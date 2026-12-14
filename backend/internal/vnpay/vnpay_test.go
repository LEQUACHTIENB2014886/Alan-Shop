package vnpay

import (
	"net/url"
	"testing"
)

func TestVNPayBuildAndVerifyHMACSHA512(t *testing.T) {
	secret := "TEST_SECRET_KEY_1234567890"
	rawURL := BuildPaymentURL(PaymentRequest{
		TmnCode:    "TESTTMN1",
		HashSecret: secret,
		PaymentURL: "https://sandbox.vnpayment.vn/paymentv2/vpcpay.html",
		ReturnURL:  "https://alan-shop.vercel.app/payment/vnpay-return",
		TxnRef:     "VN261214-1234",
		OrderInfo:  "Thanh toan don hang VN261214-1234",
		AmountVND:  800000,
		IPAddr:     "127.0.0.1",
		Locale:     "vn",
	})

	u, err := url.Parse(rawURL)
	if err != nil {
		t.Fatalf("failed to parse generated URL: %v", err)
	}
	q := u.Query()
	if q.Get("vnp_Amount") != "80000000" {
		t.Fatalf("expected vnp_Amount=80000000, got %s", q.Get("vnp_Amount"))
	}
	if !VerifyCallback(secret, q) {
		t.Fatalf("expected valid HMAC-SHA512 signature to verify")
	}

	// Tampered amount must fail verification
	q.Set("vnp_Amount", "100")
	if VerifyCallback(secret, q) {
		t.Fatalf("expected tampered callback to fail HMAC verification")
	}
}
