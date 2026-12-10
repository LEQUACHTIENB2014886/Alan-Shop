package handlers

import (
	"errors"
	"net/http"
	"strconv"
	"strings"

	"alan-shop/backend/internal/database"
	"alan-shop/backend/internal/models"
	"github.com/gin-gonic/gin"
)

type CategoryHandler struct {
	store database.Store
}

func NewCategoryHandler(store database.Store) *CategoryHandler {
	return &CategoryHandler{store: store}
}

func (h *CategoryHandler) List(c *gin.Context) {
	onlyActive := c.Query("include_inactive") != "true"
	list, err := h.store.ListCategories(c.Request.Context(), onlyActive)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to load categories"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"categories": list, "total": len(list)})
}

func (h *CategoryHandler) Create(c *gin.Context) {
	var cat models.Category
	if err := c.ShouldBindJSON(&cat); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid category payload"})
		return
	}
	cat.NameVI = strings.TrimSpace(cat.NameVI)
	cat.NameEN = strings.TrimSpace(cat.NameEN)
	cat.NameZH = strings.TrimSpace(cat.NameZH)
	cat.Slug = strings.TrimSpace(cat.Slug)

	if cat.NameVI == "" && cat.NameEN == "" && cat.NameZH == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Vui lòng nhập tên phân loại"})
		return
	}
	if cat.NameVI == "" {
		cat.NameVI = cat.NameEN
		if cat.NameVI == "" {
			cat.NameVI = cat.NameZH
		}
	}
	if cat.NameEN == "" {
		cat.NameEN = cat.NameVI
	}
	if cat.NameZH == "" {
		cat.NameZH = cat.NameVI
	}
	if cat.Slug == "" {
		cat.Slug = cat.NameVI
	}
	if cat.Emoji == "" {
		cat.Emoji = "🏷️"
	}

	if err := h.store.CreateCategory(c.Request.Context(), &cat); err != nil {
		if errors.Is(err, database.ErrAlreadyExists) {
			c.JSON(http.StatusConflict, gin.H{"error": "Phân loại này đã tồn tại"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create category"})
		return
	}
	c.JSON(http.StatusCreated, gin.H{"category": cat})
}

func (h *CategoryHandler) Update(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid category ID"})
		return
	}
	var cat models.Category
	if err := c.ShouldBindJSON(&cat); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid category payload"})
		return
	}
	cat.ID = id
	if cat.Emoji == "" {
		cat.Emoji = "🏷️"
	}
	if err := h.store.UpdateCategory(c.Request.Context(), &cat); err != nil {
		if errors.Is(err, database.ErrNotFound) {
			c.JSON(http.StatusNotFound, gin.H{"error": "Category not found"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to update category"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"category": cat})
}

func (h *CategoryHandler) Delete(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid category ID"})
		return
	}
	if err := h.store.DeleteCategory(c.Request.Context(), id); err != nil {
		if errors.Is(err, database.ErrNotFound) {
			c.JSON(http.StatusNotFound, gin.H{"error": "Category not found"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to delete category"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "Category deleted"})
}
