package vnpay

import (
	"crypto/hmac"
	"crypto/sha512"
	"encoding/hex"
	"fmt"
	"net/url"
	"sort"
	"strconv"
	"strings"
	"time"
)

type PaymentRequest struct {
	TmnCode    string
	HashSecret string
	PaymentURL string
	ReturnURL  string
	TxnRef     string
	OrderInfo  string
	AmountVND  int64
	IPAddr     string
	Locale     string // "vn" or "en"
}

func signHMACSHA512(secret, data string) string {
	mac := hmac.New(sha512.New, []byte(secret))
	_, _ = mac.Write([]byte(data))
	return hex.EncodeToString(mac.Sum(nil))
}

// BuildPaymentURL constructs an official VNPay 2.1.0 signed payment redirect URL.
func BuildPaymentURL(req PaymentRequest) string {
	loc := time.FixedZone("Asia/Ho_Chi_Minh", 7*3600)
	now := time.Now().In(loc)
	expire := now.Add(15 * time.Minute)

	locale := req.Locale
	if locale != "en" {
		locale = "vn"
	}
	ip := req.IPAddr
	if ip == "" || ip == "::1" {
		ip = "127.0.0.1"
	}

	params := map[string]string{
		"vnp_Version":    "2.1.0",
		"vnp_Command":    "pay",
		"vnp_TmnCode":    req.TmnCode,
		"vnp_Amount":     strconv.FormatInt(req.AmountVND*100, 10),
		"vnp_CurrCode":   "VND",
		"vnp_TxnRef":     req.TxnRef,
		"vnp_OrderInfo":  req.OrderInfo,
		"vnp_OrderType":  "other",
		"vnp_Locale":     locale,
		"vnp_ReturnUrl":  req.ReturnURL,
		"vnp_IpAddr":     ip,
		"vnp_CreateDate": now.Format("20060102150405"),
		"vnp_ExpireDate": expire.Format("20060102150405"),
	}

	keys := make([]string, 0, len(params))
	for k, v := range params {
		if v != "" {
			keys = append(keys, k)
		}
	}
	sort.Strings(keys)

	parts := make([]string, 0, len(keys))
	for _, k := range keys {
		parts = append(parts, fmt.Sprintf("%s=%s", url.QueryEscape(k), url.QueryEscape(params[k])))
	}
	queryString := strings.Join(parts, "&")
	secureHash := signHMACSHA512(req.HashSecret, queryString)

	return fmt.Sprintf("%s?%s&vnp_SecureHash=%s", req.PaymentURL, queryString, secureHash)
}

// VerifyCallback validates the HMAC-SHA512 vnp_SecureHash on VNPay Return / IPN callbacks.
func VerifyCallback(hashSecret string, query url.Values) bool {
	receivedHash := strings.TrimSpace(query.Get("vnp_SecureHash"))
	if receivedHash == "" || hashSecret == "" {
		return false
	}

	keys := make([]string, 0, len(query))
	for k := range query {
		if k == "vnp_SecureHash" || k == "vnp_SecureHashType" {
			continue
		}
		if strings.HasPrefix(k, "vnp_") && query.Get(k) != "" {
			keys = append(keys, k)
		}
	}
	sort.Strings(keys)

	parts := make([]string, 0, len(keys))
	for _, k := range keys {
		parts = append(parts, fmt.Sprintf("%s=%s", url.QueryEscape(k), url.QueryEscape(query.Get(k))))
	}
	signData := strings.Join(parts, "&")
	expectedHash := signHMACSHA512(hashSecret, signData)

	return hmac.Equal([]byte(strings.ToLower(receivedHash)), []byte(strings.ToLower(expectedHash)))
}
