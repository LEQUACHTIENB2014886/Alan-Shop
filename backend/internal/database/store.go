package database

import (
	"context"
	"embed"
	"encoding/json"
	"errors"
	"log"
	"path"

	"alan-shop/backend/internal/models"
	"golang.org/x/crypto/bcrypt"
)

//go:embed seed_products.json
var seedProductsJSON []byte

//go:embed seed_images/*
var seedImagesFS embed.FS

var (
	ErrNotFound      = errors.New("resource not found")
	ErrAlreadyExists = errors.New("resource already exists")
)

type ProductFilter struct {
	Category   string
	Search     string
	OnlyActive bool
	Featured   bool
}

type OrderFilter struct {
	Status        string
	PaymentStatus string
	Search        string
	UserID        *int
}

type Store interface {
	BackendName() string
	Close()

	// Images (stored directly in Neon PostgreSQL BYTEA)
	CreateImage(ctx context.Context, img *models.Image) error
	GetImageByID(ctx context.Context, id int) (*models.Image, error)

	// Email OTP Verification Codes (stored in Neon PostgreSQL)
	CreateEmailOTP(ctx context.Context, otp *models.EmailOTP) error
	GetLatestEmailOTP(ctx context.Context, email string) (*models.EmailOTP, error)
	IncrementOTPAttempts(ctx context.Context, id int) error
	MarkOTPUsed(ctx context.Context, id int) error

	// Persistent Sessions (stored in Neon PostgreSQL)
	CreateSession(ctx context.Context, sess *models.UserSession) error
	GetSessionByTokenHash(ctx context.Context, tokenHash string) (*models.UserSession, error)
	TouchSession(ctx context.Context, id int) error
	RevokeSession(ctx context.Context, tokenHash string) error
	RevokeAllUserSessions(ctx context.Context, userID int) error

	// Users
	CreateUser(ctx context.Context, u *models.User) error
	GetUserByEmail(ctx context.Context, email string) (*models.User, error)
	GetUserByID(ctx context.Context, id int) (*models.User, error)
	UpdateUserProfile(ctx context.Context, id int, fullName, phone, address string) (*models.User, error)
	UpdateUserAvatar(ctx context.Context, id int, avatarURL string) error
	MarkUserEmailVerified(ctx context.Context, id int) error
	UpdateUserPassword(ctx context.Context, id int, passwordHash string) error
	ListUsers(ctx context.Context) ([]models.User, error)
	UpdateUserAdmin(ctx context.Context, id int, role string, isActive bool) (*models.User, error)

	// Products
	ListProducts(ctx context.Context, f ProductFilter) ([]models.Product, error)
	GetProductByID(ctx context.Context, id int) (*models.Product, error)
	CreateProduct(ctx context.Context, p *models.Product) error
	UpdateProduct(ctx context.Context, p *models.Product) error
	DeleteProduct(ctx context.Context, id int) error

	// Vouchers
	GetVoucherByCode(ctx context.Context, code string) (*models.Voucher, error)
	ListVouchers(ctx context.Context) ([]models.Voucher, error)

	// Orders
	CreateOrder(ctx context.Context, o *models.Order) error
	GetOrderByID(ctx context.Context, id int) (*models.Order, error)
	GetOrderByCode(ctx context.Context, code string) (*models.Order, error)
	ListOrders(ctx context.Context, f OrderFilter) ([]models.Order, error)
	UpdateOrderStatus(ctx context.Context, id int, status, paymentStatus string) (*models.Order, error)
	DeleteOrder(ctx context.Context, id int) error

	// Dashboard
	GetDashboardStats(ctx context.Context) (*models.DashboardStats, error)
}

func LoadSeedProducts() []models.Product {
	var products []models.Product
	if err := json.Unmarshal(seedProductsJSON, &products); err != nil {
		log.Printf("warning: failed to parse seed_products.json: %v", err)
		return []models.Product{}
	}
	return products
}

// ReadSeedImage reads an embedded seed product image by its legacy path (e.g. /images/products/product-1.jpg).
func ReadSeedImage(legacyPath string) (filename string, mimeType string, data []byte, ok bool) {
	if legacyPath == "" {
		return "", "", nil, false
	}
	base := path.Base(legacyPath)
	b, err := seedImagesFS.ReadFile("seed_images/" + base)
	if err != nil || len(b) == 0 {
		return "", "", nil, false
	}
	mime := "image/jpeg"
	switch path.Ext(base) {
	case ".png":
		mime = "image/png"
	case ".webp":
		mime = "image/webp"
	case ".gif":
		mime = "image/gif"
	}
	return base, mime, b, true
}

func DefaultSeedUsers() []models.User {
	mkHash := func(pw string) string {
		h, _ := bcrypt.GenerateFromPassword([]byte(pw), bcrypt.DefaultCost)
		return string(h)
	}
	return []models.User{
		{
			Email:        "lequachtien123@gmail.com",
			PasswordHash: mkHash("Admin@123"),
			FullName:     "Lê Quách Tiến",
			Phone:        "",
			Address:      "",
			AvatarURL:     "",
			Role:          models.RoleAdmin,
			EmailVerified: true,
			IsActive:      true,
		},
	}
}

func DefaultSeedVouchers() []models.Voucher {
	return []models.Voucher{
		{
			Code:          "ALAN10",
			Description:   "全館滿 NT$500 享 9 折優惠 / Giảm 10% cho đơn từ NT$500",
			DiscountType:  "percent",
			DiscountValue: 10,
			MinOrder:      500,
			IsActive:      true,
		},
		{
			Code:          "FREESHIP",
			Description:   "免運費優惠券 / Miễn phí vận chuyển",
			DiscountType:  "freeship",
			DiscountValue: 0,
			MinOrder:      300,
			IsActive:      true,
		},
		{
			Code:          "WELCOME50",
			Description:   "新客現折 NT$50 / Giảm ngay NT$50",
			DiscountType:  "fixed",
			DiscountValue: 50,
			MinOrder:      200,
			IsActive:      true,
		},
	}
}

func NewStore(ctx context.Context, databaseURL string) (Store, error) {
	if databaseURL != "" {
		pg, err := NewPostgresStore(ctx, databaseURL)
		if err != nil {
			return nil, err
		}
		return pg, nil
	}
	log.Println("DATABASE_URL not set — running with in-memory demo store (set DATABASE_URL to connect Neon PostgreSQL)")
	return NewMemoryStore(), nil
}
