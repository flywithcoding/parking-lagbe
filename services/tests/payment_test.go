package tests

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"parkinglagbe/internal/auth"
	"parkinglagbe/internal/booking"
	"parkinglagbe/internal/payment"
	"parkinglagbe/internal/platform"
)

const storePassword = "store-password-7731"

// fakeGateway answers like SSLCommerz. Its state is what "really" happened to the money.
type fakeGateway struct {
	*httptest.Server
	mu      sync.Mutex
	orders  map[string]url.Values         // by tran_id
	paid    map[string]payment.Validation // by val_id
	refunds map[string]int                // requests by bank_tran_id
	mode    string                        // "", "down", "refund refused", "refund lost", "refund cancelled"
}

func newFakeGateway(t *testing.T) *fakeGateway {
	g := &fakeGateway{orders: map[string]url.Values{}, paid: map[string]payment.Validation{}, refunds: map[string]int{}}
	g.Server = httptest.NewServer(http.HandlerFunc(g.answer))
	t.Cleanup(g.Close)
	return g
}

func (g *fakeGateway) set(mode string) { g.mu.Lock(); g.mode = mode; g.mu.Unlock() }

func (g *fakeGateway) answer(w http.ResponseWriter, r *http.Request) {
	g.mu.Lock()
	defer g.mu.Unlock()
	r.ParseForm()
	reply := func(v any) { json.NewEncoder(w).Encode(v) }
	switch q := r.Form; {
	case g.mode == "down":
		http.Error(w, "store_passwd="+q.Get("store_passwd"), 502)
	case q.Get("store_passwd") != storePassword:
		reply(map[string]any{"status": "FAILED", "failedreason": "Store Credential Error", "APIConnect": "INVALID_REQUEST"})
	case r.URL.Path == "/gwprocess/v4/api.php":
		if g.orders[q.Get("tran_id")] != nil {
			reply(map[string]any{"status": "FAILED", "failedreason": "duplicate tran_id"})
			return
		}
		g.orders[q.Get("tran_id")] = q
		reply(map[string]any{"status": "SUCCESS", "sessionkey": "S", "GatewayPageURL": g.URL + "/page/" + q.Get("tran_id")})
	case r.URL.Path == "/validator/api/validationserverAPI.php":
		if v, ok := g.paid[q.Get("val_id")]; ok {
			reply(v)
			return
		}
		reply(map[string]any{"status": "INVALID_TRANSACTION"})
	case q.Get("refund_ref_id") != "":
		status := "refunded"
		if g.mode == "refund cancelled" {
			status = "cancelled"
		}
		reply(map[string]any{"APIConnect": "DONE", "status": status})
	case q.Get("bank_tran_id") != "":
		g.refunds[q.Get("bank_tran_id")]++
		switch g.mode {
		case "refund refused":
			reply(map[string]any{"APIConnect": "DONE", "status": "failed", "errorReason": "no balance for " + storePassword})
		case "refund lost":
			w.Write([]byte("<html>"))
		default:
			reply(map[string]any{"APIConnect": "DONE", "status": "success", "refund_ref_id": "R" + q.Get("bank_tran_id")})
		}
	default:
		found := []any{}
		for _, v := range g.paid {
			if string(v.TranID) == q.Get("tran_id") {
				found = append(found, map[string]any{"val_id": v.ValID, "tran_id": v.TranID, "status": v.Status, "amount": v.Amount, "bank_tran_id": v.BankTranID, "risk_level": 0})
			}
		}
		reply(map[string]any{"APIConnect": "DONE", "no_of_trans_found": len(found), "element": found})
	}
}

// happens is what a customer did on the payment page. It returns the notice that SSLCommerz sends.
func (g *fakeGateway) happens(tran string, change func(*payment.Validation)) url.Values {
	g.mu.Lock()
	defer g.mu.Unlock()
	v := payment.Validation{Status: "VALID", TranID: "", ValID: "", Currency: "BDT", RiskLevel: "0"}
	if err := json.Unmarshal(fmt.Appendf(nil, `{"tran_id":%q,"val_id":%q,"amount":%q,"bank_tran_id":%q}`, tran, "val-"+tran, g.orders[tran].Get("total_amount"), "bank-"+tran), &v); err != nil {
		panic(err)
	}
	if change != nil {
		change(&v)
	}
	g.paid["val-"+tran] = v
	return url.Values{"tran_id": {tran}, "val_id": {"val-" + tran}, "status": {string(v.Status)}, "amount": {string(v.Amount)}}
}

// payer has a payment-service and a booking-service, and two customers.
type payer struct {
	*testing.T
	adm      *pgxpool.Pool
	gate     *fakeGateway
	s        *payment.Service
	bookings *booking.Store
	authn    func(http.Handler) http.Handler
	h        http.Handler
	call     func(token, method, path, body string) (int, map[string]any, string)
	ana, bob string // tokens
	anaID    string
	log      *lockedBuffer
}

type lockedBuffer struct {
	mu sync.Mutex
	bytes.Buffer
}

func (b *lockedBuffer) Write(p []byte) (int, error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.Buffer.Write(p)
}

func newPayer(t *testing.T) *payer {
	address, _ := supabase(t)
	authn, err := auth.Middleware(ctx, address, "")
	if err != nil {
		t.Fatal(err)
	}
	p := &payer{T: t, authn: authn, adm: open(t, "postgres"), gate: newFakeGateway(t), log: &lockedBuffer{}}
	old := slog.Default()
	slog.SetDefault(slog.New(slog.NewJSONHandler(p.log, nil)))
	p.s = &payment.Service{DB: open(t, "svc_payment"), Gateway: payment.NewSSLCommerz(p.gate.URL, "store", storePassword), API: "http://api.test", Web: "http://web.test"}
	p.bookings = &booking.Store{DB: open(t, "svc_booking"), Hold: 15 * time.Minute}
	p.h = payment.Routes(p.s, authn, testRedis())
	p.call = caller(t, p.h)
	p.anaID, p.ana = signUp(t, "user")
	_, p.bob = signUp(t, "user")
	t.Cleanup(func() {
		slog.SetDefault(old)
		if strings.Contains(p.log.String(), storePassword) {
			t.Error("the store password is in the log")
		}
		if n := one[int](t, p.adm, `select (select count(*) from payment.payment_events where payload::text like '%'||$1||'%')::int
			+ (select count(*) from payment.refunds where last_error like '%'||$1||'%')::int
			+ (select count(*) from payment.payments where review_reason like '%'||$1||'%')::int`, storePassword); n != 0 {
			t.Error("the store password is in the database")
		}
	})
	return p
}

// book makes a booking of 90 minutes, which costs ৳90.
func (p *payer) book(garage string, h int) string {
	p.Helper()
	b, err := p.bookings.Create(ctx, p.anaID, fmt.Sprint(garage, h, time.Now().UnixNano()), booking.NewBooking{GarageID: garage, Start: at(h, 0), End: at(h+1, 30)})
	if err != nil {
		p.Fatal(err)
	}
	return b.ID
}

// start returns the payment and the ID that the gateway knows it by.
func (p *payer) start(booking string) (id, tran string) {
	p.Helper()
	code, m, text := p.call(p.ana, "POST", "/v1/payments", fmt.Sprintf(`{"booking_id":%q}`, booking))
	if code != 201 || m["url"] == "" {
		p.Fatal(code, text)
	}
	_, tran, _ = strings.Cut(m["url"].(string), "/page/")
	return m["payment_id"].(string), tran
}

func (p *payer) post(path string, form url.Values) *httptest.ResponseRecorder {
	r := httptest.NewRequest("POST", path, strings.NewReader(form.Encode()))
	r.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	w := httptest.NewRecorder()
	p.h.ServeHTTP(w, r)
	return w
}

func (p *payer) notice(form url.Values, want int) {
	p.Helper()
	if w := p.post("/v1/payments/ipn/sslcommerz", form); w.Code != want {
		p.Errorf("notice: got %d, want %d", w.Code, want)
	}
}

// deliver hands every event of a booking to both services, twice, until nothing new appears.
func (p *payer) deliver(booking string) {
	p.Helper()
	for range 3 {
		rows, err := p.adm.Query(ctx, `select topic, payload::text from (
			select 1 as n, id, topic, payload from payment.outbox union all select 2, id, topic, payload from booking.outbox) e
			where payload->>'booking_id' = $1 order by n, id`, booking)
		if err != nil {
			p.Fatal(err)
		}
		events, err := pgx.CollectRows(rows, pgx.RowToStructByPos[struct{ Topic, Payload string }])
		if err != nil {
			p.Fatal(err)
		}
		for _, e := range events {
			for _, h := range []platform.Handler{p.bookings.OnEvent, p.s.OnEvent, p.bookings.OnEvent, p.s.OnEvent} {
				if err := h(ctx, e.Topic, []byte(e.Payload)); err != nil {
					p.Fatal(e.Topic, err)
				}
			}
		}
	}
}

func (p *payer) runRefunds() {
	p.Helper()
	if err := p.s.Refund(ctx); err != nil {
		p.Fatal(err)
	}
}

func (p *payer) age(id, by string) {
	p.Helper()
	if _, err := p.adm.Exec(ctx, `update payment.payments set created_at = now() - $2::interval, checked_at = null where id = $1::uuid`, id, by); err != nil {
		p.Fatal(err)
	}
}

// expire lets the deadline of a booking pass.
func (p *payer) expire(booking string) {
	p.Helper()
	p.adm.Exec(ctx, `update booking.bookings set payment_deadline = now() - interval '1 minute' where id = $1::uuid`, booking)
	if err := p.bookings.Sweep(ctx); err != nil {
		p.Fatal(err)
	}
	p.is("booking after the deadline", p.booking(booking), "expired/pending")
}

func (p *payer) is(what string, got, want any) {
	p.Helper()
	if got != want {
		p.Errorf("%s: got %v, want %v", what, got, want)
	}
}

func (p *payer) booking(id string) string {
	return one[string](p.T, p.adm, `select status||'/'||payment_status from booking.bookings where id=$1::uuid`, id)
}
func (p *payer) payment(id string) string {
	return one[string](p.T, p.adm, `select status||case when review_reason is null then '' else ' held' end from payment.payments where id=$1::uuid`, id)
}
func (p *payer) refund(id string) string {
	return one[string](p.T, p.adm, `select coalesce((select status from payment.refunds where payment_id=$1::uuid), 'none')`, id)
}
func (p *payer) succeeded(id string) int {
	return one[int](p.T, p.adm, `select count(*)::int from payment.outbox where topic='payment.succeeded' and payload->>'payment_id'=$1`, id)
}
func (p *payer) sent(tran string) int {
	p.gate.mu.Lock()
	defer p.gate.mu.Unlock()
	return p.gate.refunds["bank-"+tran]
}
func (p *payer) needsPerson(id string) int {
	return one[int](p.T, p.adm, `select count(*)::int from payment.v_needs_person where payment_id=$1::uuid`, id)
}

func TestPaymentConfirmsABooking(t *testing.T) {
	p := newPayer(t)
	b := p.book(mkgarage(t, p.adm, 1), 10)
	id, tran := p.start(b)
	o := p.gate.orders[tran]
	p.is("amount", o.Get("total_amount"), "90.00")
	p.is("currency", o.Get("currency"), "BDT")
	p.is("length of tran_id", len(tran), 30) // SSLCommerz takes no more
	p.is("success address", o.Get("success_url"), "http://api.test/v1/payments/return/success/"+id)
	p.is("notice address", o.Get("ipn_url"), "http://api.test/v1/payments/ipn/sslcommerz")
	for _, f := range []string{"cus_name", "cus_email", "cus_phone", "cus_add1", "cus_city", "cus_postcode", "cus_country", "shipping_method", "product_name", "product_category", "product_profile"} {
		if v := o.Get(f); v == "" || len(v) > 50 {
			t.Errorf("%s is %q", f, v)
		}
	}

	notice := p.gate.happens(tran, nil)
	p.is("before the notice", p.booking(b), "pending_payment/pending")
	var wg sync.WaitGroup
	for range 8 { // the same notice, also at the same moment
		wg.Go(func() { p.notice(notice, 200) })
	}
	wg.Wait()
	p.notice(notice, 200)
	p.is("payment", p.payment(id), "paid")
	p.is("events", p.succeeded(id), 1)
	p.is("saved notices", one[int](t, p.adm, `select count(*)::int from payment.payment_events where payment_id=$1::uuid and kind='ipn'`, id), 9)
	p.deliver(b)
	p.is("booking", p.booking(b), "confirmed/paid")
	p.is("paid by", one[string](t, p.adm, `select paid_payment_id::text from booking.bookings where id=$1::uuid`, b), id)
	p.is("refund", p.refund(id), "none")

	// Pressing "Pay" again opens nothing.
	code, m, text := p.call(p.ana, "POST", "/v1/payments", fmt.Sprintf(`{"booking_id":%q}`, b))
	if code != 201 || m["url"] != "" || m["payment_id"] != id {
		t.Error(code, text)
	}
	code, m, text = p.call(p.ana, "GET", "/v1/payments?booking_id="+b, "")
	if code != 200 || m["test"] != true || len(m["payments"].([]any)) != 1 || strings.Contains(text, "bank-") {
		t.Error(code, text)
	}
}

func TestPaymentThatIsNotGood(t *testing.T) {
	p := newPayer(t)
	g := mkgarage(t, p.adm, 50)
	for name, c := range map[string]struct {
		change func(*payment.Validation)
		want   string
	}{
		"failed":         {func(v *payment.Validation) { v.Status = "FAILED" }, "failed"},
		"cancelled":      {func(v *payment.Validation) { v.Status = "CANCELLED" }, "failed"},
		"still open":     {func(v *payment.Validation) { v.Status = "PENDING" }, "pending"},
		"wrong amount":   {func(v *payment.Validation) { v.Amount = "9.00" }, "pending held"},
		"wrong currency": {func(v *payment.Validation) { v.Currency = "USD" }, "pending held"},
		"risky":          {func(v *payment.Validation) { v.RiskLevel = "1" }, "pending held"},
	} {
		t.Run(name, func(t *testing.T) {
			b := p.book(g, 10)
			id, tran := p.start(b)
			for range 2 {
				p.notice(p.gate.happens(tran, c.change), 200)
			}
			p.deliver(b)
			p.is("payment", p.payment(id), c.want)
			p.is("booking", p.booking(b), "pending_payment/pending")
			held := strings.HasSuffix(c.want, "held")
			if (p.needsPerson(id) == 1) != held {
				t.Error("on the list for a person:", p.needsPerson(id))
			}
			code, m, text := p.call(p.ana, "POST", "/v1/payments/"+id+"/check", "")
			if code != 200 || m["held"] != held {
				t.Error(code, text)
			}
			if held { // the gateway has the money, so nobody is asked to pay again
				_, m, _ = p.call(p.ana, "POST", "/v1/payments", fmt.Sprintf(`{"booking_id":%q}`, b))
				p.is("page", m["url"], "")
				return
			}
			// The customer tries again on the same page, and it works.
			p.notice(p.gate.happens(tran, nil), 200)
			p.deliver(b)
			p.is("payment after another try", p.payment(id), "paid")
			p.is("booking after another try", p.booking(b), "confirmed/paid")
		})
	}
}

func TestForgedNoticeAndReturn(t *testing.T) {
	p := newPayer(t)
	g := mkgarage(t, p.adm, 5)
	b, other := p.book(g, 10), p.book(g, 12)
	id, tran := p.start(b)
	otherID, otherTran := p.start(other)
	real := p.gate.happens(otherTran, nil)
	events := func() int { return one[int](t, p.adm, `select count(*)::int from payment.outbox`) }
	before := events()

	for _, form := range []url.Values{
		{"tran_id": {tran}, "val_id": {"invented"}, "status": {"VALID"}, "amount": {"90.00"}},
		{"tran_id": {tran}, "val_id": {real.Get("val_id")}, "status": {"VALID"}, "amount": {"90.00"}}, // somebody else's money
		{"tran_id": {tran}, "status": {"FAILED"}},
		{"tran_id": {tran}, "status": {"VALID"}},
		{"tran_id": {"no-such\x00payment"}, "status": {"VALID"}},
		{},
	} {
		p.notice(form, 200)
	}
	for _, c := range []struct{ path, to string }{
		{"success/" + id, "/payment/" + id},
		{"fail/" + id, "/payment/" + id + "?from=fail"},
		{"cancel/" + id, "/payment/" + id + "?from=cancel"},
		{"anything/" + id, "/payment/" + id},
		{"success/evil.example", "/bookings"},
	} {
		w := p.post("/v1/payments/return/"+c.path, real)
		if w.Code != 303 || w.Header().Get("Location") != "http://web.test"+c.to {
			t.Errorf("return %s: %d %s", c.path, w.Code, w.Header().Get("Location"))
		}
	}
	p.deliver(b)
	p.is("payment", p.payment(id), "pending")
	p.is("booking", p.booking(b), "pending_payment/pending")
	p.is("other payment", p.payment(otherID), "pending")
	p.is("new events", events()-before, 0)
	p.is("on the list for a person", p.needsPerson(id), 0)
}

func TestGatewayDown(t *testing.T) {
	p := newPayer(t)
	g := mkgarage(t, p.adm, 5)
	b := p.book(g, 10)
	id, tran := p.start(b)
	notice := p.gate.happens(tran, nil)

	p.gate.set("down")
	p.notice(notice, 503)
	p.is("payment", p.payment(id), "pending")
	code, m, text := p.call(p.ana, "POST", "/v1/payments/"+id+"/check", "")
	if code != 200 || m["status"] != "pending" {
		t.Error(code, text)
	}
	// Nobody knows whether the first attempt was paid, so a second one is not opened.
	code, m, _ = p.call(p.ana, "POST", "/v1/payments", fmt.Sprintf(`{"booking_id":%q}`, b))
	p.is("starting again", fmt.Sprint(code, m["code"]), "503gateway_unavailable")
	fresh := p.book(g, 14)
	code, m, _ = p.call(p.ana, "POST", "/v1/payments", fmt.Sprintf(`{"booking_id":%q}`, fresh))
	p.is("starting", fmt.Sprint(code, m["code"]), "503gateway_unavailable")
	p.is("attempt without a page", one[string](t, p.adm, `select status from payment.payments where booking_id=$1::uuid`, fresh), "failed")

	// It comes back, and the notice does not. The look-up finds the money.
	p.gate.set("")
	if err := p.s.CatchUp(ctx); err != nil {
		t.Fatal(err)
	}
	p.is("too young to look up", p.payment(id), "pending")
	p.age(id, "6 minutes")
	for range 2 {
		if err := p.s.CatchUp(ctx); err != nil {
			t.Fatal(err)
		}
	}
	p.deliver(b)
	p.is("payment", p.payment(id), "paid")
	p.is("events", p.succeeded(id), 1)
	p.is("booking", p.booking(b), "confirmed/paid")

	old := p.book(g, 16)
	oldID, _ := p.start(old)
	p.age(oldID, "4 days")
	p.s.CatchUp(ctx)
	p.is("after days without anything", p.payment(oldID), "failed")

	p.s.Gateway = payment.NewSSLCommerz(p.gate.URL, "", "")
	code, m, _ = p.call(p.ana, "POST", "/v1/payments", fmt.Sprintf(`{"booking_id":%q}`, fresh))
	p.is("without keys", fmt.Sprint(code, m["code"]), "503gateway_unavailable")
}

func TestLatePayment(t *testing.T) {
	p := newPayer(t)
	t.Run("a space is free", func(t *testing.T) {
		b := p.book(mkgarage(t, p.adm, 1), 10)
		id, tran := p.start(b)
		p.expire(b)
		p.notice(p.gate.happens(tran, nil), 200)
		p.deliver(b)
		p.is("booking", p.booking(b), "confirmed/paid")
		p.is("refund", p.refund(id), "none")
	})
	t.Run("the space is gone", func(t *testing.T) {
		g := mkgarage(t, p.adm, 1)
		b := p.book(g, 10)
		id, tran := p.start(b)
		p.expire(b)
		p.book(g, 10)
		p.notice(p.gate.happens(tran, nil), 200)
		p.deliver(b)
		p.runRefunds()
		p.is("booking", p.booking(b), "expired/pending")
		p.is("refund", p.refund(id), "accepted")
		_, m, _ := p.call(p.ana, "POST", "/v1/payments/"+id+"/check", "")
		p.is("what the customer sees", m["refund"], "started")

		p.adm.Exec(ctx, `update payment.refunds set checked_at = now() - interval '1 day' where payment_id=$1::uuid`, id)
		p.runRefunds()
		p.deliver(b)
		p.runRefunds()
		p.is("refund", p.refund(id), "done")
		p.is("payment", p.payment(id), "refunded")
		p.is("requests", p.sent(tran), 1)
		p.is("refunded amount", one[string](t, p.adm, `select refunded_amount::text from payment.payments where id=$1::uuid`, id), "90.00")
	})
	t.Run("too late to start one", func(t *testing.T) {
		b := p.book(mkgarage(t, p.adm, 1), 10)
		p.expire(b)
		code, m, _ := p.call(p.ana, "POST", "/v1/payments", fmt.Sprintf(`{"booking_id":%q}`, b))
		p.is("answer", fmt.Sprint(code, m["code"]), "409not_payable")
	})
}

func TestSecondPaymentIsRefundedOnce(t *testing.T) {
	p := newPayer(t)
	b := p.book(mkgarage(t, p.adm, 1), 10)
	first, firstTran := p.start(b)
	second, secondTran := p.start(b) // two tabs
	p.notice(p.gate.happens(firstTran, nil), 200)
	p.deliver(b)
	p.notice(p.gate.happens(secondTran, nil), 200)
	p.deliver(b)
	var wg sync.WaitGroup
	for range 6 { // several copies of the service
		wg.Go(func() {
			if err := p.s.Refund(ctx); err != nil {
				t.Error(err)
			}
		})
	}
	wg.Wait()
	p.adm.Exec(ctx, `update payment.refunds set checked_at = now() - interval '1 day' where payment_id=$1::uuid`, second)
	p.runRefunds()
	p.deliver(b)
	p.runRefunds()
	p.is("booking", p.booking(b), "confirmed/paid")
	p.is("first", p.payment(first)+" "+p.refund(first), "paid none")
	p.is("second", p.payment(second)+" "+p.refund(second), "refunded done")
	p.is("requests for the first", p.sent(firstTran), 0)
	p.is("requests for the second", p.sent(secondTran), 1)
}

func TestRefundAfterCancelling(t *testing.T) {
	p := newPayer(t)
	g := mkgarage(t, p.adm, 50)
	paid := func() (b, id, tran string) {
		b = p.book(g, 10)
		id, tran = p.start(b)
		p.notice(p.gate.happens(tran, nil), 200)
		p.deliver(b)
		p.is("booking", p.booking(b), "confirmed/paid")
		return
	}
	cancel := func(b string) {
		p.Helper()
		if err := p.bookings.Cancel(ctx, p.anaID, b, "test"); err != nil {
			t.Fatal(err)
		}
		p.deliver(b)
	}

	t.Run("everything back until the start", func(t *testing.T) {
		b, id, tran := paid()
		cancel(b)
		p.runRefunds()
		p.adm.Exec(ctx, `update payment.refunds set checked_at = now() - interval '1 day' where payment_id=$1::uuid`, id)
		p.runRefunds()
		p.deliver(b)
		p.is("refund", p.refund(id), "done")
		p.is("amount", one[string](t, p.adm, `select amount::text from payment.refunds where payment_id=$1::uuid`, id), "90.00")
		p.is("booking", p.booking(b), "cancelled/refunded")
		p.is("requests", p.sent(tran), 1)
	})
	t.Run("nothing by itself after the start", func(t *testing.T) {
		b, id, _ := paid()
		// No page allows this. If a person does it, a person also decides about the money.
		tx, _ := p.adm.Begin(ctx)
		tx.Exec(ctx, `alter table booking.bookings disable trigger user`)
		tx.Exec(ctx, `update booking.bookings set status='cancelled', cancelled_at=start_time + interval '1 minute' where id=$1::uuid`, b)
		tx.Exec(ctx, `alter table booking.bookings enable trigger user`)
		tx.Commit(ctx)
		if err := p.s.OnEvent(ctx, "booking.cancelled", fmt.Appendf(nil, `{"booking_id":%q}`, b)); err != nil {
			t.Fatal(err)
		}
		p.is("refund", p.refund(id), "none")
	})
	t.Run("cancelled while paying", func(t *testing.T) {
		b := p.book(g, 10)
		id, tran := p.start(b)
		cancel(b)
		p.is("refund before any money", p.refund(id), "none")
		p.notice(p.gate.happens(tran, nil), 200)
		p.deliver(b)
		p.runRefunds()
		p.is("booking", p.booking(b), "cancelled/pending")
		p.is("requests", p.sent(tran), 1)
	})
	for mode, want := range map[string]string{"refund refused": "no balance for ***", "refund lost": "Look in the SSLCommerz panel"} {
		t.Run(mode, func(t *testing.T) {
			b, id, tran := paid()
			cancel(b)
			p.gate.set(mode)
			defer p.gate.set("")
			p.runRefunds()
			p.gate.set("")
			p.adm.Exec(ctx, `update payment.refunds set checked_at = now() - interval '1 day' where payment_id=$1::uuid`, id)
			p.runRefunds()
			p.is("refund", p.refund(id), "failed")
			p.is("requests", p.sent(tran), 1) // never sent again by itself
			p.is("on the list for a person", p.needsPerson(id), 1)
			if why := one[string](t, p.adm, `select last_error from payment.refunds where payment_id=$1::uuid`, id); !strings.Contains(why, want) {
				t.Error(why)
			}
		})
	}
	t.Run("the gateway takes it back", func(t *testing.T) {
		b, id, _ := paid()
		cancel(b)
		p.runRefunds()
		p.adm.Exec(ctx, `update payment.refunds set checked_at = now() - interval '1 day' where payment_id=$1::uuid`, id)
		p.gate.set("refund cancelled")
		defer p.gate.set("")
		p.runRefunds()
		p.is("refund", p.refund(id), "failed")
		p.is("booking", p.booking(b), "cancelled/paid")
	})
	t.Run("no connection, then one", func(t *testing.T) {
		b, id, tran := paid()
		cancel(b)
		gateway := p.s.Gateway
		p.s.Gateway = payment.NewSSLCommerz("http://127.0.0.1:1", "store", storePassword)
		p.runRefunds()
		p.is("refund", p.refund(id), "waiting") // it surely did not leave
		p.s.Gateway = gateway
		p.runRefunds()
		p.is("too soon", p.refund(id), "waiting")
		p.adm.Exec(ctx, `update payment.refunds set checked_at = now() - interval '1 hour' where payment_id=$1::uuid`, id)
		p.runRefunds()
		p.is("refund", p.refund(id), "accepted")
		p.is("requests", p.sent(tran), 1)
	})
	t.Run("stopped halfway", func(t *testing.T) {
		b, id, tran := paid()
		cancel(b)
		tx, _ := p.adm.Begin(ctx)
		tx.Exec(ctx, `alter table payment.refunds disable trigger user`)
		tx.Exec(ctx, `update payment.refunds set status='sending', updated_at=now()-interval '10 minutes' where payment_id=$1::uuid`, id)
		tx.Exec(ctx, `alter table payment.refunds enable trigger user`)
		tx.Commit(ctx)
		p.runRefunds()
		p.is("refund", p.refund(id), "failed")
		p.is("requests", p.sent(tran), 0)
	})
}

func TestPaymentsBelongToOnePerson(t *testing.T) {
	p := newPayer(t)
	b := p.book(mkgarage(t, p.adm, 1), 10)
	id, _ := p.start(b)
	_, owner := signUp(t, "owner")
	body := fmt.Sprintf(`{"booking_id":%q}`, b)
	for _, c := range []struct {
		token, method, path, body string
		status                    int
	}{
		{"", "POST", "/v1/payments", body, 401},
		{"", "POST", "/v1/payments/" + id + "/check", "", 401},
		{owner, "POST", "/v1/payments", body, 403},
		{p.bob, "POST", "/v1/payments", body, 409},
		{p.bob, "POST", "/v1/payments/" + id + "/check", "", 404},
		{p.ana, "POST", "/v1/payments/nonsense/check", "", 404},
		{p.ana, "POST", "/v1/payments", `{"booking_id":"nonsense"}`, 404},
		{p.ana, "POST", "/v1/payments", `{"booking_id":"` + b + `","amount":"1.00"}`, 422},
	} {
		if code, _, text := p.call(c.token, c.method, c.path, c.body); code != c.status {
			t.Errorf("%s %s: got %d, want %d: %s", c.method, c.path, code, c.status, text)
		}
	}
	_, m, _ := p.call(p.bob, "GET", "/v1/payments?booking_id="+b, "")
	p.is("somebody else's list", len(m["payments"].([]any)), 0)
	p.is("payments made", one[int](t, p.adm, `select count(*)::int from payment.payments where booking_id=$1::uuid`, b), 1)

	// The login of the service sees no customer who has nothing to pay, and no bookings.
	svc := open(t, "svc_payment")
	p.is("payers", one[int](t, svc, `select count(*)::int from payment.v_payer where id=$1::uuid`, p.anaID), 1)
	p.expire(b)
	p.is("payers", one[int](t, svc, `select count(*)::int from payment.v_payer where id=$1::uuid`, p.anaID), 0)
	if _, err := svc.Exec(ctx, `select * from booking.bookings`); booking.Code(err) != "42501" {
		t.Error(err)
	}

	cheap := mkgarage(t, p.adm, 1)
	p.adm.Exec(ctx, `update garage.garages set price_per_hour=4 where id=$1::uuid`, cheap)
	code, m, _ := p.call(p.ana, "POST", "/v1/payments", fmt.Sprintf(`{"booking_id":%q}`, p.book(cheap, 10)))
	p.is("৳8", fmt.Sprint(code, m["code"]), "422amount_not_supported")
}

// 9.4: the real relay and consumers of both services, through Redis.
func TestPaymentThroughRedis(t *testing.T) {
	p := newPayer(t)
	rdb := testRedis()
	rdb.FlushDB(ctx)
	run, stop := context.WithCancel(ctx)
	var wg sync.WaitGroup
	defer func() { stop(); wg.Wait() }()
	for _, copy := range []string{"a", "b"} {
		wg.Go(func() { platform.Consume(run, rdb, "booking", copy, p.bookings.OnEvent) })
		wg.Go(func() { platform.Consume(run, rdb, "payment", copy, p.s.OnEvent) })
	}
	wg.Go(func() {
		for run.Err() == nil {
			platform.RelayOutbox(run, p.s.DB, rdb, "payment")
			platform.RelayOutbox(run, p.bookings.DB, rdb, "booking")
			p.s.Refund(run)
			time.Sleep(50 * time.Millisecond)
		}
	})
	eventually := func(what, want string, get func() string) {
		t.Helper()
		for end := time.Now().Add(20 * time.Second); get() != want; time.Sleep(50 * time.Millisecond) {
			if time.Now().After(end) {
				t.Fatalf("%s: still %s, want %s", what, get(), want)
			}
		}
	}
	b := p.book(mkgarage(t, p.adm, 1), 10)
	id, tran := p.start(b)
	p.notice(p.gate.happens(tran, nil), 200)
	eventually("booking", "confirmed/paid", func() string { return p.booking(b) })
	if err := p.bookings.Cancel(ctx, p.anaID, b, "test"); err != nil {
		t.Fatal(err)
	}
	eventually("refund", "accepted", func() string { return p.refund(id) })
	p.adm.Exec(ctx, `update payment.refunds set checked_at = now() - interval '1 day' where payment_id=$1::uuid`, id)
	eventually("booking", "cancelled/refunded", func() string { return p.booking(b) })
	p.is("requests", p.sent(tran), 1)
}
