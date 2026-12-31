// Package notification tells people what happened to their bookings, on the website and by email.
package notification

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"parkinglagbe/internal/platform"
)

type Store struct{ DB *pgxpool.Pool }

type Notification struct {
	ID        string    `json:"id"`
	Type      string    `json:"type"`
	Title     string    `json:"title"`
	Message   string    `json:"message"`
	BookingID *string   `json:"booking_id"`
	IsRead    bool      `json:"is_read"`
	CreatedAt time.Time `json:"created_at"`
}

// PageSize is how many notifications the list shows at a time.
const PageSize = 20

type Page struct {
	Notifications []Notification `json:"notifications"`
	More          bool           `json:"more"`
}

// Mine lists the caller's notifications, the newest first. after is the last one of the page before, or empty.
func (s *Store) Mine(ctx context.Context, userID, after string) (Page, error) {
	rows, err := s.DB.Query(ctx, `
		select id::text, type, title, message, reference_id::text, is_read, created_at
		from notify.notifications
		where user_id = $1::uuid and ($2::text = '' or (created_at, id) < (
			select created_at, id from notify.notifications where id = nullif($2::text, '')::uuid and user_id = $1::uuid))
		order by created_at desc, id desc limit $3::int`, userID, after, PageSize+1)
	if err != nil {
		return Page{}, err
	}
	found, err := pgx.CollectRows(rows, pgx.RowToStructByPos[Notification])
	return Page{Notifications: found[:min(len(found), PageSize)], More: len(found) > PageSize}, err
}

func (s *Store) Unread(ctx context.Context, userID string) (n int, err error) {
	err = s.DB.QueryRow(ctx, `select count(*) from notify.notifications where user_id = $1::uuid and not is_read`, userID).Scan(&n)
	return n, err
}

// Read marks one notification as read.
func (s *Store) Read(ctx context.Context, userID, id string) error {
	tag, err := s.DB.Exec(ctx, `update notify.notifications set is_read = true where id = $2::uuid and user_id = $1::uuid`, userID, id)
	if err == nil && tag.RowsAffected() == 0 {
		return platform.ErrNotFound
	}
	return err
}

// ReadUpTo marks this notification and every older one as read. One that arrived after the
// person opened the page stays unread, because they have not seen it.
func (s *Store) ReadUpTo(ctx context.Context, userID, last string) error {
	_, err := s.DB.Exec(ctx, `
		update notify.notifications set is_read = true
		where user_id = $1::uuid and not is_read and (created_at, id) <= (
			select created_at, id from notify.notifications where id = $2::uuid and user_id = $1::uuid)`, userID, last)
	return err
}

// note is one message to one person.
type note struct {
	event   string // what happened, and to which booking or payment
	to      string
	kind    string
	booking string
	title   string // never holds a name that a user typed: it is also the subject of the email
	message string
	email   bool
}

// send stores a message. The key is made of the event, the person and the type, so the same event
// again stores nothing. The email is written in the same statement, so it cannot come twice either.
func (s *Store) send(ctx context.Context, n note) error {
	_, err := s.DB.Exec(ctx, `
		with n as (
			insert into notify.notifications (user_id, title, message, type, reference_id, dedupe_key)
			values ($1::uuid, $2::text, $3::text, $4::text, $5::uuid, $6::text)
			on conflict (dedupe_key) do nothing returning id)
		insert into notify.emails (notification_id) select id from n where $7::boolean`,
		n.to, n.title, n.message, n.kind, n.booking, n.event+":"+n.to+":"+n.kind, n.email)
	return err
}
