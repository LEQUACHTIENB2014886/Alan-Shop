package handlers

import (
	"errors"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"strings"

	"alan-shop/backend/internal/database"
	"alan-shop/backend/internal/models"
	"github.com/gin-gonic/gin"
)

const maxImageSize = 4 << 20 // 4 MB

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
	c.Data(http.StatusOK, img.MimeType, img.Data)
}

// Upload stores an uploaded image (multipart/form-data field "file") directly in Neon PostgreSQL.
func (h *ImageHandler) Upload(c *gin.Context) {
	fileHeader, err := c.FormFile("file")
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Vui lòng chọn file ảnh (field: file)"})
		return
	}
	if fileHeader.Size > maxImageSize {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Ảnh quá lớn (tối đa 4MB)"})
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
		c.JSON(http.StatusBadRequest, gin.H{"error": "Ảnh quá lớn (tối đa 4MB)"})
		return
	}

	mimeType := http.DetectContentType(data)
	if !strings.HasPrefix(mimeType, "image/") {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Chỉ chấp nhận định dạng ảnh (JPG, PNG, WEBP, GIF)"})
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
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Lỗi lưu ảnh vào Neon Database"})
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"id":         img.ID,
		"url":        fmt.Sprintf("/api/images/%d", img.ID),
		"mime_type":  img.MimeType,
		"size_bytes": img.SizeBytes,
	})
}
