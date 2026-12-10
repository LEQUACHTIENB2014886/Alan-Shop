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

	// 1. Health check & Security headers
	rec := doReq(t, h, http.MethodGet, "/api/health", "", nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200 from /api/health, got %d", rec.Code)
	}
	if rec.Header().Get("X-Content-Type-Options") != "nosniff" {
		t.Fatalf("missing security header X-Content-Type-Options")
	}

	// 2. Public Auth Config
	rec = doReq(t, h, http.MethodGet, "/api/auth/config", "", nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200 from /api/auth/config, got %d", rec.Code)
	}

	// 3. Products list (61 seeded products, images served from DB via /api/images/:id)
	rec = doReq(t, h, http.MethodGet, "/api/products", "", nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200 from /api/products, got %d", rec.Code)
	}
	var prodResp struct {
		Total    int `json:"total"`
		Products []struct {
			ImageURL string `json:"image_url"`
		} `json:"products"`
	}
	_ = json.Unmarshal(rec.Body.Bytes(), &prodResp)
	if prodResp.Total != 61 {
		t.Fatalf("expected 61 seeded products, got %d", prodResp.Total)
	}
	if len(prodResp.Products) == 0 || prodResp.Products[0].ImageURL != "/api/images/1" {
		t.Fatalf("expected product #1 image_url=/api/images/1, got %+v", prodResp.Products[0].ImageURL)
	}
	imgRec := doReq(t, h, http.MethodGet, "/api/images/1", "", nil)
	if imgRec.Code != http.StatusOK || imgRec.Body.Len() == 0 {
		t.Fatalf("expected 200 and non-empty image body from /api/images/1, got %d (%d bytes)", imgRec.Code, imgRec.Body.Len())
	}

	// 4. Super Admin login (lequachtien123@gmail.com)
	rec = doReq(t, h, http.MethodPost, "/api/auth/login", "", map[string]string{
		"email":    "lequachtien123@gmail.com",
		"password": "Admin@123",
	})
	if rec.Code != http.StatusOK {
		t.Fatalf("super admin login failed: %d %s", rec.Code, rec.Body.String())
	}
	var adminLogin struct {
		Token string `json:"token"`
		User  struct {
			ID   int    `json:"id"`
			Role string `json:"role"`
		} `json:"user"`
	}
	_ = json.Unmarshal(rec.Body.Bytes(), &adminLogin)
	if adminLogin.User.Role != "admin" {
		t.Fatalf("expected lequachtien123@gmail.com to have role=admin, got %s", adminLogin.User.Role)
	}

	// 5. Register a regular customer (must ALWAYS get role=customer)
	rec = doReq(t, h, http.MethodPost, "/api/auth/register", "", map[string]string{
		"email":     "buyer@gmail.com",
		"password":  "Buyer@123",
		"full_name": "Normal Buyer",
	})
	if rec.Code != http.StatusCreated {
		t.Fatalf("customer register failed: %d %s", rec.Code, rec.Body.String())
	}
	var custReg struct {
		Token string `json:"token"`
		User  struct {
			ID   int    `json:"id"`
			Role string `json:"role"`
		} `json:"user"`
	}
	_ = json.Unmarshal(rec.Body.Bytes(), &custReg)
	if custReg.User.Role != "customer" {
		t.Fatalf("expected new user to get role=customer, got %s", custReg.User.Role)
	}

	// 6. RBAC verification
	if r := doReq(t, h, http.MethodGet, "/api/admin/dashboard", custReg.Token, nil); r.Code != http.StatusForbidden {
		t.Fatalf("customer should get 403 on /api/admin/dashboard, got %d", r.Code)
	}
	if r := doReq(t, h, http.MethodGet, "/api/admin/users", custReg.Token, nil); r.Code != http.StatusForbidden {
		t.Fatalf("customer should get 403 on /api/admin/users, got %d", r.Code)
	}
	if r := doReq(t, h, http.MethodGet, "/api/admin/dashboard", adminLogin.Token, nil); r.Code != http.StatusOK {
		t.Fatalf("super admin should get 200 on /api/admin/dashboard, got %d", r.Code)
	}
	if r := doReq(t, h, http.MethodGet, "/api/admin/users", adminLogin.Token, nil); r.Code != http.StatusOK {
		t.Fatalf("super admin should get 200 on /api/admin/users, got %d", r.Code)
	}

	// 7. Super Admin cannot be demoted
	if r := doReq(t, h, http.MethodPatch, "/api/admin/users/1", adminLogin.Token, map[string]any{
		"role":      "customer",
		"is_active": true,
	}); r.Code != http.StatusForbidden {
		t.Fatalf("expected 403 when attempting to demote super admin, got %d", r.Code)
	}

	// 8. Voucher & Order creation
	rec = doReq(t, h, http.MethodPost, "/api/orders", custReg.Token, map[string]any{
		"customer_name":    "Normal Buyer",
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
}
