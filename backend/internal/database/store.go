package database

import (
	"context"
	_ "embed"
	"encoding/json"
	"errors"
	"log"

	"alan-shop/backend/internal/models"
	"golang.org/x/crypto/bcrypt"
)

//go:embed seed_products.json
var seedProductsJSON []byte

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

	// Users
	CreateUser(ctx context.Context, u *models.User) error
	GetUserByEmail(ctx context.Context, email string) (*models.User, error)
	GetUserByID(ctx context.Context, id int) (*models.User, error)
	UpdateUserProfile(ctx context.Context, id int, fullName, phone, address string) (*models.User, error)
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

func DefaultSeedUsers() []models.User {
	mkHash := func(pw string) string {
		h, _ := bcrypt.GenerateFromPassword([]byte(pw), bcrypt.DefaultCost)
		return string(h)
	}
	return []models.User{
		{
			Email:        "admin@alanshop.com",
			PasswordHash: mkHash("Admin@123"),
			FullName:     "Alan Admin",
			Phone:        "0912-345-678",
			Address:      "台北市信義區松仁路100號",
			Role:         models.RoleAdmin,
			IsActive:     true,
		},
		{
			Email:        "staff@alanshop.com",
			PasswordHash: mkHash("Staff@123"),
			FullName:     "Aileen Staff",
			Phone:        "0922-333-444",
			Address:      "新北市板橋區縣民大道二段",
			Role:         models.RoleStaff,
			IsActive:     true,
		},
		{
			Email:        "customer@alanshop.com",
			PasswordHash: mkHash("Customer@123"),
			FullName:     "王小明",
			Phone:        "0988-777-666",
			Address:      "台中市西屯區臺灣大道三段",
			Role:         models.RoleCustomer,
			IsActive:     true,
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
