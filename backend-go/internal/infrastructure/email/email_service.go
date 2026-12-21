package email

import (
	"errors"
	"fmt"
	"net"
	"net/smtp"
	"strconv"
	"strings"
	"time"

	"github.com/rs/zerolog/log"

	"delala-backend/internal/application/ports"
	"delala-backend/internal/infrastructure/config"
)

// ErrNotConfigured is returned when SMTP is not configured outside
// development mode, so callers never silently pretend an email was sent.
var ErrNotConfigured = errors.New("email service is not configured (set SMTP_HOST and SMTP_FROM)")

// EmailService sends real email via SMTP when configured. In development
// mode without SMTP, verification/reset codes are logged server-side so the
// flows can be exercised locally; generic emails are logged by subject only.
type EmailService struct {
	cfg         config.SMTPConfig
	development bool
}

func NewEmailService(cfg config.SMTPConfig, development bool) *EmailService {
	return &EmailService{cfg: cfg, development: development}
}

func (e *EmailService) SendVerificationEmail(email, code string) error {
	body := fmt.Sprintf("Welcome to EpraHouses.\n\nYour email verification code is: %s\n\nIt expires in 30 minutes. If you did not create a EpraHouses account, ignore this email.\n", code)
	return e.send(email, "Verify your EpraHouses email", body, code)
}

func (e *EmailService) SendPasswordResetEmail(email, code string) error {
	body := fmt.Sprintf("A password reset was requested for your EpraHouses account.\n\nYour reset code is: %s\n\nIt expires in 15 minutes and can be used once. If you did not request this, ignore this email.\n", code)
	return e.send(email, "Reset your EpraHouses password", body, code)
}

func (e *EmailService) SendEmail(to, subject, body string) error {
	return e.send(to, subject, body, "")
}

func (e *EmailService) send(to, subject, body, devCode string) error {
	if strings.ContainsAny(to, "\r\n") || strings.ContainsAny(subject, "\r\n") {
		return errors.New("invalid email header")
	}
	if !e.cfg.Configured() {
		if e.development {
			if devCode != "" {
				// Development only: this is the documented way to complete
				// verification/reset flows without an SMTP server.
				log.Warn().Str("to", to).Str("subject", subject).Str("code", devCode).
					Msg("SMTP not configured; development email code (not sent)")
			} else {
				log.Warn().Str("to", to).Str("subject", subject).
					Msg("SMTP not configured; development email not sent")
			}
			return nil
		}
		return ErrNotConfigured
	}

	from := e.cfg.From
	if strings.ContainsAny(from, "\r\n") {
		return errors.New("invalid SMTP_FROM")
	}
	msg := strings.Join([]string{
		"From: " + from,
		"To: " + to,
		"Subject: " + subject,
		"Date: " + time.Now().UTC().Format(time.RFC1123Z),
		"MIME-Version: 1.0",
		"Content-Type: text/plain; charset=UTF-8",
		"",
		body,
	}, "\r\n")

	addr := net.JoinHostPort(e.cfg.Host, strconv.Itoa(e.cfg.Port))
	var auth smtp.Auth
	if e.cfg.User != "" {
		auth = smtp.PlainAuth("", e.cfg.User, e.cfg.Pass, e.cfg.Host)
	}
	// smtp.SendMail upgrades with STARTTLS when the server advertises it.
	if err := smtp.SendMail(addr, auth, extractAddress(from), []string{to}, []byte(msg)); err != nil {
		return fmt.Errorf("failed to send email: %w", err)
	}
	return nil
}

// extractAddress pulls the bare address out of a "Name <addr>" From value.
func extractAddress(from string) string {
	if start := strings.Index(from, "<"); start >= 0 {
		if end := strings.Index(from[start:], ">"); end > 0 {
			return from[start+1 : start+end]
		}
	}
	return strings.TrimSpace(from)
}

var _ ports.EmailService = (*EmailService)(nil)
