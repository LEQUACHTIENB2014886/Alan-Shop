package handlers

import (
	"errors"
	"net/http"
	"strconv"

	"alan-shop/backend/internal/config"
	"alan-shop/backend/internal/database"
	"alan-shop/backend/internal/models"
	"github.com/gin-gonic/gin"
)

type AdminHandler struct {
	store database.Store
	cfg   *config.Config
}

func NewAdminHandler(store database.Store, cfg *config.Config) *AdminHandler {
	return &AdminHandler{store: store, cfg: cfg}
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
	c.JSON(http.StatusOK, gin.H{"users": users, "total": len(users)})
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

	// Protect Super Admin email from being demoted or locked
	if h.cfg.IsSuperAdminEmail(target.Email) && (req.Role != models.RoleAdmin || !req.IsActive) {
		c.JSON(http.StatusForbidden, gin.H{"error": "Không thể hạ quyền hoặc khóa tài khoản Super Admin"})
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

	c.JSON(http.StatusOK, gin.H{"user": user})
}
