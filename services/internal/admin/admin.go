// Package admin holds what the admin endpoints of the services share.
package admin

import (
	"context"
	"net/http"

	"github.com/go-chi/chi/v5"

	"parkinglagbe/internal/auth"
	"parkinglagbe/internal/platform"
)

// PageSize is how many entries an admin's list shows at a time.
const PageSize = 50

var problems = map[string]platform.Problem{
	// The token says admin, the database does not any more.
	"PL012": platform.Forbidden,
	"PL013": {Status: 409, Code: "is_admin", Message: "An admin cannot be suspended here"},
	"22P02": platform.NotFound, // the ID in the address is not an ID
}

// Change suspends or restores one thing and records who did it. It returns false when there is no such thing.
type Change func(ctx context.Context, adminID, id string, suspend bool, reason string) (found bool, err error)

// Answer writes a list, or what went wrong.
func Answer(w http.ResponseWriter, r *http.Request, v any, err error) {
	if err != nil {
		platform.Fail(w, r, err, problems)
		return
	}
	platform.WriteJSON(w, 200, v)
}

// Search reads what to look for. When it returns false it has answered.
func Search(w http.ResponseWriter, r *http.Request) (text, after string, ok bool) {
	text, after = r.URL.Query().Get("q"), r.URL.Query().Get("after")
	if platform.Tidy(&text); !platform.Fits(text, 0, 120) {
		platform.Invalid("Search for up to 120 characters").Write(w)
		return "", "", false
	}
	return text, after, true
}

// Switch adds /{id}/suspend and /{id}/restore. A reason is needed to suspend.
func Switch(r chi.Router, change Change) {
	for path, suspend := range map[string]bool{"suspend": true, "restore": false} {
		r.Post("/{id}/"+path, func(w http.ResponseWriter, r *http.Request) {
			var in struct {
				Reason string `json:"reason"`
			}
			if !platform.ReadJSON(w, r, &in) {
				return
			}
			least := 0
			if suspend {
				least = 3
			}
			if platform.Tidy(&in.Reason); !platform.Fits(in.Reason, least, 500) {
				platform.Invalid("Give a reason of 3 to 500 characters").Write(w)
				return
			}
			found, err := change(r.Context(), auth.UserID(r), chi.URLParam(r, "id"), suspend, in.Reason)
			switch {
			case err != nil:
				platform.Fail(w, r, err, problems)
			case !found:
				platform.NotFound.Write(w)
			default:
				w.WriteHeader(http.StatusNoContent)
			}
		})
	}
}
