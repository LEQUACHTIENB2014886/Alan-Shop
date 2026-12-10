package handlers

import (
	"errors"
	"fmt"
	"math/rand"
	"net/http"
	"strconv"
	"strings"
	"time"

	"alan-shop/backend/internal/database"
	"alan-shop/backend/internal/models"
	"github.com/gin-gonic/gin"
)

type OrderHandler struct {
	store database.Store
}

func NewOrderHandler(store database.Store) *OrderHandler {
	return &OrderHandler{store: store}
}

type orderItemReq struct {
	ProductID int `json:"product_id" binding:"required"`
	Quantity  int `json:"quantity" binding:"required,min=1"`
}

type createOrderReq struct {
	CustomerName    string         `json:"customer_name" binding:"required"`
	CustomerPhone   string         `json:"customer_phone" binding:"required"`
	CustomerContact string         `json:"customer_contact"`
	ShippingAddress string         `json:"shipping_address" binding:"required"`
	DeliveryMethod  string         `json:"delivery_method"` // home_delivery | store_pickup | meetup
	PaymentMethod   string         `json:"payment_method"`  // bank_transfer | cod | ewallet
	VoucherCode     string         `json:"voucher_code"`
	Memo            string         `json:"memo"`
	Items           []orderItemReq `json:"items" binding:"required,min=1"`
}

func calcShippingFee(deliveryMethod string, subtotal int) int {
	if subtotal >= 1500 || deliveryMethod == "meetup" {
		return 0
	}
	if deliveryMethod == "store_pickup" {
		return 60
	}
	return 100
}

func (h *OrderHandler) ValidateVoucher(c *gin.Context) {
	code := c.Query("code")
	subtotal, _ := strconv.Atoi(c.Query("subtotal"))
	delivery := c.DefaultQuery("delivery_method", "home_delivery")

	if code == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Voucher code is required"})
		return
	}

	v, err := h.store.GetVoucherByCode(c.Request.Context(), code)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Invalid or expired voucher code"})
		return
	}

	if subtotal < v.MinOrder {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": fmt.Sprintf("Minimum order of NT$%d required for voucher %s", v.MinOrder, v.Code),
		})
		return
	}

	shipping := calcShippingFee(delivery, subtotal)
	discount := 0
	switch v.DiscountType {
	case "percent":
		discount = subtotal * v.DiscountValue / 100
	case "fixed":
		discount = v.DiscountValue
	case "freeship":
		discount = shipping
	}
	if discount > subtotal+shipping {
		discount = subtotal + shipping
	}

	c.JSON(http.StatusOK, gin.H{
		"voucher":  v,
		"discount": discount,
	})
}

func (h *OrderHandler) ListVouchers(c *gin.Context) {
	vouchers, err := h.store.ListVouchers(c.Request.Context())
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to load vouchers"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"vouchers": vouchers})
}

func (h *OrderHandler) Create(c *gin.Context) {
	var req createOrderReq
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Please fill in all required shipping and cart fields"})
		return
	}

	delivery := req.DeliveryMethod
	if delivery == "" {
		delivery = "home_delivery"
	}
	payment := req.PaymentMethod
	if payment == "" {
		payment = "bank_transfer"
	}

	var items []models.OrderItem
	subtotal := 0
	for _, it := range req.Items {
		prod, err := h.store.GetProductByID(c.Request.Context(), it.ProductID)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": fmt.Sprintf("Product #%d not found", it.ProductID)})
			return
		}
		if !prod.IsActive {
			c.JSON(http.StatusBadRequest, gin.H{"error": fmt.Sprintf("Sản phẩm %s hiện đã ngừng bán", prod.Name)})
			return
		}
		if prod.Price <= 0 {
			c.JSON(http.StatusBadRequest, gin.H{"error": fmt.Sprintf("Sản phẩm %s cần liên hệ báo giá trước khi đặt", prod.Name)})
			return
		}
		if prod.Stock < it.Quantity {
			c.JSON(http.StatusBadRequest, gin.H{"error": fmt.Sprintf("Sản phẩm %s chỉ còn %d sản phẩm trong kho", prod.Name, prod.Stock)})
			return
		}
		pid := prod.ID
		lineSub := prod.Price * it.Quantity
		subtotal += lineSub
		items = append(items, models.OrderItem{
			ProductID:    &pid,
			ProductName:  prod.Name,
			ProductImage: prod.ImageURL,
			UnitPrice:    prod.Price,
			Quantity:     it.Quantity,
			Subtotal:     lineSub,
		})
	}

	shippingFee := calcShippingFee(delivery, subtotal)
	discount := 0
	appliedVoucher := ""
	if strings.TrimSpace(req.VoucherCode) != "" {
		if v, err := h.store.GetVoucherByCode(c.Request.Context(), req.VoucherCode); err == nil && subtotal >= v.MinOrder {
			appliedVoucher = v.Code
			switch v.DiscountType {
			case "percent":
				discount = subtotal * v.DiscountValue / 100
			case "fixed":
				discount = v.DiscountValue
			case "freeship":
				discount = shippingFee
			}
		}
	}

	total := subtotal + shippingFee - discount
	if total < 0 {
		total = 0
	}

	var userID *int
	if uid, exists := c.Get("user_id"); exists {
		idVal := uid.(int)
		userID = &idVal
	}

	now := time.Now()
	code := fmt.Sprintf("VN%s-%04d", now.Format("060102"), 1000+rand.Intn(9000))

	paymentStatus := "unpaid"
	if payment == "ewallet" {
		paymentStatus = "paid"
	}

	order := &models.Order{
		OrderCode:       code,
		UserID:          userID,
		CustomerName:    strings.TrimSpace(req.CustomerName),
		CustomerPhone:   strings.TrimSpace(req.CustomerPhone),
		CustomerContact: strings.TrimSpace(req.CustomerContact),
		ShippingAddress: strings.TrimSpace(req.ShippingAddress),
		DeliveryMethod:  delivery,
		PaymentMethod:   payment,
		PaymentStatus:   paymentStatus,
		Status:          "pending",
		Subtotal:        subtotal,
		ShippingFee:     shippingFee,
		Discount:        discount,
		Total:           total,
		VoucherCode:     appliedVoucher,
		Memo:            strings.TrimSpace(req.Memo),
		Items:           items,
	}

	if err := h.store.CreateOrder(c.Request.Context(), order); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create order"})
		return
	}

	c.JSON(http.StatusCreated, gin.H{"order": order})
}

func (h *OrderHandler) MyOrders(c *gin.Context) {
	uid := c.GetInt("user_id")
	orders, err := h.store.ListOrders(c.Request.Context(), database.OrderFilter{UserID: &uid})
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to load orders"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"orders": orders})
}

func (h *OrderHandler) GetByCode(c *gin.Context) {
	code := c.Param("code")
	order, err := h.store.GetOrderByCode(c.Request.Context(), code)
	if err != nil {
		if errors.Is(err, database.ErrNotFound) {
			c.JSON(http.StatusNotFound, gin.H{"error": "Order not found"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to load order"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"order": order})
}

func (h *OrderHandler) ListAll(c *gin.Context) {
	orders, err := h.store.ListOrders(c.Request.Context(), database.OrderFilter{
		Status:        c.Query("status"),
		PaymentStatus: c.Query("payment_status"),
		Search:        c.Query("search"),
	})
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to load orders"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"orders": orders, "total": len(orders)})
}

type updateOrderStatusReq struct {
	Status        string `json:"status"`
	PaymentStatus string `json:"payment_status"`
}

func (h *OrderHandler) UpdateStatus(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid order ID"})
		return
	}
	var req updateOrderStatusReq
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid status update payload"})
		return
	}
	order, err := h.store.UpdateOrderStatus(c.Request.Context(), id, req.Status, req.PaymentStatus)
	if err != nil {
		if errors.Is(err, database.ErrNotFound) {
			c.JSON(http.StatusNotFound, gin.H{"error": "Order not found"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to update order"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"order": order})
}

func (h *OrderHandler) Delete(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid order ID"})
		return
	}
	if err := h.store.DeleteOrder(c.Request.Context(), id); err != nil {
		if errors.Is(err, database.ErrNotFound) {
			c.JSON(http.StatusNotFound, gin.H{"error": "Order not found"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to delete order"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "Order deleted"})
}
