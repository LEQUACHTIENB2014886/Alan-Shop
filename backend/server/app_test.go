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

func TestEmailOTPLoginAndRBAC(t *testing.T) {
	h := NewHandler()

	// 1. Health & Security headers
	rec := doReq(t, h, http.MethodGet, "/api/health", "", nil)
	if rec.Code != http.StatusOK || rec.Header().Get("X-Content-Type-Options") != "nosniff" {
		t.Fatalf("health check failed: %d", rec.Code)
	}

	// 2. Categories & Paginated Lazy-Load Products + DB-served images
	catRec := doReq(t, h, http.MethodGet, "/api/categories", "", nil)
	if catRec.Code != http.StatusOK {
		t.Fatalf("expected 200 from /api/categories, got %d", catRec.Code)
	}
	rec = doReq(t, h, http.MethodGet, "/api/products?page=1&limit=12", "", nil)
	var prodResp struct {
		Total    int  `json:"total"`
		HasMore  bool `json:"has_more"`
		Products []struct {
			ImageURL string `json:"image_url"`
		} `json:"products"`
	}
	_ = json.Unmarshal(rec.Body.Bytes(), &prodResp)
	if prodResp.Total != 61 || len(prodResp.Products) != 12 || !prodResp.HasMore || prodResp.Products[0].ImageURL != "/api/images/1" {
		t.Fatalf("unexpected paginated products response: total=%d len=%d has_more=%v", prodResp.Total, len(prodResp.Products), prodResp.HasMore)
	}
	if imgRec := doReq(t, h, http.MethodGet, "/api/images/1", "", nil); imgRec.Code != http.StatusOK || imgRec.Body.Len() == 0 {
		t.Fatalf("expected 200 image from /api/images/1, got %d", imgRec.Code)
	}

	// Helper to perform passwordless Email OTP login in dev mode
	otpLogin := func(email string) (string, string) {
		r1 := doReq(t, h, http.MethodPost, "/api/auth/otp/request", "", map[string]string{"email": email})
		if r1.Code != http.StatusOK {
			t.Fatalf("otp request for %s failed: %d %s", email, r1.Code, r1.Body.String())
		}
		var reqOut struct {
			DevCode string `json:"dev_code"`
		}
		_ = json.Unmarshal(r1.Body.Bytes(), &reqOut)
		if len(reqOut.DevCode) != 6 {
			t.Fatalf("expected 6-digit dev_code, got %q", reqOut.DevCode)
		}

		// Wrong OTP must be rejected
		bad := doReq(t, h, http.MethodPost, "/api/auth/otp/verify", "", map[string]string{
			"email": email,
			"code":  "000000",
		})
		if bad.Code != http.StatusUnauthorized && reqOut.DevCode != "000000" {
			t.Fatalf("expected 401 for wrong OTP, got %d", bad.Code)
		}

		// Valid OTP succeeds
		r2 := doReq(t, h, http.MethodPost, "/api/auth/otp/verify", "", map[string]string{
			"email": email,
			"code":  reqOut.DevCode,
		})
		if r2.Code != http.StatusOK {
			t.Fatalf("otp verify for %s failed: %d %s", email, r2.Code, r2.Body.String())
		}
		var verOut struct {
			Token string `json:"token"`
			User  struct {
				Role string `json:"role"`
			} `json:"user"`
		}
		_ = json.Unmarshal(r2.Body.Bytes(), &verOut)

		// Replay of same OTP must fail (single-use)
		replay := doReq(t, h, http.MethodPost, "/api/auth/otp/verify", "", map[string]string{
			"email": email,
			"code":  reqOut.DevCode,
		})
		if replay.Code != http.StatusUnauthorized {
			t.Fatalf("expected 401 on OTP replay, got %d", replay.Code)
		}
		return verOut.Token, verOut.User.Role
	}

	// 3. Super Admin OTP login (lequachtien123@gmail.com)
	adminTok, adminRole := otpLogin("lequachtien123@gmail.com")
	if adminRole != "admin" {
		t.Fatalf("expected lequachtien123@gmail.com to get role=admin, got %s", adminRole)
	}

	// 4. Customer OTP login (auto-registers as customer)
	custTok, custRole := otpLogin("shopper@gmail.com")
	if custRole != "customer" {
		t.Fatalf("expected shopper@gmail.com to get role=customer, got %s", custRole)
	}

	// 5. RBAC enforcement
	if r := doReq(t, h, http.MethodGet, "/api/admin/dashboard", custTok, nil); r.Code != http.StatusForbidden {
		t.Fatalf("customer should get 403 on /api/admin/dashboard, got %d", r.Code)
	}
	if r := doReq(t, h, http.MethodGet, "/api/admin/dashboard", adminTok, nil); r.Code != http.StatusOK {
		t.Fatalf("admin should get 200 on /api/admin/dashboard, got %d", r.Code)
	}
	if r := doReq(t, h, http.MethodPatch, "/api/admin/users/1", adminTok, map[string]any{"role": "customer", "is_active": true}); r.Code != http.StatusForbidden {
		t.Fatalf("expected 403 when demoting super admin, got %d", r.Code)
	}

	// 5b. Super Admin grants Admin role to a new Gmail account, then verify that second Admin CANNOT demote Super Admin or grant Admin to others
	addAdminRec := doReq(t, h, http.MethodPost, "/api/admin/users", adminTok, map[string]any{
		"email":     "subadmin@gmail.com",
		"full_name": "Sub Admin",
		"role":      "admin",
		"password":  "SubAdmin@123",
	})
	if addAdminRec.Code != http.StatusCreated {
		t.Fatalf("expected 201 when super admin creates sub-admin, got %d: %s", addAdminRec.Code, addAdminRec.Body.String())
	}
	subLogin := doReq(t, h, http.MethodPost, "/api/auth/login", "", map[string]string{
		"email":    "subadmin@gmail.com",
		"password": "SubAdmin@123",
	})
	var subOut struct {
		Token string `json:"token"`
	}
	_ = json.Unmarshal(subLogin.Body.Bytes(), &subOut)
	if r := doReq(t, h, http.MethodPost, "/api/admin/users", subOut.Token, map[string]any{
		"email": "thirdadmin@gmail.com",
		"role":  "admin",
	}); r.Code != http.StatusForbidden {
		t.Fatalf("expected 403 when non-super-admin tries to grant admin role, got %d", r.Code)
	}

	// 6. Persistent 30-day Session test: Register -> Refresh -> Logout -> Revoked Refresh fails
	regRec := doReq(t, h, http.MethodPost, "/api/auth/register", "", map[string]string{
		"email":     "persistent@gmail.com",
		"password":  "Secret@123",
		"full_name": "Persistent User",
	})
	if regRec.Code != http.StatusCreated {
		t.Fatalf("register failed: %d %s", regRec.Code, regRec.Body.String())
	}
	var regOut struct {
		RefreshToken string `json:"refresh_token"`
	}
	_ = json.Unmarshal(regRec.Body.Bytes(), &regOut)
	if regOut.RefreshToken == "" {
		t.Fatalf("expected refresh_token on register")
	}
	refRec := doReq(t, h, http.MethodPost, "/api/auth/refresh", "", map[string]string{"refresh_token": regOut.RefreshToken})
	if refRec.Code != http.StatusOK {
		t.Fatalf("expected 200 on session refresh, got %d: %s", refRec.Code, refRec.Body.String())
	}
	_ = doReq(t, h, http.MethodPost, "/api/auth/logout", "", map[string]string{"refresh_token": regOut.RefreshToken})
	refAfterLogout := doReq(t, h, http.MethodPost, "/api/auth/refresh", "", map[string]string{"refresh_token": regOut.RefreshToken})
	if refAfterLogout.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401 on refresh after logout, got %d", refAfterLogout.Code)
	}

	// 6b. Forgot Password -> Reset Password flow
	fpRec := doReq(t, h, http.MethodPost, "/api/auth/forgot-password", "", map[string]string{"email": "persistent@gmail.com"})
	if fpRec.Code != http.StatusOK {
		t.Fatalf("forgot-password failed: %d %s", fpRec.Code, fpRec.Body.String())
	}
	var fpOut struct {
		DevCode string `json:"dev_code"`
	}
	_ = json.Unmarshal(fpRec.Body.Bytes(), &fpOut)
	rpRec := doReq(t, h, http.MethodPost, "/api/auth/reset-password", "", map[string]string{
		"email":        "persistent@gmail.com",
		"code":         fpOut.DevCode,
		"new_password": "NewPassword@456",
	})
	if rpRec.Code != http.StatusOK {
		t.Fatalf("reset-password failed: %d %s", rpRec.Code, rpRec.Body.String())
	}
	if oldPwLogin := doReq(t, h, http.MethodPost, "/api/auth/login", "", map[string]string{"email": "persistent@gmail.com", "password": "Secret@123"}); oldPwLogin.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401 with old password after reset, got %d", oldPwLogin.Code)
	}
	if newPwLogin := doReq(t, h, http.MethodPost, "/api/auth/login", "", map[string]string{"email": "persistent@gmail.com", "password": "NewPassword@456"}); newPwLogin.Code != http.StatusOK {
		t.Fatalf("expected 200 with new password after reset, got %d", newPwLogin.Code)
	}

	// 7. Order creation
	rec = doReq(t, h, http.MethodPost, "/api/orders", custTok, map[string]any{
		"customer_name":    "Shopper",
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
