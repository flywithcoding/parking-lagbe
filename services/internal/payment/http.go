package payment

import (
	"errors"
	"log/slog"
	"net/http"
	"regexp"
	"strings"

	"github.com/go-chi/chi/v5"
	"github.com/redis/go-redis/v9"

	"parkinglagbe/internal/admin"
	"parkinglagbe/internal/auth"
	"parkinglagbe/internal/platform"
)

var (
	notPayable = platform.Problem{Status: 409, Code: "not_payable", Message: "This booking can no longer be paid"}
	badAmount  = platform.Problem{Status: 422, Code: "amount_not_supported", Message: "Online payment works for amounts from ৳10 to ৳5,00,000"}
	noGateway  = platform.Problem{Status: 503, Code: "gateway_unavailable", Message: "Payment could not be started. Please try again"}
	// An ID that is not even an ID.
	problems = map[string]platform.Problem{"22P02": platform.NotFound}
	uuid     = regexp.MustCompile(`^[0-9a-f]{8}(-[0-9a-f]{4}){3}-[0-9a-f]{12}$`)
)

func Routes(s *Service, authn func(http.Handler) http.Handler, rdb *redis.Client) http.Handler {
	r := platform.NewRouter()
	r.With(authn, auth.RequireRole("owner")).Get("/v1/owner/earnings", func(w http.ResponseWriter, r *http.Request) {
		e, err := s.Earnings(r.Context(), auth.UserID(r))
		if err != nil {
			platform.Fail(w, r, err, problems)
			return
		}
		platform.WriteJSON(w, 200, e)
	})
	r.With(authn, auth.RequireRole("admin")).Get("/v1/admin/payments", func(w http.ResponseWriter, r *http.Request) {
		found, err := s.NeedPerson(r.Context())
		admin.Answer(w, r, found, err)
	})
	r.Route("/v1/payments", func(r chi.Router) {
		// The gateway calls this one, and anybody else can too. So nothing in it is believed.
		r.With(platform.LimitReads(rdb, "payment:ipn")).Post("/ipn/sslcommerz", func(w http.ResponseWriter, r *http.Request) {
			r.Body = http.MaxBytesReader(w, r.Body, 64<<10)
			if err := r.ParseForm(); err != nil {
				platform.Invalid("Unreadable notice").Write(w)
				return
			}
			form := map[string]string{}
			for k, v := range r.PostForm {
				form[strings.ReplaceAll(k, "\x00", "")] = strings.ReplaceAll(v[0], "\x00", "")
			}
			if err := s.Notice(r.Context(), form); err != nil {
				// Not an answer to the customer. CatchUp asks again later.
				slog.Error("notice not handled", "request_id", platform.RequestID(r.Context()), "err", err)
				noGateway.Write(w)
				return
			}
			w.WriteHeader(http.StatusOK)
		})

		// The browser comes back here with a form POST, which a page of the website cannot
		// receive. This only sends it on, and never changes a payment.
		back := func(w http.ResponseWriter, r *http.Request) {
			id, result := chi.URLParam(r, "id"), chi.URLParam(r, "result")
			to := s.Web + "/bookings"
			if uuid.MatchString(id) {
				to = s.Web + "/payment/" + id
				if result == "fail" || result == "cancel" {
					to += "?from=" + result
				}
			}
			w.Header().Set("Cache-Control", "no-store")
			http.Redirect(w, r, to, http.StatusSeeOther)
		}
		r.Post("/return/{result}/{id}", back)
		r.Get("/return/{result}/{id}", back)

		mine := r.With(authn, auth.RequireRole("user"))
		mine.Get("/", func(w http.ResponseWriter, r *http.Request) {
			found, err := s.Of(r.Context(), auth.UserID(r), r.URL.Query().Get("booking_id"))
			if err != nil {
				platform.Fail(w, r, err, problems)
				return
			}
			platform.WriteJSON(w, 200, map[string]any{"payments": found, "test": !s.Gateway.Live()})
		})
		mine.With(platform.Limit(rdb, "payment:start", platform.WritesPerUser, auth.UserID)).Post("/", func(w http.ResponseWriter, r *http.Request) {
			var in struct {
				BookingID string `json:"booking_id"`
			}
			if !platform.ReadJSON(w, r, &in) {
				return
			}
			started, err := s.Start(r.Context(), auth.UserID(r), in.BookingID)
			switch {
			case errors.Is(err, ErrNotPayable):
				notPayable.Write(w)
			case errors.Is(err, ErrAmount):
				badAmount.Write(w)
			case errors.Is(err, ErrGateway):
				noGateway.Write(w)
			case err != nil:
				platform.Fail(w, r, err, problems)
			default:
				platform.WriteJSON(w, 201, started)
			}
		})
		// A page that waits calls this every few seconds, so it has a limit of its own.
		mine.With(platform.Limit(rdb, "payment:check", 2*platform.WritesPerUser, auth.UserID)).Post("/{id}/check", func(w http.ResponseWriter, r *http.Request) {
			p, err := s.Check(r.Context(), auth.UserID(r), chi.URLParam(r, "id"))
			if err != nil {
				platform.Fail(w, r, err, problems)
				return
			}
			platform.WriteJSON(w, 200, p)
		})
	})
	return r
}
