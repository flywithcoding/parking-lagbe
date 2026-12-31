package account

import (
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/redis/go-redis/v9"

	"parkinglagbe/internal/auth"
	"parkinglagbe/internal/platform"
)

// What the database refuses, by error code.
var problems = map[string]platform.Problem{
	"23505": {Status: 409, Code: "vehicle_exists", Message: "This vehicle is already on your account"},
	"22P02": platform.NotFound, // the ID in the address is not an ID
}

func answer(w http.ResponseWriter, r *http.Request, status int, v any, err error) {
	if err != nil {
		platform.Fail(w, r, err, problems)
		return
	}
	platform.WriteJSON(w, status, v)
}

func Routes(s *Store, authn func(http.Handler) http.Handler, rdb *redis.Client) http.Handler {
	r := platform.NewRouter()
	limit := platform.Limit(rdb, "account:write", platform.WritesPerUser, auth.UserID)

	r.Route("/v1/me", func(r chi.Router) {
		r.Use(authn)
		r.Get("/", func(w http.ResponseWriter, r *http.Request) {
			p, err := s.Profile(r.Context(), auth.UserID(r))
			answer(w, r, 200, p, err)
		})
		r.With(limit).Patch("/", func(w http.ResponseWriter, r *http.Request) {
			var c ProfileChange
			if !platform.ReadJSON(w, r, &c) {
				return
			}
			if p := c.check(); p != nil {
				p.Write(w)
				return
			}
			p, err := s.ChangeProfile(r.Context(), auth.UserID(r), c)
			answer(w, r, 200, p, err)
		})
	})

	r.With(authn, auth.RequireRole("admin"), platform.Limit(rdb, "admin", 4*platform.WritesPerUser, auth.UserID)).Route("/v1/admin/accounts", s.adminRoutes)

	r.Route("/v1/vehicles", func(r chi.Router) {
		r.Use(authn, auth.RequireRole("user"))
		r.Get("/", func(w http.ResponseWriter, r *http.Request) {
			v, err := s.Vehicles(r.Context(), auth.UserID(r))
			answer(w, r, 200, v, err)
		})
		r.Get("/{id}", func(w http.ResponseWriter, r *http.Request) {
			v, err := s.Vehicle(r.Context(), auth.UserID(r), chi.URLParam(r, "id"))
			answer(w, r, 200, v, err)
		})
		write := r.With(limit)
		write.Post("/", func(w http.ResponseWriter, r *http.Request) {
			var c VehicleChange
			if !platform.ReadJSON(w, r, &c) {
				return
			}
			if p := c.check(true); p != nil {
				p.Write(w)
				return
			}
			v, err := s.AddVehicle(r.Context(), auth.UserID(r), c)
			answer(w, r, 201, v, err)
		})
		write.Patch("/{id}", func(w http.ResponseWriter, r *http.Request) {
			var c VehicleChange
			if !platform.ReadJSON(w, r, &c) {
				return
			}
			if p := c.check(false); p != nil {
				p.Write(w)
				return
			}
			v, err := s.ChangeVehicle(r.Context(), auth.UserID(r), chi.URLParam(r, "id"), c)
			answer(w, r, 200, v, err)
		})
		write.Delete("/{id}", func(w http.ResponseWriter, r *http.Request) {
			if err := s.DeleteVehicle(r.Context(), auth.UserID(r), chi.URLParam(r, "id")); err != nil {
				platform.Fail(w, r, err, problems)
				return
			}
			w.WriteHeader(http.StatusNoContent)
		})
	})
	return r
}
