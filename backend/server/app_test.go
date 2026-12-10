package server

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func doReq(t *testing.T, h http.Handler, method, path, token string, body any) *httptest.ResponseRecorder {
	t.Helper()
	var buf bytes.Buffer
	if body != nil {
		if err := json.NewEncoder(&buf).Encode(body); err != nil {
			t.Fatalf("encode body: %v", err)
		}
	}
	req := httptest.NewRequest(method, path, &buf)
	req.Header.Set("Content-Type", "application/json")
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec
}

func TestFullStackAPIFlowsAndRBAC(t *testing.T) {
	h := NewHandler()

	// 1. Health check
	rec := doReq(t, h, http.MethodGet, "/api/health", "", nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200 from /api/health, got %d", rec.Code)
	}

	// 2. Products list (61 seeded products)
	rec = doReq(t, h, http.MethodGet, "/api/products", "", nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200 from /api/products, got %d", rec.Code)
	}
	var prodResp struct {
		Total int `json:"total"`
	}
	_ = json.Unmarshal(rec.Body.Bytes(), &prodResp)
	if prodResp.Total != 61 {
		t.Fatalf("expected 61 seeded products, got %d", prodResp.Total)
	}

	// 3. Login as admin, staff, customer
	login := func(email, pw string) string {
		r := doReq(t, h, http.MethodPost, "/api/auth/login", "", map[string]string{"email": email, "password": pw})
		if r.Code != http.StatusOK {
			t.Fatalf("login %s failed: %d %s", email, r.Code, r.Body.String())
		}
		var out struct {
			Token string `json:"token"`
		}
		_ = json.Unmarshal(r.Body.Bytes(), &out)
		return out.Token
	}

	adminTok := login("admin@alanshop.com", "Admin@123")
	staffTok := login("staff@alanshop.com", "Staff@123")
	custTok := login("customer@alanshop.com", "Customer@123")

	// 4. RBAC verification
	if r := doReq(t, h, http.MethodGet, "/api/admin/dashboard", custTok, nil); r.Code != http.StatusForbidden {
		t.Fatalf("customer should get 403 on /api/admin/dashboard, got %d", r.Code)
	}
	if r := doReq(t, h, http.MethodGet, "/api/admin/dashboard", staffTok, nil); r.Code != http.StatusOK {
		t.Fatalf("staff should get 200 on /api/admin/dashboard, got %d", r.Code)
	}
	if r := doReq(t, h, http.MethodGet, "/api/admin/users", staffTok, nil); r.Code != http.StatusForbidden {
		t.Fatalf("staff should get 403 on /api/admin/users, got %d", r.Code)
	}
	if r := doReq(t, h, http.MethodGet, "/api/admin/users", adminTok, nil); r.Code != http.StatusOK {
		t.Fatalf("admin should get 200 on /api/admin/users, got %d", r.Code)
	}

	// 5. Voucher validation
	rec = doReq(t, h, http.MethodGet, "/api/vouchers/validate?code=ALAN10&subtotal=1000", "", nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200 for ALAN10 voucher, got %d: %s", rec.Code, rec.Body.String())
	}

	// 6. Create Order & Track Order
	rec = doReq(t, h, http.MethodPost, "/api/orders", custTok, map[string]any{
		"customer_name":    "Test Buyer",
		"customer_phone":   "0900111222",
		"shipping_address": "Taipei 101",
		"delivery_method":  "home_delivery",
		"payment_method":   "bank_transfer",
		"voucher_code":     "ALAN10",
		"items":            []map[string]int{{"product_id": 1, "quantity": 2}},
	})
	if rec.Code != http.StatusCreated {
		t.Fatalf("expected 201 on create order, got %d: %s", rec.Code, rec.Body.String())
	}
	var orderResp struct {
		Order struct {
			OrderCode string `json:"order_code"`
			Total     int    `json:"total"`
		} `json:"order"`
	}
	_ = json.Unmarshal(rec.Body.Bytes(), &orderResp)
	if orderResp.Order.OrderCode == "" || orderResp.Order.Total <= 0 {
		t.Fatalf("unexpected order response: %s", rec.Body.String())
	}

	rec = doReq(t, h, http.MethodGet, "/api/orders/track/"+orderResp.Order.OrderCode, "", nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200 tracking order, got %d", rec.Code)
	}
}
