package handlers

import (
	"errors"
	"fmt"
	"io"
	"net/http"
	"strconv"

	"alan-shop/backend/internal/database"
	"alan-shop/backend/internal/models"
	"github.com/gin-gonic/gin"
)

// Keep stored images lightweight for Neon PostgreSQL (client compresses to ~50-150KB WebP/JPEG at 800x800px).
const maxImageSize = 800 << 10 // 800 KB

var allowedImageMimes = map[string]bool{
	"image/jpeg": true,
	"image/png":  true,
	"image/webp": true,
	"image/gif":  true,
}

type ImageHandler struct {
	store database.Store
}

func NewImageHandler(store database.Store) *ImageHandler {
	return &ImageHandler{store: store}
}

// Serve streams an image stored in Neon PostgreSQL with long-term immutable HTTP caching.
func (h *ImageHandler) Serve(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.AbortWithStatus(http.StatusBadRequest)
		return
	}
	img, err := h.store.GetImageByID(c.Request.Context(), id)
	if err != nil {
		if errors.Is(err, database.ErrNotFound) {
			c.AbortWithStatus(http.StatusNotFound)
			return
		}
		c.AbortWithStatus(http.StatusInternalServerError)
		return
	}
	c.Header("Cache-Control", "public, max-age=31536000, immutable")
	c.Header("X-Content-Type-Options", "nosniff")
	c.Data(http.StatusOK, img.MimeType, img.Data)
}

// Upload validates and stores an optimized image (max 800KB, JPG/PNG/WEBP/GIF only) in Neon PostgreSQL.
func (h *ImageHandler) Upload(c *gin.Context) {
	fileHeader, err := c.FormFile("file")
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Vui lòng chọn file ảnh"})
		return
	}
	if fileHeader.Size > maxImageSize {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Ảnh sau khi nén vẫn vượt quá 800KB. Vui lòng chọn ảnh nhẹ hơn."})
		return
	}

	f, err := fileHeader.Open()
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Không đọc được file ảnh"})
		return
	}
	defer f.Close()

	data, err := io.ReadAll(io.LimitReader(f, maxImageSize+1))
	if err != nil || len(data) == 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "File ảnh trống hoặc lỗi"})
		return
	}
	if len(data) > maxImageSize {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Ảnh vượt quá giới hạn 800KB"})
		return
	}

	mimeType := http.DetectContentType(data)
	if !allowedImageMimes[mimeType] {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Chỉ chấp nhận định dạng ảnh JPG, PNG, WEBP hoặc GIF"})
		return
	}

	var uploaderID *int
	if uid := c.GetInt("user_id"); uid > 0 {
		uploaderID = &uid
	}

	img := &models.Image{
		Filename:   fileHeader.Filename,
		MimeType:   mimeType,
		Data:       data,
		SizeBytes:  len(data),
		UploadedBy: uploaderID,
	}
	if err := h.store.CreateImage(c.Request.Context(), img); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Lỗi lưu ảnh vào hệ thống"})
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"id":         img.ID,
		"url":        fmt.Sprintf("/api/images/%d", img.ID),
		"mime_type":  img.MimeType,
		"size_bytes": img.SizeBytes,
	})
}
