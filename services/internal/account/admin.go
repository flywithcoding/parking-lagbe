package account

import (
	"context"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5"

	"parkinglagbe/internal/admin"
)

// Account is what an admin sees of a person.
type Account struct {
	ID        string    `json:"id"`
	FullName  string    `json:"full_name"`
	Phone     *string   `json:"phone"`
	Email     *string   `json:"email"`
	Role      string    `json:"role"`
	IsActive  bool      `json:"is_active"`
	CreatedAt time.Time `json:"created_at"`
}

// Accounts lists the newest first, or those whose name, email address or phone number has this text.
func (s *Store) Accounts(ctx context.Context, text, after string) ([]Account, error) {
	rows, err := s.DB.Query(ctx, `
		select id::text, full_name, phone, email, role, is_active, created_at from account.v_account
		where ($1::text = '' or strpos(lower(concat_ws(' ', full_name, email, phone)), lower($1::text)) > 0)
		  and ($2::text = '' or (created_at, id) < (select created_at, id from account.profiles where id = nullif($2::text, '')::uuid))
		order by created_at desc, id desc limit $3::int`, text, after, admin.PageSize)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, pgx.RowToStructByPos[Account])
}

// Suspend also closes the garages of an owner, in the same transaction.
func (s *Store) Suspend(ctx context.Context, adminID, id string, suspend bool, reason string) (found bool, err error) {
	err = s.DB.QueryRow(ctx, `select account.suspend_account($1::uuid, $2::uuid, $3::boolean, nullif($4::text, ''))`, adminID, id, suspend, reason).Scan(&found)
	return found, err
}

func (s *Store) adminRoutes(r chi.Router) {
	r.Get("/", func(w http.ResponseWriter, r *http.Request) {
		if text, after, ok := admin.Search(w, r); ok {
			found, err := s.Accounts(r.Context(), text, after)
			admin.Answer(w, r, found, err)
		}
	})
	admin.Switch(r, s.Suspend)
}
