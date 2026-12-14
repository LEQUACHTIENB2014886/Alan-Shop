package router

import (
	"net/http"
	"time"

	"alan-shop/backend/internal/config"
	"alan-shop/backend/internal/database"
	"alan-shop/backend/internal/handlers"
	"alan-shop/backend/internal/middleware"
	"alan-shop/backend/internal/models"
	"github.com/gin-gonic/gin"
)

func New(cfg *config.Config, store database.Store) *gin.Engine {
	if cfg.Env == "production" {
		gin.SetMode(gin.ReleaseMode)
	}

	r := gin.New()
	r.Use(gin.Recovery())
	r.Use(middleware.SecurityHeaders())
	r.Use(middleware.CORS(cfg.AllowedOrigins))

	authH := handlers.NewAuthHandler(store, cfg)
	catH := handlers.NewCategoryHandler(store)
	prodH := handlers.NewProductHandler(store)
	orderH := handlers.NewOrderHandler(store)
	vnpayH := handlers.NewVNPayHandler(store, cfg)
	adminH := handlers.NewAdminHandler(store, cfg)
	imgH := handlers.NewImageHandler(store)

	authLimiter := middleware.RateLimit(25, time.Minute)
	authRequired := middleware.AuthRequired(cfg.JWTSecret, store)
	optionalAuth := middleware.OptionalAuth(cfg.JWTSecret, store)

	api := r.Group("/api")
	{
		api.GET("/health", func(c *gin.Context) {
			c.JSON(http.StatusOK, gin.H{
				"status":   "ok",
				"service":  "alan-shop-go-api",
				"database": store.BackendName(),
			})
		})

		// Auth (Email/Password + Auto-Register + Optional Email OTP + 30-Day Persistent Sessions)
		auth := api.Group("/auth")
		{
			auth.GET("/config", authH.PublicConfig)
			auth.POST("/register", authLimiter, authH.Register)
			auth.POST("/login", authLimiter, authH.Login)
			auth.POST("/google", authLimiter, authH.GoogleLogin)
			auth.POST("/otp/request", authLimiter, authH.RequestOTP)
			auth.POST("/otp/verify", authLimiter, authH.VerifyOTP)
			auth.POST("/forgot-password", authLimiter, authH.ForgotPassword)
			auth.POST("/reset-password", authLimiter, authH.ResetPassword)
			auth.POST("/refresh", authH.Refresh)
			auth.POST("/logout", authH.Logout)
			auth.GET("/me", authRequired, authH.Me)
			auth.PUT("/profile", authRequired, authH.UpdateProfile)
			auth.PUT("/password", authRequired, authH.ChangePassword)
		}

		// Public Images (served from Neon PostgreSQL)
		api.GET("/images/:id", imgH.Serve)

		// Public Categories, Products & Vouchers
		api.GET("/categories", catH.List)
		api.GET("/products", prodH.List)
		api.GET("/products/:id", prodH.Get)
		api.GET("/vouchers", orderH.ListVouchers)
		api.GET("/vouchers/validate", orderH.ValidateVoucher)

		// Orders & Payments (Guest or Authenticated)
		api.POST("/orders", optionalAuth, orderH.Create)
		api.GET("/orders/track/:code", orderH.GetByCode)
		api.GET("/orders/mine", authRequired, orderH.MyOrders)

		api.GET("/payments/config", vnpayH.Config)
		api.POST("/payments/vnpay/create", vnpayH.CreatePaymentURL)
		api.GET("/payments/vnpay/return", vnpayH.VerifyReturn)
		api.GET("/payments/vnpay/ipn", vnpayH.IPN)

		// Admin & Staff RBAC Routes
		admin := api.Group("/admin")
		admin.Use(authRequired)
		admin.Use(middleware.RequireRoles(models.RoleAdmin, models.RoleStaff))
		{
			admin.GET("/dashboard", adminH.Dashboard)

			// Categories CRUD (Staff + Admin)
			admin.POST("/categories", catH.Create)
			admin.PUT("/categories/:id", catH.Update)
			admin.DELETE("/categories/:id", middleware.RequireRoles(models.RoleAdmin), catH.Delete)

			// Product CRUD & Image Upload to Neon (Staff + Admin)
			admin.POST("/images", imgH.Upload)
			admin.POST("/products", prodH.Create)
			admin.PUT("/products/:id", prodH.Update)
			admin.DELETE("/products/:id", middleware.RequireRoles(models.RoleAdmin), prodH.Delete)

			// Order Management (Staff + Admin)
			admin.GET("/orders", orderH.ListAll)
			admin.PATCH("/orders/:id/status", orderH.UpdateStatus)
			admin.DELETE("/orders/:id", middleware.RequireRoles(models.RoleAdmin), orderH.Delete)

			// User & Role Management (Admin ONLY; granting/modifying Admin is Super Admin ONLY)
			admin.GET("/users", middleware.RequireRoles(models.RoleAdmin), adminH.ListUsers)
			admin.POST("/users", middleware.RequireRoles(models.RoleAdmin), adminH.CreateOrGrantUser)
			admin.PATCH("/users/:id", middleware.RequireRoles(models.RoleAdmin), adminH.UpdateUser)
		}
	}

	return r
}
