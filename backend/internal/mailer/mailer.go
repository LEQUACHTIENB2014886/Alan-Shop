package mailer

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/smtp"
	"time"

	"alan-shop/backend/internal/config"
)

var ErrNotConfigured = errors.New("email service not configured")

type Mailer struct {
	cfg *config.Config
}

func New(cfg *config.Config) *Mailer {
	return &Mailer{cfg: cfg}
}

func (m *Mailer) IsConfigured() bool {
	return m.cfg.ResendAPIKey != "" || (m.cfg.SMTPUser != "" && m.cfg.SMTPPass != "")
}

func (m *Mailer) SendOTP(toEmail, code string) error {
	subject := fmt.Sprintf("[Alan Shop] Mã xác nhận đăng nhập: %s", code)
	htmlBody := fmt.Sprintf(`
<!DOCTYPE html>
<html>
<body style="font-family:-apple-system,BlinkMacSystemFont,'Segoe UI',Roboto,sans-serif;background:#faf7f0;padding:24px;margin:0;">
  <div style="max-width:460px;margin:0 auto;background:#ffffff;border-radius:20px;padding:32px;border:1px solid #e6dfcd;">
    <div style="text-align:center;margin-bottom:20px;">
      <div style="font-size:28px;">🇻🇳</div>
      <h2 style="margin:8px 0 4px;color:#2a2418;">Alan Shop — 艾倫專業越南代購</h2>
      <p style="margin:0;color:#7a705e;font-size:13px;">Email Verification Code / Mã xác nhận đăng nhập / 登入驗證碼</p>
    </div>
    <div style="background:#fef3f0;border:1px solid #fbc9ba;border-radius:14px;padding:20px;text-align:center;margin:20px 0;">
      <div style="font-size:34px;font-weight:800;letter-spacing:8px;color:#b8321f;font-family:monospace;">%s</div>
    </div>
    <p style="font-size:13px;color:#57534e;line-height:1.6;">
      Mã xác nhận có hiệu lực trong <strong>5 phút</strong>. Không chia sẻ mã này cho bất kỳ ai.<br/>
      This code expires in <strong>5 minutes</strong>. Do not share it with anyone.<br/>
      此驗證碼將於 <strong>5 分鐘</strong>內失效，請勿透露給他人。
    </p>
  </div>
</body>
</html>`, code)

	// Priority 1: Resend API (HTTPS, ideal for Vercel Serverless)
	if m.cfg.ResendAPIKey != "" {
		return m.sendViaResend(toEmail, subject, htmlBody)
	}

	// Priority 2: Gmail / Custom SMTP (STARTTLS on port 587)
	if m.cfg.SMTPUser != "" && m.cfg.SMTPPass != "" {
		return m.sendViaSMTP(toEmail, subject, htmlBody)
	}

	return ErrNotConfigured
}

func (m *Mailer) sendViaResend(toEmail, subject, htmlBody string) error {
	from := m.cfg.SMTPFrom
	if from == "" {
		from = "Alan Shop <onboarding@resend.dev>"
	}
	payload := map[string]any{
		"from":    from,
		"to":      []string{toEmail},
		"subject": subject,
		"html":    htmlBody,
	}
	body, _ := json.Marshal(payload)
	req, err := http.NewRequest(http.MethodPost, "https://api.resend.com/emails", bytes.NewReader(body))
	if err != nil {
		return err
	}
	req.Header.Set("Authorization", "Bearer "+m.cfg.ResendAPIKey)
	req.Header.Set("Content-Type", "application/json")

	client := &http.Client{Timeout: 10 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 300 {
		return fmt.Errorf("resend API returned status %d", resp.StatusCode)
	}
	return nil
}

func (m *Mailer) sendViaSMTP(toEmail, subject, htmlBody string) error {
	from := m.cfg.SMTPFrom
	if from == "" {
		from = m.cfg.SMTPUser
	}
	msg := fmt.Sprintf(
		"From: Alan Shop <%s>\r\nTo: %s\r\nSubject: %s\r\nMIME-Version: 1.0\r\nContent-Type: text/html; charset=\"UTF-8\"\r\n\r\n%s",
		from, toEmail, subject, htmlBody,
	)
	auth := smtp.PlainAuth("", m.cfg.SMTPUser, m.cfg.SMTPPass, m.cfg.SMTPHost)
	addr := fmt.Sprintf("%s:%s", m.cfg.SMTPHost, m.cfg.SMTPPort)
	return smtp.SendMail(addr, auth, from, []string{toEmail}, []byte(msg))
}
