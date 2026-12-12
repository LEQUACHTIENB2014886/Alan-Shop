package config

import (
	"os"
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

	return &Config{
		Port:           port,
		DatabaseURL:    dbURL,
		JWTSecret:      jwtSecret,
		AllowedOrigins: origins,
		Env:            env,
		GoogleClientID: strings.TrimSpace(os.Getenv("GOOGLE_CLIENT_ID")),
		AdminEmails:    adminEmails,
		ResendAPIKey:   strings.TrimSpace(os.Getenv("RESEND_API_KEY")),
		SMTPHost:       smtpHost,
		SMTPPort:       smtpPort,
		SMTPUser:       smtpUser,
		SMTPPass:       strings.TrimSpace(os.Getenv("SMTP_PASS")),
		SMTPFrom:       smtpFrom,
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
