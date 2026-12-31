package main

import (
	"log/slog"
	"net/http"
	"os"
	"strings"
	"time"

	"parkinglagbe/internal/auth"
	"parkinglagbe/internal/notification"
	"parkinglagbe/internal/platform"
)

func main() {
	platform.Run("notification", func(s *platform.Service) (http.Handler, error) {
		authn, err := auth.Middleware(s.Context(), platform.Setting("SUPABASE_URL"), os.Getenv("SUPABASE_JWKS_URL"))
		if err != nil {
			return nil, err
		}
		var sender notification.Sender = notification.Log{}
		if addr := os.Getenv("SMTP_ADDR"); addr != "" {
			sender = notification.SMTP{Addr: addr, User: os.Getenv("SMTP_USER"), Password: os.Getenv("SMTP_PASSWORD"), From: platform.Setting("EMAIL_FROM")}
		} else {
			slog.Warn("emails are only logged", "missing_setting", "SMTP_ADDR")
		}
		store := &notification.Store{DB: s.DB}
		s.OnEvents(store.OnEvent)
		s.Every(15*time.Second, "reminders", store.Remind)
		s.Every(5*time.Second, "emails", store.SendEmails(sender, strings.TrimRight(platform.Setting("WEB_URL"), "/")))
		return notification.Routes(store, authn, s.Redis), nil
	})
}
