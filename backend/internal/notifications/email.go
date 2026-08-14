// Package notifications handles outbound alerts.
package notifications

import (
	"context"
	"fmt"
	"net/smtp"
	"strings"
	"time"

	"github.com/compliance-copilot/backend/internal/ai"
	"github.com/compliance-copilot/backend/internal/models"
)

// Notifier sends human-readable regulatory alerts to operators.
type Notifier interface {
	NotifyRegulationAlert(ctx context.Context, payload RegulationAlertPayload) error
}

// RegulationAlertPayload is the unified email for both new circulars and updates.
type RegulationAlertPayload struct {
	IsNew           bool
	Regulation      *models.Regulation
	ChangeSummary   string
	TeamImpacts     []ai.TeamImpact
	OverallDeadline *time.Time
	Risk            *models.Risk
	Tasks           []models.Task
	AffectedAreas   []string
}

type SMTPNotifier struct {
	Host       string
	Port       int
	User       string
	Password   string
	From       string
	Recipients []string
}

func NewSMTP(host string, port int, user, password, from string, recipients []string) *SMTPNotifier {
	return &SMTPNotifier{Host: host, Port: port, User: user, Password: password, From: from, Recipients: recipients}
}

func (s *SMTPNotifier) NotifyRegulationAlert(ctx context.Context, payload RegulationAlertPayload) error {
	reg := payload.Regulation
	if reg == nil {
		return fmt.Errorf("regulation is nil")
	}
	kind := "REGULATORY UPDATE"
	if payload.IsNew {
		kind = "NEW REGULATION"
	}
	subject := fmt.Sprintf("[Compliance Copilot] %s · %s — %s", kind, reg.Source, truncateSubject(reg.Title, 80))
	body := renderAlertHTML(payload)

	msg := []byte(
		"From: " + s.From + "\r\n" +
			"To: " + strings.Join(s.Recipients, ", ") + "\r\n" +
			"Subject: " + subject + "\r\n" +
			"MIME-Version: 1.0\r\n" +
			"Content-Type: text/html; charset=\"utf-8\"\r\n\r\n" +
			body + "\r\n")

	auth := smtp.PlainAuth("", s.User, s.Password, s.Host)
	addr := fmt.Sprintf("%s:%d", s.Host, s.Port)

	done := make(chan error, 1)
	go func() { done <- smtp.SendMail(addr, auth, s.From, s.Recipients, msg) }()
	select {
	case <-ctx.Done():
		return ctx.Err()
	case err := <-done:
		return err
	}
}

func truncateSubject(s string, n int) string {
	if len(s) <= n {
		return s
	}
	return s[:n] + "…"
}

func renderAlertHTML(p RegulationAlertPayload) string {
	reg := p.Regulation
	var b strings.Builder
	b.WriteString(`<!doctype html><html><body style="font-family:Inter,Arial,sans-serif;max-width:720px;margin:auto;color:#0f172a">`)

	headerBg := "#1e3a5f"
	if p.IsNew {
		headerBg = "#0f766e"
	}
	fmt.Fprintf(&b, `<div style="background:%s;color:#fff;padding:18px 22px;border-radius:8px 8px 0 0">
		<div style="font-size:11px;letter-spacing:2px;opacity:.85">%s · %s</div>
		<div style="font-size:20px;font-weight:700;margin-top:6px;line-height:1.25">%s</div></div>`,
		headerBg, reg.Source, labelKind(p.IsNew), escape(reg.Title))

	b.WriteString(`<div style="background:#f8fafc;padding:22px;border:1px solid #e2e8f0;border-top:0;border-radius:0 0 8px 8px">`)

	fmt.Fprintf(&b, `<h2 style="margin:0 0 8px;font-size:15px;color:#334155">What changed</h2>
		<p style="margin:0 0 18px;line-height:1.55;font-size:14px">%s</p>`, escape(p.ChangeSummary))

	if p.Risk != nil {
		fmt.Fprintf(&b, `<p style="font-size:13px;color:#475569"><strong>Risk:</strong> %s (%d/100)</p>`, escape(string(p.Risk.Level)), p.Risk.Score)
	}
	if len(p.AffectedAreas) > 0 {
		fmt.Fprintf(&b, `<p style="font-size:13px;color:#475569"><strong>Business areas:</strong> %s</p>`, escape(strings.Join(p.AffectedAreas, ", ")))
	}
	if p.OverallDeadline != nil {
		fmt.Fprintf(&b, `<p style="font-size:13px;color:#b45309"><strong>Overall compliance deadline:</strong> %s</p>`,
			p.OverallDeadline.Format("02 Jan 2006"))
	}

	b.WriteString(`<h2 style="margin:24px 0 10px;font-size:15px;color:#334155">Who is affected &amp; what to do</h2>`)
	b.WriteString(`<table style="width:100%;border-collapse:collapse;font-size:13px"><thead><tr style="background:#e2e8f0;text-align:left">
		<th style="padding:8px;border:1px solid #cbd5e1">Team</th>
		<th style="padding:8px;border:1px solid #cbd5e1">Impact</th>
		<th style="padding:8px;border:1px solid #cbd5e1">Required change</th>
		<th style="padding:8px;border:1px solid #cbd5e1">Due</th>
	</tr></thead><tbody>`)
	now := time.Now()
	for _, ti := range p.TeamImpacts {
		due := "—"
		if ti.DeadlineDays > 0 {
			due = now.AddDate(0, 0, ti.DeadlineDays).Format("02 Jan 2006")
		}
		fmt.Fprintf(&b, `<tr>
			<td style="padding:8px;border:1px solid #e2e8f0;vertical-align:top;font-weight:600">%s</td>
			<td style="padding:8px;border:1px solid #e2e8f0;vertical-align:top">%s</td>
			<td style="padding:8px;border:1px solid #e2e8f0;vertical-align:top">%s</td>
			<td style="padding:8px;border:1px solid #e2e8f0;vertical-align:top;white-space:nowrap">%s</td>
		</tr>`,
			escape(ti.Team), escape(ti.HowAffected), escape(ti.RequiredChange), escape(due))
	}
	b.WriteString(`</tbody></table>`)

	if len(p.Tasks) > 0 {
		b.WriteString(`<h2 style="margin:24px 0 10px;font-size:15px;color:#334155">Tracked tasks</h2><ol style="margin:0;padding-left:18px;font-size:13px;line-height:1.5">`)
		for _, t := range p.Tasks {
			line := t.Title + " — " + t.Description
			if t.Owner != "" {
				line += " (" + t.Owner + ")"
			}
			if t.Deadline != nil {
				line += " · Due " + t.Deadline.Format("02 Jan 2006")
			}
			fmt.Fprintf(&b, `<li style="margin-bottom:8px">%s</li>`, escape(line))
		}
		b.WriteString(`</ol>`)
	}

	fmt.Fprintf(&b, `<p style="margin-top:24px"><a href="%s" style="background:#0f172a;color:#fff;padding:10px 16px;text-decoration:none;border-radius:6px;display:inline-block">Open source document</a></p>`, escape(reg.URL))
	b.WriteString(`<p style="color:#94a3b8;font-size:12px;margin-top:20px">Sent automatically by Compliance Copilot.</p>`)
	b.WriteString(`</div></body></html>`)
	return b.String()
}

func labelKind(isNew bool) string {
	if isNew {
		return "NEW"
	}
	return "UPDATED"
}

func escape(s string) string {
	r := strings.NewReplacer("&", "&amp;", "<", "&lt;", ">", "&gt;", "\"", "&quot;")
	return r.Replace(s)
}

// NoopNotifier is used when SMTP is not configured.
type NoopNotifier struct{}

func (NoopNotifier) NotifyRegulationAlert(ctx context.Context, payload RegulationAlertPayload) error {
	return nil
}
