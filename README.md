# 🇻🇳 Alan Shop — Full-Stack E-Commerce (Vue.js 3 + Go + Neon + Vercel)

Website thương mại điện tử chuyên đặc sản Việt Nam (**艾倫專業越南代購**), được xây dựng theo kiến trúc tách biệt **Frontend (Vue 3 + Tailwind CSS + Pinia)** và **Backend (Go + Gin + pgx/v5)**, sẵn sàng deploy miễn phí lên **Vercel** + **Neon PostgreSQL**.

## Kiến trúc thư mục

```text
Alan-Shop/
├── frontend/               # Vue 3 + Vite + Pinia + Vue Router + Tailwind CSS
│   ├── public/images/      # 52 ảnh sản phẩm đã trích xuất
│   └── src/
│       ├── components/     # Navbar, CartDrawer, ProductCard, ProductModal, Toast
│       ├── views/          # Home, Checkout, TrackOrder, Login, Register, Profile
│       ├── views/admin/    # Admin Portal (Dashboard, Products, Orders, Users RBAC)
│       ├── stores/         # Pinia stores (auth, cart, ui)
│       └── services/api.js # HTTP Client kết nối Go API
├── backend/                # Go Backend API
│   ├── cmd/server/         # Standalone HTTP server (local / Docker / Render)
│   ├── internal/           # config, database (Neon PG + Memory fallback), handlers, middleware, models, router
│   └── migrations/         # 001_init.sql (PostgreSQL schema)
├── api/index.go            # Vercel Go Serverless Function entrypoint (/api/*)
└── vercel.json             # Cấu hình deploy trọn gói FE + BE lên Vercel
```

## Tài khoản Demo (tự động seed khi khởi chạy)

| Vai trò | Email | Mật khẩu | Quyền hạn |
| :--- | :--- | :--- | :--- |
| **Admin** | `admin@alanshop.com` | `Admin@123` | Toàn quyền: Dashboard, Sản phẩm, Đơn hàng, Phân quyền User |
| **Staff** | `staff@alanshop.com` | `Staff@123` | Quản lý Đơn hàng, Sản phẩm (không quản lý User / không xóa) |
| **Customer** | `customer@alanshop.com` | `Customer@123` | Mua hàng, Thanh toán, Xem lịch sử đơn hàng cá nhân |

## Chạy Local (Development)

```powershell
# 1. Chạy Go Backend (port 8080)
# (Copy .env.example -> .env và dán DATABASE_URL của Neon nếu muốn nối DB thật)
go run ./backend/cmd/server

# 2. Chạy Vue.js Frontend (port 5173, tự động proxy /api -> localhost:8080)
cd frontend
npm install
npm run dev
```

## Deploy miễn phí lên Vercel + Neon PostgreSQL

1. Push code lên GitHub (`git push origin main`).
2. Vào [https://vercel.com/new](https://vercel.com/new) -> Import repository `Alan-Shop`.
3. Vào tab **Storage** trên Vercel (hoặc tạo DB tại [https://console.neon.tech](https://console.neon.tech)) để kết nối **Neon PostgreSQL**.
4. Thêm Environment Variables trên Vercel:
   - `DATABASE_URL`: Chuỗi kết nối Neon PostgreSQL (`postgresql://...sslmode=require`)
   - `JWT_SECRET`: Một chuỗi bí mật ngẫu nhiên bất kỳ
   - `APP_ENV`: `production`
5. Bấm **Deploy** -> Vercel sẽ cấp domain miễn phí (`https://alan-shop.vercel.app`), tự động chạy cả Vue.js Frontend và Go Backend (`/api/*`), đồng thời Go backend sẽ **tự động tạo bảng và seed 61 sản phẩm** vào Neon PostgreSQL ngay lần gọi đầu tiên!
