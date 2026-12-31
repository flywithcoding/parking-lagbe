package tests

import (
	"fmt"
	"math/rand/v2"
	"net/http"
	"net/url"
	"strings"
	"testing"
	"time"

	"parkinglagbe/internal/account"
	"parkinglagbe/internal/booking"
	"parkinglagbe/internal/garage"
	"parkinglagbe/internal/notification"
	"parkinglagbe/internal/payment"
)

// everything is the whole API in one process, as the gateway joins it.
func (p *payer) everything(t *testing.T) func(token, method, path, body string) (int, map[string]any, string) {
	garages := garage.Routes(&garage.Store{DB: open(t, "svc_garage")}, p.authn, testRedis(), garage.Google{})
	bookings := booking.Routes(p.bookings, p.authn, testRedis())
	accounts := account.Routes(&account.Store{DB: open(t, "svc_account")}, p.authn, testRedis())
	notes := notification.Routes(&notification.Store{DB: open(t, "svc_notify")}, p.authn, testRedis())
	return caller(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		to := accounts
		for _, x := range []struct {
			prefix string
			h      http.Handler
		}{
			{"/v1/owner/bookings", bookings}, {"/v1/bookings", bookings}, {"/v1/owner/earnings", p.h}, {"/v1/admin/payments", p.h},
			{"/v1/owner/", garages}, {"/v1/garages", garages}, {"/v1/places", garages}, {"/v1/admin/garages", garages}, {"/v1/notifications", notes},
		} {
			if strings.HasPrefix(r.URL.Path, x.prefix) {
				to = x.h
				break
			}
		}
		to.ServeHTTP(w, r)
	}))
}

func (p *payer) pay(garage string, h int) (booking, payment string) {
	p.Helper()
	b := p.book(garage, h)
	id, tran := p.start(b)
	p.notice(p.gate.happens(tran, nil), 200)
	p.deliver(b)
	p.is("booking", p.booking(b), "confirmed/paid")
	return b, id
}

func TestOwnerDashboard(t *testing.T) {
	p := newPayer(t)
	call, want := p.everything(t), wants(t)
	ownerID, owner := signUp(t, "owner")
	_, stranger := signUp(t, "owner")
	first, second, foreign := mkgarage(t, p.adm, 50), mkgarage(t, p.adm, 50), mkgarage(t, p.adm, 50)
	run := func(q string, args ...any) {
		t.Helper()
		if _, err := p.adm.Exec(ctx, q, args...); err != nil {
			t.Fatal(err)
		}
	}
	run(`update garage.garages set owner_id = $3::uuid, pay_at_garage = true, open_time = '00:00' where id in ($1::uuid, $2::uuid)`, first, second, ownerID)
	run(`update account.profiles set phone = '+8801712345678', full_name = 'Ana Akter' where id = $1::uuid`, p.anaID)

	t.Run("nothing yet", func(t *testing.T) {
		code, m, text := call(owner, "GET", "/v1/owner/earnings", "")
		want(code, 200, text)
		if m["online"] != "0.00" || m["at_garage"] != "0.00" || m["test"] != true || len(m["garages"].([]any))+len(m["latest"].([]any)) != 0 {
			t.Error(text)
		}
		code, m, text = call(owner, "GET", "/v1/owner/bookings/summary", "")
		want(code, 200, text)
		if m["total"] != 0.0 || len(m["needs"].([]any))+len(m["next"].([]any)) != 0 {
			t.Error(text)
		}
	})

	paid, _ := p.pay(first, 10)
	_, lastYear := p.pay(second, 12)
	run(`update payment.payments set paid_at = now() - interval '400 days' where id = $1::uuid`, lastYear)
	back, refunded := p.pay(first, 14)
	if err := p.bookings.Cancel(ctx, p.anaID, back, "test"); err != nil {
		t.Fatal(err)
	}
	p.deliver(back)
	p.pay(foreign, 10)
	_, real := p.pay(first, 18) // as if it was made with live keys
	run(`update payment.payments set is_test = false where id = $1::uuid`, real)

	made, err := p.bookings.Create(ctx, p.anaID, "garage", booking.NewBooking{GarageID: first, Start: at(20, 0), End: at(21, 30), Method: booking.AtGarage})
	if err != nil {
		t.Fatal(err)
	}
	b := &booker{T: t, adm: p.adm}
	b.change(made.ID, `start_time = now() - interval '10 minutes', end_time = now() + interval '80 minutes', payment_deadline = now() - interval '10 minutes', status = 'in_progress'`)

	summary := func() (needs, next []any, m map[string]any) {
		t.Helper()
		code, m, text := call(owner, "GET", "/v1/owner/bookings/summary", "")
		want(code, 200, text)
		return m["needs"].([]any), m["next"].([]any), m
	}
	needs, next, m := summary()
	if len(needs) != 1 || needs[0].(map[string]any)["id"] != made.ID || m["to_record"] != 1.0 || m["active"] != 1.0 || m["upcoming"] != 3.0 || m["total"] != 4.0 || len(next) != 3 {
		t.Error(m)
	}
	code, _, text := call(owner, "POST", "/v1/owner/bookings/"+made.ID+"/garage-payment", "")
	want(code, 204, text)
	if needs, next, _ = summary(); len(needs) != 0 || next[0].(map[string]any)["id"] != made.ID {
		t.Error(needs, next)
	}

	t.Run("earnings are what a plain sum says", func(t *testing.T) {
		online := func(more string) string {
			return one[string](t, p.adm, `select (
				(select sum(p.amount) from payment.payments p join booking.bookings b on b.id = p.booking_id join garage.garages g on g.id = b.garage_id
				 where g.owner_id = $1::uuid and p.paid_at is not null and p.is_test `+more+`)
				- (select sum(r.amount) from payment.refunds r join payment.payments p on p.id = r.payment_id join booking.bookings b on b.id = p.booking_id
				   join garage.garages g on g.id = b.garage_id where g.owner_id = $1::uuid and p.is_test))::text`, ownerID)
		}
		check := func(when string) {
			t.Helper()
			code, m, text := call(owner, "GET", "/v1/owner/earnings", "")
			want(code, 200, text)
			for field, wanted := range map[string]any{
				"online": online(""), "online_month": online("and p.paid_at > now() - interval '100 days'"), "online_refunded": "90.00", "online_payments": 3.0,
				"at_garage": one[string](t, p.adm, `select sum(total_price)::text from booking.bookings b join garage.garages g on g.id = b.garage_id
					where g.owner_id = $1::uuid and b.payment_status = 'paid_at_garage'`, ownerID),
				"at_garage_month": "90.00", "garage_payments": 1.0,
			} {
				if m[field] != wanted {
					t.Errorf("%s, %s: got %v, want %v", when, field, m[field], wanted)
				}
			}
			if m["online"] != "180.00" || len(m["garages"].([]any)) != 2 || len(m["latest"].([]any)) != 4 {
				t.Error(when, text)
			}
		}
		check("refund asked for")
		p.runRefunds()
		run(`update payment.refunds set checked_at = now() - interval '1 day' where payment_id = $1::uuid`, refunded)
		p.runRefunds()
		p.is("refund", p.refund(refunded), "done")
		check("refund done")
	})

	t.Run("nothing says how to reach a customer", func(t *testing.T) {
		n := &teller{payer: p, copies: [2]*notification.Store{{DB: open(t, "svc_notify")}, {DB: open(t, "svc_notify")}}, post: &postbox{got: map[string]notification.Email{}}}
		n.tell(paid)
		run(`insert into garage.reviews (booking_id, garage_id, user_id, rating, comment) select id, garage_id, user_id, 5, 'Good' from booking.bookings where id = $1::uuid`, func() string {
			b.change(paid, `status = 'completed'`)
			return paid
		}())
		email := one[string](t, p.adm, `select email from auth.users where id = $1::uuid`, p.anaID)
		for _, path := range []string{
			"/v1/me", "/v1/notifications", "/v1/owner/earnings", "/v1/owner/reviews", "/v1/owner/garages", "/v1/owner/garages/" + first,
			"/v1/owner/bookings/summary", "/v1/owner/bookings/" + paid, "/v1/owner/bookings?list=upcoming", "/v1/owner/bookings?list=active", "/v1/owner/bookings?list=past",
			"/v1/garages/" + first + "/reviews",
		} {
			code, _, text := call(owner, "GET", path, "")
			want(code, 200, path+" "+text)
			if strings.Contains(text, "1712345678") || strings.Contains(text, email) || strings.Contains(text, "@") || strings.Contains(text, p.anaID) {
				t.Errorf("%s: %s", path, text)
			}
		}
		// The checks above mean something only if she is in the answers at all.
		if _, m, text := call(owner, "GET", "/v1/owner/bookings/"+paid, ""); m["customer_name"] != "Ana Akter" {
			t.Error(text)
		}
	})

	t.Run("another owner sees nothing of it", func(t *testing.T) {
		code, _, text := call(stranger, "GET", "/v1/owner/bookings/"+paid, "")
		want(code, 404, text)
		code, _, text = call(owner, "GET", "/v1/owner/bookings/nonsense", "")
		want(code, 404, text)
		if _, m, text := call(stranger, "GET", "/v1/owner/earnings", ""); m["online"] != "0.00" || m["at_garage"] != "0.00" {
			t.Error(text)
		}
		for _, path := range []string{"/v1/owner/earnings", "/v1/owner/bookings/summary", "/v1/owner/reviews", "/v1/owner/bookings/" + paid} {
			code, _, text := call(p.ana, "GET", path, "")
			want(code, 403, path+text)
			code, _, text = call("", "GET", path, "")
			want(code, 401, path+text)
		}
	})

	t.Run("the home page of the customer", func(t *testing.T) {
		unpaid := p.book(first, 16)
		code, m, text := call(p.ana, "GET", "/v1/bookings/summary", "")
		want(code, 200, text)
		next := m["next"].([]any)
		if m["unpaid"] != 1.0 || m["active"] != 4.0 || m["completed"] != 1.0 || m["to_review"] != 0.0 || len(next) != 3 ||
			next[0].(map[string]any)["id"] != unpaid || next[1].(map[string]any)["id"] != made.ID {
			t.Error(text)
		}
		run(`delete from garage.reviews where booking_id = $1::uuid`, paid)
		if _, m, text = call(p.ana, "GET", "/v1/bookings/summary", ""); m["to_review"] != 1.0 || m["review"].([]any)[0].(map[string]any)["id"] != paid {
			t.Error(text)
		}
		if _, m, text = call(p.bob, "GET", "/v1/bookings/summary", ""); m["active"] != 0.0 || len(m["next"].([]any)) != 0 {
			t.Error(text)
		}
	})
}

func TestAdmin(t *testing.T) {
	p := newPayer(t)
	call, want := p.everything(t), wants(t)
	adminID, admin := newPerson(t, "user", "admin")
	otherAdmin, _ := newPerson(t, "user", "admin")
	ownerID, owner := signUp(t, "owner")
	name := "Suspended " + time.Now().Format("150405.000000")
	g := mkgarage(t, p.adm, 5)
	if _, err := p.adm.Exec(ctx, `update garage.garages set owner_id = $2::uuid, name = $3, open_time = '00:00' where id = $1::uuid`, g, ownerID, name); err != nil {
		t.Fatal(err)
	}
	lat, lng := 25.2+rand.Float64()*0.4, 88.7+rand.Float64()*0.5 // where nothing else is
	if _, err := p.adm.Exec(ctx, `update garage.garages set latitude = $2::float8, longitude = $3::float8 where id = $1::uuid`, g, lat, lng); err != nil {
		t.Fatal(err)
	}
	// visible says in how many ways a driver finds the garage: in the search, by its name, and by its address.
	asked := 0
	visible := func() (n int) {
		t.Helper()
		asked++ // another period each time, because an answer of the search is kept for some seconds
		q := url.Values{"lat": {fmt.Sprint(lat)}, "lng": {fmt.Sprint(lng)}, "from": {at(10, 0).Format(time.RFC3339)}, "to": {at(12, asked).Format(time.RFC3339)}}
		for path, status := range map[string]int{
			"/v1/garages/search?" + q.Encode():                                                   200,
			"/v1/garages/" + g + "?" + q.Encode():                                                0,
			"/v1/places?session=00000000-0000-4000-8000-000000000000&q=" + url.QueryEscape(name): 200,
		} {
			code, _, text := call("", "GET", path, "")
			if status != 0 {
				want(code, status, text)
			}
			if code == 200 && strings.Contains(text, g) {
				n++
			}
		}
		return n
	}
	press := func(token, path, body string, status int) {
		t.Helper()
		code, _, text := call(token, "POST", path, body)
		want(code, status, path+" "+text)
	}
	actions := func(target string) string {
		return one[string](t, p.adm, `select coalesce(string_agg(action || ' ' || target_kind || ' ' || coalesce(reason, '-') || case when admin_id = $2::uuid then '' else ' by another' end, ', ' order by id), '')
			from account.admin_actions where target_id = $1::uuid`, target, adminID)
	}
	const why = `{"reason":"Wrong photos"}`

	t.Run("only for admins", func(t *testing.T) {
		for _, token := range []string{p.ana, owner} {
			for _, path := range []string{"/v1/admin/garages", "/v1/admin/accounts", "/v1/admin/payments"} {
				code, _, text := call(token, "GET", path, "")
				want(code, 403, text)
				code, _, text = call("", "GET", path, "")
				want(code, 401, text)
			}
			press(token, "/v1/admin/garages/"+g+"/suspend", why, 403)
			press(token, "/v1/admin/accounts/"+ownerID+"/suspend", why, 403)
		}
		if visible() != 3 || actions(g)+actions(ownerID) != "" {
			t.Error("something changed")
		}
	})

	t.Run("a garage", func(t *testing.T) {
		press(admin, "/v1/admin/garages/"+g+"/suspend", `{}`, 422)
		press(admin, "/v1/admin/garages/"+g+"/suspend", why, 204)
		press(admin, "/v1/admin/garages/"+g+"/suspend", why, 204) // a second press changes and records nothing
		p.is("found", visible(), 0)
		press(admin, "/v1/admin/garages/"+g+"/restore", `{}`, 204)
		p.is("found", visible(), 3)
		p.is("record", actions(g), "suspend garage Wrong photos, restore garage -")
	})

	t.Run("an owner", func(t *testing.T) {
		press(admin, "/v1/admin/accounts/"+ownerID+"/suspend", why, 204)
		p.is("found", visible(), 0)
		if _, err := p.bookings.Create(ctx, p.anaID, name, booking.NewBooking{GarageID: g, Start: at(10, 0), End: at(12, 0)}); err == nil {
			t.Error("booked a garage of a suspended owner")
		}
		// The token still works for a while, and must not open a new garage or an old one.
		code, _, text := call(owner, "PATCH", "/v1/owner/garages/"+g, `{"is_active":true}`)
		want(code, 200, text)
		p.is("found", visible(), 0)
		fresh := one[bool](t, p.adm, `insert into garage.garages (owner_id,name,address,district,area,latitude,longitude,price_per_hour,total_spaces,vehicle_type,open_time,close_time)
			values ($1::uuid,'New','445','Dhaka','Matikata',23.82,90.39,45,5,'car','06:00','24:00') returning takes_bookings`, ownerID)
		p.is("a new garage takes bookings", fresh, false)

		press(admin, "/v1/admin/accounts/"+ownerID+"/restore", `{"reason":"Fixed"}`, 204)
		p.is("found", visible(), 3)
		p.is("record", actions(ownerID), "suspend account Wrong photos, restore account Fixed")

		// Its own suspension stays when the owner comes back.
		press(admin, "/v1/admin/garages/"+g+"/suspend", why, 204)
		press(admin, "/v1/admin/accounts/"+ownerID+"/suspend", why, 204)
		press(admin, "/v1/admin/accounts/"+ownerID+"/restore", `{}`, 204)
		p.is("found", visible(), 0)
	})

	t.Run("lists", func(t *testing.T) {
		code, _, text := call(admin, "GET", "/v1/admin/garages?q="+url.QueryEscape(name), "")
		want(code, 200, text)
		if !strings.Contains(text, g) || !strings.Contains(text, `"is_suspended":true,"owner_suspended":false`) {
			t.Error(text)
		}
		email := one[string](t, p.adm, `select email from auth.users where id = $1::uuid`, ownerID)
		code, _, text = call(admin, "GET", "/v1/admin/accounts?q="+url.QueryEscape(email), "")
		want(code, 200, text)
		if strings.Count(text, `"id"`) != 1 || !strings.Contains(text, ownerID) {
			t.Error(text)
		}
		b := p.book(mkgarage(t, p.adm, 5), 10)
		id, tran := p.start(b)
		p.notice(p.gate.happens(tran, func(v *payment.Validation) { v.Amount = "1.00" }), 200)
		code, _, text = call(admin, "GET", "/v1/admin/payments", "")
		want(code, 200, text)
		if p.needsPerson(id) != 1 || !strings.Contains(text, id) {
			t.Error(p.payment(id), id)
		}
	})

	t.Run("refused", func(t *testing.T) {
		press(admin, "/v1/admin/accounts/"+otherAdmin+"/suspend", why, 409)
		press(admin, "/v1/admin/accounts/"+adminID+"/suspend", why, 409)
		press(admin, "/v1/admin/accounts/00000000-0000-0000-0000-000000000001/suspend", why, 404)
		press(admin, "/v1/admin/garages/nonsense/suspend", why, 404)
		// Not an admin any more, but the token still says so.
		p.adm.Exec(ctx, `update account.profiles set role = 'user' where id = $1::uuid`, adminID)
		press(admin, "/v1/admin/accounts/"+ownerID+"/suspend", why, 403)
		press(admin, "/v1/admin/garages/"+g+"/restore", `{}`, 403)
	})
}
