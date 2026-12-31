-- Step 11: notifications, email, earnings, and what an admin can do.

---------------------------------------------------------------- suspending an owner closes their garages

-- The owner's switch and the admin's switch for one garage exist already. This one follows the
-- owner's account. takes_bookings is the answer of all three, so no query can forget one of them.
alter table garage.garages add column owner_suspended boolean not null default false;
update garage.garages g set owner_suspended = true
  from account.profiles p where p.id = g.owner_id and not p.is_active;
alter table garage.garages add column takes_bookings boolean not null
  generated always as (is_active and not is_suspended and not owner_suspended) stored;
drop index garage.garages_geog_idx;
create index garages_geog_idx on garage.garages using gist (geog) where takes_bookings;

create function garage.follow_owner() returns trigger
language plpgsql security definer set search_path = '' as $$
begin
  update garage.garages set owner_suspended = not new.is_active where owner_id = new.id;
  return null;
end $$;
create trigger profiles_garages after update of is_active on account.profiles
  for each row when (new.is_active is distinct from old.is_active) execute function garage.follow_owner();

-- The token of a suspended owner works until it runs out. The lock makes this wait for a
-- suspension that is being written at the same moment.
create function garage.start_with_owner() returns trigger
language plpgsql security definer set search_path = '' as $$
begin
  select not is_active into new.owner_suspended from account.profiles where id = new.owner_id for share;
  new.owner_suspended := coalesce(new.owner_suspended, false);     -- no such person: the foreign key says so
  return new;
end $$;
create trigger garages_owner before insert on garage.garages
  for each row execute function garage.start_with_owner();
revoke execute on function garage.follow_owner, garage.start_with_owner from public;

create or replace view booking.v_garage_terms as
  select id, price_per_hour, vehicle_type from garage.garages where takes_bookings;
create or replace view booking.v_garage as
  select g.id, g.owner_id, g.name, g.address, g.area, g.district, g.latitude, g.longitude,
         g.price_per_hour, g.total_spaces, g.vehicle_type, g.open_time, g.close_time,
         g.takes_bookings,
         (select i.storage_path from garage.garage_images i where i.garage_id = g.id and i.is_primary) as image_path,
         g.pay_at_garage
  from garage.garages g;

-- As before, but "is this garage open for booking" is now takes_bookings.
create or replace function booking.guard_booking() returns trigger
language plpgsql security definer set search_path = '' as $$
declare
  g record;
  day date;
  takes_space boolean := new.status in ('pending_payment','confirmed','in_progress');
begin
  if tg_op = 'UPDATE' then
    if (new.garage_id, new.user_id, new.start_time, new.end_time, new.hourly_rate, new.total_price, new.payment_method)
       is distinct from
       (old.garage_id, old.user_id, old.start_time, old.end_time, old.hourly_rate, old.total_price, old.payment_method) then
      raise exception 'booking terms are fixed' using errcode = 'PL001';
    end if;
    if new.status = old.status then return new; end if;
    if (old.status, new.status) not in (
      ('pending_payment','confirmed'), ('pending_payment','cancelled'), ('pending_payment','expired'),
      ('confirmed','in_progress'), ('confirmed','completed'), ('confirmed','cancelled'),
      ('in_progress','completed'), ('in_progress','cancelled'),
      ('expired','confirmed'),              -- late payment; capacity is checked again below
      ('confirmed','expired'), ('in_progress','expired'),    -- a no-show
      ('expired','in_progress'), ('expired','completed')     -- not a no-show after all
    ) then
      raise exception 'illegal status change % -> %', old.status, new.status using errcode = 'PL001';
    end if;
    if new.status = 'confirmed' and new.payment_status <> 'paid' then
      raise exception 'cannot confirm an unpaid booking' using errcode = 'PL001';
    end if;
    if new.status = 'expired' and old.status <> 'pending_payment' and not (
         new.payment_method = 'garage' and new.payment_status = 'pending' and new.arrived_at is null
         and new.no_show_at is not null and booking.arrive_by(new.start_time, new.end_time) <= now()) then
      raise exception 'not a no-show' using errcode = 'PL001';
    end if;
    if old.status = 'expired' and new.status in ('in_progress', 'completed') and not (
         new.payment_method = 'garage' and old.no_show_at is not null and new.no_show_at is null and new.arrived_at is not null) then
      raise exception 'was not a no-show' using errcode = 'PL001';
    end if;
    -- Moving between statuses that already hold the space needs no new check,
    -- except when the hold has lapsed.
    if not takes_space or old.status in ('confirmed','in_progress')
       or (old.status = 'pending_payment' and old.payment_deadline > now()) then
      return new;
    end if;
  elsif new.status <> (case new.payment_method when 'garage' then 'confirmed' else 'pending_payment' end)
        or new.payment_status <> 'pending' or new.arrived_at is not null or new.no_show_at is not null then
    raise exception 'bookings start as pending_payment, or confirmed when paid at the garage' using errcode = 'PL001';
  end if;

  -- The lock comes first. Under READ COMMITTED the reads below then see
  -- everything that the previous lock holder committed.
  perform booking.lock_garage(new.garage_id);

  select * into g from garage.garages where id = new.garage_id;
  if tg_op = 'INSERT' then
    if new.start_time <= now() then
      raise exception 'start time is in the past' using errcode = 'PL007';
    end if;
    if new.vehicle_id is not null and not exists (
         select 1 from account.vehicles where id = new.vehicle_id and user_id = new.user_id) then
      raise exception 'not your vehicle' using errcode = 'PL008';
    end if;
    if g.id is null or not g.takes_bookings then
      raise exception 'garage is not open for booking' using errcode = 'PL002';
    end if;
    if new.payment_method = 'garage' then
      if not g.pay_at_garage then
        raise exception 'garage takes no payment on the spot' using errcode = 'PL010';
      end if;
      if booking.too_many_no_shows(new.user_id) then
        raise exception 'too many no-shows' using errcode = 'PL011';
      end if;
    end if;
    day := (new.start_time at time zone 'Asia/Dhaka')::date;
    if new.start_time at time zone 'Asia/Dhaka' < day + g.open_time
       or new.end_time at time zone 'Asia/Dhaka' > day + g.close_time then
      raise exception 'outside operating hours' using errcode = 'PL003';
    end if;
  end if;
  if new.end_time <= now()
     or booking.peak_usage(new.garage_id, new.start_time, new.end_time, new.id) >= g.total_spaces then
    raise exception 'no space for this period' using errcode = 'PL004';
  end if;
  return new;
end $$;

---------------------------------------------------------------- what an admin does

create table account.admin_actions (
  id          bigint generated always as identity primary key,
  admin_id    uuid not null references account.profiles(id),
  action      text not null check (action in ('suspend', 'restore')),
  target_kind text not null check (target_kind in ('account', 'garage')),
  target_id   uuid not null,
  reason      text check (length(reason) <= 500),
  created_at  timestamptz not null default now()
);
create index admin_actions_target_idx on account.admin_actions (target_id, created_at desc);
alter table account.admin_actions enable row level security;      -- and no policy: only the functions below write it

-- The services cannot change these switches themselves. The functions ask the database whether the
-- caller is an admin, and the change and its record are one transaction.
create function account.require_admin(p_admin uuid) returns void
language plpgsql security definer set search_path = '' as $$
begin
  if not exists (select 1 from account.profiles where id = p_admin and role = 'admin' and is_active) then
    raise exception 'not an admin' using errcode = 'PL012';
  end if;
end $$;

-- Both return false when there is no such target. Asking for what is already so records nothing.
create function account.suspend_account(p_admin uuid, p_account uuid, p_suspend boolean, p_reason text) returns boolean
language plpgsql security definer set search_path = '' as $$
declare p record;
begin
  perform account.require_admin(p_admin);
  select role, is_active into p from account.profiles where id = p_account for no key update;
  if not found then return false; end if;
  if p.role = 'admin' then
    raise exception 'admins cannot be suspended here' using errcode = 'PL013';
  end if;
  if p.is_active = p_suspend then
    update account.profiles set is_active = not p_suspend where id = p_account;
    insert into account.admin_actions (admin_id, action, target_kind, target_id, reason)
    values (p_admin, case when p_suspend then 'suspend' else 'restore' end, 'account', p_account, p_reason);
  end if;
  return true;
end $$;

create function garage.suspend_garage(p_admin uuid, p_garage uuid, p_suspend boolean, p_reason text) returns boolean
language plpgsql security definer set search_path = '' as $$
declare suspended boolean;
begin
  perform account.require_admin(p_admin);
  select is_suspended into suspended from garage.garages where id = p_garage for no key update;
  if not found then return false; end if;
  if suspended <> p_suspend then
    update garage.garages set is_suspended = p_suspend where id = p_garage;
    insert into account.admin_actions (admin_id, action, target_kind, target_id, reason)
    values (p_admin, case when p_suspend then 'suspend' else 'restore' end, 'garage', p_garage, p_reason);
  end if;
  return true;
end $$;
revoke execute on function account.require_admin, account.suspend_account, garage.suspend_garage from public;
grant execute on function account.suspend_account to svc_account;
grant execute on function garage.suspend_garage to svc_garage;

-- For the admin's lists only.
create view account.v_account as
  select p.id, p.full_name, p.phone, u.email, p.role, p.is_active, p.created_at
  from account.profiles p join auth.users u on u.id = p.id;
create view garage.v_owner as
  select id, full_name, is_active from account.profiles where role = 'owner';
grant select on account.v_account to svc_account;
grant select on garage.v_owner to svc_garage;
grant select on payment.v_needs_person to svc_payment;

---------------------------------------------------------------- earnings

-- Whose garage a payment belongs to, and what owners say they received themselves.
create view payment.v_owner_booking as
  select b.id, g.owner_id, g.id as garage_id, g.name as garage_name, b.start_time,
         b.garage_paid_at, case when b.garage_paid_at is not null then b.total_price end as garage_amount
  from booking.bookings b join garage.garages g on g.id = b.garage_id;
grant select on payment.v_owner_booking to svc_payment;

---------------------------------------------------------------- notifications

-- One row for each email. It is written together with its notification, so when an event comes
-- twice and the dedupe_key stops the second notification, there is no second email either.
create table notify.emails (
  notification_id uuid primary key references notify.notifications(id) on delete cascade,
  status          text not null default 'waiting' check (status in ('waiting', 'sent', 'failed')),
  attempts        integer not null default 0,
  next_try_at     timestamptz not null default now(),     -- also the lease of the copy that sends it
  last_error      text,
  created_at      timestamptz not null default now()
);
create index emails_waiting_idx on notify.emails (next_try_at) where status = 'waiting';
alter table notify.emails enable row level security;
create policy svc on notify.emails for all to svc_notify using (true) with check (true);
grant select, insert, update on notify.emails to svc_notify;

drop index notify.notifications_user_idx;
create index notifications_user_idx on notify.notifications (user_id, created_at desc, id desc);
create index notifications_unread_idx on notify.notifications (user_id) where not is_read;

-- An open website hears that there is something new, and then asks for it.
create function notify.announce() returns trigger
language plpgsql security definer set search_path = '' as $$
begin
  perform realtime.send(jsonb_build_object('id', new.id), 'notification', 'user:' || new.user_id, true);
  return null;
end $$;
revoke execute on function notify.announce from public;
create trigger notifications_announce after insert on notify.notifications
  for each row execute function notify.announce();

-- What a message about a booking says. No phone number and no email address of anybody.
create view notify.v_booking as
  select b.id, b.user_id, b.owner_id, b.garage_name, b.customer_name, b.vehicle_number,
         b.start_time, b.end_time, b.total_price, b.status, b.payment_method, b.payment_status,
         b.payment_deadline, b.arrive_by, b.no_show, b.created_at, b.review_rating is not null as reviewed,
         exists (select 1 from booking.booking_status_history h
                 where h.booking_id = b.id and h.new_status = 'confirmed') as was_confirmed
  from booking.v_booking b;
grant execute on function booking.arrive_by to svc_notify;        -- the view above uses it
create view notify.v_payment as
  select id, booking_id, user_id, amount, refunded_amount from payment.payments;

-- An address is visible only while an email to it waits.
create view notify.v_recipient as
  select p.id, u.email from account.profiles p join auth.users u on u.id = p.id
  where p.is_active and u.email_confirmed_at is not null and exists (
    select 1 from notify.emails e join notify.notifications n on n.id = e.notification_id
    where n.user_id = p.id and e.status = 'waiting');
grant select on notify.v_booking, notify.v_payment, notify.v_recipient to svc_notify;
