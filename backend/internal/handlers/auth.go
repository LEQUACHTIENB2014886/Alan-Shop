package handlers

import (
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"math/big"
	"net/http"
	"net/url"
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

const (
	refreshCookieName = "alan_refresh"
	sessionDuration   = 30 * 24 * time.Hour // 30-day persistent login session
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

func sha256Hex(v string) string {
	sum := sha256.Sum256([]byte(v))
	return hex.EncodeToString(sum[:])
}

func hashOTP(email, code string) string {
	return sha256Hex(strings.ToLower(strings.TrimSpace(email)) + ":" + strings.TrimSpace(code))
}

func generate6DigitCode() (string, error) {
	n, err := rand.Int(rand.Reader, big.NewInt(1000000))
	if err != nil {
		return "", err
	}
	return fmt.Sprintf("%06d", n.Int64()), nil
}

func generateRefreshToken() (string, error) {
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return hex.EncodeToString(b), nil
}

// issueSession creates a 30-day persistent session in Neon DB, sets an HttpOnly cookie,
// and returns the JWT access token + raw refresh token.
func (h *AuthHandler) decorateUser(u *models.User) *models.User {
	if u != nil {
		u.IsSuperAdmin = h.cfg.IsSuperAdminEmail(u.Email)
	}
	return u
}

func (h *AuthHandler) issueSession(c *gin.Context, user *models.User) (accessToken string, refreshToken string, err error) {
	h.decorateUser(user)
	accessToken, err = middleware.GenerateToken(h.cfg.JWTSecret, user.ID, user.Email, user.Role)
	if err != nil {
		return "", "", err
	}

	refreshToken, err = generateRefreshToken()
	if err != nil {
		return "", "", err
	}

	sess := &models.UserSession{
		UserID:           user.ID,
		RefreshTokenHash: sha256Hex(refreshToken),
		UserAgent:        c.GetHeader("User-Agent"),
		IPAddress:        c.ClientIP(),
		ExpiresAt:        time.Now().Add(sessionDuration),
	}
	if err := h.store.CreateSession(c.Request.Context(), sess); err != nil {
		return "", "", err
	}

	secure := h.cfg.Env == "production" || c.Request.TLS != nil || c.GetHeader("X-Forwarded-Proto") == "https"
	c.SetSameSite(http.SameSiteLaxMode)
	c.SetCookie(refreshCookieName, refreshToken, int(sessionDuration.Seconds()), "/", "", secure, true)

	return accessToken, refreshToken, nil
}

func (h *AuthHandler) PublicConfig(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"otp_email_enabled": h.mailer.IsConfigured(),
		"google_client_id":  h.cfg.GoogleClientID,
	})
}

type googleLoginReq struct {
	Credential string `json:"credential" binding:"required"`
}

type googleTokenInfo struct {
	Aud           string `json:"aud"`
	Email         string `json:"email"`
	EmailVerified string `json:"email_verified"`
	Name          string `json:"name"`
	Picture       string `json:"picture"`
	Sub           string `json:"sub"`
}

// GoogleLogin verifies a Google Identity Services ID token, auto-creates/loads the user in Neon,
// enforces Super Admin role for configured admin Gmail, and issues a 30-day persistent session.
func (h *AuthHandler) GoogleLogin(c *gin.Context) {
	if h.cfg.GoogleClientID == "" {
		c.JSON(http.StatusServiceUnavailable, gin.H{
			"error": "Đăng nhập Google chưa được kích hoạt (cần thêm GOOGLE_CLIENT_ID trên Vercel)",
		})
		return
	}

	var req googleLoginReq
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Missing Google credential"})
		return
	}

	client := &http.Client{Timeout: 8 * time.Second}
	verifyURL := fmt.Sprintf("https://oauth2.googleapis.com/tokeninfo?id_token=%s", url.QueryEscape(req.Credential))
	resp, err := client.Get(verifyURL)
	if err != nil || resp.StatusCode != http.StatusOK {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Xác thực tài khoản Google thất bại"})
		return
	}
	defer resp.Body.Close()

	var info googleTokenInfo
	if err := json.NewDecoder(resp.Body).Decode(&info); err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid Google token response"})
		return
	}

	if info.Aud != h.cfg.GoogleClientID || info.EmailVerified != "true" || info.Email == "" {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Token Google không hợp lệ hoặc email chưa được xác minh"})
		return
	}

	email := strings.ToLower(strings.TrimSpace(info.Email))
	user, err := h.store.GetUserByEmail(c.Request.Context(), email)
	if err != nil {
		if !errors.Is(err, database.ErrNotFound) {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Database error"})
			return
		}
		randBytes := make([]byte, 24)
		_, _ = rand.Read(randBytes)
		pwHash, _ := bcrypt.GenerateFromPassword([]byte(hex.EncodeToString(randBytes)), bcrypt.DefaultCost)

		role := models.RoleCustomer
		if h.cfg.IsSuperAdminEmail(email) {
			role = models.RoleAdmin
		}
		fullName := strings.TrimSpace(info.Name)
		if fullName == "" {
			fullName = strings.Split(email, "@")[0]
		}

		user = &models.User{
			Email:         email,
			PasswordHash:  string(pwHash),
			FullName:      fullName,
			AvatarURL:     info.Picture,
			Role:          role,
			EmailVerified: true,
			IsActive:      true,
		}
		if err := h.store.CreateUser(c.Request.Context(), user); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create Gmail user"})
			return
		}
	} else {
		if info.Picture != "" && user.AvatarURL != info.Picture {
			_ = h.store.UpdateUserAvatar(c.Request.Context(), user.ID, info.Picture)
			user.AvatarURL = info.Picture
		}
		if !user.EmailVerified {
			_ = h.store.MarkUserEmailVerified(c.Request.Context(), user.ID)
			user.EmailVerified = true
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

	token, refreshToken, err := h.issueSession(c, user)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create login session"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"token":         token,
		"refresh_token": refreshToken,
		"user":          user,
	})
}

type registerReq struct {
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required,min=6"`
	FullName string `json:"full_name" binding:"required"`
	Phone    string `json:"phone"`
	Address  string `json:"address"`
}

func (h *AuthHandler) Register(c *gin.Context) {
	var req registerReq
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Vui lòng nhập Họ tên, Email hợp lệ và Mật khẩu (tối thiểu 6 ký tự)"})
		return
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to process password"})
		return
	}

	email := strings.ToLower(strings.TrimSpace(req.Email))
	role := models.RoleCustomer
	if h.cfg.IsSuperAdminEmail(email) {
		role = models.RoleAdmin
	}

	user := &models.User{
		Email:         email,
		PasswordHash:  string(hash),
		FullName:      strings.TrimSpace(req.FullName),
		Phone:         strings.TrimSpace(req.Phone),
		Address:       strings.TrimSpace(req.Address),
		Role:          role,
		EmailVerified: false,
		IsActive:      true,
	}

	if err := h.store.CreateUser(c.Request.Context(), user); err != nil {
		if errors.Is(err, database.ErrAlreadyExists) {
			c.JSON(http.StatusConflict, gin.H{"error": "Email này đã được đăng ký. Vui lòng đăng nhập."})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create account"})
		return
	}

	token, refreshToken, err := h.issueSession(c, user)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create login session"})
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"token":         token,
		"refresh_token": refreshToken,
		"user":          user,
	})
}

type loginReq struct {
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required"`
}

func (h *AuthHandler) Login(c *gin.Context) {
	var req loginReq
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Vui lòng nhập Email và Mật khẩu"})
		return
	}

	user, err := h.store.GetUserByEmail(c.Request.Context(), req.Email)
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Email hoặc mật khẩu không chính xác"})
		return
	}

	if !user.IsActive {
		c.JSON(http.StatusForbidden, gin.H{"error": "Tài khoản đã bị khóa. Vui lòng liên hệ quản trị viên."})
		return
	}

	if err := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(req.Password)); err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Email hoặc mật khẩu không chính xác"})
		return
	}

	if h.cfg.IsSuperAdminEmail(user.Email) && user.Role != models.RoleAdmin {
		if updated, err := h.store.UpdateUserAdmin(c.Request.Context(), user.ID, models.RoleAdmin, true); err == nil {
			user = updated
		}
	}

	token, refreshToken, err := h.issueSession(c, user)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create login session"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"token":         token,
		"refresh_token": refreshToken,
		"user":          user,
	})
}

type requestOTPReq struct {
	Email string `json:"email" binding:"required,email"`
}

// RequestOTP sends a 6-digit verification code to email (used for passwordless login or email verification).
func (h *AuthHandler) RequestOTP(c *gin.Context) {
	var req requestOTPReq
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Vui lòng nhập địa chỉ Email hợp lệ"})
		return
	}

	email := strings.ToLower(strings.TrimSpace(req.Email))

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

	origin := c.GetHeader("Origin")
	if origin == "" {
		scheme := "https"
		if c.Request.TLS == nil && c.GetHeader("X-Forwarded-Proto") != "https" {
			scheme = "http"
		}
		origin = fmt.Sprintf("%s://%s", scheme, c.Request.Host)
	}
	magicLink := fmt.Sprintf("%s/login?email=%s&code=%s", strings.TrimRight(origin, "/"), url.QueryEscape(email), code)

	if err := h.mailer.SendOTP(email, code, magicLink); err != nil {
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
				"error": "Gửi mã OTP qua Email chưa được kích hoạt. Vui lòng đăng nhập bằng Email & Mật khẩu.",
			})
			return
		}
		c.JSON(http.StatusBadGateway, gin.H{"error": "Không thể gửi email xác nhận. Vui lòng thử lại sau."})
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
			Email:         email,
			PasswordHash:  string(pwHash),
			FullName:      fullName,
			Role:          role,
			EmailVerified: true,
			IsActive:      true,
		}
		if err := h.store.CreateUser(c.Request.Context(), user); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create account"})
			return
		}
	} else if !user.EmailVerified {
		_ = h.store.MarkUserEmailVerified(c.Request.Context(), user.ID)
		user.EmailVerified = true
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

	token, refreshToken, err := h.issueSession(c, user)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create login session"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"token":         token,
		"refresh_token": refreshToken,
		"user":          user,
	})
}

type refreshReq struct {
	RefreshToken string `json:"refresh_token"`
}

// Refresh validates a 30-day persistent session (from HttpOnly cookie or body) and issues a fresh JWT.
func (h *AuthHandler) Refresh(c *gin.Context) {
	rawToken, _ := c.Cookie(refreshCookieName)
	if rawToken == "" {
		var req refreshReq
		if err := c.ShouldBindJSON(&req); err == nil {
			rawToken = strings.TrimSpace(req.RefreshToken)
		}
	}
	if rawToken == "" {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "No active session"})
		return
	}

	sess, err := h.store.GetSessionByTokenHash(c.Request.Context(), sha256Hex(rawToken))
	if err != nil || sess.Revoked || time.Now().After(sess.ExpiresAt) {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Session expired or revoked"})
		return
	}

	user, err := h.store.GetUserByID(c.Request.Context(), sess.UserID)
	if err != nil || !user.IsActive {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Account unavailable"})
		return
	}

	_ = h.store.TouchSession(c.Request.Context(), sess.ID)

	accessToken, err := middleware.GenerateToken(h.cfg.JWTSecret, user.ID, user.Email, user.Role)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to refresh token"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"token": accessToken,
		"user":  h.decorateUser(user),
	})
}

func (h *AuthHandler) Logout(c *gin.Context) {
	rawToken, _ := c.Cookie(refreshCookieName)
	if rawToken == "" {
		var req refreshReq
		if err := c.ShouldBindJSON(&req); err == nil {
			rawToken = strings.TrimSpace(req.RefreshToken)
		}
	}
	if rawToken != "" {
		_ = h.store.RevokeSession(c.Request.Context(), sha256Hex(rawToken))
	}
	secure := h.cfg.Env == "production" || c.Request.TLS != nil || c.GetHeader("X-Forwarded-Proto") == "https"
	c.SetSameSite(http.SameSiteLaxMode)
	c.SetCookie(refreshCookieName, "", -1, "/", "", secure, true)
	c.JSON(http.StatusOK, gin.H{"message": "Logged out"})
}

func (h *AuthHandler) Me(c *gin.Context) {
	userID := c.GetInt("user_id")
	user, err := h.store.GetUserByID(c.Request.Context(), userID)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "User not found"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"user": h.decorateUser(user)})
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

type changePasswordReq struct {
	CurrentPassword string `json:"current_password" binding:"required"`
	NewPassword     string `json:"new_password" binding:"required,min=6"`
}

func (h *AuthHandler) ChangePassword(c *gin.Context) {
	userID := c.GetInt("user_id")
	var req changePasswordReq
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Current password and new password (min 6 chars) are required"})
		return
	}

	user, err := h.store.GetUserByID(c.Request.Context(), userID)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "User not found"})
		return
	}

	if err := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(req.CurrentPassword)); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Mật khẩu hiện tại không đúng"})
		return
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(req.NewPassword), bcrypt.DefaultCost)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to hash password"})
		return
	}

	if err := h.store.UpdateUserPassword(c.Request.Context(), userID, string(hash)); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to update password"})
		return
	}

	// Revoke all old sessions and issue a fresh session for the current device
	_ = h.store.RevokeAllUserSessions(c.Request.Context(), userID)
	token, refreshToken, _ := h.issueSession(c, user)

	c.JSON(http.StatusOK, gin.H{
		"message":       "Password updated successfully",
		"token":         token,
		"refresh_token": refreshToken,
	})
}

type forgotPasswordReq struct {
	Email string `json:"email" binding:"required,email"`
}

// ForgotPassword generates a 6-digit password reset code + 1-click reset link and emails it.
func (h *AuthHandler) ForgotPassword(c *gin.Context) {
	var req forgotPasswordReq
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Vui lòng nhập địa chỉ Email hợp lệ"})
		return
	}

	email := strings.ToLower(strings.TrimSpace(req.Email))
	user, err := h.store.GetUserByEmail(c.Request.Context(), email)
	if err != nil {
		// Prevent email enumeration: return generic success message
		c.JSON(http.StatusOK, gin.H{
			"message": "Nếu email tồn tại trong hệ thống, mã khôi phục mật khẩu đã được gửi.",
		})
		return
	}
	if !user.IsActive {
		c.JSON(http.StatusForbidden, gin.H{"error": "Tài khoản đã bị khóa"})
		return
	}

	code, err := generate6DigitCode()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to generate reset code"})
		return
	}

	otp := &models.EmailOTP{
		Email:     email,
		CodeHash:  hashOTP(email, code),
		ExpiresAt: time.Now().Add(10 * time.Minute),
	}
	if err := h.store.CreateEmailOTP(c.Request.Context(), otp); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to save reset code"})
		return
	}

	origin := c.GetHeader("Origin")
	if origin == "" {
		scheme := "https"
		if c.Request.TLS == nil && c.GetHeader("X-Forwarded-Proto") != "https" {
			scheme = "http"
		}
		origin = fmt.Sprintf("%s://%s", scheme, c.Request.Host)
	}
	resetLink := fmt.Sprintf("%s/reset-password?email=%s&code=%s", strings.TrimRight(origin, "/"), url.QueryEscape(email), code)

	if err := h.mailer.SendPasswordReset(email, code, resetLink); err != nil {
		if errors.Is(err, mailer.ErrNotConfigured) {
			if h.cfg.Env != "production" {
				c.JSON(http.StatusOK, gin.H{
					"message":  "Mã khôi phục đã được tạo (dev)",
					"dev_code": code,
				})
				return
			}
			c.JSON(http.StatusServiceUnavailable, gin.H{
				"error": "Hệ thống gửi email chưa được cấu hình. Vui lòng liên hệ quản trị viên hoặc đăng nhập bằng Google.",
			})
			return
		}
		c.JSON(http.StatusBadGateway, gin.H{"error": "Không thể gửi email khôi phục. Vui lòng thử lại sau."})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Mã khôi phục 6 số và liên kết đặt lại mật khẩu đã được gửi tới email của bạn.",
	})
}

type resetPasswordReq struct {
	Email       string `json:"email" binding:"required,email"`
	Code        string `json:"code" binding:"required,len=6"`
	NewPassword string `json:"new_password" binding:"required,min=6"`
}

// ResetPassword verifies the 6-digit email code, sets the new password, revokes all old sessions, and logs the user in.
func (h *AuthHandler) ResetPassword(c *gin.Context) {
	var req resetPasswordReq
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Vui lòng nhập Email, mã 6 số và mật khẩu mới (tối thiểu 6 ký tự)"})
		return
	}

	email := strings.ToLower(strings.TrimSpace(req.Email))
	code := strings.TrimSpace(req.Code)

	otp, err := h.store.GetLatestEmailOTP(c.Request.Context(), email)
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Mã khôi phục không tồn tại hoặc đã được sử dụng"})
		return
	}
	if time.Now().After(otp.ExpiresAt) {
		_ = h.store.MarkOTPUsed(c.Request.Context(), otp.ID)
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Mã khôi phục đã hết hạn. Vui lòng yêu cầu mã mới."})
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
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Mã khôi phục không chính xác"})
		return
	}

	user, err := h.store.GetUserByEmail(c.Request.Context(), email)
	if err != nil || !user.IsActive {
		c.JSON(http.StatusNotFound, gin.H{"error": "Tài khoản không tồn tại hoặc đã bị khóa"})
		return
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(req.NewPassword), bcrypt.DefaultCost)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to hash password"})
		return
	}

	if err := h.store.UpdateUserPassword(c.Request.Context(), user.ID, string(hash)); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to update password"})
		return
	}
	_ = h.store.MarkOTPUsed(c.Request.Context(), otp.ID)
	_ = h.store.MarkUserEmailVerified(c.Request.Context(), user.ID)
	user.EmailVerified = true

	// Revoke all old sessions across all devices for security
	_ = h.store.RevokeAllUserSessions(c.Request.Context(), user.ID)

	token, refreshToken, err := h.issueSession(c, user)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create session"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message":       "Đặt lại mật khẩu thành công",
		"token":         token,
		"refresh_token": refreshToken,
		"user":          h.decorateUser(user),
	})
}
