package tests

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
	"testing"
	"time"

	"parkinglagbe/internal/auth"
)

// These checks need the running Supabase services, not only the database.
// SUPABASE_PUBLISHABLE_KEY comes from `npx supabase status`.
func supabase(t *testing.T) (url, key string) {
	key = os.Getenv("SUPABASE_PUBLISHABLE_KEY")
	if key == "" {
		t.Skip("SUPABASE_PUBLISHABLE_KEY is not set")
	}
	return env("SUPABASE_URL", "http://127.0.0.1:54321"), key
}

func request(t *testing.T, method, url, key, token, schema string, body any) (int, []byte) {
	t.Helper()
	b, _ := json.Marshal(body)
	r, err := http.NewRequest(method, url, bytes.NewReader(b))
	if err != nil {
		t.Fatal(err)
	}
	r.Header.Set("apikey", key)
	r.Header.Set("Content-Type", "application/json")
	if token != "" {
		r.Header.Set("Authorization", "Bearer "+token)
	}
	if schema != "" {
		r.Header.Set("Accept-Profile", schema)
	}
	res, err := http.DefaultClient.Do(r)
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	out, _ := io.ReadAll(res.Body)
	return res.StatusCode, out
}

// signUp creates a throwaway user, confirms the email address, signs in, and returns
// the id and access token.
func signUp(t *testing.T, role string) (id, token string) { t.Helper(); return newPerson(t, role, role) }

// newPerson signs up with one role and gets another one in the database, as the first admin does.
func newPerson(t *testing.T, role, becomes string) (id, token string) {
	t.Helper()
	url, key := supabase(t)
	n := time.Now().UnixNano()
	login := map[string]any{"email": fmt.Sprintf("test-%d@example.com", n), "password": fmt.Sprintf("Test-%d", n)}
	// No session comes back until the address is confirmed.
	code, out := request(t, "POST", url+"/auth/v1/signup", key, "", "", map[string]any{
		"email": login["email"], "password": login["password"],
		"data": map[string]string{"full_name": "Test user", "role": role},
	})
	if code != 200 || strings.Contains(string(out), "access_token") {
		t.Fatalf("sign-up as %q: status %d", role, code)
	}
	// What the link in the email does.
	if _, err := open(t, "postgres").Exec(ctx, `update auth.users set email_confirmed_at = now() where email = $1`, login["email"]); err != nil {
		t.Fatal(err)
	}
	if becomes != role {
		if _, err := open(t, "postgres").Exec(ctx, `update account.profiles set role = $2 where id = (select id from auth.users where email = $1)`, login["email"], becomes); err != nil {
			t.Fatal(err)
		}
	}
	code, out = request(t, "POST", url+"/auth/v1/token?grant_type=password", key, "", "", login)
	var s struct {
		AccessToken string `json:"access_token"`
		User        struct {
			ID string `json:"id"`
		} `json:"user"`
	}
	if err := json.Unmarshal(out, &s); err != nil || code != 200 || s.AccessToken == "" {
		t.Fatalf("sign-in as %q: status %d, error %v", role, code, err)
	}
	return s.User.ID, s.AccessToken
}

func TestSignUpAndToken(t *testing.T) {
	url, _ := supabase(t)
	adm := open(t, "postgres")
	mw, err := auth.Middleware(ctx, url, "")
	if err != nil {
		t.Fatal(err)
	}
	for asked, want := range map[string]string{"admin": "user", "user": "user", "owner": "owner"} {
		id, token := signUp(t, asked)
		if got := one[string](t, adm, `select role from account.profiles where id=$1::uuid`, id); got != want {
			t.Errorf("asked for %q: profile role is %q, want %q", asked, got, want)
		}
		parts := strings.Split(token, ".")
		var head struct{ Alg string }
		var claims struct {
			UserRole string `json:"user_role"`
		}
		for i, v := range []any{&head, &claims} {
			b, err := base64.RawURLEncoding.DecodeString(parts[i])
			if err != nil {
				t.Fatal(err)
			}
			if err := json.Unmarshal(b, v); err != nil {
				t.Fatal(err)
			}
		}
		if head.Alg != "ES256" && head.Alg != "RS256" {
			t.Errorf("token is signed with %s, which the services refuse", head.Alg)
		}
		if claims.UserRole != want {
			t.Errorf("asked for %q: user_role in the token is %q, want %q", asked, claims.UserRole, want)
		}
		// The services accept the real token and read the same user and role from it.
		r, _ := http.NewRequest("GET", "/", nil)
		r.Header.Set("Authorization", "Bearer "+token)
		var seen auth.User
		mw(http.HandlerFunc(func(_ http.ResponseWriter, r *http.Request) { seen = auth.From(r.Context()) })).
			ServeHTTP(discard{}, r)
		if seen != (auth.User{ID: id, Role: want}) {
			t.Errorf("the middleware read %+v, want %s %s", seen, id, want)
		}
	}
}

type discard struct{}

func (discard) Header() http.Header         { return http.Header{} }
func (discard) Write(b []byte) (int, error) { return len(b), nil }
func (discard) WriteHeader(int)             {}

// Business tables must be out of reach of the browser's key, signed in or not.
func TestRestCannotReadBusinessTables(t *testing.T) {
	url, key := supabase(t)
	_, token := signUp(t, "owner")
	for _, table := range []string{"account.profiles", "garage.garages", "booking.bookings", "payment.payments"} {
		schema, name, _ := strings.Cut(table, ".")
		for _, as := range []string{"", token} {
			for _, s := range []string{"", schema} { // the default schema, then the real one
				code, _ := request(t, "GET", url+"/rest/v1/"+name+"?select=*", key, as, s, nil)
				if code != http.StatusNotFound && code != http.StatusNotAcceptable {
					t.Errorf("%s (schema %q, signed in %v): status %d", table, s, as != "", code)
				}
			}
		}
	}
	// Proves the refusals above come from the API itself and not from a bad key.
	if code, _ := request(t, "GET", url+"/auth/v1/user", key, token, "", nil); code != 200 {
		t.Fatalf("the key or token does not work: status %d", code)
	}
}
