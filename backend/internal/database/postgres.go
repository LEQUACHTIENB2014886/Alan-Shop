package database

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"alan-shop/backend/internal/models"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

const initSchemaSQL = `
CREATE TABLE IF NOT EXISTS users (
    id SERIAL PRIMARY KEY,
    email VARCHAR(255) UNIQUE NOT NULL,
    password_hash TEXT NOT NULL,
    full_name VARCHAR(150) NOT NULL,
    phone VARCHAR(50) DEFAULT '',
    address TEXT DEFAULT '',
    avatar_url TEXT DEFAULT '',
    role VARCHAR(20) NOT NULL DEFAULT 'customer' CHECK (role IN ('customer', 'staff', 'admin')),
    is_active BOOLEAN NOT NULL DEFAULT TRUE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

ALTER TABLE users ADD COLUMN IF NOT EXISTS avatar_url TEXT DEFAULT '';
ALTER TABLE users ADD COLUMN IF NOT EXISTS email_verified BOOLEAN NOT NULL DEFAULT FALSE;

CREATE TABLE IF NOT EXISTS user_sessions (
    id SERIAL PRIMARY KEY,
    user_id INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    refresh_token_hash VARCHAR(64) UNIQUE NOT NULL,
    user_agent TEXT DEFAULT '',
    ip_address VARCHAR(100) DEFAULT '',
    expires_at TIMESTAMPTZ NOT NULL,
    revoked BOOLEAN NOT NULL DEFAULT FALSE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    last_used_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS images (
    id SERIAL PRIMARY KEY,
    filename VARCHAR(255) NOT NULL,
    mime_type VARCHAR(100) NOT NULL,
    data BYTEA NOT NULL,
    size_bytes INTEGER NOT NULL DEFAULT 0,
    uploaded_by INTEGER REFERENCES users(id) ON DELETE SET NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS email_otps (
    id SERIAL PRIMARY KEY,
    email VARCHAR(255) NOT NULL,
    code_hash VARCHAR(64) NOT NULL,
    expires_at TIMESTAMPTZ NOT NULL,
    used BOOLEAN NOT NULL DEFAULT FALSE,
    attempts INTEGER NOT NULL DEFAULT 0,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS categories (
    id SERIAL PRIMARY KEY,
    slug VARCHAR(100) UNIQUE NOT NULL,
    name_vi VARCHAR(150) NOT NULL,
    name_en VARCHAR(150) NOT NULL DEFAULT '',
    name_zh VARCHAR(150) NOT NULL DEFAULT '',
    emoji VARCHAR(20) DEFAULT '🏷️',
    sort_order INTEGER NOT NULL DEFAULT 0,
    is_active BOOLEAN NOT NULL DEFAULT TRUE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS products (
    id SERIAL PRIMARY KEY,
    category VARCHAR(100) NOT NULL,
    emoji VARCHAR(20) DEFAULT '🛍️',
    name VARCHAR(255) NOT NULL,
    spec VARCHAR(255) DEFAULT '',
    description TEXT DEFAULT '',
    price INTEGER NOT NULL DEFAULT 0,
    stock INTEGER NOT NULL DEFAULT 50,
    image_url TEXT DEFAULT '',
    is_active BOOLEAN NOT NULL DEFAULT TRUE,
    is_featured BOOLEAN NOT NULL DEFAULT FALSE,
    sold_count INTEGER NOT NULL DEFAULT 0,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS vouchers (
    id SERIAL PRIMARY KEY,
    code VARCHAR(50) UNIQUE NOT NULL,
    description VARCHAR(255) DEFAULT '',
    discount_type VARCHAR(20) NOT NULL CHECK (discount_type IN ('percent', 'fixed', 'freeship')),
    discount_value INTEGER NOT NULL DEFAULT 0,
    min_order INTEGER NOT NULL DEFAULT 0,
    is_active BOOLEAN NOT NULL DEFAULT TRUE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS orders (
    id SERIAL PRIMARY KEY,
    order_code VARCHAR(50) UNIQUE NOT NULL,
    user_id INTEGER REFERENCES users(id) ON DELETE SET NULL,
    customer_name VARCHAR(150) NOT NULL,
    customer_phone VARCHAR(50) DEFAULT '',
    customer_contact VARCHAR(150) DEFAULT '',
    shipping_address TEXT NOT NULL DEFAULT '',
    delivery_method VARCHAR(50) NOT NULL DEFAULT 'home_delivery',
    payment_method VARCHAR(50) NOT NULL DEFAULT 'bank_transfer',
    payment_status VARCHAR(30) NOT NULL DEFAULT 'unpaid' CHECK (payment_status IN ('unpaid', 'paid', 'refunded')),
    status VARCHAR(30) NOT NULL DEFAULT 'pending' CHECK (status IN ('pending', 'confirmed', 'shipping', 'completed', 'cancelled')),
    subtotal INTEGER NOT NULL DEFAULT 0,
    shipping_fee INTEGER NOT NULL DEFAULT 0,
    discount INTEGER NOT NULL DEFAULT 0,
    total INTEGER NOT NULL DEFAULT 0,
    voucher_code VARCHAR(50) DEFAULT '',
    memo TEXT DEFAULT '',
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS order_items (
    id SERIAL PRIMARY KEY,
    order_id INTEGER NOT NULL REFERENCES orders(id) ON DELETE CASCADE,
    product_id INTEGER REFERENCES products(id) ON DELETE SET NULL,
    product_name VARCHAR(255) NOT NULL,
    product_image TEXT DEFAULT '',
    unit_price INTEGER NOT NULL DEFAULT 0,
    quantity INTEGER NOT NULL DEFAULT 1,
    subtotal INTEGER NOT NULL DEFAULT 0
);
`

type PostgresStore struct {
	pool *pgxpool.Pool
}

func NewPostgresStore(ctx context.Context, databaseURL string) (*PostgresStore, error) {
	cfg, err := pgxpool.ParseConfig(databaseURL)
	if err != nil {
		return nil, fmt.Errorf("parse DATABASE_URL: %w", err)
	}
	cfg.MaxConns = 10
	cfg.MinConns = 1
	cfg.MaxConnLifetime = 30 * time.Minute

	pool, err := pgxpool.NewWithConfig(ctx, cfg)
	if err != nil {
		return nil, fmt.Errorf("connect neon postgres: %w", err)
	}
	if err := pool.Ping(ctx); err != nil {
		pool.Close()
		return nil, fmt.Errorf("ping neon postgres: %w", err)
	}

	s := &PostgresStore{pool: pool}
	if err := s.migrateAndSeed(ctx); err != nil {
		pool.Close()
		return nil, fmt.Errorf("migrate/seed: %w", err)
	}
	return s, nil
}

func (s *PostgresStore) BackendName() string { return "neon-postgresql" }
func (s *PostgresStore) Close()              { s.pool.Close() }

func (s *PostgresStore) migrateAndSeed(ctx context.Context) error {
	// Acquire a PostgreSQL advisory lock so concurrent Vercel serverless cold starts
	// never race or insert duplicate seed records.
	conn, err := s.pool.Acquire(ctx)
	if err != nil {
		return err
	}
	defer conn.Release()

	const seedLockKey int64 = 98765432101
	if _, err := conn.Exec(ctx, `SELECT pg_advisory_lock($1)`, seedLockKey); err != nil {
		return err
	}
	defer func() {
		_, _ = conn.Exec(context.Background(), `SELECT pg_advisory_unlock($1)`, seedLockKey)
	}()

	if _, err := s.pool.Exec(ctx, initSchemaSQL); err != nil {
		return err
	}

	// Clean up any duplicate products created by earlier concurrent cold starts
	_, _ = s.pool.Exec(ctx, `
		DELETE FROM products a USING products b
		WHERE a.id > b.id AND a.name = b.name AND COALESCE(a.spec,'') = COALESCE(b.spec,'')
	`)

	// Ensure default categories exist
	for _, cat := range DefaultSeedCategories() {
		_, err := s.pool.Exec(ctx,
			`INSERT INTO categories (slug, name_vi, name_en, name_zh, emoji, sort_order, is_active)
			 VALUES ($1,$2,$3,$4,$5,$6,$7) ON CONFLICT (slug) DO NOTHING`,
			cat.Slug, cat.NameVI, cat.NameEN, cat.NameZH, cat.Emoji, cat.SortOrder, cat.IsActive,
		)
		if err != nil {
			return err
		}
	}

	// Ensure default Super Admin users exist and retain admin privileges
	for _, u := range DefaultSeedUsers() {
		_, err := s.pool.Exec(ctx,
			`INSERT INTO users (email, password_hash, full_name, phone, address, avatar_url, role, email_verified, is_active)
			 VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9)
			 ON CONFLICT (email) DO UPDATE SET role = 'admin', is_active = TRUE`,
			u.Email, u.PasswordHash, u.FullName, u.Phone, u.Address, u.AvatarURL, u.Role, u.EmailVerified, u.IsActive,
		)
		if err != nil {
			return err
		}
	}

	// Idempotent fast batch-seeding: ensures all 61 seed products & their 52 images exist in Neon PostgreSQL
	existingKeys := map[string]bool{}
	if rows, err := s.pool.Query(ctx, `SELECT name, COALESCE(spec,'') FROM products`); err == nil {
		for rows.Next() {
			var n, sp string
			if rows.Scan(&n, &sp) == nil {
				existingKeys[n+"||"+sp] = true
			}
		}
		rows.Close()
	}

	var missing []models.Product
	for _, p := range LoadSeedProducts() {
		if !existingKeys[p.Name+"||"+p.Spec] {
			missing = append(missing, p)
		}
	}

	if len(missing) > 0 {
		// Step 1: Batch insert all missing product images in 1 round-trip
		imgBatch := &pgx.Batch{}
		imgIndexes := []int{}
		for idx, p := range missing {
			if fname, mime, raw, ok := ReadSeedImage(p.ImageURL); ok {
				imgBatch.Queue(
					`INSERT INTO images (filename, mime_type, data, size_bytes) VALUES ($1,$2,$3,$4) RETURNING id`,
					fname, mime, raw, len(raw),
				)
				imgIndexes = append(imgIndexes, idx)
			}
		}
		imgURLByIdx := map[int]string{}
		if len(imgIndexes) > 0 {
			br := s.pool.SendBatch(ctx, imgBatch)
			for _, idx := range imgIndexes {
				var imgID int
				if err := br.QueryRow().Scan(&imgID); err == nil {
					imgURLByIdx[idx] = fmt.Sprintf("/api/images/%d", imgID)
				}
			}
			_ = br.Close()
		}

		// Step 2: Batch insert all missing products in 1 round-trip
		prodBatch := &pgx.Batch{}
		for idx, p := range missing {
			imgURL := imgURLByIdx[idx]
			prodBatch.Queue(
				`INSERT INTO products (category, emoji, name, spec, description, price, stock, image_url, is_active, is_featured, sold_count)
				 VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11)`,
				p.Category, p.Emoji, p.Name, p.Spec, p.Description, p.Price, p.Stock, imgURL, p.IsActive, p.IsFeatured, p.SoldCount,
			)
		}
		br := s.pool.SendBatch(ctx, prodBatch)
		for range missing {
			_, _ = br.Exec()
		}
		_ = br.Close()
	}

	// Upgrade any legacy /images/products/* rows if present
	if rows, err := s.pool.Query(ctx, `SELECT id, image_url FROM products WHERE image_url LIKE '/images/products/%'`); err == nil {
		type legacyRow struct {
			id  int
			url string
		}
		var toUpgrade []legacyRow
		for rows.Next() {
			var r legacyRow
			if rows.Scan(&r.id, &r.url) == nil {
				toUpgrade = append(toUpgrade, r)
			}
		}
		rows.Close()
		for _, r := range toUpgrade {
			if fname, mime, raw, ok := ReadSeedImage(r.url); ok {
				img := &models.Image{Filename: fname, MimeType: mime, Data: raw, SizeBytes: len(raw)}
				if err := s.CreateImage(ctx, img); err == nil {
					_, _ = s.pool.Exec(ctx, `UPDATE products SET image_url = $1 WHERE id = $2`, fmt.Sprintf("/api/images/%d", img.ID), r.id)
				}
			}
		}
	}

	// Seed default vouchers
	var voucherCount int
	if err := s.pool.QueryRow(ctx, "SELECT COUNT(*) FROM vouchers").Scan(&voucherCount); err != nil {
		return err
	}
	if voucherCount == 0 {
		for _, v := range DefaultSeedVouchers() {
			_, err := s.pool.Exec(ctx,
				`INSERT INTO vouchers (code, description, discount_type, discount_value, min_order, is_active)
				 VALUES ($1,$2,$3,$4,$5,$6) ON CONFLICT (code) DO NOTHING`,
				v.Code, v.Description, v.DiscountType, v.DiscountValue, v.MinOrder, v.IsActive,
			)
			if err != nil {
				return err
			}
		}
	}
	return nil
}

// --- Images (Neon BYTEA) ---

func (s *PostgresStore) CreateImage(ctx context.Context, img *models.Image) error {
	return s.pool.QueryRow(ctx,
		`INSERT INTO images (filename, mime_type, data, size_bytes, uploaded_by)
		 VALUES ($1,$2,$3,$4,$5) RETURNING id, created_at`,
		img.Filename, img.MimeType, img.Data, len(img.Data), img.UploadedBy,
	).Scan(&img.ID, &img.CreatedAt)
}

func (s *PostgresStore) GetImageByID(ctx context.Context, id int) (*models.Image, error) {
	img := &models.Image{}
	err := s.pool.QueryRow(ctx,
		`SELECT id, filename, mime_type, data, size_bytes, uploaded_by, created_at
		 FROM images WHERE id = $1`, id,
	).Scan(&img.ID, &img.Filename, &img.MimeType, &img.Data, &img.SizeBytes, &img.UploadedBy, &img.CreatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrNotFound
	}
	return img, err
}

// --- Email OTPs ---

func (s *PostgresStore) CreateEmailOTP(ctx context.Context, otp *models.EmailOTP) error {
	email := strings.ToLower(strings.TrimSpace(otp.Email))
	// Invalidate previous unused OTPs for this email
	_, _ = s.pool.Exec(ctx, `UPDATE email_otps SET used = TRUE WHERE LOWER(email) = $1 AND used = FALSE`, email)
	return s.pool.QueryRow(ctx,
		`INSERT INTO email_otps (email, code_hash, expires_at, used, attempts)
		 VALUES ($1,$2,$3,FALSE,0) RETURNING id, created_at`,
		email, otp.CodeHash, otp.ExpiresAt,
	).Scan(&otp.ID, &otp.CreatedAt)
}

func (s *PostgresStore) GetLatestEmailOTP(ctx context.Context, email string) (*models.EmailOTP, error) {
	otp := &models.EmailOTP{}
	err := s.pool.QueryRow(ctx,
		`SELECT id, email, code_hash, expires_at, used, attempts, created_at
		 FROM email_otps WHERE LOWER(email) = LOWER($1) AND used = FALSE
		 ORDER BY created_at DESC LIMIT 1`, strings.TrimSpace(email),
	).Scan(&otp.ID, &otp.Email, &otp.CodeHash, &otp.ExpiresAt, &otp.Used, &otp.Attempts, &otp.CreatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrNotFound
	}
	return otp, err
}

func (s *PostgresStore) IncrementOTPAttempts(ctx context.Context, id int) error {
	_, err := s.pool.Exec(ctx, `UPDATE email_otps SET attempts = attempts + 1 WHERE id = $1`, id)
	return err
}

func (s *PostgresStore) MarkOTPUsed(ctx context.Context, id int) error {
	_, err := s.pool.Exec(ctx, `UPDATE email_otps SET used = TRUE WHERE id = $1`, id)
	return err
}

// --- Persistent Sessions ---

func (s *PostgresStore) CreateSession(ctx context.Context, sess *models.UserSession) error {
	return s.pool.QueryRow(ctx,
		`INSERT INTO user_sessions (user_id, refresh_token_hash, user_agent, ip_address, expires_at, revoked)
		 VALUES ($1,$2,$3,$4,$5,FALSE) RETURNING id, created_at, last_used_at`,
		sess.UserID, sess.RefreshTokenHash, sess.UserAgent, sess.IPAddress, sess.ExpiresAt,
	).Scan(&sess.ID, &sess.CreatedAt, &sess.LastUsedAt)
}

func (s *PostgresStore) GetSessionByTokenHash(ctx context.Context, tokenHash string) (*models.UserSession, error) {
	sess := &models.UserSession{}
	err := s.pool.QueryRow(ctx,
		`SELECT id, user_id, refresh_token_hash, COALESCE(user_agent,''), COALESCE(ip_address,''), expires_at, revoked, created_at, last_used_at
		 FROM user_sessions WHERE refresh_token_hash = $1`, tokenHash,
	).Scan(&sess.ID, &sess.UserID, &sess.RefreshTokenHash, &sess.UserAgent, &sess.IPAddress, &sess.ExpiresAt, &sess.Revoked, &sess.CreatedAt, &sess.LastUsedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrNotFound
	}
	return sess, err
}

func (s *PostgresStore) TouchSession(ctx context.Context, id int) error {
	_, err := s.pool.Exec(ctx, `UPDATE user_sessions SET last_used_at = NOW() WHERE id = $1`, id)
	return err
}

func (s *PostgresStore) RevokeSession(ctx context.Context, tokenHash string) error {
	_, err := s.pool.Exec(ctx, `UPDATE user_sessions SET revoked = TRUE WHERE refresh_token_hash = $1`, tokenHash)
	return err
}

func (s *PostgresStore) RevokeAllUserSessions(ctx context.Context, userID int) error {
	_, err := s.pool.Exec(ctx, `UPDATE user_sessions SET revoked = TRUE WHERE user_id = $1`, userID)
	return err
}

// --- Users ---

func (s *PostgresStore) CreateUser(ctx context.Context, u *models.User) error {
	err := s.pool.QueryRow(ctx,
		`INSERT INTO users (email, password_hash, full_name, phone, address, avatar_url, role, email_verified, is_active)
		 VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9) RETURNING id, created_at, updated_at`,
		strings.ToLower(strings.TrimSpace(u.Email)), u.PasswordHash, u.FullName, u.Phone, u.Address, u.AvatarURL, u.Role, u.EmailVerified, u.IsActive,
	).Scan(&u.ID, &u.CreatedAt, &u.UpdatedAt)
	if err != nil {
		if strings.Contains(err.Error(), "duplicate key") || strings.Contains(err.Error(), "23505") {
			return ErrAlreadyExists
		}
		return err
	}
	return nil
}

func (s *PostgresStore) GetUserByEmail(ctx context.Context, email string) (*models.User, error) {
	u := &models.User{}
	err := s.pool.QueryRow(ctx,
		`SELECT id, email, password_hash, full_name, phone, address, COALESCE(avatar_url,''), role, COALESCE(email_verified, FALSE), is_active, created_at, updated_at
		 FROM users WHERE LOWER(email) = LOWER($1)`, strings.TrimSpace(email),
	).Scan(&u.ID, &u.Email, &u.PasswordHash, &u.FullName, &u.Phone, &u.Address, &u.AvatarURL, &u.Role, &u.EmailVerified, &u.IsActive, &u.CreatedAt, &u.UpdatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrNotFound
	}
	return u, err
}

func (s *PostgresStore) GetUserByID(ctx context.Context, id int) (*models.User, error) {
	u := &models.User{}
	err := s.pool.QueryRow(ctx,
		`SELECT id, email, password_hash, full_name, phone, address, COALESCE(avatar_url,''), role, COALESCE(email_verified, FALSE), is_active, created_at, updated_at
		 FROM users WHERE id = $1`, id,
	).Scan(&u.ID, &u.Email, &u.PasswordHash, &u.FullName, &u.Phone, &u.Address, &u.AvatarURL, &u.Role, &u.EmailVerified, &u.IsActive, &u.CreatedAt, &u.UpdatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrNotFound
	}
	return u, err
}

func (s *PostgresStore) UpdateUserProfile(ctx context.Context, id int, fullName, phone, address string) (*models.User, error) {
	u := &models.User{}
	err := s.pool.QueryRow(ctx,
		`UPDATE users SET full_name=$1, phone=$2, address=$3, updated_at=NOW()
		 WHERE id=$4
		 RETURNING id, email, password_hash, full_name, phone, address, COALESCE(avatar_url,''), role, COALESCE(email_verified, FALSE), is_active, created_at, updated_at`,
		fullName, phone, address, id,
	).Scan(&u.ID, &u.Email, &u.PasswordHash, &u.FullName, &u.Phone, &u.Address, &u.AvatarURL, &u.Role, &u.EmailVerified, &u.IsActive, &u.CreatedAt, &u.UpdatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrNotFound
	}
	return u, err
}

func (s *PostgresStore) UpdateUserAvatar(ctx context.Context, id int, avatarURL string) error {
	_, err := s.pool.Exec(ctx, `UPDATE users SET avatar_url=$1, updated_at=NOW() WHERE id=$2`, avatarURL, id)
	return err
}

func (s *PostgresStore) MarkUserEmailVerified(ctx context.Context, id int) error {
	_, err := s.pool.Exec(ctx, `UPDATE users SET email_verified=TRUE, updated_at=NOW() WHERE id=$1`, id)
	return err
}

func (s *PostgresStore) UpdateUserPassword(ctx context.Context, id int, passwordHash string) error {
	ct, err := s.pool.Exec(ctx, `UPDATE users SET password_hash=$1, updated_at=NOW() WHERE id=$2`, passwordHash, id)
	if err != nil {
		return err
	}
	if ct.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}

func (s *PostgresStore) ListUsers(ctx context.Context) ([]models.User, error) {
	rows, err := s.pool.Query(ctx,
		`SELECT id, email, full_name, phone, address, COALESCE(avatar_url,''), role, COALESCE(email_verified, FALSE), is_active, created_at, updated_at
		 FROM users ORDER BY id ASC`,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	users := []models.User{}
	for rows.Next() {
		var u models.User
		if err := rows.Scan(&u.ID, &u.Email, &u.FullName, &u.Phone, &u.Address, &u.AvatarURL, &u.Role, &u.EmailVerified, &u.IsActive, &u.CreatedAt, &u.UpdatedAt); err != nil {
			return nil, err
		}
		users = append(users, u)
	}
	return users, nil
}

func (s *PostgresStore) UpdateUserAdmin(ctx context.Context, id int, role string, isActive bool) (*models.User, error) {
	u := &models.User{}
	err := s.pool.QueryRow(ctx,
		`UPDATE users SET role=$1, is_active=$2, updated_at=NOW()
		 WHERE id=$3
		 RETURNING id, email, password_hash, full_name, phone, address, COALESCE(avatar_url,''), role, COALESCE(email_verified, FALSE), is_active, created_at, updated_at`,
		role, isActive, id,
	).Scan(&u.ID, &u.Email, &u.PasswordHash, &u.FullName, &u.Phone, &u.Address, &u.AvatarURL, &u.Role, &u.EmailVerified, &u.IsActive, &u.CreatedAt, &u.UpdatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrNotFound
	}
	return u, err
}

// --- Categories ---

func (s *PostgresStore) ListCategories(ctx context.Context, onlyActive bool) ([]models.Category, error) {
	q := `SELECT c.id, c.slug, c.name_vi, c.name_en, c.name_zh, COALESCE(c.emoji,'🏷️'), c.sort_order, c.is_active,
	      (SELECT COUNT(*) FROM products p WHERE p.category = c.slug AND p.is_active = TRUE) AS product_count,
	      c.created_at
	      FROM categories c`
	if onlyActive {
		q += ` WHERE c.is_active = TRUE`
	}
	q += ` ORDER BY c.sort_order ASC, c.id ASC`

	rows, err := s.pool.Query(ctx, q)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	list := []models.Category{}
	for rows.Next() {
		var c models.Category
		if err := rows.Scan(&c.ID, &c.Slug, &c.NameVI, &c.NameEN, &c.NameZH, &c.Emoji, &c.SortOrder, &c.IsActive, &c.ProductCount, &c.CreatedAt); err != nil {
			return nil, err
		}
		list = append(list, c)
	}
	return list, nil
}

func (s *PostgresStore) CreateCategory(ctx context.Context, cat *models.Category) error {
	err := s.pool.QueryRow(ctx,
		`INSERT INTO categories (slug, name_vi, name_en, name_zh, emoji, sort_order, is_active)
		 VALUES ($1,$2,$3,$4,$5,$6,$7) RETURNING id, created_at`,
		strings.TrimSpace(cat.Slug), strings.TrimSpace(cat.NameVI), strings.TrimSpace(cat.NameEN), strings.TrimSpace(cat.NameZH),
		cat.Emoji, cat.SortOrder, cat.IsActive,
	).Scan(&cat.ID, &cat.CreatedAt)
	if err != nil {
		if strings.Contains(err.Error(), "duplicate key") || strings.Contains(err.Error(), "23505") {
			return ErrAlreadyExists
		}
		return err
	}
	return nil
}

func (s *PostgresStore) UpdateCategory(ctx context.Context, cat *models.Category) error {
	ct, err := s.pool.Exec(ctx,
		`UPDATE categories SET name_vi=$1, name_en=$2, name_zh=$3, emoji=$4, sort_order=$5, is_active=$6
		 WHERE id=$7`,
		strings.TrimSpace(cat.NameVI), strings.TrimSpace(cat.NameEN), strings.TrimSpace(cat.NameZH),
		cat.Emoji, cat.SortOrder, cat.IsActive, cat.ID,
	)
	if err != nil {
		return err
	}
	if ct.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}

func (s *PostgresStore) DeleteCategory(ctx context.Context, id int) error {
	ct, err := s.pool.Exec(ctx, `DELETE FROM categories WHERE id=$1`, id)
	if err != nil {
		return err
	}
	if ct.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}

// --- Products ---

func (s *PostgresStore) ListProducts(ctx context.Context, f ProductFilter) ([]models.Product, int, error) {
	where := ` WHERE 1=1`
	args := []any{}
	idx := 1

	if f.OnlyActive {
		where += ` AND is_active = TRUE`
	}
	if f.Category != "" && f.Category != "all" {
		where += fmt.Sprintf(` AND category = $%d`, idx)
		args = append(args, f.Category)
		idx++
	}
	if f.Featured {
		where += ` AND is_featured = TRUE`
	}
	if f.Search != "" {
		where += fmt.Sprintf(` AND (LOWER(name) LIKE $%d OR LOWER(spec) LIKE $%d OR LOWER(category) LIKE $%d)`, idx, idx, idx)
		args = append(args, "%"+strings.ToLower(f.Search)+"%")
		idx++
	}

	var total int
	if err := s.pool.QueryRow(ctx, `SELECT COUNT(*) FROM products`+where, args...).Scan(&total); err != nil {
		return nil, 0, err
	}

	orderBy := ` ORDER BY id ASC`
	switch f.Sort {
	case "popular":
		orderBy = ` ORDER BY sold_count DESC, id ASC`
	case "price_asc":
		orderBy = ` ORDER BY CASE WHEN price = 0 THEN 99999999 ELSE price END ASC, id ASC`
	case "price_desc":
		orderBy = ` ORDER BY price DESC, id ASC`
	}

	query := `SELECT id, category, emoji, name, spec, description, price, stock, image_url, is_active, is_featured, sold_count, created_at, updated_at FROM products` + where + orderBy
	if f.Limit > 0 {
		page := f.Page
		if page < 1 {
			page = 1
		}
		offset := (page - 1) * f.Limit
		query += fmt.Sprintf(` LIMIT $%d OFFSET $%d`, idx, idx+1)
		args = append(args, f.Limit, offset)
	}

	rows, err := s.pool.Query(ctx, query, args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()
	list := []models.Product{}
	for rows.Next() {
		var p models.Product
		if err := rows.Scan(&p.ID, &p.Category, &p.Emoji, &p.Name, &p.Spec, &p.Description, &p.Price, &p.Stock, &p.ImageURL, &p.IsActive, &p.IsFeatured, &p.SoldCount, &p.CreatedAt, &p.UpdatedAt); err != nil {
			return nil, 0, err
		}
		list = append(list, p)
	}
	return list, total, nil
}

func (s *PostgresStore) GetProductByID(ctx context.Context, id int) (*models.Product, error) {
	p := &models.Product{}
	err := s.pool.QueryRow(ctx,
		`SELECT id, category, emoji, name, spec, description, price, stock, image_url, is_active, is_featured, sold_count, created_at, updated_at
		 FROM products WHERE id = $1`, id,
	).Scan(&p.ID, &p.Category, &p.Emoji, &p.Name, &p.Spec, &p.Description, &p.Price, &p.Stock, &p.ImageURL, &p.IsActive, &p.IsFeatured, &p.SoldCount, &p.CreatedAt, &p.UpdatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrNotFound
	}
	return p, err
}

func (s *PostgresStore) CreateProduct(ctx context.Context, p *models.Product) error {
	return s.pool.QueryRow(ctx,
		`INSERT INTO products (category, emoji, name, spec, description, price, stock, image_url, is_active, is_featured)
		 VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10) RETURNING id, created_at, updated_at`,
		p.Category, p.Emoji, p.Name, p.Spec, p.Description, p.Price, p.Stock, p.ImageURL, p.IsActive, p.IsFeatured,
	).Scan(&p.ID, &p.CreatedAt, &p.UpdatedAt)
}

func (s *PostgresStore) UpdateProduct(ctx context.Context, p *models.Product) error {
	err := s.pool.QueryRow(ctx,
		`UPDATE products SET category=$1, emoji=$2, name=$3, spec=$4, description=$5, price=$6, stock=$7, image_url=$8, is_active=$9, is_featured=$10, updated_at=NOW()
		 WHERE id=$11 RETURNING updated_at`,
		p.Category, p.Emoji, p.Name, p.Spec, p.Description, p.Price, p.Stock, p.ImageURL, p.IsActive, p.IsFeatured, p.ID,
	).Scan(&p.UpdatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return ErrNotFound
	}
	return err
}

func (s *PostgresStore) DeleteProduct(ctx context.Context, id int) error {
	ct, err := s.pool.Exec(ctx, `DELETE FROM products WHERE id=$1`, id)
	if err != nil {
		return err
	}
	if ct.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}

// --- Vouchers ---

func (s *PostgresStore) GetVoucherByCode(ctx context.Context, code string) (*models.Voucher, error) {
	v := &models.Voucher{}
	err := s.pool.QueryRow(ctx,
		`SELECT id, code, description, discount_type, discount_value, min_order, is_active, created_at
		 FROM vouchers WHERE UPPER(code) = UPPER($1) AND is_active = TRUE`, strings.TrimSpace(code),
	).Scan(&v.ID, &v.Code, &v.Description, &v.DiscountType, &v.DiscountValue, &v.MinOrder, &v.IsActive, &v.CreatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrNotFound
	}
	return v, err
}

func (s *PostgresStore) ListVouchers(ctx context.Context) ([]models.Voucher, error) {
	rows, err := s.pool.Query(ctx, `SELECT id, code, description, discount_type, discount_value, min_order, is_active, created_at FROM vouchers ORDER BY id ASC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	list := []models.Voucher{}
	for rows.Next() {
		var v models.Voucher
		if err := rows.Scan(&v.ID, &v.Code, &v.Description, &v.DiscountType, &v.DiscountValue, &v.MinOrder, &v.IsActive, &v.CreatedAt); err != nil {
			return nil, err
		}
		list = append(list, v)
	}
	return list, nil
}

// --- Orders ---

func (s *PostgresStore) CreateOrder(ctx context.Context, o *models.Order) error {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)

	err = tx.QueryRow(ctx,
		`INSERT INTO orders (order_code, user_id, customer_name, customer_phone, customer_contact, shipping_address, delivery_method, payment_method, payment_status, status, subtotal, shipping_fee, discount, total, voucher_code, memo)
		 VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13,$14,$15,$16)
		 RETURNING id, created_at, updated_at`,
		o.OrderCode, o.UserID, o.CustomerName, o.CustomerPhone, o.CustomerContact, o.ShippingAddress,
		o.DeliveryMethod, o.PaymentMethod, o.PaymentStatus, o.Status,
		o.Subtotal, o.ShippingFee, o.Discount, o.Total, o.VoucherCode, o.Memo,
	).Scan(&o.ID, &o.CreatedAt, &o.UpdatedAt)
	if err != nil {
		return err
	}

	for i := range o.Items {
		it := &o.Items[i]
		it.OrderID = o.ID
		err = tx.QueryRow(ctx,
			`INSERT INTO order_items (order_id, product_id, product_name, product_image, unit_price, quantity, subtotal)
			 VALUES ($1,$2,$3,$4,$5,$6,$7) RETURNING id`,
			it.OrderID, it.ProductID, it.ProductName, it.ProductImage, it.UnitPrice, it.Quantity, it.Subtotal,
		).Scan(&it.ID)
		if err != nil {
			return err
		}
		if it.ProductID != nil {
			_, _ = tx.Exec(ctx,
				`UPDATE products SET sold_count = sold_count + $1, stock = GREATEST(0, stock - $1) WHERE id = $2`,
				it.Quantity, *it.ProductID,
			)
		}
	}

	return tx.Commit(ctx)
}

func (s *PostgresStore) loadOrderItems(ctx context.Context, orderID int) ([]models.OrderItem, error) {
	rows, err := s.pool.Query(ctx,
		`SELECT id, order_id, product_id, product_name, product_image, unit_price, quantity, subtotal
		 FROM order_items WHERE order_id = $1 ORDER BY id ASC`, orderID,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	items := []models.OrderItem{}
	for rows.Next() {
		var it models.OrderItem
		if err := rows.Scan(&it.ID, &it.OrderID, &it.ProductID, &it.ProductName, &it.ProductImage, &it.UnitPrice, &it.Quantity, &it.Subtotal); err != nil {
			return nil, err
		}
		items = append(items, it)
	}
	return items, nil
}

func (s *PostgresStore) GetOrderByID(ctx context.Context, id int) (*models.Order, error) {
	o := &models.Order{}
	err := s.pool.QueryRow(ctx,
		`SELECT id, order_code, user_id, customer_name, customer_phone, customer_contact, shipping_address,
		 delivery_method, payment_method, payment_status, status, subtotal, shipping_fee, discount, total, voucher_code, memo, created_at, updated_at
		 FROM orders WHERE id = $1`, id,
	).Scan(&o.ID, &o.OrderCode, &o.UserID, &o.CustomerName, &o.CustomerPhone, &o.CustomerContact, &o.ShippingAddress,
		&o.DeliveryMethod, &o.PaymentMethod, &o.PaymentStatus, &o.Status, &o.Subtotal, &o.ShippingFee, &o.Discount, &o.Total, &o.VoucherCode, &o.Memo, &o.CreatedAt, &o.UpdatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	o.Items, err = s.loadOrderItems(ctx, o.ID)
	return o, err
}

func (s *PostgresStore) GetOrderByCode(ctx context.Context, code string) (*models.Order, error) {
	o := &models.Order{}
	err := s.pool.QueryRow(ctx,
		`SELECT id, order_code, user_id, customer_name, customer_phone, customer_contact, shipping_address,
		 delivery_method, payment_method, payment_status, status, subtotal, shipping_fee, discount, total, voucher_code, memo, created_at, updated_at
		 FROM orders WHERE order_code = $1`, code,
	).Scan(&o.ID, &o.OrderCode, &o.UserID, &o.CustomerName, &o.CustomerPhone, &o.CustomerContact, &o.ShippingAddress,
		&o.DeliveryMethod, &o.PaymentMethod, &o.PaymentStatus, &o.Status, &o.Subtotal, &o.ShippingFee, &o.Discount, &o.Total, &o.VoucherCode, &o.Memo, &o.CreatedAt, &o.UpdatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	o.Items, err = s.loadOrderItems(ctx, o.ID)
	return o, err
}

func (s *PostgresStore) ListOrders(ctx context.Context, f OrderFilter) ([]models.Order, error) {
	query := `SELECT id, order_code, user_id, customer_name, customer_phone, customer_contact, shipping_address,
		 delivery_method, payment_method, payment_status, status, subtotal, shipping_fee, discount, total, voucher_code, memo, created_at, updated_at
		 FROM orders WHERE 1=1`
	args := []any{}
	idx := 1

	if f.UserID != nil {
		query += fmt.Sprintf(` AND user_id = $%d`, idx)
		args = append(args, *f.UserID)
		idx++
	}
	if f.Status != "" && f.Status != "all" {
		query += fmt.Sprintf(` AND status = $%d`, idx)
		args = append(args, f.Status)
		idx++
	}
	if f.PaymentStatus != "" && f.PaymentStatus != "all" {
		query += fmt.Sprintf(` AND payment_status = $%d`, idx)
		args = append(args, f.PaymentStatus)
		idx++
	}
	if f.Search != "" {
		query += fmt.Sprintf(` AND (LOWER(order_code) LIKE $%d OR LOWER(customer_name) LIKE $%d OR LOWER(customer_phone) LIKE $%d)`, idx, idx, idx)
		args = append(args, "%"+strings.ToLower(f.Search)+"%")
		idx++
	}
	query += ` ORDER BY created_at DESC`

	rows, err := s.pool.Query(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	orders := []models.Order{}
	for rows.Next() {
		var o models.Order
		if err := rows.Scan(&o.ID, &o.OrderCode, &o.UserID, &o.CustomerName, &o.CustomerPhone, &o.CustomerContact, &o.ShippingAddress,
			&o.DeliveryMethod, &o.PaymentMethod, &o.PaymentStatus, &o.Status, &o.Subtotal, &o.ShippingFee, &o.Discount, &o.Total, &o.VoucherCode, &o.Memo, &o.CreatedAt, &o.UpdatedAt); err != nil {
			return nil, err
		}
		orders = append(orders, o)
	}
	for i := range orders {
		items, err := s.loadOrderItems(ctx, orders[i].ID)
		if err != nil {
			return nil, err
		}
		orders[i].Items = items
	}
	return orders, nil
}

func (s *PostgresStore) UpdateOrderStatus(ctx context.Context, id int, status, paymentStatus string) (*models.Order, error) {
	ct, err := s.pool.Exec(ctx,
		`UPDATE orders SET status = COALESCE(NULLIF($1, ''), status), payment_status = COALESCE(NULLIF($2, ''), payment_status), updated_at = NOW() WHERE id = $3`,
		status, paymentStatus, id,
	)
	if err != nil {
		return nil, err
	}
	if ct.RowsAffected() == 0 {
		return nil, ErrNotFound
	}
	return s.GetOrderByID(ctx, id)
}

func (s *PostgresStore) DeleteOrder(ctx context.Context, id int) error {
	ct, err := s.pool.Exec(ctx, `DELETE FROM orders WHERE id=$1`, id)
	if err != nil {
		return err
	}
	if ct.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}

// --- Dashboard ---

func (s *PostgresStore) GetDashboardStats(ctx context.Context) (*models.DashboardStats, error) {
	stats := &models.DashboardStats{
		OrdersByStatus:  map[string]int{},
		DatabaseBackend: s.BackendName(),
	}

	_ = s.pool.QueryRow(ctx, `SELECT COALESCE(SUM(total), 0), COUNT(*) FROM orders WHERE status != 'cancelled'`).Scan(&stats.TotalRevenue, &stats.TotalOrders)
	_ = s.pool.QueryRow(ctx, `SELECT COUNT(*) FROM orders WHERE status = 'pending'`).Scan(&stats.PendingOrders)
	_ = s.pool.QueryRow(ctx, `SELECT COUNT(*) FROM products`).Scan(&stats.TotalProducts)
	_ = s.pool.QueryRow(ctx, `SELECT COUNT(*) FROM users`).Scan(&stats.TotalUsers)

	rows, err := s.pool.Query(ctx, `SELECT status, COUNT(*) FROM orders GROUP BY status`)
	if err == nil {
		defer rows.Close()
		for rows.Next() {
			var st string
			var cnt int
			if rows.Scan(&st, &cnt) == nil {
				stats.OrdersByStatus[st] = cnt
			}
		}
	}

	recent, _ := s.ListOrders(ctx, OrderFilter{})
	if len(recent) > 8 {
		recent = recent[:8]
	}
	stats.RecentOrders = recent

	pRows, err := s.pool.Query(ctx, `SELECT id, category, emoji, name, spec, description, price, stock, image_url, is_active, is_featured, sold_count, created_at, updated_at FROM products ORDER BY sold_count DESC LIMIT 6`)
	if err == nil {
		defer pRows.Close()
		for pRows.Next() {
			var p models.Product
			if pRows.Scan(&p.ID, &p.Category, &p.Emoji, &p.Name, &p.Spec, &p.Description, &p.Price, &p.Stock, &p.ImageURL, &p.IsActive, &p.IsFeatured, &p.SoldCount, &p.CreatedAt, &p.UpdatedAt) == nil {
				stats.TopProducts = append(stats.TopProducts, p)
			}
		}
	}

	return stats, nil
}
