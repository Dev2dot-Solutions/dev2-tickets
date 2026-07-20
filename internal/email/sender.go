package email

import (
	"crypto/tls"
	"fmt"
	"log"

	gomail "gopkg.in/gomail.v2"
)

// Config holds SMTP configuration for sending emails.
type Config struct {
	Host     string
	Port     int
	User     string
	Password string
	FromName string
	FromAddr string
}

// NotificationParams defines the data for a ticket notification email.
type NotificationParams struct {
	TicketID    string
	TicketTitle string
	Status      string
	ChangeType  string // "created" | "assigned" | "status_changed" | "comment_added"
	OldStatus   string
	NewStatus   string
	Comment     string
	RecipientName  string
	RecipientEmail string
	SiteURL     string
}

// Sender handles sending email notifications.
type Sender struct {
	config Config
	dialer *gomail.Dialer
}

// NewSender creates a new email sender. If SMTP is not configured, sends are silently skipped.
func NewSender(cfg Config) *Sender {
	var dialer *gomail.Dialer
	if cfg.Host != "" && cfg.Port != 0 {
		d := gomail.NewDialer(cfg.Host, cfg.Port, cfg.User, cfg.Password)
		d.TLSConfig = &tls.Config{InsecureSkipVerify: false}
		dialer = d
	}
	return &Sender{config: cfg, dialer: dialer}
}

// SendTicketNotification sends a notification email for a ticket event.
// Silently skips if SMTP is not configured. Never returns errors to callers (best-effort).
func (s *Sender) SendTicketNotification(params NotificationParams) {
	if s.dialer == nil {
		log.Printf("[email] SMTP not configured — skipping notification to %s", params.RecipientEmail)
		return
	}

	subject := s.buildSubject(params)
	html := s.buildHTML(subject, params)

	msg := gomail.NewMessage()
	msg.SetHeader("From", fmt.Sprintf("%s <%s>", s.config.FromName, s.config.FromAddr))
	msg.SetHeader("To", params.RecipientEmail)
	msg.SetHeader("Subject", subject)
	msg.SetBody("text/html", html)

	if err := s.dialer.DialAndSend(msg); err != nil {
		log.Printf("[email] Failed to send to %s: %v", params.RecipientEmail, err)
	}
}

// SendBulkTicketNotification sends the same notification to multiple recipients.
func (s *Sender) SendBulkTicketNotification(params NotificationParams, recipients []struct{ Email, Name string }) {
	for _, r := range recipients {
		p := params
		p.RecipientEmail = r.Email
		p.RecipientName = r.Name
		s.SendTicketNotification(p)
	}
}

func (s *Sender) buildSubject(p NotificationParams) string {
	switch p.ChangeType {
	case "created":
		return fmt.Sprintf("[Dev2] New ticket: %s", p.TicketTitle)
	case "assigned":
		return fmt.Sprintf("[Dev2] You've been assigned: %s", p.TicketTitle)
	case "status_changed":
		return fmt.Sprintf("[Dev2] Ticket %s: %s", p.NewStatus, p.TicketTitle)
	case "comment_added":
		return fmt.Sprintf("[Dev2] New comment on: %s", p.TicketTitle)
	default:
		return fmt.Sprintf("[Dev2] Ticket update: %s", p.TicketTitle)
	}
}

func (s *Sender) buildHTML(subject string, p NotificationParams) string {
	ticketURL := fmt.Sprintf("%s/tickets/%s", p.SiteURL, p.TicketID)

	previewLine := ""
	switch p.ChangeType {
	case "created":
		previewLine = fmt.Sprintf("A new ticket has been created: %q", p.TicketTitle)
	case "assigned":
		previewLine = fmt.Sprintf("You have been assigned to ticket: %q", p.TicketTitle)
	case "status_changed":
		if p.OldStatus != "" && p.NewStatus != "" {
			previewLine = fmt.Sprintf("Status changed from %q to %q", p.OldStatus, p.NewStatus)
		} else {
			previewLine = fmt.Sprintf("Ticket status updated to: %s", p.NewStatus)
		}
	case "comment_added":
		previewLine = fmt.Sprintf("A new comment was added to: %q", p.TicketTitle)
	}

	commentHTML := ""
	if p.Comment != "" {
		commentHTML = fmt.Sprintf(`<tr><td style="padding:6px 12px 6px 0;color:#64748b;width:100px;vertical-align:top;">Comment:</td><td style="padding:6px 0;"><em style="color:#475569;">%s</em></td></tr>`, p.Comment)
	}

	return fmt.Sprintf(`<!DOCTYPE html>
<html>
<head><meta charset="utf-8"></head>
<body style="font-family:-apple-system,BlinkMacSystemFont,'Segoe UI',Roboto,sans-serif;max-width:600px;margin:0 auto;padding:20px;">
  <h2 style="color:#1e293b;font-size:20px;margin-bottom:8px;">%s</h2>
  <p style="color:#475569;margin-bottom:16px;">Hi %s,</p>
  <p style="color:#334155;margin-bottom:16px;">%s</p>
  <table style="border-collapse:collapse;margin:16px 0;width:100%%;">
    <tr>
      <td style="padding:6px 12px 6px 0;color:#64748b;width:100px;vertical-align:top;">Status:</td>
      <td style="padding:6px 0;"><strong style="color:#1e293b;">%s</strong></td>
    </tr>
    %s
  </table>
  <p style="margin-top:24px;">
    <a href="%s" style="display:inline-block;background:#4f46e5;color:white;padding:10px 24px;text-decoration:none;border-radius:6px;font-weight:500;">View Ticket</a>
  </p>
  <hr style="border:none;border-top:1px solid #e2e8f0;margin:24px 0;">
  <p style="color:#94a3b8;font-size:12px;">Dev2 &middot; dev2.solutions</p>
</body>
</html>`, subject, p.RecipientName, previewLine, p.Status, commentHTML, ticketURL)
}

// BuildRequirementsFormEmail builds an email asking the client to fill in requirements.
func (s *Sender) BuildRequirementsFormEmail(ticketID, ticketTitle, formURL string) (subject, html string) {
	subject = fmt.Sprintf("[Action Required] More info needed: %s", ticketTitle)
	html = fmt.Sprintf(`<!DOCTYPE html>
<html>
<head><meta charset="utf-8"></head>
<body style="font-family:-apple-system,BlinkMacSystemFont,'Segoe UI',Roboto,sans-serif;max-width:600px;margin:0 auto;padding:20px;">
  <h2 style="color:#1e293b;font-size:20px;margin-bottom:8px;">Additional Information Required</h2>
  <p style="color:#475569;margin-bottom:16px;">Hi there,</p>
  <p style="color:#334155;margin-bottom:16px;">To help us better understand your request and build the right solution, we need a bit more information.</p>
  <div style="background:#f8fafc;border:1px solid #e2e8f0;border-radius:8px;padding:16px;margin:16px 0;">
    <h3 style="color:#1e293b;font-size:16px;margin:0 0 4px 0;">%s</h3>
    <p style="color:#64748b;font-size:13px;margin:0;">Request #%s</p>
  </div>
  <p style="margin-bottom:32px;">
    <a href="%s" style="display:inline-block;background:#4f46e5;color:white;padding:12px 32px;text-decoration:none;border-radius:6px;font-weight:600;font-size:15px;">Answer Questions</a>
  </p>
  <hr style="border:none;border-top:1px solid #e2e8f0;margin:24px 0;">
  <p style="color:#94a3b8;font-size:12px;">Dev2 &middot; dev2.solutions</p>
</body>
</html>`, ticketTitle, ticketID[:8], formURL)
	return
}
