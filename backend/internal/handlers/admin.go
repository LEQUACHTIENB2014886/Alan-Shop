package handlers

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
	"net/http"
	"strconv"
	"strings"

	"alan-shop/backend/internal/config"
	"alan-shop/backend/internal/database"
	"alan-shop/backend/internal/models"
	"github.com/gin-gonic/gin"
	"golang.org/x/crypto/bcrypt"
)

type AdminHandler struct {
	store database.Store
	cfg   *config.Config
}

func NewAdminHandler(store database.Store, cfg *config.Config) *AdminHandler {
	return &AdminHandler{store: store, cfg: cfg}
}

func (h *AdminHandler) isCallerSuperAdmin(c *gin.Context) bool {
	email, _ := c.Get("user_email")
	emailStr, _ := email.(string)
	return h.cfg.IsSuperAdminEmail(emailStr)
}

func (h *AdminHandler) Dashboard(c *gin.Context) {
	stats, err := h.store.GetDashboardStats(c.Request.Context())
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to load dashboard stats"})
		return
	}
	c.JSON(http.StatusOK, stats)
}

func (h *AdminHandler) ListUsers(c *gin.Context) {
	users, err := h.store.ListUsers(c.Request.Context())
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to load users"})
		return
	}
	for i := range users {
		users[i].IsSuperAdmin = h.cfg.IsSuperAdminEmail(users[i].Email)
	}
	c.JSON(http.StatusOK, gin.H{"users": users, "total": len(users)})
}

type createAdminUserReq struct {
	Email    string `json:"email" binding:"required,email"`
	FullName string `json:"full_name"`
	Role     string `json:"role" binding:"required"`
	Password string `json:"password"`
}

// CreateOrGrantUser allows Super Admin (lequachtien123@gmail.com) to add a new Admin/Staff
// or immediately promote an existing email to Admin/Staff.
func (h *AdminHandler) CreateOrGrantUser(c *gin.Context) {
	var req createAdminUserReq
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Vui lòng nhập Email hợp lệ và vai trò"})
		return
	}

	if req.Role != models.RoleAdmin && req.Role != models.RoleStaff && req.Role != models.RoleCustomer {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Vai trò phải là admin, staff hoặc customer"})
		return
	}

	// Only Super Admin can grant the Admin role
	if req.Role == models.RoleAdmin && !h.isCallerSuperAdmin(c) {
		c.JSON(http.StatusForbidden, gin.H{"error": "Chỉ Super Admin (chủ hệ thống) mới có quyền cấp quyền Admin"})
		return
	}

	email := strings.ToLower(strings.TrimSpace(req.Email))

	// If account already exists -> promote/update role immediately
	if existing, err := h.store.GetUserByEmail(c.Request.Context(), email); err == nil {
		if h.cfg.IsSuperAdminEmail(existing.Email) && req.Role != models.RoleAdmin {
			c.JSON(http.StatusForbidden, gin.H{"error": "Không thể thay đổi quyền của Super Admin"})
			return
		}
		updated, err := h.store.UpdateUserAdmin(c.Request.Context(), existing.ID, req.Role, true)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Không thể cập nhật quyền tài khoản"})
			return
		}
		updated.IsSuperAdmin = h.cfg.IsSuperAdminEmail(updated.Email)
		c.JSON(http.StatusOK, gin.H{"user": updated, "created": false})
		return
	}

	// Otherwise create a new account in Neon DB with the granted role
	rawPw := strings.TrimSpace(req.Password)
	if rawPw == "" {
		b := make([]byte, 24)
		_, _ = rand.Read(b)
		rawPw = hex.EncodeToString(b)
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(rawPw), bcrypt.DefaultCost)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to hash password"})
		return
	}

	fullName := strings.TrimSpace(req.FullName)
	if fullName == "" {
		fullName = strings.Split(email, "@")[0]
	}

	user := &models.User{
		Email:         email,
		PasswordHash:  string(hash),
		FullName:      fullName,
		Role:          req.Role,
		EmailVerified: true,
		IsActive:      true,
	}
	if err := h.store.CreateUser(c.Request.Context(), user); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Không thể tạo tài khoản mới"})
		return
	}
	user.IsSuperAdmin = h.cfg.IsSuperAdminEmail(user.Email)
	c.JSON(http.StatusCreated, gin.H{"user": user, "created": true})
}

type updateUserAdminReq struct {
	Role     string `json:"role" binding:"required"`
	IsActive bool   `json:"is_active"`
}

func (h *AdminHandler) UpdateUser(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid user ID"})
		return
	}

	var req updateUserAdminReq
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Role is required"})
		return
	}

	if req.Role != models.RoleCustomer && req.Role != models.RoleStaff && req.Role != models.RoleAdmin {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Role must be customer, staff, or admin"})
		return
	}

	target, err := h.store.GetUserByID(c.Request.Context(), id)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "User not found"})
		return
	}

	// Nobody can demote or lock Super Admin (lequachtien123@gmail.com)
	if h.cfg.IsSuperAdminEmail(target.Email) && (req.Role != models.RoleAdmin || !req.IsActive) {
		c.JSON(http.StatusForbidden, gin.H{"error": "Không thể hạ quyền hoặc khóa tài khoản Super Admin"})
		return
	}

	// Only Super Admin can grant Admin role or modify another Admin
	callerSuper := h.isCallerSuperAdmin(c)
	if !callerSuper && (req.Role == models.RoleAdmin || target.Role == models.RoleAdmin) {
		c.JSON(http.StatusForbidden, gin.H{"error": "Chỉ Super Admin (chủ hệ thống) mới có quyền quản lý tài khoản Admin"})
		return
	}

	currentUserID := c.GetInt("user_id")
	if currentUserID == id && (req.Role != models.RoleAdmin || !req.IsActive) {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Không thể tự hạ quyền hoặc khóa tài khoản của chính mình"})
		return
	}

	user, err := h.store.UpdateUserAdmin(c.Request.Context(), id, req.Role, req.IsActive)
	if err != nil {
		if errors.Is(err, database.ErrNotFound) {
			c.JSON(http.StatusNotFound, gin.H{"error": "User not found"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to update user"})
		return
	}

	user.IsSuperAdmin = h.cfg.IsSuperAdminEmail(user.Email)
	c.JSON(http.StatusOK, gin.H{"user": user})
}
