package handlers

import (
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/hex"
	"errors"
	"fmt"
	"math/big"
	"net/http"
	"strings"
	"time"

	"alan-shop/backend/internal/config"
	"alan-shop/backend/internal/database"
	"alan-shop/backend/internal/mailer"
	"alan-shop/backend/internal/middleware"
	"alan-shop/backend/internal/models"
	"github.com/gin-gonic/gin"
	"golang.org/x/crypto/bcrypt"
)

type AuthHandler struct {
	store  database.Store
	cfg    *config.Config
	mailer *mailer.Mailer
}

func NewAuthHandler(store database.Store, cfg *config.Config) *AuthHandler {
	return &AuthHandler{
		store:  store,
		cfg:    cfg,
		mailer: mailer.New(cfg),
	}
}

func hashOTP(email, code string) string {
	sum := sha256.Sum256([]byte(strings.ToLower(strings.TrimSpace(email)) + ":" + strings.TrimSpace(code)))
	return hex.EncodeToString(sum[:])
}

func generate6DigitCode() (string, error) {
	n, err := rand.Int(rand.Reader, big.NewInt(1000000))
	if err != nil {
		return "", err
	}
	return fmt.Sprintf("%06d", n.Int64()), nil
}

type requestOTPReq struct {
	Email string `json:"email" binding:"required,email"`
}

// RequestOTP generates a 6-digit verification code, stores its SHA-256 hash in Neon DB, and emails it.
func (h *AuthHandler) RequestOTP(c *gin.Context) {
	var req requestOTPReq
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Vui lòng nhập địa chỉ Email hợp lệ"})
		return
	}

	email := strings.ToLower(strings.TrimSpace(req.Email))

	// If existing user is disabled, block login early
	if existing, err := h.store.GetUserByEmail(c.Request.Context(), email); err == nil && !existing.IsActive {
		c.JSON(http.StatusForbidden, gin.H{"error": "Tài khoản đã bị khóa. Vui lòng liên hệ quản trị viên."})
		return
	}

	code, err := generate6DigitCode()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to generate verification code"})
		return
	}

	otp := &models.EmailOTP{
		Email:     email,
		CodeHash:  hashOTP(email, code),
		ExpiresAt: time.Now().Add(5 * time.Minute),
	}
	if err := h.store.CreateEmailOTP(c.Request.Context(), otp); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to save verification code"})
		return
	}

	if err := h.mailer.SendOTP(email, code); err != nil {
		if errors.Is(err, mailer.ErrNotConfigured) {
			if h.cfg.Env != "production" {
				c.JSON(http.StatusOK, gin.H{
					"message":          "Mã xác nhận đã được tạo (chế độ dev)",
					"expires_in_secs":  300,
					"dev_code":         code,
					"delivery_channel": "dev-preview",
				})
				return
			}
			c.JSON(http.StatusServiceUnavailable, gin.H{
				"error": "Hệ thống gửi email chưa được cấu hình (cần thêm SMTP_USER + SMTP_PASS hoặc RESEND_API_KEY trên Vercel)",
			})
			return
		}
		c.JSON(http.StatusBadGateway, gin.H{"error": "Không thể gửi email xác nhận. Vui lòng kiểm tra cấu hình SMTP/Resend."})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message":          "Mã xác nhận 6 số đã được gửi tới email của bạn",
		"expires_in_secs":  300,
		"delivery_channel": "email",
	})
}

type verifyOTPReq struct {
	Email    string `json:"email" binding:"required,email"`
	Code     string `json:"code" binding:"required,len=6"`
	FullName string `json:"full_name"`
}

// VerifyOTP verifies the 6-digit email code, auto-creates the user in Neon if new,
// enforces Super Admin role for configured admin email, and returns a signed JWT.
func (h *AuthHandler) VerifyOTP(c *gin.Context) {
	var req verifyOTPReq
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Vui lòng nhập Email và mã xác nhận gồm 6 chữ số"})
		return
	}

	email := strings.ToLower(strings.TrimSpace(req.Email))
	code := strings.TrimSpace(req.Code)

	otp, err := h.store.GetLatestEmailOTP(c.Request.Context(), email)
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Mã xác nhận không tồn tại hoặc đã được sử dụng"})
		return
	}

	if time.Now().After(otp.ExpiresAt) {
		_ = h.store.MarkOTPUsed(c.Request.Context(), otp.ID)
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Mã xác nhận đã hết hạn. Vui lòng yêu cầu mã mới."})
		return
	}

	if otp.Attempts >= 5 {
		_ = h.store.MarkOTPUsed(c.Request.Context(), otp.ID)
		c.JSON(http.StatusTooManyRequests, gin.H{"error": "Bạn đã nhập sai quá 5 lần. Vui lòng yêu cầu mã mới."})
		return
	}

	expectedHash := hashOTP(email, code)
	if subtle.ConstantTimeCompare([]byte(otp.CodeHash), []byte(expectedHash)) != 1 {
		_ = h.store.IncrementOTPAttempts(c.Request.Context(), otp.ID)
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Mã xác nhận không chính xác"})
		return
	}

	_ = h.store.MarkOTPUsed(c.Request.Context(), otp.ID)

	user, err := h.store.GetUserByEmail(c.Request.Context(), email)
	if err != nil {
		if !errors.Is(err, database.ErrNotFound) {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Database error"})
			return
		}
		// Auto-register new verified email user
		randBytes := make([]byte, 24)
		_, _ = rand.Read(randBytes)
		pwHash, _ := bcrypt.GenerateFromPassword([]byte(hex.EncodeToString(randBytes)), bcrypt.DefaultCost)

		role := models.RoleCustomer
		if h.cfg.IsSuperAdminEmail(email) {
			role = models.RoleAdmin
		}
		fullName := strings.TrimSpace(req.FullName)
		if fullName == "" {
			fullName = strings.Split(email, "@")[0]
		}

		user = &models.User{
			Email:        email,
			PasswordHash: string(pwHash),
			FullName:     fullName,
			Role:         role,
			IsActive:     true,
		}
		if err := h.store.CreateUser(c.Request.Context(), user); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create account"})
			return
		}
	}

	if !user.IsActive {
		c.JSON(http.StatusForbidden, gin.H{"error": "Tài khoản đã bị khóa"})
		return
	}

	if h.cfg.IsSuperAdminEmail(user.Email) && user.Role != models.RoleAdmin {
		if updated, err := h.store.UpdateUserAdmin(c.Request.Context(), user.ID, models.RoleAdmin, true); err == nil {
			user = updated
		}
	}

	token, err := middleware.GenerateToken(h.cfg.JWTSecret, user.ID, user.Email, user.Role)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to generate token"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"token": token, "user": user})
}

func (h *AuthHandler) Me(c *gin.Context) {
	userID := c.GetInt("user_id")
	user, err := h.store.GetUserByID(c.Request.Context(), userID)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "User not found"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"user": user})
}

type updateProfileReq struct {
	FullName string `json:"full_name" binding:"required"`
	Phone    string `json:"phone"`
	Address  string `json:"address"`
}

func (h *AuthHandler) UpdateProfile(c *gin.Context) {
	userID := c.GetInt("user_id")
	var req updateProfileReq
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Full name is required"})
		return
	}

	user, err := h.store.UpdateUserProfile(c.Request.Context(), userID, strings.TrimSpace(req.FullName), strings.TrimSpace(req.Phone), strings.TrimSpace(req.Address))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to update profile"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"user": user})
}
