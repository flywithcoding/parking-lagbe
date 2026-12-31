package garage

import (
	"log/slog"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/redis/go-redis/v9"

	"parkinglagbe/internal/auth"
	"parkinglagbe/internal/platform"
)

const badAmenity = "Choose the amenities from the list"

// What the database refuses, by error code.
var problems = map[string]platform.Problem{
	"PL005": {Status: 409, Code: "capacity_in_use", Message: "Your bookings need more spaces than this. Enter a higher number"},
	"23514": *platform.Invalid(badHours), // check() has already covered every other rule of the table
	"23503": *platform.Invalid(badAmenity),
	"22P02": platform.NotFound, // the ID in the address is not an ID
}

func answer(w http.ResponseWriter, r *http.Request, status int, v any, err error) {
	if err != nil {
		platform.Fail(w, r, err, problems)
		return
	}
	platform.WriteJSON(w, status, v)
}

func Routes(s *Store, authn func(http.Handler) http.Handler, rdb *redis.Client, google Google) http.Handler {
	r := platform.NewRouter()

	r.With(platform.LimitReads(rdb, "garage")).Get("/v1/amenities", func(w http.ResponseWriter, r *http.Request) {
		a, err := s.Amenities(r.Context())
		if err == nil {
			w.Header().Set("Cache-Control", "public, max-age=3600")
		}
		answer(w, r, 200, a, err)
	})

	// Open to guests.
	public := r.With(platform.LimitReads(rdb, "garage"))
	public.Get("/v1/garages/search", func(w http.ResponseWriter, r *http.Request) {
		q, bad := readSearch(r.URL.Query(), time.Now())
		if bad != nil {
			bad.Write(w)
			return
		}
		body, err := s.CachedSearch(r.Context(), rdb, q)
		if err != nil {
			platform.Fail(w, r, err, problems)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		w.Write(body)
	})
	public.Get("/v1/garages/{id}", func(w http.ResponseWriter, r *http.Request) {
		p, bad := platform.ReadPeriod(r.URL.Query(), time.Now())
		if bad != nil {
			bad.Write(w)
			return
		}
		g, err := s.Details(r.Context(), chi.URLParam(r, "id"), p)
		answer(w, r, 200, g, err)
	})
	mayAskGoogle := func(r *http.Request) func() bool {
		return func() bool {
			return platform.Allow(r.Context(), rdb, "google:"+platform.ClientAddress(r), googlePerMinute, time.Minute)
		}
	}
	public.Get("/v1/places", func(w http.ResponseWriter, r *http.Request) {
		text, session := r.URL.Query().Get("q"), r.URL.Query().Get("session")
		if platform.Tidy(&text); !platform.Fits(text, 0, 80) || !uuid.MatchString(session) {
			badSession.Write(w)
			return
		}
		m, err := s.find(r.Context(), google, mayAskGoogle(r), text, session)
		answer(w, r, 200, m, err)
	})
	public.Get("/v1/places/{id}", func(w http.ResponseWriter, r *http.Request) {
		id, session := chi.URLParam(r, "id"), r.URL.Query().Get("session")
		if !placeID.MatchString(id) || !uuid.MatchString(session) {
			badSession.Write(w)
			return
		}
		if google.Key == "" || !mayAskGoogle(r)() {
			noGoogle.Write(w)
			return
		}
		at, err := google.Position(r.Context(), id, session)
		if err != nil {
			slog.Error("place lookup failed", "request_id", platform.RequestID(r.Context()), "err", err)
			noGoogle.Write(w)
			return
		}
		if !inBangladesh(at.Latitude, at.Longitude) {
			platform.Invalid(badPosition).Write(w)
			return
		}
		platform.WriteJSON(w, 200, at)
	})

	reviewRoutes(s, public, r.With(authn, auth.RequireRole("user"), platform.Limit(rdb, "review:write", platform.WritesPerUser, auth.UserID)))

	r.With(authn, auth.RequireRole("admin"), platform.Limit(rdb, "admin", 4*platform.WritesPerUser, auth.UserID)).Route("/v1/admin/garages", s.adminRoutes)

	r.With(authn, auth.RequireRole("owner")).Get("/v1/owner/reviews", func(w http.ResponseWriter, r *http.Request) {
		found, err := s.LatestReviews(r.Context(), auth.UserID(r))
		answer(w, r, 200, found, err)
	})

	// The owner's own garages.
	r.Route("/v1/owner/garages", func(r chi.Router) {
		r.Use(authn, auth.RequireRole("owner"))
		r.Get("/", func(w http.ResponseWriter, r *http.Request) {
			g, err := s.Mine(r.Context(), auth.UserID(r))
			answer(w, r, 200, g, err)
		})
		r.Get("/{id}", func(w http.ResponseWriter, r *http.Request) {
			g, err := s.One(r.Context(), auth.UserID(r), chi.URLParam(r, "id"))
			answer(w, r, 200, g, err)
		})
		write := r.With(platform.Limit(rdb, "garage:write", platform.WritesPerUser, auth.UserID))
		write.Post("/", func(w http.ResponseWriter, r *http.Request) {
			if c, ok := read(w, r, true); ok {
				g, err := s.Create(r.Context(), auth.UserID(r), c)
				answer(w, r, 201, g, err)
			}
		})
		write.Patch("/{id}", func(w http.ResponseWriter, r *http.Request) {
			if c, ok := read(w, r, false); ok {
				g, err := s.Change(r.Context(), auth.UserID(r), chi.URLParam(r, "id"), c)
				answer(w, r, 200, g, err)
			}
		})
		// A garage is never removed, because bookings refer to it. It closes.
		write.Delete("/{id}", func(w http.ResponseWriter, r *http.Request) {
			closed := false
			if _, err := s.Change(r.Context(), auth.UserID(r), chi.URLParam(r, "id"), Change{IsActive: &closed}); err != nil {
				platform.Fail(w, r, err, problems)
				return
			}
			w.WriteHeader(http.StatusNoContent)
		})
	})
	return r
}

func read(w http.ResponseWriter, r *http.Request, isNew bool) (c Change, ok bool) {
	if !platform.ReadJSON(w, r, &c) {
		return c, false
	}
	if p := c.check(isNew, auth.UserID(r)); p != nil {
		p.Write(w)
		return c, false
	}
	return c, true
}
