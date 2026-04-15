# Dont-Miss-Passwd

Công cụ mã hóa mật khẩu sử dụng thuật toán Argon2id, hỗ trợ cả phiên bản Web và Desktop (Native Windows).

## Cấu trúc thư mục (Standardized Layout)

```text
.
├── cmd/
│   ├── desktop/   # Mã nguồn ứng dụng Desktop (Wails + Svelte/Vite)
│   └── web/       # Mã nguồn ứng dụng Web (Go Standard Library)
├── internal/      # Logic xử lý chung (Crypto, Handlers)
├── web/           # Assets (CSS/Templates) cho phiên bản Web
└── go.mod         # Quản lý dependencies Go
```

## Hướng dẫn sử dụng

### 1. Phiên bản Desktop (Wails)
Yêu cầu: [Wails CLI](https://wails.io/docs/gettingstarted/installation)

```bash
cd cmd/desktop
wails dev
```
Hoặc build file `.exe`:
```bash
wails build
```

### 2. Phiên bản Web
```bash
go run cmd/web/main.go
```
Truy cập tại: `http://localhost:8080`

## Bảo mật
Ứng dụng sử dụng Argon2id - thuật toán chiến thắng trong Password Hashing Competition (PHC).
- **Deterministic Mode**: Cho phép tạo ra cùng một mã băm nếu cùng `master_key` và `hint`.
- **Pepper (Master Key)**: Lớp bảo vệ bổ sung giúp tăng độ khó cho việc phá mã.

---
Vibing chilling by me with AI
