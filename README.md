# COMITHRIFT Backend API (`be-comithrift`)

REST API backend untuk platform **COMITHRIFT** — aplikasi web pemasaran dan penjualan pakaian bekas (satu stok per item) yang terintegrasi dengan program donasi **“Tebar Cinta”** untuk satu yayasan.

Backend ini menjadi satu-satunya jalur baca/tulis data produk, pesanan, dan donasi, serta dilengkapi autentikasi JWT Supabase, kontrol akses berbasis peran (RBAC), integrasi pembayaran **Midtrans Snap (Sandbox)**, dan dokumentasi interaktif **Swagger UI**.

---

## Anggota Kelompok

Program Studi **D4 Teknik Informatika**, Universitas Logistik dan Bisnis Internasional (ULBI) — Mata Kuliah **Keamanan Sistem Informasi (TI42365)**

| No | Nama Lengkap | NPM | Peran Proyek |
| --- | --- | --- | --- |
| 1 | Rafli Mochamad Ramadhan | `714240059` | Backend Developer (`be-comithrift`) |
| 2 | Aditya Firmansyah | `714240015` | Frontend Developer (`proyek3`) |

---

## Teknologi & Dependensi Utama

Berdasarkan `go.mod`:

- **Bahasa:** Go `1.26.1`
- **Web Framework:** Go Fiber `v2.52.16`
- **ORM & Driver DB:** GORM `v1.31.2` + `gorm.io/driver/postgres v1.6.3`
- **Basis Data, Auth & Storage:** Supabase (PostgreSQL, Supabase Auth JWT ES256/HS256, Storage)
- **Validasi Input:** `github.com/go-playground/validator/v10 v10.30.6`
- **JWT Verification:** `github.com/golang-jwt/jwt/v5 v5.3.1`
- **Payment Gateway:** `github.com/midtrans/midtrans-go v1.3.8` (Sandbox + verifikasi signature SHA-512)
- **Dokumentasi API:** `github.com/gofiber/swagger v1.1.1` & `swaggo/swag v1.16.6`
- **Env Loader:** `github.com/joho/godotenv v1.5.1`
- **Testing:** `stretchr/testify v1.11.1` & `DATA-DOG/go-sqlmock v1.5.2`

---

## Role Pengguna

1. **Publik (Pembeli / Donatur):** Melihat katalog produk, detail produk, ringkasan transparansi donasi, dan membuat pesanan/donasi langsung tanpa login.
2. **Relawan:** Mengelola data produk (kurasi, tambah, ubah, hapus produk yang belum terjual/dipesan) melalui panel Relawan dengan token JWT valid.
3. **Admin:** Memiliki seluruh hak akses Relawan ditambah persetujuan produk, daftar & pembaruan status pesanan, pencatatan penyaluran donasi, serta rekapitulasi keuangan/donasi.

---

## Struktur Direktori

```text
be-comithrift/
├── cmd/api/main.go          # Entry point server Fiber, middleware, & routing
├── internal/
│   ├── config/              # Loader konfigurasi environment variable
│   ├── db/                  # Koneksi PostgreSQL, AutoMigrate, & seed data dummy dev
│   ├── handlers/            # HTTP handler (produk, pesanan, donasi, rekap, midtrans, dev, healthz)
│   ├── middleware/          # VerifyJWT (ES256 JWKS / HS256), RequireRole, RespondError
│   ├── models/              # Model GORM (tabel database)
│   └── services/            # Logika bisnis & transaksi database atomik
├── migrations/              # File migrasi SQL up/down
├── docs/                    # Dokumentasi OpenAPI / Swagger
├── postman/                 # Koleksi pengujian API Postman
├── .env.example             # Template environment variable (tanpa secret asli)
├── .gitignore
├── go.mod
└── go.sum
```

---

## Instalasi & Konfigurasi

1. **Clone repository:**
   ```bash
   git clone <URL_REPO_BE_COMITHRIFT>
   cd be-comithrift
   ```
2. **Unduh dependensi Go:**
   ```bash
   go mod download
   ```
3. **Siapkan file environment (`.env`):**
   Salin `.env.example` menjadi `.env`, lalu isi nilai konfigurasi lokal/sandbox:
   ```powershell
   Copy-Item .env.example .env
   ```
   Variabel penting pada `.env.example`:
   - `PORT` — default `8080`
   - `ENV` — `development` (lokal) atau `production` (deploy)
   - `DATABASE_URL` — connection string PostgreSQL Supabase (role non-anon untuk backend)
   - `SUPABASE_PROJECT_URL` — URL project Supabase (untuk JWKS ES256)
   - `SUPABASE_JWT_SECRET` — secret JWT Supabase (HS256 legacy/test)
   - `CORS_ALLOWED_ORIGINS` — origin frontend yang diizinkan (pisahkan koma jika lebih dari satu)
   - `LOG_LEVEL` — level logging (mis. `info`)
   - `MIDTRANS_SERVER_KEY`, `MIDTRANS_CLIENT_KEY`, `MIDTRANS_IS_PRODUCTION` — kredensial Midtrans Sandbox

> **Peringatan Keamanan:** Jangan pernah meng-commit file `.env`, password database, JWT secret, token autentikasi, atau private key ke Git. Pastikan `.env` selalu terdaftar di `.gitignore`.

---

## Database & Migrasi

Tabel utama yang dikelola aplikasi:

| Tabel | Keterangan |
| --- | --- |
| `produk` | Katalog pakaian bekas beserta harga, ukuran, kondisi, kategori, foto, status, dan catatan admin |
| `pesanan` | Transaksi checkout & donasi langsung (kode pesanan, pembeli, kontak WA, total, nominal donasi, status, token/URL Midtrans) |
| `item_pesanan` | Relasi item produk pada setiap pesanan |
| `penyaluran_donasi` | Riwayat penyaluran dana donasi oleh Admin (`nominal <= saldo tersedia`) |
| `profil_pengguna` | Profil staf (`id_pengguna` UUID dari Supabase Auth, `nama`, `peran`: `Admin` / `Relawan`) — **tidak menyimpan password** |
| `info_program` | Informasi program donasi “Tebar Cinta” |

Saat server dijalankan, `db.AutoMigrate(gormDB)` otomatis menyinkronkan skema database. Jika `ENV=development`, `db.SeedData(gormDB)` akan mengisi data produk/akun dummy fiktif untuk pengujian lokal. File SQL migrasi referensi juga tersedia di folder `migrations/`.

---

## Cara Menjalankan

### 1. Menjalankan Server API
```powershell
go run cmd/api/main.go
```
Server berjalan di `http://localhost:8080`.

### 2. Endpoint Utility & Dokumentasi
- **Health Check:** `GET http://localhost:8080/healthz`
- **Swagger UI:** `http://localhost:8080/swagger/index.html`

### 3. Menjalankan Pengujian Otomatis (Unit Test)
```powershell
go test ./...
```
Untuk verifikasi build dan static check:
```powershell
go build ./...
go vet ./...
```

---

## Daftar Endpoint & Access Control Matrix (RBAC)

| Method & Endpoint | Publik | Relawan | Admin | Keterangan |
| --- | :---: | :---: | :---: | --- |
| `GET /healthz` | Ya | Ya | Ya | Pengecekan status server |
| `GET /api/produk` | Ya | Ya | Ya | Daftar katalog produk (filter `kategori`, `ukuran`, `status`) |
| `GET /api/produk/:id` | Ya | Ya | Ya | Detail satu produk |
| `POST /api/pesanan` | Ya | Ya | Ya | Checkout atomik / donasi langsung (`items: []`, min. Rp 1.000) |
| `GET /api/donasi/ringkasan` | Ya | Ya | Ya | Ringkasan transparansi donasi & riwayat penyaluran |
| `POST /api/midtrans/notification` | Webhook | — | — | Notifikasi pembayaran Midtrans (verifikasi signature SHA-512) |
| `GET /api/dev/tokens` | Dev Only | — | — | Token uji lokal **hanya aktif saat `ENV=development`** |
| `POST /api/admin/produk` | `401` | Ya | Ya | Tambah produk baru |
| `PATCH /api/admin/produk/:id` | `401` | Ya | Ya | Ubah data/status produk |
| `DELETE /api/admin/produk/:id` | `401` | Ya | Ya | Hapus produk yang tidak sedang dipesan |
| `PATCH /api/admin/produk/:id/persetujuan` | `401` | `403` | Ya | Persetujuan/penolakan produk kurasi |
| `GET /api/admin/pesanan` | `401` | `403` | Ya | Daftar seluruh pesanan (filter `status`) |
| `PATCH /api/admin/pesanan/:id/status` | `401` | `403` | Ya | Pembaruan status pesanan (state machine atomik) |
| `POST /api/admin/donasi/penyaluran` | `401` | `403` | Ya | Pencatatan penyaluran donasi (`nominal <= saldo`) |
| `GET /api/admin/rekap` | `401` | `403` | Ya | Rekapitulasi penjualan, pesanan, dan donasi |

---

## Akun Dummy untuk Pengujian

Seluruh pengujian menggunakan **akun dan data dummy** (bukan data asli). Tidak ada password plaintext yang dicantumkan pada repository ini.

Saat berjalan di lingkungan lokal (`ENV=development`), profil dummy dan token JWT pengujian dapat diperoleh otomatis melalui endpoint:

```http
GET http://localhost:8080/api/dev/tokens
```

Profil dummy yang dibuat otomatis di tabel `profil_pengguna`:

| Peran | UUID Dummy | Nama Profil |
| --- | --- | --- |
| **Admin** | `00000000-0000-0000-0000-000000000001` | `Admin Fiktif COMITHRIFT` |
| **Relawan** | `00000000-0000-0000-0000-000000000002` | `Relawan Fiktif COMITHRIFT` |

> Untuk pengujian login email/password melalui **Supabase Auth**, gunakan akun dummy yang dibuat secara lokal di dashboard Supabase (kredensial diserahkan secara terpisah saat pengujian, tidak disimpan di Git).

---

## Ringkasan Kontrol Keamanan

- **Autentikasi:** Verifikasi JWT Supabase menggunakan algoritma **ES256 (JWKS)** dan **HS256** pada middleware `VerifyJWT`.
- **Otorisasi (RBAC):** Validasi peran **di sisi server** (`RequireRole`) dengan pengecekan langsung ke tabel `profil_pengguna` (`401` tanpa/token tidak valid, `403` peran tidak berwenang).
- **Perlindungan Data:** Tabel aplikasi tidak menyimpan kolom password; pengelolaan kredensial & hashing sepenuhnya ditangani Supabase Auth.
- **Validasi Input & Anti-SQLi:** Validasi struct melalui `go-playground/validator` dan seluruh query menggunakan *parameterized query* GORM.
- **Error Handling Aman:** Response error JSON menggunakan format konsisten melalui `RespondError` & `MapServiceError` tanpa mengungkap stack trace atau detail SQL.
- **Logging:** Middleware `logger.New()` merekam request/response HTTP tanpa mencetak password, token JWT, atau secret.
- **Integrasi Pembayaran:** Webhook Midtrans memverifikasi signature SHA-512 dari server key.

---

## Versi & Audit Keamanan (KSI)

- **`v1.0-audit`:** Baseline audit internal keamanan aplikasi — **LKM 06 (30 Desember 2026)**.
- **`v1.1-final`:** Versi akhir setelah perbaikan temuan dan *retesting* — **Tugas Besar / AAS (6 Januari 2027)**.
