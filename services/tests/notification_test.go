package tests

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"io"
	"mime"
	"mime/quotedprintable"
	"net"
	"net/mail"
	"strings"
	"sync"
	"testing"

	"github.com/jackc/pgx/v5"

	"parkinglagbe/internal/booking"
	"parkinglagbe/internal/notification"
)

// postbox is an email service that only remembers.
type postbox struct {
	mu   sync.Mutex
	got  map[string]notification.Email
	down bool
}

func (p *postbox) Send(_ context.Context, e notification.Email) error {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.down {
		return errors.New("the email service is down")
	}
	p.got[e.ID] = e
	return nil
}

// teller is notification-service with two copies.
type teller struct {
	*payer
	copies [2]*notification.Store
	post   *postbox
}

func newTeller(t *testing.T) *teller {
	n := &teller{payer: newPayer(t), post: &postbox{got: map[string]notification.Email{}}}
	for i := range n.copies {
		n.copies[i] = &notification.Store{DB: open(t, "svc_notify")}
	}
	return n
}

// atOnce runs the same job in both copies, three times each, at the same moment.
func (n *teller) atOnce(job func(*notification.Store) error) {
	n.Helper()
	var wg sync.WaitGroup
	for _, s := range n.copies {
		for range 3 {
			wg.Go(func() {
				if err := job(s); err != nil {
					n.Error(err)
				}
			})
		}
	}
	wg.Wait()
}

// tell hands every event of a booking to both copies, several times, and sends the emails.
func (n *teller) tell(booking string) {
	n.Helper()
	rows, err := n.adm.Query(ctx, `select topic, payload::text from (
		select created_at, topic, payload from payment.outbox union all select created_at, topic, payload from booking.outbox) e
		where payload->>'booking_id' = $1 order by created_at`, booking)
	if err != nil {
		n.Fatal(err)
	}
	events, err := pgx.CollectRows(rows, pgx.RowToStructByPos[struct{ Topic, Payload string }])
	if err != nil {
		n.Fatal(err)
	}
	for _, e := range events {
		n.atOnce(func(s *notification.Store) error { return s.OnEvent(ctx, e.Topic, []byte(e.Payload)) })
	}
	n.atOnce(func(s *notification.Store) error { return s.SendEmails(n.post, "http://web.test")(ctx) })
}

// types lists what one person was told about a booking. A * marks an email that was sent, once.
func (n *teller) types(booking, user string) string {
	n.Helper()
	return one[string](n.T, n.adm, `
		select coalesce(string_agg(n.type || case when e.status = 'sent' and e.attempts = 1 then '*' when e.status is not null then '?' else '' end, ' ' order by n.type), '')
		from notify.notifications n left join notify.emails e on e.notification_id = n.id
		where n.reference_id = $1::uuid and n.user_id = $2::uuid`, booking, user)
}

func (n *teller) text(booking, kind string) string {
	n.Helper()
	return one[string](n.T, n.adm, `select title || ': ' || message from notify.notifications where reference_id = $1::uuid and type = $2`, booking, kind)
}

func (n *teller) run(q string, args ...any) {
	n.Helper()
	if _, err := n.adm.Exec(ctx, q, args...); err != nil {
		n.Fatal(err)
	}
}

func TestNotifications(t *testing.T) {
	n := newTeller(t)
	ownerID, owner := signUp(t, "owner")
	garage := mkgarage(t, n.adm, 50)
	n.run(`update garage.garages set owner_id = $2::uuid, pay_at_garage = true where id = $1::uuid`, garage, ownerID)

	t.Run("paid, cancelled and refunded", func(t *testing.T) {
		b := n.book(garage, 10)
		n.tell(b)
		n.is("nothing before the payment", n.types(b, n.anaID)+n.types(b, ownerID), "")
		id, tran := n.start(b)
		n.notice(n.gate.happens(tran, nil), 200)
		n.deliver(b)
		n.tell(b)
		n.is("customer after paying", n.types(b, n.anaID), "booking_confirmed*")
		n.is("owner after paying", n.types(b, ownerID), "owner_new_booking*")
		n.is("text for the customer", n.text(b, "booking_confirmed"),
			"Your parking is booked: Abir Home, "+at(10, 0).Format("Mon, 2 Jan 2006")+", 10:00 AM – 11:30 AM. It is paid.")

		if err := n.bookings.Cancel(ctx, n.anaID, b, "test"); err != nil {
			t.Fatal(err)
		}
		n.deliver(b)
		n.runRefunds()
		n.run(`update payment.refunds set checked_at = now() - interval '1 day' where payment_id = $1::uuid`, id)
		n.runRefunds()
		n.deliver(b)
		n.is("refund", n.refund(id), "done")
		n.tell(b)
		n.tell(b)
		n.is("customer at the end", n.types(b, n.anaID), "booking_cancelled* booking_confirmed* refunded*")
		n.is("owner at the end", n.types(b, ownerID), "owner_booking_cancelled* owner_new_booking*")
		if text := n.text(b, "booking_cancelled"); !strings.Contains(text, "Your ৳90 goes back to you") {
			t.Error(text)
		}
		if text := n.text(b, "refunded"); !strings.Contains(text, "৳90 for Abir Home") {
			t.Error(text)
		}
	})

	t.Run("never paid", func(t *testing.T) {
		b := n.book(garage, 13)
		n.expire(b)
		n.tell(b)
		n.is("customer", n.types(b, n.anaID), "booking_expired")
		n.is("the owner never heard of it", n.types(b, ownerID), "")
	})

	t.Run("the owner's messages hold no contact details", func(t *testing.T) {
		n.run(`update account.profiles set phone = '+8801712345678' where id = $1::uuid`, n.anaID)
		_, m, text := caller(t, notification.Routes(n.copies[0], n.authn, testRedis()))(owner, "GET", "/v1/notifications", "")
		if len(m["notifications"].([]any)) != 2 || strings.Contains(text, "1712345678") || strings.Contains(text, "@example.com") {
			t.Error(text)
		}
	})

	t.Run("an event about a booking that is gone, and one nobody needs", func(t *testing.T) {
		for topic, payload := range map[string]string{
			"booking.confirmed": `{"booking_id":"00000000-0000-0000-0000-000000000001"}`, "payment.succeeded": `{}`, "something.new": `[]`} {
			if err := n.copies[0].OnEvent(ctx, topic, []byte(payload)); err != nil {
				t.Error(topic, err)
			}
		}
	})
}

func TestReminders(t *testing.T) {
	n := newTeller(t)
	b := &booker{T: t, adm: n.adm}
	ownerID := user(t, n.adm, "owner")
	garage := mkgarage(t, n.adm, 50)
	n.run(`update garage.garages set owner_id = $2::uuid where id = $1::uuid`, garage, ownerID)
	const early = `created_at = now() - interval '2 hours', `
	for i, c := range []struct{ name, set, customer, owner string }{
		{"payment due", `payment_deadline = now() + interval '4 minutes', ` + early + `status = 'pending_payment'`, "payment_due", ""},
		{"payment due later", `payment_deadline = now() + interval '7 minutes', ` + early + `status = 'pending_payment'`, "", ""},
		{"starts soon", early + `status = 'confirmed', payment_status = 'paid', start_time = now() + interval '29 minutes', end_time = now() + interval '2 hours'`, "starts_soon", ""},
		{"starts later", early + `status = 'confirmed', payment_status = 'paid', start_time = now() + interval '40 minutes', end_time = now() + interval '2 hours'`, "", ""},
		{"booked just now", `status = 'confirmed', payment_status = 'paid', start_time = now() + interval '20 minutes', end_time = now() + interval '2 hours'`, "", ""},
		{"ends soon", early + `status = 'in_progress', payment_deadline = now() - interval '90 minutes', payment_status = 'paid', start_time = now() - interval '1 hour', end_time = now() + interval '14 minutes'`, "ends_soon", ""},
		{"ends later", early + `status = 'in_progress', payment_deadline = now() - interval '90 minutes', payment_status = 'paid', start_time = now() - interval '1 hour', end_time = now() + interval '20 minutes'`, "", ""},
		{"nobody pressed a button", early + `status = 'in_progress', payment_deadline = now() - interval '90 minutes', payment_method = 'garage', start_time = now() - interval '16 minutes', end_time = now() + interval '3 hours'`, "", "owner_record_arrival"},
		{"started a moment ago", early + `status = 'in_progress', payment_deadline = now() - interval '90 minutes', payment_method = 'garage', start_time = now() - interval '10 minutes', end_time = now() + interval '3 hours'`, "", ""},
		{"the driver is there", early + `status = 'in_progress', payment_deadline = now() - interval '90 minutes', payment_method = 'garage', arrived_at = now(), start_time = now() - interval '16 minutes', end_time = now() + interval '3 hours'`, "", ""},
	} {
		t.Run(c.name, func(t *testing.T) {
			id := n.book(garage, 8+i)
			b.change(id, c.set)
			defer b.change(id, `status = 'cancelled'`) // only one open booking may wait for payment at a garage
			for range 2 {
				n.atOnce(func(s *notification.Store) error { return s.Remind(ctx) })
			}
			if got := n.types(id, n.anaID); got != c.customer {
				t.Errorf("customer: got %q, want %q", got, c.customer)
			}
			if got := n.types(id, ownerID); got != c.owner {
				t.Errorf("owner: got %q, want %q", got, c.owner)
			}
		})
	}
}

func TestEmails(t *testing.T) {
	n := newTeller(t)
	garage := mkgarage(t, n.adm, 50)
	n.run(`update garage.garages set pay_at_garage = true, name = E'Abir\r\nBcc: x@example.com' where id = $1::uuid`, garage)
	made, err := n.bookings.Create(ctx, n.anaID, "email", booking.NewBooking{GarageID: garage, Start: at(10, 0), End: at(11, 30), Method: booking.AtGarage})
	if err != nil {
		t.Fatal(err)
	}
	b := made.ID
	id := func() string {
		return one[string](t, n.adm, `select id::text from notify.notifications where reference_id = $1::uuid and type = 'booking_confirmed'`, b)
	}
	state := func() string {
		return one[string](t, n.adm, `select status || attempts from notify.emails where notification_id = $1::uuid`, id())
	}

	n.post.down = true
	n.tell(b)
	n.is("the service is down", state(), "waiting1")
	n.tell(b)
	n.is("not again at once", state(), "waiting1")
	n.post.down = false
	n.run(`update notify.emails set next_try_at = now() where notification_id = $1::uuid`, id())
	n.tell(b)
	n.is("the second try", state(), "sent2")
	e := n.post.got[id()]
	if !strings.Contains(e.To, "@example.com") || e.Subject != "Your parking is booked" || !strings.Contains(e.Text, "Pay ৳90 at the garage.") ||
		!strings.Contains(e.Text, "http://web.test/bookings/"+b) {
		t.Errorf("%+v", e)
	}
	if strings.Contains(n.log.String(), e.To) {
		t.Error("the address is in the log")
	}

	t.Run("through SMTP", func(t *testing.T) {
		addr, got := smtpServer(t)
		if err := (notification.SMTP{Addr: addr, From: "Parking Lagbe <booking@parking.test>"}).Send(ctx, e); err != nil {
			t.Fatal(err)
		}
		m, err := mail.ReadMessage(strings.NewReader(<-got))
		if err != nil {
			t.Fatal(err)
		}
		text, _ := io.ReadAll(quotedprintable.NewReader(m.Body))
		subject, _ := new(mime.WordDecoder).DecodeHeader(m.Header.Get("Subject"))
		if subject != e.Subject || m.Header.Get("To") != "<"+e.To+">" || m.Header.Get("Bcc") != "" || !strings.Contains(string(text), "Pay ৳90") {
			t.Errorf("%v %s", m.Header, text)
		}
		// A password never travels without encryption, and nothing is sent then.
		if err := (notification.SMTP{Addr: addr, User: "u", Password: "secret", From: "a@parking.test"}).Send(ctx, e); err == nil {
			t.Error("sent over an open connection")
		} else if strings.Contains(err.Error(), "secret") {
			t.Error(err)
		}
	})

	t.Run("a suspended person gets none", func(t *testing.T) {
		n.run(`update notify.emails set status = 'waiting', attempts = 0, next_try_at = now() where notification_id = $1::uuid`, id())
		n.run(`update account.profiles set is_active = false where id = $1::uuid`, n.anaID)
		delete(n.post.got, id())
		n.tell(b)
		n.is("email", state(), "failed1")
		if _, sent := n.post.got[id()]; sent {
			t.Error("sent")
		}
	})
}

// smtpServer takes one letter after another. It offers no encryption.
func smtpServer(t *testing.T) (addr string, letters chan string) {
	l, err := net.Listen("tcp", "127.0.0.2:0") // Go trusts 127.0.0.1 with a password
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { l.Close() })
	letters = make(chan string, 4)
	go func() {
		for {
			c, err := l.Accept()
			if err != nil {
				return
			}
			go func() {
				defer c.Close()
				r := bufio.NewReader(c)
				fmt.Fprint(c, "220 test\r\n")
				for {
					line, err := r.ReadString('\n')
					switch {
					case err != nil:
						return
					case strings.HasPrefix(line, "EHLO"):
						fmt.Fprint(c, "250-test\r\n250 AUTH PLAIN\r\n")
					case strings.HasPrefix(line, "DATA"):
						fmt.Fprint(c, "354 go\r\n")
						var letter strings.Builder
						for {
							line, err := r.ReadString('\n')
							if err != nil || line == ".\r\n" {
								break
							}
							letter.WriteString(line)
						}
						letters <- letter.String()
						fmt.Fprint(c, "250 ok\r\n")
					default:
						fmt.Fprint(c, "250 ok\r\n")
					}
				}
			}()
		}
	}()
	return l.Addr().String(), letters
}

func TestNotificationsBelongToOnePerson(t *testing.T) {
	n := newTeller(t)
	call := caller(t, notification.Routes(n.copies[0], n.authn, testRedis()))
	want := wants(t)
	n.run(`insert into notify.notifications (user_id, title, message, type, dedupe_key, created_at)
		select $1::uuid, 'T' || i, 'm', 'test', $1 || ':' || i, now() - interval '1 minute' * (30 - i / 2) from generate_series(1, 25) i`, n.anaID)
	list := func(token, after string) (titles, ids []string, more bool) {
		t.Helper()
		code, m, text := call(token, "GET", "/v1/notifications?after="+after, "")
		want(code, 200, text)
		for _, x := range m["notifications"].([]any) {
			titles = append(titles, x.(map[string]any)["title"].(string))
			ids = append(ids, x.(map[string]any)["id"].(string))
		}
		return titles, ids, m["more"].(bool)
	}
	unread := func(token string, wanted float64) {
		t.Helper()
		if _, m, text := call(token, "GET", "/v1/notifications/unread", ""); m["unread"] != wanted {
			t.Errorf("unread: %s, want %v", text, wanted)
		}
	}

	first, ids, more := list(n.ana, "")
	if len(first) != 20 || !more {
		t.Fatal(first, more)
	}
	rest, _, more := list(n.ana, ids[19])
	seen := map[string]bool{}
	for _, x := range append(first, rest...) {
		seen[x] = true
	}
	if len(rest) != 5 || more || len(seen) != 25 { // some have the same time
		t.Error(rest, more, len(seen))
	}
	unread(n.ana, 25)

	// Somebody else sees, reads and marks nothing of hers.
	if none, _, _ := list(n.bob, ""); len(none) != 0 {
		t.Error(none)
	}
	if none, _, _ := list(n.bob, ids[3]); len(none) != 0 {
		t.Error(none)
	}
	code, _, text := call(n.bob, "POST", "/v1/notifications/"+ids[0]+"/read", "")
	want(code, 404, text)
	call(n.bob, "POST", "/v1/notifications/read", `{"last":"`+ids[0]+`"}`)
	unread(n.ana, 25)

	code, _, text = call(n.ana, "POST", "/v1/notifications/"+ids[0]+"/read", "")
	want(code, 204, text)
	unread(n.ana, 24)
	// The page was open when ids[0] and ids[1] arrived, so the button must not hide them.
	n.run(`update notify.notifications set is_read = false where id = $1::uuid`, ids[0])
	code, _, text = call(n.ana, "POST", "/v1/notifications/read", `{"last":"`+ids[2]+`"}`)
	want(code, 204, text)
	unread(n.ana, 2)

	for _, c := range []struct {
		token, method, path, body string
		status                    int
	}{
		{"", "GET", "/v1/notifications", "", 401},
		{"", "POST", "/v1/notifications/read", `{}`, 401},
		{n.ana, "POST", "/v1/notifications/nonsense/read", "", 404},
		{n.ana, "GET", "/v1/notifications?after=nonsense", "", 404},
		{n.ana, "POST", "/v1/notifications/read", `{"user_id":"x"}`, 422},
	} {
		code, _, text := call(c.token, c.method, c.path, c.body)
		want(code, c.status, text)
	}
}
