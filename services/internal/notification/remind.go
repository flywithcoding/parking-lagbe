package notification

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5"
)

// A reminder is due from a while before a moment until that moment. A booking that was made
// inside this time gets none: its driver knows, because they booked just now.
var reminders = []struct {
	due  string
	note func(booking) note
}{
	{`status = 'pending_payment' and payment_deadline > now() and payment_deadline <= now() + interval '5 minutes'
	  and created_at < payment_deadline - interval '5 minutes'`,
		func(b booking) note {
			return note{to: b.UserID, kind: "payment_due", title: "Pay in the next 5 minutes",
				message: fmt.Sprintf("Your space at %s waits for the payment until %s.", b.Garage, b.Deadline.In(dhaka).Format(clock))}
		}},
	{`status = 'confirmed' and start_time > now() and start_time <= now() + interval '30 minutes'
	  and created_at < start_time - interval '30 minutes'`,
		func(b booking) note {
			return note{to: b.UserID, kind: "starts_soon", title: "Your parking starts soon",
				message: fmt.Sprintf("%s, from %s.", b.Garage, b.Start.In(dhaka).Format(clock))}
		}},
	// A driver who has not come yet, as far as the owner said, needs no reminder to leave.
	{`status = 'in_progress' and arrive_by is null and end_time > now() and end_time <= now() + interval '15 minutes'
	  and start_time < end_time - interval '15 minutes'`,
		func(b booking) note {
			return note{to: b.UserID, kind: "ends_soon", title: "Your parking ends soon",
				message: fmt.Sprintf("Your time at %s ends at %s.", b.Garage, b.End.In(dhaka).Format(clock))}
		}},
	// arrive_by is set only while the space depends on one of the owner's two buttons.
	{`arrive_by > now() and start_time <= now() - interval '15 minutes'`,
		func(b booking) note {
			return note{to: b.OwnerID, kind: ownerKind + "record_arrival", title: "Did the driver come?",
				message: fmt.Sprintf("%s at %s. Record the arrival or the payment before %s, or the space is given free.", b.driver(), b.Garage, b.ArriveBy.In(dhaka).Format(clock))}
		}},
}

// Remind sends the reminders that are due. Every copy of the service runs it: the key of a
// reminder is the same in all of them, so only the first one is stored.
func (s *Store) Remind(ctx context.Context) error {
	for _, r := range reminders {
		rows, err := s.DB.Query(ctx, selectBooking+`where `+r.due)
		if err != nil {
			return err
		}
		due, err := pgx.CollectRows(rows, pgx.RowToStructByPos[booking])
		if err != nil {
			return err
		}
		for _, b := range due {
			n := r.note(b)
			n.event, n.booking = "reminder:"+b.ID, b.ID
			if err := s.send(ctx, n); err != nil {
				return err
			}
		}
	}
	return nil
}
