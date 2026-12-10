package handlers

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"time"

	"alan-shop/backend/internal/config"
	"alan-shop/backend/internal/database"
	"alan-shop/backend/internal/middleware"
	"alan-shop/backend/internal/models"
	"github.com/gin-gonic/gin"
	"golang.org/x/crypto/bcrypt"
)

type AuthHandler struct {
	store database.Store
	cfg   *config.Config
}

func NewAuthHandler(store database.Store, cfg *config.Config) *AuthHandler {
	return &AuthHandler{store: store, cfg: cfg}
}

func (h *AuthHandler) PublicConfig(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"google_client_id": h.cfg.GoogleClientID,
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
		c.JSON(http.StatusBadRequest, gin.H{"error": "Vui lòng nhập Email hợp lệ, Họ tên và Mật khẩu (tối thiểu 6 ký tự)"})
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
		Email:        email,
		PasswordHash: string(hash),
		FullName:     strings.TrimSpace(req.FullName),
		Phone:        strings.TrimSpace(req.Phone),
		Address:      strings.TrimSpace(req.Address),
		Role:         role,
		IsActive:     true,
	}

	if err := h.store.CreateUser(c.Request.Context(), user); err != nil {
		if errors.Is(err, database.ErrAlreadyExists) {
			c.JSON(http.StatusConflict, gin.H{"error": "Email này đã được đăng ký"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create account"})
		return
	}

	token, err := middleware.GenerateToken(h.cfg.JWTSecret, user.ID, user.Email, user.Role)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to generate token"})
		return
	}

	c.JSON(http.StatusCreated, gin.H{"token": token, "user": user})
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

	// Ensure super admin email always retains admin privileges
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

// GoogleLogin verifies a Google Identity Services ID token with Google's tokeninfo endpoint,
// creates or fetches the user, enforces Super Admin role for configured admin Gmail, and issues a JWT.
func (h *AuthHandler) GoogleLogin(c *gin.Context) {
	if h.cfg.GoogleClientID == "" {
		c.JSON(http.StatusServiceUnavailable, gin.H{
			"error": "Google Sign-In chưa được cấu hình GOOGLE_CLIENT_ID trên server",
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
		// Auto-register new Gmail user with random unguessable password hash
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
			Email:        email,
			PasswordHash: string(pwHash),
			FullName:     fullName,
			AvatarURL:    info.Picture,
			Role:         role,
			IsActive:     true,
		}
		if err := h.store.CreateUser(c.Request.Context(), user); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create Gmail user"})
			return
		}
	} else if info.Picture != "" && user.AvatarURL != info.Picture {
		_ = h.store.UpdateUserAvatar(c.Request.Context(), user.ID, info.Picture)
		user.AvatarURL = info.Picture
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

	c.JSON(http.StatusOK, gin.H{"message": "Password updated successfully"})
}
