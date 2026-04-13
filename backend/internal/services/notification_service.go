package services

import (
	"fmt"
	"log"
	"net/smtp"

	"fullstack4agents/internal/config"
)

type NotificationService struct {
	cfg *config.Config
}

func NewNotificationService(cfg *config.Config) *NotificationService {
	return &NotificationService{cfg: cfg}
}

// SendReminderEmail sends (or logs in mock mode) a pill reminder email.
// If SMTP_HOST is not configured, it logs to stdout instead of sending.
func (s *NotificationService) SendReminderEmail(toEmail, pillName, scheduledAt, confirmURL string) error {
	if s.cfg.SMTPHost == "" {
		log.Printf("[MOCK EMAIL] To: %s | Pill: %s | Scheduled: %s | Confirm: %s",
			toEmail, pillName, scheduledAt, confirmURL)
		return nil
	}

	subject := fmt.Sprintf("PillPal Reminder: Time to take %s", pillName)
	body := fmt.Sprintf(
		"Hi there!\r\n\r\nIt's time to take your pill: %s\r\nScheduled at: %s\r\n\r\nClick here to confirm you took it:\r\n%s\r\n\r\nStay consistent!\r\nPillPal",
		pillName, scheduledAt, confirmURL,
	)

	msg := []byte(
		"To: " + toEmail + "\r\n" +
			"From: " + s.cfg.SMTPFrom + "\r\n" +
			"Subject: " + subject + "\r\n" +
			"MIME-Version: 1.0\r\n" +
			"Content-Type: text/plain; charset=UTF-8\r\n" +
			"\r\n" +
			body,
	)

	addr := s.cfg.SMTPHost + ":" + s.cfg.SMTPPort
	auth := smtp.PlainAuth("", s.cfg.SMTPUser, s.cfg.SMTPPassword, s.cfg.SMTPHost)

	return smtp.SendMail(addr, auth, s.cfg.SMTPFrom, []string{toEmail}, msg)
}
