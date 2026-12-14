package config

import (
	"os"
	"strconv"
	"strings"

	"github.com/joho/godotenv"
)

type Config struct {
	Port           string
	DatabaseURL    string
	JWTSecret      string
	AllowedOrigins string
	Env            string
	GoogleClientID string
	AdminEmails    []string

	// Email delivery (Gmail SMTP or Resend API)
	ResendAPIKey string
	SMTPHost     string
	SMTPPort     string
	SMTPUser     string
	SMTPPass     string
	SMTPFrom     string

	// VNPay Payment Gateway (2.1.0)
	VNPayTmnCode    string
	VNPayHashSecret string
	VNPayPaymentURL string
	VNPayReturnURL  string
	VNDPerTWD       int
}

func Load() *Config {
	_ = godotenv.Load()
	_ = godotenv.Load("backend/.env")

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	jwtSecret := os.Getenv("JWT_SECRET")
	if jwtSecret == "" {
		jwtSecret = "alan-shop-dev-jwt-secret-change-in-production-2026"
	}

	origins := os.Getenv("ALLOWED_ORIGINS")
	if origins == "" {
		origins = "*"
	}

	env := os.Getenv("APP_ENV")
	if env == "" {
		env = "development"
	}

	rawAdmins := os.Getenv("ADMIN_EMAILS")
	if rawAdmins == "" {
		rawAdmins = "lequachtien123@gmail.com,alan22212639@gmail.com"
	}
	var adminEmails []string
	for _, e := range strings.Split(rawAdmins, ",") {
		cleaned := strings.ToLower(strings.TrimSpace(e))
		if cleaned != "" {
			adminEmails = append(adminEmails, cleaned)
		}
	}

	dbURL := strings.TrimSpace(os.Getenv("DATABASE_URL"))
	if dbURL == "" {
		dbURL = strings.TrimSpace(os.Getenv("POSTGRES_URL"))
	}
	if dbURL == "" {
		dbURL = strings.TrimSpace(os.Getenv("NEON_DATABASE_URL"))
	}

	smtpHost := strings.TrimSpace(os.Getenv("SMTP_HOST"))
	if smtpHost == "" {
		smtpHost = "smtp.gmail.com"
	}
	smtpPort := strings.TrimSpace(os.Getenv("SMTP_PORT"))
	if smtpPort == "" {
		smtpPort = "587"
	}
	smtpUser := strings.TrimSpace(os.Getenv("SMTP_USER"))
	smtpFrom := strings.TrimSpace(os.Getenv("SMTP_FROM"))
	if smtpFrom == "" {
		smtpFrom = smtpUser
	}

	vnpayURL := strings.TrimSpace(os.Getenv("VNPAY_PAYMENT_URL"))
	if vnpayURL == "" {
		vnpayURL = "https://sandbox.vnpayment.vn/paymentv2/vpcpay.html"
	}
	vndPerTWD := 800
	if rawRate := strings.TrimSpace(os.Getenv("VND_PER_TWD")); rawRate != "" {
		if n, err := strconv.Atoi(rawRate); err == nil && n > 0 {
			vndPerTWD = n
		}
	}

	return &Config{
		Port:            port,
		DatabaseURL:     dbURL,
		JWTSecret:       jwtSecret,
		AllowedOrigins:  origins,
		Env:             env,
		GoogleClientID:  strings.TrimSpace(os.Getenv("GOOGLE_CLIENT_ID")),
		AdminEmails:     adminEmails,
		ResendAPIKey:    strings.TrimSpace(os.Getenv("RESEND_API_KEY")),
		SMTPHost:        smtpHost,
		SMTPPort:        smtpPort,
		SMTPUser:        smtpUser,
		SMTPPass:        strings.TrimSpace(os.Getenv("SMTP_PASS")),
		SMTPFrom:        smtpFrom,
		VNPayTmnCode:    strings.TrimSpace(os.Getenv("VNPAY_TMN_CODE")),
		VNPayHashSecret: strings.TrimSpace(os.Getenv("VNPAY_HASH_SECRET")),
		VNPayPaymentURL: vnpayURL,
		VNPayReturnURL:  strings.TrimSpace(os.Getenv("VNPAY_RETURN_URL")),
		VNDPerTWD:       vndPerTWD,
	}
}

func (c *Config) IsSuperAdminEmail(email string) bool {
	target := strings.ToLower(strings.TrimSpace(email))
	for _, e := range c.AdminEmails {
		if e == target {
			return true
		}
	}
	return false
}
