package notification

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"parkinglagbe/internal/platform"
)

// booking is what a message about it may say.
type booking struct {
	ID, UserID, OwnerID string
	Garage, Customer    string
	Vehicle             *string
	Start, End          time.Time
	Price               string
	PaymentMethod       string
	PaymentStatus       string
	Deadline            *time.Time
	ArriveBy            *time.Time
	Reviewed, WasBooked bool
}

const selectBooking = `
	select id::text, user_id::text, owner_id::text, garage_name, customer_name, vehicle_number, start_time, end_time,
	       total_price::text, payment_method, payment_status, payment_deadline, arrive_by, reviewed, was_confirmed
	from notify.v_booking `

func (b booking) when() string   { return period(b.Start, b.End) }
func (b booking) atGarage() bool { return b.PaymentMethod == "garage" }

// driver is how the owner knows them at the gate.
func (b booking) driver() string {
	if b.Vehicle != nil {
		return b.Customer + " (" + *b.Vehicle + ")"
	}
	return b.Customer
}

// The texts of the reminders and of the messages to an owner start with this.
const ownerKind = "owner_"

// OnEvent writes the messages about one event. It may get the same event again.
func (s *Store) OnEvent(ctx context.Context, topic string, payload []byte) error {
	var e struct {
		BookingID     string `json:"booking_id"`
		PaymentID     string `json:"payment_id"`
		PaymentStatus string `json:"payment_status"`
		NoShow        bool   `json:"no_show"`
	}
	switch topic {
	case "booking.confirmed", "booking.cancelled", "booking.expired", "booking.completed", "booking.unfulfillable", "payment.refunded":
	default:
		return nil
	}
	if err := json.Unmarshal(payload, &e); err != nil {
		return err
	}
	b, err := platform.Single[booking](s.DB.Query(ctx, selectBooking+`where id = $1::uuid`, e.BookingID))
	if errors.Is(err, platform.ErrNotFound) {
		return nil // nobody is left to tell
	}
	if err != nil {
		return err
	}

	about := e.BookingID
	if topic == "booking.unfulfillable" || topic == "payment.refunded" {
		about = e.PaymentID // a booking can have more than one payment
	}
	event := topic + ":" + about
	customer := func(kind, title, message string, email bool) note {
		return note{event, b.UserID, kind, b.ID, title, message, email}
	}
	owner := func(kind, title, message string, email bool) note {
		return note{event, b.OwnerID, ownerKind + kind, b.ID, title, message, email}
	}

	var notes []note
	switch topic {
	case "booking.confirmed":
		if b.End.Before(time.Now()) {
			break // the event waited so long that this is no news any more
		}
		pays, gets := "It is paid.", "Paid online."
		if b.atGarage() {
			pays, gets = fmt.Sprintf("Pay %s at the garage.", taka(b.Price)), fmt.Sprintf("The driver pays you %s at the garage.", taka(b.Price))
			if b.ArriveBy != nil {
				pays += fmt.Sprintf(" The space waits for you until %s.", b.ArriveBy.In(dhaka).Format(clock))
			}
		}
		notes = append(notes,
			customer("booking_confirmed", "Your parking is booked", fmt.Sprintf("%s, %s. %s", b.Garage, b.when(), pays), true),
			owner("new_booking", "New booking", fmt.Sprintf("%s at %s, %s. %s", b.driver(), b.Garage, b.when(), gets), true))

	case "booking.cancelled":
		back := ""
		if e.PaymentStatus == "paid" {
			back = fmt.Sprintf(" Your %s goes back to you.", taka(b.Price))
		}
		notes = append(notes, customer("booking_cancelled", "Your booking is cancelled", fmt.Sprintf("%s, %s.%s", b.Garage, b.when(), back), true))
		if b.WasBooked { // of an unpaid one the owner never heard
			notes = append(notes, owner("booking_cancelled", "A booking was cancelled",
				fmt.Sprintf("%s at %s, %s. The space is free again.", b.driver(), b.Garage, b.when()), true))
		}

	case "booking.expired":
		if e.NoShow {
			notes = append(notes,
				customer("no_show", "Your space was given free", fmt.Sprintf("Nobody recorded that you came to %s, %s. If you are there, talk to the owner.", b.Garage, b.when()), false),
				owner("no_show", "A driver did not come", fmt.Sprintf("%s at %s, %s. The space is free again. If the driver came, record it on the booking.", b.driver(), b.Garage, b.when()), false))
		} else {
			notes = append(notes, customer("booking_expired", "Your booking ran out", fmt.Sprintf("%s, %s. The payment did not arrive in time, so the space is free again.", b.Garage, b.when()), false))
		}

	case "booking.completed":
		if !b.Reviewed && (b.PaymentStatus == "paid" || b.PaymentStatus == "paid_at_garage") {
			notes = append(notes, customer("review", "How was your parking?", fmt.Sprintf("Write a review of %s. It helps other drivers.", b.Garage), false))
		}

	case "booking.unfulfillable":
		notes = append(notes, customer("money_back", "Your money goes back to you", fmt.Sprintf("Your payment for %s, %s arrived, but we could not book the space.", b.Garage, b.when()), false))

	case "payment.refunded":
		var amount string
		if err := s.DB.QueryRow(ctx, `select refunded_amount::text from notify.v_payment where id = $1::uuid`, e.PaymentID).Scan(&amount); err != nil {
			return err
		}
		notes = append(notes, customer("refunded", "Your refund was sent", fmt.Sprintf("%s for %s, %s. Your bank or wallet can take some days to show it.", taka(amount), b.Garage, b.when()), true))
	}
	for _, n := range notes {
		if err := s.send(ctx, n); err != nil {
			return err
		}
	}
	return nil
}
