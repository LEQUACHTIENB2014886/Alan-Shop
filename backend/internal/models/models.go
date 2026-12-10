package models

import "time"

const (
	RoleCustomer = "customer"
	RoleStaff    = "staff"
	RoleAdmin    = "admin"
)

type User struct {
	ID            int       `json:"id"`
	Email         string    `json:"email"`
	PasswordHash  string    `json:"-"`
	FullName      string    `json:"full_name"`
	Phone         string    `json:"phone"`
	Address       string    `json:"address"`
	AvatarURL     string    `json:"avatar_url"`
	Role          string    `json:"role"`
	IsSuperAdmin  bool      `json:"is_super_admin"`
	EmailVerified bool      `json:"email_verified"`
	IsActive      bool      `json:"is_active"`
	CreatedAt     time.Time `json:"created_at"`
	UpdatedAt     time.Time `json:"updated_at"`
}

type UserSession struct {
	ID               int       `json:"id"`
	UserID           int       `json:"user_id"`
	RefreshTokenHash string    `json:"-"`
	UserAgent        string    `json:"user_agent"`
	IPAddress        string    `json:"ip_address"`
	ExpiresAt        time.Time `json:"expires_at"`
	Revoked          bool      `json:"revoked"`
	CreatedAt        time.Time `json:"created_at"`
	LastUsedAt       time.Time `json:"last_used_at"`
}

type Image struct {
	ID         int       `json:"id"`
	Filename   string    `json:"filename"`
	MimeType   string    `json:"mime_type"`
	Data       []byte    `json:"-"`
	SizeBytes  int       `json:"size_bytes"`
	UploadedBy *int      `json:"uploaded_by"`
	CreatedAt  time.Time `json:"created_at"`
}

type EmailOTP struct {
	ID        int       `json:"id"`
	Email     string    `json:"email"`
	CodeHash  string    `json:"-"`
	ExpiresAt time.Time `json:"expires_at"`
	Used      bool      `json:"used"`
	Attempts  int       `json:"attempts"`
	CreatedAt time.Time `json:"created_at"`
}

type Category struct {
	ID           int       `json:"id"`
	Slug         string    `json:"slug"`
	NameVI       string    `json:"name_vi"`
	NameEN       string    `json:"name_en"`
	NameZH       string    `json:"name_zh"`
	Emoji        string    `json:"emoji"`
	SortOrder    int       `json:"sort_order"`
	IsActive     bool      `json:"is_active"`
	ProductCount int       `json:"product_count"`
	CreatedAt    time.Time `json:"created_at"`
}

type Product struct {
	ID          int       `json:"id"`
	Category    string    `json:"category"`
	Emoji       string    `json:"emoji"`
	Name        string    `json:"name"`
	Spec        string    `json:"spec"`
	Description string    `json:"description"`
	Price       int       `json:"price"`
	Stock       int       `json:"stock"`
	ImageURL    string    `json:"image_url"`
	IsActive    bool      `json:"is_active"`
	IsFeatured  bool      `json:"is_featured"`
	SoldCount   int       `json:"sold_count"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

type Voucher struct {
	ID            int       `json:"id"`
	Code          string    `json:"code"`
	Description   string    `json:"description"`
	DiscountType  string    `json:"discount_type"` // percent | fixed | freeship
	DiscountValue int       `json:"discount_value"`
	MinOrder      int       `json:"min_order"`
	IsActive      bool      `json:"is_active"`
	CreatedAt     time.Time `json:"created_at"`
}

type Order struct {
	ID              int         `json:"id"`
	OrderCode       string      `json:"order_code"`
	UserID          *int        `json:"user_id"`
	CustomerName    string      `json:"customer_name"`
	CustomerPhone   string      `json:"customer_phone"`
	CustomerContact string      `json:"customer_contact"`
	ShippingAddress string      `json:"shipping_address"`
	DeliveryMethod  string      `json:"delivery_method"` // home_delivery | store_pickup | meetup
	PaymentMethod   string      `json:"payment_method"`  // bank_transfer | cod | ewallet
	PaymentStatus   string      `json:"payment_status"`  // unpaid | paid | refunded
	Status          string      `json:"status"`          // pending | confirmed | shipping | completed | cancelled
	Subtotal        int         `json:"subtotal"`
	ShippingFee     int         `json:"shipping_fee"`
	Discount        int         `json:"discount"`
	Total           int         `json:"total"`
	VoucherCode     string      `json:"voucher_code"`
	Memo            string      `json:"memo"`
	Items           []OrderItem `json:"items"`
	CreatedAt       time.Time   `json:"created_at"`
	UpdatedAt       time.Time   `json:"updated_at"`
}

type OrderItem struct {
	ID           int    `json:"id"`
	OrderID      int    `json:"order_id"`
	ProductID    *int   `json:"product_id"`
	ProductName  string `json:"product_name"`
	ProductImage string `json:"product_image"`
	UnitPrice    int    `json:"unit_price"`
	Quantity     int    `json:"quantity"`
	Subtotal     int    `json:"subtotal"`
}

type DashboardStats struct {
	TotalRevenue    int            `json:"total_revenue"`
	TotalOrders     int            `json:"total_orders"`
	PendingOrders   int            `json:"pending_orders"`
	TotalProducts   int            `json:"total_products"`
	TotalUsers      int            `json:"total_users"`
	OrdersByStatus  map[string]int `json:"orders_by_status"`
	RecentOrders    []Order        `json:"recent_orders"`
	TopProducts     []Product      `json:"top_products"`
	DatabaseBackend string         `json:"database_backend"`
}
