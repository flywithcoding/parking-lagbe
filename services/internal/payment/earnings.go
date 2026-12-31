package payment

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5"
)

// Sums are kept apart on purpose. The first is money that the gateway confirmed, less every refund.
// The second is what the owner says they received. They are never added up.
type Sums struct {
	Online         string `json:"online"`
	OnlineMonth    string `json:"online_month"` // of the payments that came in this month
	AtGarage       string `json:"at_garage"`
	AtGarageMonth  string `json:"at_garage_month"`
	OnlineRefunded string `json:"online_refunded"` // already taken off
	OnlinePayments int    `json:"online_payments"`
	GaragePayments int    `json:"garage_payments"`
}

type GarageSums struct {
	GarageID   string `json:"garage_id"`
	GarageName string `json:"garage_name"`
	Sums
}

// Received is one payment for a booking.
type Received struct {
	BookingID  string    `json:"booking_id"`
	GarageName string    `json:"garage_name"`
	AtGarage   bool      `json:"at_garage"`
	Amount     string    `json:"amount"`
	Refunded   string    `json:"refunded"`
	At         time.Time `json:"at"`
}

type Earnings struct {
	Sums
	Garages []GarageSums `json:"garages"`
	Latest  []Received   `json:"latest"`
	Test    bool         `json:"test"` // payments of the sandbox: no real money
}

// A refund counts from the moment it is asked for, because that money is not the owner's any
// more. Payments of the sandbox and real ones are never mixed.
const received = `
	with received as (
		select b.garage_id, b.garage_name, b.id as booking_id, false as at_garage, p.amount,
		       greatest(p.refunded_amount, coalesce(r.amount, 0)) as refunded, p.paid_at as at
		from payment.payments p
		join payment.v_owner_booking b on b.id = p.booking_id
		left join payment.refunds r on r.payment_id = p.id
		where b.owner_id = $1::uuid and p.status in ('paid', 'refunded', 'partially_refunded') and p.is_test = $2::boolean
		union all
		select garage_id, garage_name, id, true, garage_amount, 0, garage_paid_at
		from payment.v_owner_booking where owner_id = $1::uuid and garage_paid_at is not null) `

func (s *Service) Earnings(ctx context.Context, ownerID string) (e Earnings, err error) {
	e.Test = !s.Gateway.Live()
	rows, err := s.DB.Query(ctx, received+`
		select coalesce(garage_id::text, ''), coalesce(garage_name, ''),
		       coalesce(sum(amount - refunded) filter (where not at_garage), 0.00)::text,
		       coalesce(sum(amount - refunded) filter (where not at_garage and this_month), 0.00)::text,
		       coalesce(sum(amount) filter (where at_garage), 0.00)::text,
		       coalesce(sum(amount) filter (where at_garage and this_month), 0.00)::text,
		       coalesce(sum(refunded) filter (where not at_garage), 0.00)::text,
		       count(*) filter (where not at_garage), count(*) filter (where at_garage)
		from received, lateral (select date_trunc('month', at at time zone 'Asia/Dhaka') = date_trunc('month', now() at time zone 'Asia/Dhaka') as this_month) m
		group by grouping sets ((), (garage_id, garage_name))
		order by garage_id is not null, garage_name, garage_id`, ownerID, e.Test)
	if err != nil {
		return e, err
	}
	found, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) (g GarageSums, err error) {
		err = row.Scan(&g.GarageID, &g.GarageName, &g.Online, &g.OnlineMonth, &g.AtGarage, &g.AtGarageMonth, &g.OnlineRefunded, &g.OnlinePayments, &g.GaragePayments)
		return
	})
	if err != nil {
		return e, err
	}
	e.Sums, e.Garages = found[0].Sums, found[1:] // the row of everything exists even without a payment

	rows, err = s.DB.Query(ctx, received+`
		select booking_id::text, garage_name, at_garage, amount::text, refunded::numeric(10,2)::text, at
		from received order by at desc, booking_id limit 20`, ownerID, e.Test)
	if err != nil {
		return e, err
	}
	e.Latest, err = pgx.CollectRows(rows, pgx.RowToStructByPos[Received])
	return e, err
}

// Open is a payment or a refund that a person has to look at. See the README.
type Open struct {
	Kind      string    `json:"kind"`
	PaymentID string    `json:"payment_id"`
	BookingID string    `json:"booking_id"`
	TranID    string    `json:"tran_id"`
	Amount    string    `json:"amount"`
	Test      bool      `json:"test"`
	Problem   *string   `json:"problem"`
	CreatedAt time.Time `json:"created_at"`
}

// NeedPerson lists the oldest first.
func (s *Service) NeedPerson(ctx context.Context) ([]Open, error) {
	rows, err := s.DB.Query(ctx, `select kind, payment_id::text, booking_id::text, tran_id, amount::text, is_test, problem, created_at
		from payment.v_needs_person order by created_at, payment_id limit 200`)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, pgx.RowToStructByPos[Open])
}
