package booking

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5"

	"parkinglagbe/internal/platform"
)

// PageSize is how many bookings a list shows at a time.
const PageSize = 20

// Page is a part of a list. The next part starts after the last booking of this one.
type Page[T any] struct {
	Bookings []T  `json:"bookings"`
	More     bool `json:"more"`
}

// Details is a booking as its customer sees it.
type Details struct {
	Booking
	HourlyRate     string     `json:"hourly_rate"`
	GarageName     string     `json:"garage_name"`
	GarageAddress  string     `json:"garage_address"`
	GarageArea     string     `json:"garage_area"`
	GarageDistrict string     `json:"garage_district"`
	Latitude       float64    `json:"latitude"`
	Longitude      float64    `json:"longitude"`
	ImagePath      *string    `json:"image_path"`
	VehicleNumber  *string    `json:"vehicle_number"`
	PaidPaymentID  *string    `json:"paid_payment_id"` // the payment that confirmed this booking
	ReviewRating   *int       `json:"review_rating"`   // of this customer's own review, or null
	ReviewComment  *string    `json:"review_comment"`
	Arrived        bool       `json:"arrived"`   // the owner said that the driver is here
	NoShow         bool       `json:"no_show"`   // nobody came, so the space was given free
	ArriveBy       *time.Time `json:"arrive_by"` // the space waits until then for a driver who pays at the garage
	Now            time.Time  `json:"now"`       // to count down to the deadline, because a phone's clock can be wrong
}

const selectDetails = `select ` + columns + `, hourly_rate::text, garage_name, garage_address, garage_area,
	garage_district, latitude, longitude, image_path, vehicle_number, paid_payment_id::text,
	review_rating, review_comment, arrived, no_show, arrive_by, now() from booking.v_booking `

// Mine lists the caller's bookings, the latest start first. An empty status means all of
// them. after is the last booking of the page before, or empty.
func (s *Store) Mine(ctx context.Context, userID, status, after string) (Page[Details], error) {
	return page[Details](s.DB.Query(ctx, selectDetails+`
		where user_id = $1::uuid and ($2::text = '' or status = $2::text)
		  and ($3::text = '' or (start_time, id) < (
		      select start_time, id from booking.bookings where id = nullif($3::text, '')::uuid and user_id = $1::uuid))
		order by start_time desc, id desc limit $4::int`, userID, status, after, PageSize+1))
}

func (s *Store) One(ctx context.Context, userID, id string) (Details, error) {
	return platform.Single[Details](s.DB.Query(ctx, selectDetails+`where id = $2::uuid and user_id = $1::uuid`, userID, id))
}

// OwnerBooking is what the owner of the garage sees. Of the customer that is a name and the
// number of the vehicle, which the guard at the gate needs, and nothing else.
type OwnerBooking struct {
	ID            string     `json:"id"`
	GarageID      string     `json:"garage_id"`
	GarageName    string     `json:"garage_name"`
	CustomerName  string     `json:"customer_name"`
	VehicleNumber *string    `json:"vehicle_number"`
	Start         time.Time  `json:"start_time"`
	End           time.Time  `json:"end_time"`
	TotalPrice    string     `json:"total_price"`
	Status        string     `json:"status"`
	PaymentStatus string     `json:"payment_status"`
	PaymentMethod string     `json:"payment_method"`
	Arrived       bool       `json:"arrived"`
	NoShow        bool       `json:"no_show"`
	ArriveBy      *time.Time `json:"arrive_by"`
	// What the owner can press now.
	CanRecordArrival bool `json:"can_record_arrival"`
	CanRecordPayment bool `json:"can_record_payment"`
}

const selectForOwner = `
	select id::text, garage_id::text, garage_name, customer_name, vehicle_number, start_time, end_time,
	       total_price::text, status, payment_status, payment_method, arrived, no_show, arrive_by, can_record_arrival, can_record_payment
	from booking.v_booking `

// The three lists of an owner: what comes next is first, and of the past what was last.
var ownerLists = map[string]struct {
	statuses       []string
	compare, order string
}{
	"upcoming": {[]string{"pending_payment", "confirmed"}, ">", "asc"},
	"active":   {[]string{"in_progress"}, ">", "asc"},
	"past":     {[]string{"completed", "cancelled", "expired"}, "<", "desc"},
}

// ForOwner lists bookings of the caller's garages, or of one of them.
func (s *Store) ForOwner(ctx context.Context, ownerID, list, garageID, after string) (Page[OwnerBooking], error) {
	l := ownerLists[list]
	return page[OwnerBooking](s.DB.Query(ctx, selectForOwner+`
		where owner_id = $1::uuid and status = any($2::text[])
		  and ($3::text = '' or garage_id = nullif($3::text, '')::uuid)
		  and ($4::text = '' or (start_time, id) `+l.compare+` (
		      select start_time, id from booking.v_booking where id = nullif($4::text, '')::uuid and owner_id = $1::uuid))
		order by start_time `+l.order+`, id `+l.order+` limit $5::int`, ownerID, l.statuses, garageID, after, PageSize+1))
}

func page[T any](rows pgx.Rows, err error) (Page[T], error) {
	if err != nil {
		return Page[T]{}, err
	}
	found, err := pgx.CollectRows(rows, pgx.RowToStructByPos[T])
	return Page[T]{Bookings: found[:min(len(found), PageSize)], More: len(found) > PageSize}, err
}

// Quote is what a period would cost and whether it is free. It promises nothing: the price
// and the space are fixed when the booking is made.
type Quote struct {
	GarageID      string  `json:"garage_id"`
	GarageName    string  `json:"garage_name"`
	GarageAddress string  `json:"garage_address"`
	GarageArea    string  `json:"garage_area"`
	District      string  `json:"garage_district"`
	ImagePath     *string `json:"image_path"`
	VehicleType   string  `json:"vehicle_type"`
	OpenTime      string  `json:"open_time"`
	CloseTime     string  `json:"close_time"`
	HourlyRate    string  `json:"hourly_rate"`
	BillableHours string  `json:"billable_hours"`
	TotalPrice    string  `json:"total_price"`
	Currency      string  `json:"currency"`
	SpacesLeft    int     `json:"spaces_left"` // all through the period
	IsOpen        bool    `json:"is_open"`     // all through the period
	HoldMinutes   int     `json:"hold_minutes"`
	// The half hours of that day without a free space, such as 14:30.
	Full        []string  `json:"full"`
	ArriveBy    time.Time `json:"arrive_by"` // so long a space waits for a driver who pays at the garage
	PayOnline   bool      `json:"pay_online"`
	PayAtGarage bool      `json:"pay_at_garage"` // the garage allows it
	// Why this customer cannot pay at the garage now: "", "unpaid_booking" or "no_shows".
	GarageRefusal string `json:"garage_refusal"`
}

func (s *Store) Quote(ctx context.Context, userID, garageID string, p platform.Period) (Quote, error) {
	return platform.Single[Quote](s.DB.Query(ctx, `
		select g.id::text, g.name, g.address, g.area, g.district, g.image_path, g.vehicle_type,
		       left(g.open_time::text, 5), left(g.close_time::text, 5), g.price_per_hour::text, h::text, (g.price_per_hour * h)::text, 'BDT',
		       greatest(g.total_spaces - booking.peak_usage(g.id, $2::timestamptz, $3::timestamptz), 0),
		       $2::timestamptz at time zone 'Asia/Dhaka' >= day + g.open_time and $3::timestamptz at time zone 'Asia/Dhaka' <= day + g.close_time,
		       $4::int,
		       array(select to_char(t, 'HH24:MI') from generate_series(day::timestamp, day + interval '23 hours 30 minutes', interval '30 minutes') t
		             where booking.peak_usage(g.id, t at time zone 'Asia/Dhaka', (t + interval '30 minutes') at time zone 'Asia/Dhaka') >= g.total_spaces order by t),
		       booking.arrive_by($2::timestamptz, $3::timestamptz),
		       $5::boolean, g.pay_at_garage,
		       case when booking.too_many_no_shows($6::uuid) then 'no_shows'
		            when exists (select 1 from booking.bookings where user_id = $6::uuid and payment_method = 'garage'
		                         and payment_status = 'pending' and status in ('confirmed', 'in_progress')) then 'unpaid_booking' else '' end
		from booking.v_garage g,
			ceil(extract(epoch from ($3::timestamptz - $2::timestamptz)) / 3600) h,
			lateral (select ($2::timestamptz at time zone 'Asia/Dhaka')::date as day) d
		where g.id = $1::uuid and g.takes_bookings`, garageID, p.From, p.To, int(s.Hold.Minutes()), !s.OnlineOff, userID))
}
