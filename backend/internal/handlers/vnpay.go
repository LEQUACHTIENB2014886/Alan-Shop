package handlers

import (
	"fmt"
	"net/http"
	"strconv"
	"strings"

	"alan-shop/backend/internal/config"
	"alan-shop/backend/internal/database"
	"alan-shop/backend/internal/vnpay"
	"github.com/gin-gonic/gin"
)

type VNPayHandler struct {
	store database.Store
	cfg   *config.Config
}

func NewVNPayHandler(store database.Store, cfg *config.Config) *VNPayHandler {
	return &VNPayHandler{store: store, cfg: cfg}
}

func (h *VNPayHandler) IsConfigured() bool {
	return h.cfg.VNPayTmnCode != "" && h.cfg.VNPayHashSecret != ""
}

func (h *VNPayHandler) Config(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"vnpay_enabled": h.IsConfigured(),
		"vnd_per_twd":   h.cfg.VNDPerTWD,
	})
}

type createVNPayReq struct {
	OrderCode string `json:"order_code" binding:"required"`
	Locale    string `json:"locale"`
}

func (h *VNPayHandler) CreatePaymentURL(c *gin.Context) {
	if !h.IsConfigured() {
		c.JSON(http.StatusServiceUnavailable, gin.H{
			"error": "Cổng thanh toán VNPay chưa được cấu hình VNPAY_TMN_CODE và VNPAY_HASH_SECRET trên server",
		})
		return
	}

	var req createVNPayReq
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Mã đơn hàng là bắt buộc"})
		return
	}

	order, err := h.store.GetOrderByCode(c.Request.Context(), strings.TrimSpace(req.OrderCode))
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Không tìm thấy đơn hàng"})
		return
	}
	if order.PaymentStatus == "paid" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Đơn hàng này đã được thanh toán"})
		return
	}

	returnURL := h.cfg.VNPayReturnURL
	if returnURL == "" {
		origin := c.GetHeader("Origin")
		if origin == "" {
			scheme := "https"
			if c.Request.TLS == nil && c.GetHeader("X-Forwarded-Proto") != "https" {
				scheme = "http"
			}
			origin = fmt.Sprintf("%s://%s", scheme, c.Request.Host)
		}
		returnURL = strings.TrimRight(origin, "/") + "/payment/vnpay-return"
	}

	amountVND := int64(order.Total) * int64(h.cfg.VNDPerTWD)
	if amountVND < 10000 {
		amountVND = 10000
	}

	payURL := vnpay.BuildPaymentURL(vnpay.PaymentRequest{
		TmnCode:    h.cfg.VNPayTmnCode,
		HashSecret: h.cfg.VNPayHashSecret,
		PaymentURL: h.cfg.VNPayPaymentURL,
		ReturnURL:  returnURL,
		TxnRef:     order.OrderCode,
		OrderInfo:  fmt.Sprintf("Thanh toan don hang Alan Shop %s", order.OrderCode),
		AmountVND:  amountVND,
		IPAddr:     c.ClientIP(),
		Locale:     req.Locale,
	})

	c.JSON(http.StatusOK, gin.H{
		"payment_url": payURL,
		"order_code":  order.OrderCode,
		"amount_vnd":  amountVND,
	})
}

// VerifyReturn verifies VNPay's browser return query params and updates order payment_status in Neon DB.
func (h *VNPayHandler) VerifyReturn(c *gin.Context) {
	q := c.Request.URL.Query()
	if !vnpay.VerifyCallback(h.cfg.VNPayHashSecret, q) {
		c.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"code":    "97",
			"error":   "Chữ ký bảo mật VNPay không hợp lệ",
		})
		return
	}

	orderCode := q.Get("vnp_TxnRef")
	respCode := q.Get("vnp_ResponseCode")
	txnStatus := q.Get("vnp_TransactionStatus")
	rawAmt, _ := strconv.ParseInt(q.Get("vnp_Amount"), 10, 64)

	order, err := h.store.GetOrderByCode(c.Request.Context(), orderCode)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"success": false, "code": "01", "error": "Không tìm thấy đơn hàng"})
		return
	}

	expectedAmt := int64(order.Total) * int64(h.cfg.VNDPerTWD) * 100
	if expectedAmt < 1000000 {
		expectedAmt = 1000000
	}
	if rawAmt != expectedAmt {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "code": "04", "error": "Số tiền thanh toán không khớp"})
		return
	}

	if respCode == "00" && (txnStatus == "" || txnStatus == "00") {
		if order.PaymentStatus != "paid" {
			nextStatus := order.Status
			if nextStatus == "pending" {
				nextStatus = "confirmed"
			}
			if updated, err := h.store.UpdateOrderStatus(c.Request.Context(), order.ID, nextStatus, "paid"); err == nil {
				order = updated
			}
		}
		c.JSON(http.StatusOK, gin.H{
			"success": true,
			"code":    "00",
			"message": "Thanh toán VNPay thành công!",
			"order":   order,
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": false,
		"code":    respCode,
		"message": "Giao dịch VNPay chưa hoàn tất hoặc đã bị hủy",
		"order":   order,
	})
}

// IPN handles VNPay's server-to-server Instant Payment Notification webhook.
func (h *VNPayHandler) IPN(c *gin.Context) {
	q := c.Request.URL.Query()
	if !vnpay.VerifyCallback(h.cfg.VNPayHashSecret, q) {
		c.JSON(http.StatusOK, gin.H{"RspCode": "97", "Message": "Invalid signature"})
		return
	}

	orderCode := q.Get("vnp_TxnRef")
	order, err := h.store.GetOrderByCode(c.Request.Context(), orderCode)
	if err != nil {
		c.JSON(http.StatusOK, gin.H{"RspCode": "01", "Message": "Order not found"})
		return
	}

	rawAmt, _ := strconv.ParseInt(q.Get("vnp_Amount"), 10, 64)
	expectedAmt := int64(order.Total) * int64(h.cfg.VNDPerTWD) * 100
	if expectedAmt < 1000000 {
		expectedAmt = 1000000
	}
	if rawAmt != expectedAmt {
		c.JSON(http.StatusOK, gin.H{"RspCode": "04", "Message": "Invalid amount"})
		return
	}

	if order.PaymentStatus == "paid" {
		c.JSON(http.StatusOK, gin.H{"RspCode": "02", "Message": "Order already confirmed"})
		return
	}

	if q.Get("vnp_ResponseCode") == "00" && (q.Get("vnp_TransactionStatus") == "" || q.Get("vnp_TransactionStatus") == "00") {
		nextStatus := order.Status
		if nextStatus == "pending" {
			nextStatus = "confirmed"
		}
		_, _ = h.store.UpdateOrderStatus(c.Request.Context(), order.ID, nextStatus, "paid")
	}

	c.JSON(http.StatusOK, gin.H{"RspCode": "00", "Message": "Confirm Success"})
}
