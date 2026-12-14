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

func (m *Mailer) SendOTP(toEmail, code, magicLink string) error {
	subject := fmt.Sprintf("[Alan Shop] Xác nhận Email đăng nhập: %s", code)
	buttonHTML := ""
	if magicLink != "" {
		buttonHTML = fmt.Sprintf(`
    <div style="text-align:center;margin:22px 0;">
      <a href="%s" style="display:inline-block;background:#b8321f;color:#ffffff;text-decoration:none;font-weight:700;font-size:15px;padding:14px 28px;border-radius:12px;">
        ✅ Xác nhận Email &amp; Đăng nhập ngay
      </a>
    </div>`, magicLink)
	}

	htmlBody := fmt.Sprintf(`
<!DOCTYPE html>
<html>
<body style="font-family:-apple-system,BlinkMacSystemFont,'Segoe UI',Roboto,sans-serif;background:#faf7f0;padding:24px;margin:0;">
  <div style="max-width:480px;margin:0 auto;background:#ffffff;border-radius:20px;padding:32px;border:1px solid #e6dfcd;">
    <div style="text-align:center;margin-bottom:18px;">
      <div style="font-size:30px;">🇻🇳</div>
      <h2 style="margin:8px 0 4px;color:#2a2418;">Alan Shop — 艾倫專業越南代購</h2>
      <p style="margin:0;color:#7a705e;font-size:13px;">Xác nhận Email đăng nhập / Email Sign-In / 信箱登入驗證</p>
    </div>
    %s
    <p style="text-align:center;font-size:12px;color:#7a705e;margin:12px 0 6px;">Hoặc nhập mã 6 số / Or enter 6-digit code:</p>
    <div style="background:#fef3f0;border:1px solid #fbc9ba;border-radius:14px;padding:16px;text-align:center;margin:8px 0 20px;">
      <div style="font-size:32px;font-weight:800;letter-spacing:8px;color:#b8321f;font-family:monospace;">%s</div>
    </div>
    <p style="font-size:12px;color:#57534e;line-height:1.6;">
      Liên kết và mã xác nhận có hiệu lực trong <strong>5 phút</strong>. Không chia sẻ email này cho bất kỳ ai.<br/>
      Valid for <strong>5 minutes</strong>. Do not share this email with anyone.
    </p>
  </div>
</body>
</html>`, buttonHTML, code)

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

func (m *Mailer) SendPasswordReset(toEmail, code, resetLink string) error {
	subject := fmt.Sprintf("[Alan Shop] Khôi phục mật khẩu: %s", code)
	buttonHTML := ""
	if resetLink != "" {
		buttonHTML = fmt.Sprintf(`
    <div style="text-align:center;margin:22px 0;">
      <a href="%s" style="display:inline-block;background:#b8321f;color:#ffffff;text-decoration:none;font-weight:700;font-size:15px;padding:14px 28px;border-radius:12px;">
        🔐 Đặt lại mật khẩu ngay
      </a>
    </div>`, resetLink)
	}

	htmlBody := fmt.Sprintf(`
<!DOCTYPE html>
<html>
<body style="font-family:-apple-system,BlinkMacSystemFont,'Segoe UI',Roboto,sans-serif;background:#faf7f0;padding:24px;margin:0;">
  <div style="max-width:480px;margin:0 auto;background:#ffffff;border-radius:20px;padding:32px;border:1px solid #e6dfcd;">
    <div style="text-align:center;margin-bottom:18px;">
      <div style="font-size:30px;">🇻🇳</div>
      <h2 style="margin:8px 0 4px;color:#2a2418;">Alan Shop — 艾倫專業越南代購</h2>
      <p style="margin:0;color:#7a705e;font-size:13px;">Khôi phục mật khẩu / Password Reset / 重設密碼</p>
    </div>
    %s
    <p style="text-align:center;font-size:12px;color:#7a705e;margin:12px 0 6px;">Hoặc nhập mã xác nhận 6 số / Verification code:</p>
    <div style="background:#fef3f0;border:1px solid #fbc9ba;border-radius:14px;padding:16px;text-align:center;margin:8px 0 20px;">
      <div style="font-size:32px;font-weight:800;letter-spacing:8px;color:#b8321f;font-family:monospace;">%s</div>
    </div>
    <p style="font-size:12px;color:#57534e;line-height:1.6;">
      Mã khôi phục có hiệu lực trong <strong>10 phút</strong>. Nếu bạn không yêu cầu đặt lại mật khẩu, hãy bỏ qua email này.<br/>
      Valid for <strong>10 minutes</strong>. If you didn't request this, you can safely ignore this email.
    </p>
  </div>
</body>
</html>`, buttonHTML, code)

	if m.cfg.ResendAPIKey != "" {
		return m.sendViaResend(toEmail, subject, htmlBody)
	}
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
