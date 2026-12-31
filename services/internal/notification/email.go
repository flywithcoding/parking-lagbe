package notification

import (
	"bytes"
	"context"
	"crypto/tls"
	"errors"
	"fmt"
	"log/slog"
	"mime"
	"mime/quotedprintable"
	"net"
	"net/mail"
	"net/smtp"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
)

type Email struct {
	ID      string // the same for every try, so a mail program can see that two are one
	Kind    string
	To      string
	Subject string
	Text    string
}

// Sender hands an email to a service that delivers it.
type Sender interface {
	Send(ctx context.Context, e Email) error
}

// Log is the sender while no email service is set up. It never writes the address or the text.
type Log struct{}

func (Log) Send(_ context.Context, e Email) error {
	slog.Info("email not sent, no email service is set up", "notification", e.ID, "type", e.Kind)
	return nil
}

// SMTP sends through any email service. All of them offer it.
type SMTP struct {
	Addr           string // host:587
	User, Password string
	From           string // Parking Lagbe <booking@example.com>
}

func (s SMTP) Send(ctx context.Context, e Email) error {
	from, err := mail.ParseAddress(s.From)
	if err != nil {
		return err
	}
	to, err := mail.ParseAddress(e.To)
	if err != nil {
		return errors.New("the address of the person is not valid") // without the address: this goes into the log
	}
	host, _, err := net.SplitHostPort(s.Addr)
	if err != nil {
		return err
	}

	ctx, cancel := context.WithTimeout(ctx, 20*time.Second)
	defer cancel()
	conn, err := (&net.Dialer{}).DialContext(ctx, "tcp", s.Addr)
	if err != nil {
		return err
	}
	defer conn.Close()
	deadline, _ := ctx.Deadline()
	conn.SetDeadline(deadline)
	c, err := smtp.NewClient(conn, host)
	if err != nil {
		return err
	}
	if ok, _ := c.Extension("STARTTLS"); ok {
		if err := c.StartTLS(&tls.Config{ServerName: host, MinVersion: tls.VersionTLS12}); err != nil {
			return err
		}
	}
	if s.User != "" {
		// PlainAuth refuses to send the password over a connection that is not encrypted.
		if err := c.Auth(smtp.PlainAuth("", s.User, s.Password, host)); err != nil {
			return err
		}
	}
	if err := c.Mail(from.Address); err != nil {
		return err
	}
	if err := c.Rcpt(to.Address); err != nil {
		return errors.New("the email service refused the address of the person")
	}
	w, err := c.Data()
	if err != nil {
		return err
	}
	if _, err := w.Write(letter(from, to, e)); err != nil {
		return err
	}
	if err := w.Close(); err != nil {
		return err
	}
	c.Quit() // it is sent, whatever the answer to this is
	return nil
}

func letter(from, to *mail.Address, e Email) []byte {
	var b bytes.Buffer
	_, domain, _ := strings.Cut(from.Address, "@")
	fmt.Fprintf(&b, "From: %s\r\nTo: %s\r\nSubject: %s\r\nDate: %s\r\nMessage-ID: <%s@%s>\r\n",
		from, to, mime.QEncoding.Encode("utf-8", e.Subject), time.Now().Format(time.RFC1123Z), e.ID, domain)
	b.WriteString("MIME-Version: 1.0\r\nContent-Type: text/plain; charset=utf-8\r\nContent-Transfer-Encoding: quoted-printable\r\nAuto-Submitted: auto-generated\r\n\r\n")
	q := quotedprintable.NewWriter(&b)
	q.Write([]byte(e.Text))
	q.Close()
	return b.Bytes()
}

const tries = 8 // over about two hours

// SendEmails sends what waits, one at a time. Taking an email also reserves it for a while, so
// another copy of the service does not send it too, and one whose copy stopped is tried again.
func (s *Store) SendEmails(sender Sender, web string) func(context.Context) error {
	return func(ctx context.Context) error {
		for ctx.Err() == nil {
			var id string
			var attempt int
			err := s.DB.QueryRow(ctx, `
				update notify.emails set attempts = attempts + 1, next_try_at = now() + interval '1 minute' * 2 ^ attempts
				where notification_id = (
					select notification_id from notify.emails where status = 'waiting' and next_try_at <= now()
					order by next_try_at limit 1 for update skip locked)
				returning notification_id::text, attempts`).Scan(&id, &attempt)
			if errors.Is(err, pgx.ErrNoRows) {
				return nil
			}
			if err != nil {
				return err
			}

			e, err := s.email(ctx, id, web)
			switch {
			case errors.Is(err, pgx.ErrNoRows):
				// The account is suspended, or its address was never confirmed.
				err, attempt = errors.New("nobody to send it to"), tries
			case err != nil:
				return err
			default:
				err = sender.Send(ctx, e)
			}

			status, problem := "sent", ""
			if err != nil {
				status, problem = "waiting", err.Error()
				if attempt >= tries {
					status = "failed"
				}
				slog.Warn("email not sent", "notification", id, "attempt", attempt, "status", status, "err", problem)
			}
			// Also when the service is told to stop now: the email is out, and must not go out again.
			save, cancel := context.WithTimeout(context.WithoutCancel(ctx), 5*time.Second)
			_, err = s.DB.Exec(save, `update notify.emails set status = $2::text, last_error = nullif($3::text, '') where notification_id = $1::uuid`, id, status, problem)
			cancel()
			if err != nil {
				return err
			}
		}
		return nil
	}
}

func (s *Store) email(ctx context.Context, id, web string) (e Email, err error) {
	var name, message, booking string
	err = s.DB.QueryRow(ctx, `
		select n.id::text, n.type, r.email, n.title, n.message, n.reference_id::text
		from notify.notifications n join notify.v_recipient r on r.id = n.user_id where n.id = $1::uuid`, id).
		Scan(&e.ID, &e.Kind, &e.To, &name, &message, &booking)
	e.Subject = name
	page := "/bookings/"
	if strings.HasPrefix(e.Kind, ownerKind) {
		page = "/owner/bookings/"
	}
	e.Text = fmt.Sprintf("%s\n\nSee the booking: %s%s%s\n\nParking Lagbe\n", message, web, page, booking)
	return e, err
}
