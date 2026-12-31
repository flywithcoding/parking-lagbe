package garage

import (
	"context"
	"errors"
	"net/http"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5"

	"parkinglagbe/internal/auth"
	"parkinglagbe/internal/platform"
)

// ReviewPageSize is how many reviews a list shows at a time.
const ReviewPageSize = 20

var errNotReviewable = errors.New("booking cannot be reviewed")

// The wording comes from PRD 26.6.
var (
	notReviewable = platform.Problem{Status: 409, Code: "not_reviewable", Message: "Review is available after paid booking completion"}

	reviewProblems = map[string]platform.Problem{
		"PL006": notReviewable,
		"23505": {Status: 409, Code: "already_reviewed", Message: "You have already reviewed this booking"},
		"22P02": platform.NotFound, // the ID in the address is not an ID
	}
)

// NewReview is what a customer sends. Everything else comes from the booking.
type NewReview struct {
	Rating  int     `json:"rating"`
	Comment *string `json:"comment"`
}

func (n *NewReview) check() *platform.Problem {
	if n.Rating < 1 || n.Rating > 5 {
		return platform.Invalid("Select a rating between 1 and 5")
	}
	if n.Comment != nil {
		*n.Comment = strings.TrimSpace(*n.Comment) // its line breaks stay
		if !platform.Fits(*n.Comment, 0, 1000) {
			return platform.Invalid("A comment can have up to 1000 characters")
		}
	}
	return nil
}

// Review is what everybody may read.
type Review struct {
	ID        string    `json:"id"`
	FirstName string    `json:"first_name"`
	Rating    int       `json:"rating"`
	Comment   *string   `json:"comment"`
	CreatedAt time.Time `json:"created_at"`
}

// Reviews is a part of a garage's reviews, with its rating as the database keeps it. The
// next part starts after the last review of this one.
type Reviews struct {
	GarageName  string   `json:"garage_name"`
	AvgRating   float64  `json:"avg_rating"`
	ReviewCount int      `json:"review_count"`
	Reviews     []Review `json:"reviews"`
	More        bool     `json:"more"`
}

// AddReview saves the one review that a booking can have.
func (s *Store) AddReview(ctx context.Context, userID, bookingID string, n NewReview) error {
	var garageID string
	var can bool
	err := s.DB.QueryRow(ctx, `select garage_id::text, can_be_reviewed from garage.v_booking where id = $2::uuid and user_id = $1::uuid`,
		userID, bookingID).Scan(&garageID, &can)
	switch {
	case errors.Is(err, pgx.ErrNoRows):
		return platform.ErrNotFound
	case err != nil:
		return err
	case !can:
		return errNotReviewable
	}
	_, err = s.DB.Exec(ctx, `insert into garage.reviews (booking_id, garage_id, user_id, rating, comment)
		values ($1::uuid, $2::uuid, $3::uuid, $4::int, nullif($5::text, ''))`, bookingID, garageID, userID, n.Rating, n.Comment)
	return err
}

// Reviews lists the newest first. A closed garage keeps its reviews, for its owner and for
// people who have a booking there.
func (s *Store) Reviews(ctx context.Context, garageID, after string) (Reviews, error) {
	var out Reviews
	err := s.DB.QueryRow(ctx, `select name, avg_rating::float8, review_count from garage.garages where id = $1::uuid`, garageID).
		Scan(&out.GarageName, &out.AvgRating, &out.ReviewCount)
	if errors.Is(err, pgx.ErrNoRows) {
		return out, platform.ErrNotFound
	}
	if err != nil {
		return out, err
	}
	rows, err := s.DB.Query(ctx, `
		select id::text, first_name, rating, comment, created_at from garage.v_review
		where garage_id = $1::uuid
		  and ($2::text = '' or (created_at, id) < (
		      select created_at, id from garage.reviews where id = nullif($2::text, '')::uuid and garage_id = $1::uuid))
		order by created_at desc, id desc limit $3::int`, garageID, after, ReviewPageSize+1)
	if err != nil {
		return out, err
	}
	found, err := pgx.CollectRows(rows, pgx.RowToStructByPos[Review])
	out.Reviews, out.More = found[:min(len(found), ReviewPageSize)], len(found) > ReviewPageSize
	return out, err
}

// OwnReview is a review of one of the caller's garages.
type OwnReview struct {
	Review
	GarageID   string `json:"garage_id"`
	GarageName string `json:"garage_name"`
}

// LatestReviews are the newest of all garages of an owner, for the dashboard.
func (s *Store) LatestReviews(ctx context.Context, ownerID string) ([]OwnReview, error) {
	rows, err := s.DB.Query(ctx, `
		select r.id::text, r.first_name, r.rating, r.comment, r.created_at, g.id::text, g.name
		from garage.v_review r join garage.garages g on g.id = r.garage_id
		where g.owner_id = $1::uuid order by r.created_at desc, r.id desc limit 3`, ownerID)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, pgx.RowToStructByPos[OwnReview])
}

func reviewRoutes(s *Store, public, customer chi.Router) {
	public.Get("/v1/garages/{id}/reviews", func(w http.ResponseWriter, r *http.Request) {
		found, err := s.Reviews(r.Context(), chi.URLParam(r, "id"), r.URL.Query().Get("after"))
		if err != nil {
			platform.Fail(w, r, err, reviewProblems)
			return
		}
		platform.WriteJSON(w, 200, found)
	})
	// The gateway sends this one address under /v1/bookings here and not to booking-service.
	customer.Post("/v1/bookings/{id}/review", func(w http.ResponseWriter, r *http.Request) {
		var n NewReview
		if !platform.ReadJSON(w, r, &n) {
			return
		}
		if bad := n.check(); bad != nil {
			bad.Write(w)
			return
		}
		switch err := s.AddReview(r.Context(), auth.UserID(r), chi.URLParam(r, "id"), n); {
		case errors.Is(err, errNotReviewable):
			notReviewable.Write(w)
		case err != nil:
			platform.Fail(w, r, err, reviewProblems)
		default:
			w.WriteHeader(http.StatusNoContent)
		}
	})
}
