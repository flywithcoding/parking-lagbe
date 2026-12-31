package notification

import (
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/redis/go-redis/v9"

	"parkinglagbe/internal/auth"
	"parkinglagbe/internal/platform"
)

// An ID that is no ID is one that does not exist.
var problems = map[string]platform.Problem{"22P02": platform.NotFound}

func Routes(s *Store, authn func(http.Handler) http.Handler, rdb *redis.Client) http.Handler {
	r := platform.NewRouter()
	r.Route("/v1/notifications", func(r chi.Router) {
		r.Use(authn) // for every role: each person has their own
		r.Get("/", func(w http.ResponseWriter, r *http.Request) {
			p, err := s.Mine(r.Context(), auth.UserID(r), r.URL.Query().Get("after"))
			answer(w, r, p, err)
		})
		r.Get("/unread", func(w http.ResponseWriter, r *http.Request) {
			n, err := s.Unread(r.Context(), auth.UserID(r))
			answer(w, r, map[string]int{"unread": n}, err)
		})

		write := r.With(platform.Limit(rdb, "notification:write", platform.WritesPerUser, auth.UserID))
		write.Post("/read", func(w http.ResponseWriter, r *http.Request) {
			var in struct {
				Last string `json:"last"`
			}
			if platform.ReadJSON(w, r, &in) {
				answer(w, r, nil, s.ReadUpTo(r.Context(), auth.UserID(r), in.Last))
			}
		})
		write.Post("/{id}/read", func(w http.ResponseWriter, r *http.Request) {
			answer(w, r, nil, s.Read(r.Context(), auth.UserID(r), chi.URLParam(r, "id")))
		})
	})
	return r
}

func answer(w http.ResponseWriter, r *http.Request, v any, err error) {
	switch {
	case err != nil:
		platform.Fail(w, r, err, problems)
	case v == nil:
		w.WriteHeader(http.StatusNoContent)
	default:
		platform.WriteJSON(w, 200, v)
	}
}
