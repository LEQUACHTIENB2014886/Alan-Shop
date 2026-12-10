package database

import (
	"context"
	"fmt"
	"sort"
	"strings"
	"sync"
	"time"

	"alan-shop/backend/internal/models"
)

type MemoryStore struct {
	mu          sync.RWMutex
	users       []models.User
	products    []models.Product
	vouchers    []models.Voucher
	orders      []models.Order
	images      map[int]models.Image
	otps        []models.EmailOTP
	sessions    map[string]*models.UserSession
	nextUserID  int
	nextProdID  int
	nextOrderID int
	nextItemID  int
	nextVouchID int
	nextImageID int
	nextOTPID   int
	nextSessID  int
}

func NewMemoryStore() *MemoryStore {
	now := time.Now()
	ms := &MemoryStore{
		images:      map[int]models.Image{},
		sessions:    map[string]*models.UserSession{},
		nextUserID:  1,
		nextProdID:  1,
		nextOrderID: 1,
		nextItemID:  1,
		nextVouchID: 1,
		nextImageID: 1,
		nextOTPID:   1,
		nextSessID:  1,
	}

	for _, u := range DefaultSeedUsers() {
		u.ID = ms.nextUserID
		ms.nextUserID++
		u.CreatedAt = now
		u.UpdatedAt = now
		ms.users = append(ms.users, u)
	}

	for _, p := range LoadSeedProducts() {
		if fname, mime, raw, ok := ReadSeedImage(p.ImageURL); ok {
			imgID := ms.nextImageID
			ms.nextImageID++
			ms.images[imgID] = models.Image{
				ID:        imgID,
				Filename:  fname,
				MimeType:  mime,
				Data:      raw,
				SizeBytes: len(raw),
				CreatedAt: now,
			}
			p.ImageURL = fmt.Sprintf("/api/images/%d", imgID)
		} else {
			p.ImageURL = ""
		}
		p.ID = ms.nextProdID
		ms.nextProdID++
		p.CreatedAt = now
		p.UpdatedAt = now
		ms.products = append(ms.products, p)
	}

	for _, v := range DefaultSeedVouchers() {
		v.ID = ms.nextVouchID
		ms.nextVouchID++
		v.CreatedAt = now
		ms.vouchers = append(ms.vouchers, v)
	}

	return ms
}

func (m *MemoryStore) BackendName() string { return "in-memory-demo" }
func (m *MemoryStore) Close()              {}

// --- Images ---

func (m *MemoryStore) CreateImage(_ context.Context, img *models.Image) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	img.ID = m.nextImageID
	m.nextImageID++
	img.SizeBytes = len(img.Data)
	img.CreatedAt = time.Now()
	cp := make([]byte, len(img.Data))
	copy(cp, img.Data)
	stored := *img
	stored.Data = cp
	m.images[img.ID] = stored
	return nil
}

func (m *MemoryStore) GetImageByID(_ context.Context, id int) (*models.Image, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	img, ok := m.images[id]
	if !ok {
		return nil, ErrNotFound
	}
	return &img, nil
}

// --- Email OTPs ---

func (m *MemoryStore) CreateEmailOTP(_ context.Context, otp *models.EmailOTP) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	email := strings.ToLower(strings.TrimSpace(otp.Email))
	for i := range m.otps {
		if m.otps[i].Email == email && !m.otps[i].Used {
			m.otps[i].Used = true
		}
	}
	otp.ID = m.nextOTPID
	m.nextOTPID++
	otp.Email = email
	otp.Used = false
	otp.Attempts = 0
	otp.CreatedAt = time.Now()
	m.otps = append(m.otps, *otp)
	return nil
}

func (m *MemoryStore) GetLatestEmailOTP(_ context.Context, email string) (*models.EmailOTP, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	target := strings.ToLower(strings.TrimSpace(email))
	for i := len(m.otps) - 1; i >= 0; i-- {
		if m.otps[i].Email == target && !m.otps[i].Used {
			cp := m.otps[i]
			return &cp, nil
		}
	}
	return nil, ErrNotFound
}

func (m *MemoryStore) IncrementOTPAttempts(_ context.Context, id int) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	for i := range m.otps {
		if m.otps[i].ID == id {
			m.otps[i].Attempts++
			return nil
		}
	}
	return ErrNotFound
}

func (m *MemoryStore) MarkOTPUsed(_ context.Context, id int) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	for i := range m.otps {
		if m.otps[i].ID == id {
			m.otps[i].Used = true
			return nil
		}
	}
	return ErrNotFound
}

// --- Persistent Sessions ---

func (m *MemoryStore) CreateSession(_ context.Context, sess *models.UserSession) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	now := time.Now()
	sess.ID = m.nextSessID
	m.nextSessID++
	sess.CreatedAt = now
	sess.LastUsedAt = now
	cp := *sess
	m.sessions[sess.RefreshTokenHash] = &cp
	return nil
}

func (m *MemoryStore) GetSessionByTokenHash(_ context.Context, tokenHash string) (*models.UserSession, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	sess, ok := m.sessions[tokenHash]
	if !ok {
		return nil, ErrNotFound
	}
	cp := *sess
	return &cp, nil
}

func (m *MemoryStore) TouchSession(_ context.Context, id int) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	for _, s := range m.sessions {
		if s.ID == id {
			s.LastUsedAt = time.Now()
			return nil
		}
	}
	return ErrNotFound
}

func (m *MemoryStore) RevokeSession(_ context.Context, tokenHash string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if s, ok := m.sessions[tokenHash]; ok {
		s.Revoked = true
	}
	return nil
}

func (m *MemoryStore) RevokeAllUserSessions(_ context.Context, userID int) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	for _, s := range m.sessions {
		if s.UserID == userID {
			s.Revoked = true
		}
	}
	return nil
}

// --- Users ---

func (m *MemoryStore) CreateUser(_ context.Context, u *models.User) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	email := strings.ToLower(strings.TrimSpace(u.Email))
	for _, ex := range m.users {
		if strings.ToLower(ex.Email) == email {
			return ErrAlreadyExists
		}
	}
	now := time.Now()
	u.ID = m.nextUserID
	m.nextUserID++
	u.Email = email
	u.CreatedAt = now
	u.UpdatedAt = now
	m.users = append(m.users, *u)
	return nil
}

func (m *MemoryStore) GetUserByEmail(_ context.Context, email string) (*models.User, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	e := strings.ToLower(strings.TrimSpace(email))
	for _, u := range m.users {
		if strings.ToLower(u.Email) == e {
			cp := u
			return &cp, nil
		}
	}
	return nil, ErrNotFound
}

func (m *MemoryStore) GetUserByID(_ context.Context, id int) (*models.User, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	for _, u := range m.users {
		if u.ID == id {
			cp := u
			return &cp, nil
		}
	}
	return nil, ErrNotFound
}

func (m *MemoryStore) UpdateUserProfile(_ context.Context, id int, fullName, phone, address string) (*models.User, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	for i := range m.users {
		if m.users[i].ID == id {
			m.users[i].FullName = fullName
			m.users[i].Phone = phone
			m.users[i].Address = address
			m.users[i].UpdatedAt = time.Now()
			cp := m.users[i]
			return &cp, nil
		}
	}
	return nil, ErrNotFound
}

func (m *MemoryStore) UpdateUserAvatar(_ context.Context, id int, avatarURL string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	for i := range m.users {
		if m.users[i].ID == id {
			m.users[i].AvatarURL = avatarURL
			m.users[i].UpdatedAt = time.Now()
			return nil
		}
	}
	return ErrNotFound
}

func (m *MemoryStore) MarkUserEmailVerified(_ context.Context, id int) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	for i := range m.users {
		if m.users[i].ID == id {
			m.users[i].EmailVerified = true
			m.users[i].UpdatedAt = time.Now()
			return nil
		}
	}
	return ErrNotFound
}

func (m *MemoryStore) UpdateUserPassword(_ context.Context, id int, passwordHash string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	for i := range m.users {
		if m.users[i].ID == id {
			m.users[i].PasswordHash = passwordHash
			m.users[i].UpdatedAt = time.Now()
			return nil
		}
	}
	return ErrNotFound
}

func (m *MemoryStore) ListUsers(_ context.Context) ([]models.User, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	res := make([]models.User, len(m.users))
	copy(res, m.users)
	return res, nil
}

func (m *MemoryStore) UpdateUserAdmin(_ context.Context, id int, role string, isActive bool) (*models.User, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	for i := range m.users {
		if m.users[i].ID == id {
			m.users[i].Role = role
			m.users[i].IsActive = isActive
			m.users[i].UpdatedAt = time.Now()
			cp := m.users[i]
			return &cp, nil
		}
	}
	return nil, ErrNotFound
}

// --- Products ---

func (m *MemoryStore) ListProducts(_ context.Context, f ProductFilter) ([]models.Product, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	res := []models.Product{}
	q := strings.ToLower(strings.TrimSpace(f.Search))
	for _, p := range m.products {
		if f.OnlyActive && !p.IsActive {
			continue
		}
		if f.Category != "" && f.Category != "all" && p.Category != f.Category {
			continue
		}
		if f.Featured && !p.IsFeatured {
			continue
		}
		if q != "" && !strings.Contains(strings.ToLower(p.Name), q) &&
			!strings.Contains(strings.ToLower(p.Spec), q) &&
			!strings.Contains(strings.ToLower(p.Category), q) {
			continue
		}
		res = append(res, p)
	}
	return res, nil
}

func (m *MemoryStore) GetProductByID(_ context.Context, id int) (*models.Product, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	for _, p := range m.products {
		if p.ID == id {
			cp := p
			return &cp, nil
		}
	}
	return nil, ErrNotFound
}

func (m *MemoryStore) CreateProduct(_ context.Context, p *models.Product) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	now := time.Now()
	p.ID = m.nextProdID
	m.nextProdID++
	p.CreatedAt = now
	p.UpdatedAt = now
	m.products = append(m.products, *p)
	return nil
}

func (m *MemoryStore) UpdateProduct(_ context.Context, p *models.Product) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	for i := range m.products {
		if m.products[i].ID == p.ID {
			p.CreatedAt = m.products[i].CreatedAt
			p.SoldCount = m.products[i].SoldCount
			p.UpdatedAt = time.Now()
			m.products[i] = *p
			return nil
		}
	}
	return ErrNotFound
}

func (m *MemoryStore) DeleteProduct(_ context.Context, id int) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	for i := range m.products {
		if m.products[i].ID == id {
			m.products = append(m.products[:i], m.products[i+1:]...)
			return nil
		}
	}
	return ErrNotFound
}

// --- Vouchers ---

func (m *MemoryStore) GetVoucherByCode(_ context.Context, code string) (*models.Voucher, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	c := strings.ToUpper(strings.TrimSpace(code))
	for _, v := range m.vouchers {
		if strings.ToUpper(v.Code) == c && v.IsActive {
			cp := v
			return &cp, nil
		}
	}
	return nil, ErrNotFound
}

func (m *MemoryStore) ListVouchers(_ context.Context) ([]models.Voucher, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	res := make([]models.Voucher, len(m.vouchers))
	copy(res, m.vouchers)
	return res, nil
}

// --- Orders ---

func (m *MemoryStore) CreateOrder(_ context.Context, o *models.Order) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	now := time.Now()
	o.ID = m.nextOrderID
	m.nextOrderID++
	o.CreatedAt = now
	o.UpdatedAt = now
	for i := range o.Items {
		o.Items[i].ID = m.nextItemID
		m.nextItemID++
		o.Items[i].OrderID = o.ID
		if o.Items[i].ProductID != nil {
			for j := range m.products {
				if m.products[j].ID == *o.Items[i].ProductID {
					m.products[j].SoldCount += o.Items[i].Quantity
					if m.products[j].Stock >= o.Items[i].Quantity {
						m.products[j].Stock -= o.Items[i].Quantity
					} else {
						m.products[j].Stock = 0
					}
				}
			}
		}
	}
	m.orders = append([]models.Order{*o}, m.orders...)
	return nil
}

func (m *MemoryStore) GetOrderByID(_ context.Context, id int) (*models.Order, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	for _, o := range m.orders {
		if o.ID == id {
			cp := o
			return &cp, nil
		}
	}
	return nil, ErrNotFound
}

func (m *MemoryStore) GetOrderByCode(_ context.Context, code string) (*models.Order, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	for _, o := range m.orders {
		if o.OrderCode == code {
			cp := o
			return &cp, nil
		}
	}
	return nil, ErrNotFound
}

func (m *MemoryStore) ListOrders(_ context.Context, f OrderFilter) ([]models.Order, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	res := []models.Order{}
	q := strings.ToLower(strings.TrimSpace(f.Search))
	for _, o := range m.orders {
		if f.UserID != nil && (o.UserID == nil || *o.UserID != *f.UserID) {
			continue
		}
		if f.Status != "" && f.Status != "all" && o.Status != f.Status {
			continue
		}
		if f.PaymentStatus != "" && f.PaymentStatus != "all" && o.PaymentStatus != f.PaymentStatus {
			continue
		}
		if q != "" && !strings.Contains(strings.ToLower(o.OrderCode), q) &&
			!strings.Contains(strings.ToLower(o.CustomerName), q) &&
			!strings.Contains(strings.ToLower(o.CustomerPhone), q) {
			continue
		}
		res = append(res, o)
	}
	sort.Slice(res, func(i, j int) bool { return res[i].CreatedAt.After(res[j].CreatedAt) })
	return res, nil
}

func (m *MemoryStore) UpdateOrderStatus(_ context.Context, id int, status, paymentStatus string) (*models.Order, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	for i := range m.orders {
		if m.orders[i].ID == id {
			if status != "" {
				m.orders[i].Status = status
			}
			if paymentStatus != "" {
				m.orders[i].PaymentStatus = paymentStatus
			}
			m.orders[i].UpdatedAt = time.Now()
			cp := m.orders[i]
			return &cp, nil
		}
	}
	return nil, ErrNotFound
}

func (m *MemoryStore) DeleteOrder(_ context.Context, id int) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	for i := range m.orders {
		if m.orders[i].ID == id {
			m.orders = append(m.orders[:i], m.orders[i+1:]...)
			return nil
		}
	}
	return ErrNotFound
}

// --- Dashboard ---

func (m *MemoryStore) GetDashboardStats(_ context.Context) (*models.DashboardStats, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	stats := &models.DashboardStats{
		OrdersByStatus:  map[string]int{},
		TotalProducts:   len(m.products),
		TotalUsers:      len(m.users),
		DatabaseBackend: m.BackendName(),
	}
	for _, o := range m.orders {
		stats.OrdersByStatus[o.Status]++
		if o.Status != "cancelled" {
			stats.TotalRevenue += o.Total
			stats.TotalOrders++
		}
		if o.Status == "pending" {
			stats.PendingOrders++
		}
	}
	recent := make([]models.Order, len(m.orders))
	copy(recent, m.orders)
	sort.Slice(recent, func(i, j int) bool { return recent[i].CreatedAt.After(recent[j].CreatedAt) })
	if len(recent) > 8 {
		recent = recent[:8]
	}
	stats.RecentOrders = recent

	top := make([]models.Product, len(m.products))
	copy(top, m.products)
	sort.Slice(top, func(i, j int) bool { return top[i].SoldCount > top[j].SoldCount })
	if len(top) > 6 {
		top = top[:6]
	}
	stats.TopProducts = top
	return stats, nil
}
