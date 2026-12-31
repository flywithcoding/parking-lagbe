package booking

import (
	"context"

	"github.com/jackc/pgx/v5"

	"parkinglagbe/internal/platform"
)

// Summary is what the home page of a customer says about their bookings.
type Summary struct {
	Active    int       `json:"active"` // booked, now or later
	Unpaid    int       `json:"unpaid"`
	Completed int       `json:"completed"`
	ToReview  int       `json:"to_review"`
	Next      []Details `json:"next"`   // at most two, and what needs the customer is first
	Review    []Details `json:"review"` // the last one without a review, if any
}

const (
	stillUnpaid = `(status = 'pending_payment' and payment_deadline > now())`
	toReview    = `(status = 'completed' and payment_status in ('paid', 'paid_at_garage') and review_rating is null)`
)

func (s *Store) Summary(ctx context.Context, userID string) (out Summary, err error) {
	err = s.DB.QueryRow(ctx, `
		select count(*) filter (where status in ('confirmed', 'in_progress')), count(*) filter (where `+stillUnpaid+`),
		       count(*) filter (where status = 'completed'), count(*) filter (where `+toReview+`)
		from booking.v_booking where user_id = $1::uuid`, userID).Scan(&out.Active, &out.Unpaid, &out.Completed, &out.ToReview)
	if err != nil {
		return out, err
	}
	if out.Next, err = list[Details](s.DB.Query(ctx, selectDetails+`
		where user_id = $1::uuid and (status in ('confirmed', 'in_progress') or `+stillUnpaid+`)
		order by status <> 'pending_payment', status <> 'in_progress', start_time, id limit 2`, userID)); err != nil {
		return out, err
	}
	out.Review, err = list[Details](s.DB.Query(ctx, selectDetails+`
		where user_id = $1::uuid and `+toReview+` order by end_time desc, id limit 1`, userID))
	return out, err
}

// OwnerSummary is what the dashboard of an owner says about the bookings of their garages.
type OwnerSummary struct {
	Total     int            `json:"total"` // without those that nobody paid for
	Upcoming  int            `json:"upcoming"`
	Active    int            `json:"active"`
	Completed int            `json:"completed"`
	ToRecord  int            `json:"to_record"`
	Needs     []OwnerBooking `json:"needs"` // the driver pays at the garage, and the owner has a button to press
	Next      []OwnerBooking `json:"next"`
}

// A no-show can still be corrected, but it does not ask for anything.
const toRecord = `(can_record_payment and not no_show)`

func (s *Store) OwnerSummary(ctx context.Context, ownerID string) (out OwnerSummary, err error) {
	err = s.DB.QueryRow(ctx, `
		select count(*) filter (where status in ('confirmed', 'in_progress', 'completed')), count(*) filter (where status = 'confirmed'),
		       count(*) filter (where status = 'in_progress'), count(*) filter (where status = 'completed'), count(*) filter (where `+toRecord+`)
		from booking.v_booking where owner_id = $1::uuid`, ownerID).Scan(&out.Total, &out.Upcoming, &out.Active, &out.Completed, &out.ToRecord)
	if err != nil {
		return out, err
	}
	// The space that is lost first comes first.
	if out.Needs, err = list[OwnerBooking](s.DB.Query(ctx, selectForOwner+`
		where owner_id = $1::uuid and `+toRecord+` order by arrive_by nulls last, start_time, id limit 5`, ownerID)); err != nil {
		return out, err
	}
	out.Next, err = list[OwnerBooking](s.DB.Query(ctx, selectForOwner+`
		where owner_id = $1::uuid and status in ('confirmed', 'in_progress') and not `+toRecord+`
		order by start_time, id limit 3`, ownerID))
	return out, err
}

// OneForOwner is one booking of the caller's garages.
func (s *Store) OneForOwner(ctx context.Context, ownerID, id string) (OwnerBooking, error) {
	return platform.Single[OwnerBooking](s.DB.Query(ctx, selectForOwner+`where id = $2::uuid and owner_id = $1::uuid`, ownerID, id))
}

func list[T any](rows pgx.Rows, err error) ([]T, error) {
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, pgx.RowToStructByPos[T])
}
