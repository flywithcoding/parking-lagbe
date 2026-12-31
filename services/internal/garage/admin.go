package garage

import (
	"context"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5"

	"parkinglagbe/internal/admin"
)

// Listed is a garage as an admin sees it.
type Listed struct {
	ID             string    `json:"id"`
	Name           string    `json:"name"`
	Address        string    `json:"address"`
	Area           string    `json:"area"`
	District       string    `json:"district"`
	OwnerID        string    `json:"owner_id"`
	OwnerName      string    `json:"owner_name"`
	IsActive       bool      `json:"is_active"`    // the owner's switch
	IsSuspended    bool      `json:"is_suspended"` // the admin's switch for this garage
	OwnerSuspended bool      `json:"owner_suspended"`
	AvgRating      string    `json:"avg_rating"`
	ReviewCount    int       `json:"review_count"`
	CreatedAt      time.Time `json:"created_at"`
}

// All lists the newest garages first, or those where the text is in the name, the place or the owner's name.
func (s *Store) All(ctx context.Context, text, after string) ([]Listed, error) {
	rows, err := s.DB.Query(ctx, `
		select g.id::text, g.name, g.address, g.area, g.district, g.owner_id::text, o.full_name,
		       g.is_active, g.is_suspended, g.owner_suspended, g.avg_rating::text, g.review_count, g.created_at
		from garage.garages g join garage.v_owner o on o.id = g.owner_id
		where ($1::text = '' or strpos(lower(concat_ws(' ', g.name, g.address, g.area, g.district, o.full_name)), lower($1::text)) > 0)
		  and ($2::text = '' or (g.created_at, g.id) < (select created_at, id from garage.garages where id = nullif($2::text, '')::uuid))
		order by g.created_at desc, g.id desc limit $3::int`, text, after, admin.PageSize)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, pgx.RowToStructByPos[Listed])
}

// Suspend takes a garage out of the search and stops new bookings. The bookings it has stay.
func (s *Store) Suspend(ctx context.Context, adminID, id string, suspend bool, reason string) (found bool, err error) {
	err = s.DB.QueryRow(ctx, `select garage.suspend_garage($1::uuid, $2::uuid, $3::boolean, nullif($4::text, ''))`, adminID, id, suspend, reason).Scan(&found)
	return found, err
}

func (s *Store) adminRoutes(r chi.Router) {
	r.Get("/", func(w http.ResponseWriter, r *http.Request) {
		if text, after, ok := admin.Search(w, r); ok {
			found, err := s.All(r.Context(), text, after)
			admin.Answer(w, r, found, err)
		}
	})
	admin.Switch(r, s.Suspend)
}
