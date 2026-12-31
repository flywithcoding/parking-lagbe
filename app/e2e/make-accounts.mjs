// Makes five customers and four owners in the local Supabase, signs them in, and saves the
// sign-ins in e2e/.auth/ for the screen checks. Safe to run again.
//
//   node e2e/make-accounts.mjs
//
// It needs `npx supabase start` and the API at EXPO_PUBLIC_API_URL. A saved sign-in lasts an
// hour, so run it before each audit. WEB_URL must be the address that the audit opens.
import { execFileSync, execSync } from 'node:child_process';
import { randomBytes } from 'node:crypto';
import { mkdirSync, readFileSync, writeFileSync } from 'node:fs';
import { fileURLToPath } from 'node:url';

import { createClient } from '@supabase/supabase-js';

// For the local database only, so it may stand here. Use it to sign in by hand.
const password = 'local-test-only';
const accounts = {
  customer: { email: 'customer@example.com', full_name: 'Mohammad Abdullah Al Mamun Chowdhury Rahman', phone: '+8801712345678', role: 'user' },
  newCustomer: { email: 'new-customer@example.com', full_name: 'Customer Without Anything', phone: '', role: 'user' },
  testCustomer: { email: 'test-customer@example.com', full_name: 'Customer For Tests', phone: '', role: 'user' },
  // Only one booking at a time can wait for payment at a garage, so each browser has a driver of its own.
  'garagePayer-chromium': { email: 'garage-payer-chromium@example.com', full_name: 'Karim Uddin', phone: '', role: 'user' },
  'garagePayer-webkit': { email: 'garage-payer-webkit@example.com', full_name: 'Rahima Khatun', phone: '', role: 'user' },
  owner: { email: 'owner@example.com', full_name: 'Test Owner', phone: '', role: 'owner' },
  newOwner: { email: 'new-owner@example.com', full_name: 'Owner Without Garages', phone: '', role: 'owner' },
  searchOwner: { email: 'search-owner@example.com', full_name: 'Owner For Searches', phone: '', role: 'owner' },
  testOwner: { email: 'test-owner@example.com', full_name: 'Owner For Tests', phone: '', role: 'owner' },
};

const api = process.env.EXPO_PUBLIC_API_URL ?? 'http://localhost:8000';
const web = process.env.WEB_URL ?? 'http://localhost:8081';
const root = fileURLToPath(new URL('../..', import.meta.url));
const status = JSON.parse(execSync('npx --yes supabase@3.8.0 status -o json', { cwd: root, stdio: ['ignore', 'pipe', 'ignore'] }).toString());
const url = process.env.EXPO_PUBLIC_SUPABASE_URL ?? status.API_URL;

// Never against a real project: these accounts have a password that everyone can read.
for (const address of [url, status.API_URL, api, web]) {
  if (!['127.0.0.1', 'localhost'].includes(new URL(address).hostname)) {
    console.error(`Refused: ${address} is not on this computer. Test accounts are for local development only.`);
    process.exit(1);
  }
}

const must = ({ data, error }) => {
  if (error) throw error;
  return data;
};
const admin = createClient(url, status.SECRET_KEY, { auth: { persistSession: false, autoRefreshToken: false } });

const dir = new URL('./.auth/', import.meta.url);
mkdirSync(dir, { recursive: true });

async function signIn(name, { email, ...profile }) {
  const made = await admin.auth.admin.createUser({ email, password, email_confirm: true, user_metadata: profile });
  if (made.error && made.error.code !== 'email_exists') throw made.error;
  // Supabase writes the sign-in here under the same name that it uses in the browser.
  const saved = new Map();
  const client = createClient(url, status.PUBLISHABLE_KEY, {
    auth: {
      autoRefreshToken: false,
      storage: { getItem: (k) => saved.get(k) ?? null, setItem: (k, v) => void saved.set(k, v), removeItem: (k) => void saved.delete(k) },
    },
  });
  const { session } = must(await client.auth.signInWithPassword({ email, password }));
  const localStorage = [...saved].map(([key, value]) => ({ name: key, value }));
  writeFileSync(new URL(`${name}.json`, dir), JSON.stringify({ cookies: [], origins: [{ origin: new URL(web).origin, localStorage }] }));
  const call = async (path, init) => {
    const res = await fetch(api + path, { ...init, headers: { Authorization: `Bearer ${session.access_token}`, 'Content-Type': 'application/json' } });
    if (!res.ok) throw new Error(`${path}: ${res.status} ${await res.text()}`);
    return res.json();
  };
  return { call, client, id: session.user.id };
}

const { call: customer, id: customerId } = await signIn('customer', accounts.customer);
await signIn('newCustomer', accounts.newCustomer);
const { call: testCustomer, id: testCustomerId } = await signIn('testCustomer', accounts.testCustomer);
const payers = [];
for (const name of ['garagePayer-chromium', 'garagePayer-webkit']) payers.push((await signIn(name, accounts[name])).call);
const owner = await signIn('owner', accounts.owner);
await signIn('newOwner', accounts.newOwner);
await signIn('testOwner', accounts.testOwner);
const searchOwner = await signIn('searchOwner', accounts.searchOwner);

// One vehicle with long texts, so the audit sees how they wrap.
let [vehicle] = await customer('/v1/vehicles');
vehicle ??= await customer('/v1/vehicles', {
  method: 'POST',
  body: JSON.stringify({ vehicle_type: 'car', registration_number: 'CHATTOGRAM METRO-GHA 12-3456', brand: 'Mercedes-Benz', model: 'E 350 e Exclusive Estate', color: 'Selenite grey metallic' }),
});
const testCar = 'DHAKA METRO-GA 11-2233';
for (const driver of [testCustomer, ...payers]) {
  if ((await driver('/v1/vehicles')).some((v) => v.registration_number === testCar)) continue;
  await driver('/v1/vehicles', { method: 'POST', body: JSON.stringify({ vehicle_type: 'car', registration_number: testCar, brand: 'Toyota', model: 'Axio', color: '' }) });
}

// Two garages: one with a photo and long texts, and one that is closed and has only what it needs.
async function addGarage(garage, by = owner) {
  const path = `${by.id}/${randomBytes(16).toString('hex')}`;
  for (const ending of ['', '-small']) {
    must(await by.client.storage.from('garage-images').upload(`${path}${ending}.jpg`, readFileSync(new URL('garage.jpg', import.meta.url)), { contentType: 'image/jpeg' }));
  }
  return by.call('/v1/owner/garages', { method: 'POST', body: JSON.stringify({ ...garage, image_path: `${path}.jpg` }) });
}
let garage = (await owner.call('/v1/owner/garages')).find((g) => g.landmark);
if (!garage) {
  await addGarage({
    name: 'Abir Home', address: '445', district: 'Dhaka', area: 'Matikata', latitude: 23.8203, longitude: 90.3925,
    price_per_hour: '45.50', total_spaces: 1, vehicle_type: 'motorcycle', open_time: '00:00', close_time: '24:00', is_active: false,
  });
  const amenities = await owner.call('/v1/amenities');
  garage = await addGarage({
    name: 'Bashundhara Residential Area Block D Underground Parking', address: 'Plot 1234, Road 15 (East), Block D, Bashundhara Residential Area, beside the central mosque',
    division: 'Dhaka', district: 'Dhaka', area: 'Bashundhara Residential Area', landmark: 'Opposite the Evercare Hospital emergency gate', postal_code: '1229',
    latitude: 23.8151, longitude: 90.4312, price_per_hour: '12500.00', total_spaces: 120, vehicle_type: 'suv', open_time: '06:00', close_time: '23:30',
    description: 'The entrance is narrow. Drive slowly.\nThe guard shows you your space.', amenity_ids: amenities.slice(0, 5).map((a) => a.id),
  });
}

// What the search shows, in a town where no other test puts garages. Two are at the same address.
const sylhet = { district: 'Sylhet', division: 'Sylhet', vehicle_type: 'car', open_time: '00:00', close_time: '24:00', total_spaces: 3 };
const searchable = [
  { name: 'Ambarkhana Point Parking', address: '12 Airport Road', area: 'Ambarkhana', latitude: 24.905, longitude: 91.87, price_per_hour: '45.50' },
  { name: 'Zindabazar Budget Garage', address: '3 Zindabazar Road', area: 'Zindabazar', latitude: 24.8955, longitude: 91.8712, price_per_hour: '30.00' },
  { name: 'Shahjalal Uposhahar Underground Parking Beside The Central Community Centre', address: 'Block D, Road 34, Shahjalal Uposhahar, opposite the northern gate of the community centre', area: 'Shahjalal Uposhahar Residential Area', latitude: 24.8895, longitude: 91.8925, price_per_hour: '12500.00', full: true },
  { name: 'Twin Garage East', address: '1 Subidbazar', area: 'Subidbazar', latitude: 24.9062, longitude: 91.855, price_per_hour: '60.00' },
  { name: 'Twin Garage West', address: '1 Subidbazar', area: 'Subidbazar', latitude: 24.9062, longitude: 91.855, price_per_hour: '55.00' },
];
const there = await searchOwner.call('/v1/owner/garages');
const allAmenities = await owner.call('/v1/amenities');
const searched = {};
for (const { full, ...g } of searchable) {
  const made = there.find((t) => t.name === g.name) ?? (await addGarage({ ...sylhet, ...g, landmark: full ? 'Next to the water tank' : undefined, description: full ? 'The entrance is narrow. Drive slowly.' : undefined, amenity_ids: allAmenities.slice(0, full ? 6 : 1).map((a) => a.id) }, searchOwner));
  searched[g.name] = made.id;
  if (full || g.name === 'Ambarkhana Point Parking') await searchOwner.call(`/v1/owner/garages/${made.id}`, { method: 'PATCH', body: JSON.stringify({ pay_at_garage: true }) });
}

// A booking in every state, in the garage with the long name, and enough old ones to fill a page.
// The rules of the database allow none of this at once, so they are off while these rows are made.
const inGarage = searched[searchable.find((g) => g.full).name];
const mine = `user_id in ('${customerId}', '${testCustomerId}') and idempotency_key like 'audit-%'`;
const at = (days, hour) => `((now() at time zone 'Asia/Dhaka')::date + ${days} + interval '${hour} hours') at time zone 'Asia/Dhaka'`;
const row = (key, from, to, hours, state, paid) =>
  `('audit-${key}', ${from}, ${to}, ${hours}, '${state}', '${paid ? 'paid' : 'pending'}')`;
const rows = [
  row('pending', at(1, 10), at(1, 12.5), 3, 'pending_payment', false),
  row('confirmed', at(2, 14), at(2, 16), 2, 'confirmed', true),
  row('active', `now() - interval '1 hour'`, `now() + interval '20 hours'`, 21, 'in_progress', true),
  row('completed', at(-1, 9), at(-1, 10), 1, 'completed', true),
  row('cancelled', at(-1, 11), at(-1, 12), 1, 'cancelled', false),
  row('expired', at(-1, 13), at(-1, 14), 1, 'expired', false),
  ...[1, 2, 3].map((n) => row(`full-${n}`, at(3, 10), at(3, 12), 2, 'confirmed', true)),
  ...Array.from({ length: 25 }, (_, n) => row(`old-${n}`, at(-2 - n, 9), at(-2 - n, 11), 2, 'completed', true)),
];
const made = execFileSync('docker', ['exec', '-i', 'supabase_db_parking-lagbe', 'psql', '-U', 'postgres', '-v', 'ON_ERROR_STOP=1', '-qAt'], {
  input: `
    begin;
    alter table booking.bookings disable trigger user;
    delete from booking.booking_status_history where booking_id in (select id from booking.bookings where ${mine});
    create temp table old on commit drop as select id from payment.payments where booking_id in (select id from booking.bookings where ${mine});
    delete from payment.payment_events where payment_id in (select id from old);
    delete from payment.refunds where payment_id in (select id from old);
    delete from payment.payments where id in (select id from old);
    delete from garage.reviews where booking_id in (select id from booking.bookings where ${mine});
    delete from booking.bookings where ${mine};
    insert into booking.bookings (user_id, garage_id, vehicle_id, start_time, end_time, hourly_rate, billable_hours, total_price, status, payment_status, payment_deadline, idempotency_key)
    select '${customerId}', g.id, '${vehicle.id}', v.s, v.e, g.price_per_hour, v.h, g.price_per_hour * v.h, v.state, v.paid, v.s, v.key
    from garage.garages g, (values ${rows.join(',')}) v(key, s, e, h, state, paid) where g.id = '${inGarage}';
    -- Paid at the garage. One that is still to be paid per person, so the one who is parked now is someone else.
    insert into booking.bookings (user_id, garage_id, start_time, end_time, hourly_rate, billable_hours, total_price, status, payment_deadline, idempotency_key,
                                  payment_method, payment_status, arrived_at, no_show_at, garage_paid_at, garage_paid_by)
    select v.who::uuid, g.id, v.s, v.e, g.price_per_hour, 2, g.price_per_hour * 2, v.state, v.s, 'audit-garage-' || v.key, 'garage',
           case when v.paid then 'paid_at_garage' else 'pending' end, case when v.arrived then v.s end, case when v.state = 'expired' then v.s end,
           case when v.paid then v.s end, case when v.paid then g.owner_id end
    from garage.garages g, (values
      ('${customerId}', 'waiting', ${at(4, 10)}, ${at(4, 12)}, 'confirmed', false, false),
      ('${testCustomerId}', 'parked', now() - interval '1 hour', now() + interval '20 hours', 'in_progress', true, false),
      ('${customerId}', 'unrecorded', now() - interval '4 hours', now() - interval '2 hours', 'completed', true, false),
      ('${customerId}', 'no-show', now() - interval '5 hours', now() - interval '3 hours', 'expired', false, false),
      ('${customerId}', 'paid', now() - interval '7 hours', now() - interval '5 hours', 'completed', true, true)) v(who, key, s, e, state, arrived, paid)
    where g.id = '${inGarage}';
    -- A payment in every state. Refunds are not marked as tests, so payment-service leaves them alone.
    create temp table pay on commit drop as
      select p.*, gen_random_uuid() as id, b.id as booking_id, b.total_price from booking.bookings b
      join (values ('verifying', 'pending', 'pending', null, null), ('failed', 'pending', 'failed', null, null), ('held', 'pending', 'pending', 'made for the audit', null),
                   ('booked', 'confirmed', 'paid', null, null), ('twice', 'confirmed', 'paid', null, 'accepted'), ('late', 'expired', 'paid', null, 'accepted'),
                   ('earned', 'completed', 'paid', null, null), ('partly', 'old-3', 'partially_refunded', null, null))
        p(name, key, status, why, refund) on b.idempotency_key = 'audit-' || p.key where b.user_id = '${customerId}';
    insert into payment.payments (id, booking_id, user_id, provider, amount, status, is_test, review_reason, reviewed_at, paid_at, refunded_amount)
      select id, booking_id, '${customerId}', 'sslcommerz', total_price, status, refund is null, why, case when why is not null then now() end,
             case when status in ('paid', 'partially_refunded') then now() - interval '1 hour' end, case when name = 'partly' then 5000 else 0 end from pay;
    insert into payment.refunds (payment_id, amount, reason, status) select id, total_price, 'audit', refund from pay where refund is not null;
    update booking.bookings b set paid_payment_id = pay.id from pay where b.id = pay.booking_id and pay.name in ('booked', 'earned');
    alter table booking.bookings enable trigger user;
    -- The old bookings are reviewed, and the newest completed one is not.
    insert into garage.reviews (booking_id, garage_id, user_id, rating, comment, created_at)
      select id, garage_id, user_id, 5 - n % 4, case when n = 0 then 'The guard showed me my space at once.\n\nThe entrance is narrow for a big car, and the ramp is dark in the evening. Everything else was good: clean, safe, and close to the northern gate of the community centre.' when n % 3 = 0 then 'Good' end, end_time + interval '1 hour'
      from (select *, substr(idempotency_key, 11)::int as n from booking.bookings where user_id = '${customerId}' and idempotency_key like 'audit-old-%') b;
    -- More than one page for the customer, and a few for the owner.
    delete from notify.notifications where dedupe_key like 'audit-%';
    insert into notify.notifications (user_id, title, message, type, reference_id, is_read, dedupe_key, created_at)
      select v.who::uuid, v.title, v.message, v.type, b.id, v.old, 'audit-' || v.type || v.who, now() - v.ago::interval
      from (values
        ('${customerId}', 'ends_soon', 'active', 'Your parking ends soon', 'Your time at Shahjalal Uposhahar Underground Parking Beside The Central Community Centre ends at 6:00 PM. Please leave by then.', '5 minutes', false),
        ('${customerId}', 'booking_confirmed', 'confirmed', 'Your parking is booked', 'Shahjalal Uposhahar Underground Parking Beside The Central Community Centre, Sat, 2 Jan 2027, 2:00 PM – 4:00 PM. It is paid.', '2 hours', false),
        ('${customerId}', 'refunded', 'late', 'Your refund was sent', '৳12,500 for Shahjalal Uposhahar Underground Parking Beside The Central Community Centre. Your bank or wallet can take some days to show it.', '3 hours', true),
        ('${searchOwner.id}', 'owner_new_booking', 'garage-waiting', 'New booking', 'Mohammad Abdullah Al Mamun Chowdhury Rahman booked Shahjalal Uposhahar Underground Parking Beside The Central Community Centre.', '5 minutes', false),
        ('${searchOwner.id}', 'owner_record_arrival', 'garage-unrecorded', 'Is the driver here?', 'Record it, or the space is given free.', '4 hours', true)) v(who, type, key, title, message, ago, old)
      join booking.bookings b on b.idempotency_key = 'audit-' || case when v.key = 'late' then 'expired' else v.key end and b.user_id = '${customerId}';
    insert into notify.notifications (user_id, title, message, type, reference_id, is_read, dedupe_key, created_at)
      select user_id, 'How was your parking?', 'You can write a review now.', 'review', id, true, idempotency_key, end_time from booking.bookings where user_id = '${customerId}' and idempotency_key like 'audit-old-%';
    create temp table made as select 'payment-' || name as name, id from pay;
    commit;
    select name || ' ' || id from made;
    select substr(idempotency_key, 7) || ' ' || id from booking.bookings where ${mine};
    select 'fullDay ' || ((now() at time zone 'Asia/Dhaka')::date + 3);`,
}).toString();
const { fullDay, ...bookings } = Object.fromEntries(made.trim().split(/\r?\n/).map((line) => line.split(' ')));
writeFileSync(new URL('data.json', dir), JSON.stringify({ vehicle: vehicle.id, garage: garage.id, searched, bookings, fullDay }));
console.log(`Saved the sign-ins of ${Object.values(accounts).map((a) => a.email).join(', ')} in e2e/.auth/`);
