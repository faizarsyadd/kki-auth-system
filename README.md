# KKI Auth System

Aplikasi sistem autentikasi fullstack (Backend **Go**, Database **PostgreSQL**, Frontend **HTML/Bootstrap/JS via Nginx**) yang dijalankan sepenuhnya menggunakan **Docker Compose** tanpa langkah manual tambahan.

## Fitur Utama
- **Registrasi Pengguna:** Pendaftaran akun baru menggunakan email, username, dan password (minimal 6 karakter).
- **Login Fleksibel & Logout:** Masuk menggunakan **email atau username** beserta password, serta logout yang langsung menghapus sesi di database.
- **Halaman Profil Terproteksi:** Hanya dapat diakses oleh pengguna yang sudah login dan menampilkan informasi akun terkait.
- **Role-Based Access Control (`user` & `admin`):** Admin dapat melihat daftar seluruh pengguna beserta jumlah sesi aktifnya, sedangkan pengguna biasa ditolak oleh backend (`403 Forbidden`).
- **Auto-Migration & Auto-Seed Admin:** Skema database (`migrations/001_init.sql`) dan akun admin pertama dibuat otomatis saat backend dijalankan.
- **Batas Maksimal 2 Sesi Aktif:** Satu akun hanya diizinkan memiliki maksimal 2 sesi aktif secara bersamaan. Login ke-3 akan mengakhiri sesi paling lama secara otomatis.
- **Force Logout oleh Admin:** Admin dapat memaksa keluar pengguna lain sehingga seluruh sesi aktif pengguna tersebut langsung tidak berlaku.

## Cara Menjalankan Aplikasi
```bash
git clone https://github.com/faizarsyadd/kki-auth-system.git
cd kki-auth-system
cp .env.example .env
docker compose up -d --build
```
Setelah selesai:
- **Frontend:** `http://localhost:3000`
- **Backend:** `http://localhost:8080`
- **Health Check:** `http://localhost:8080/api/health`

### Kredensial Admin Pertama (Default dari `.env.example`)
- **Email:** `admin@kki.local`
- **Username:** `admin`
- **Password:** `Admin123!`

## Daftar Endpoint API
| Method | Endpoint | Akses | Deskripsi |
| --- | --- | --- | --- |
| `GET` | `/api/health` | Publik | Cek status backend |
| `POST` | `/api/auth/register` | Publik | Mendaftarkan pengguna baru (`role: user`) |
| `POST` | `/api/auth/login` | Publik | Login dengan email/username & password |
| `POST` | `/api/auth/logout` | Auth | Mengakhiri sesi aktif saat ini |
| `GET` | `/api/profile` | Auth | Mengambil data profil pengguna yang sedang login |
| `GET` | `/api/admin/users` | Admin | Melihat daftar seluruh pengguna & jumlah sesi aktif |
| `POST` | `/api/admin/users/{id}/force-logout` | Admin | Mengakhiri seluruh sesi aktif milik pengguna tertentu |

## Keputusan Teknis Penting
- **Stateful Session di PostgreSQL (bukan JWT stateless murni):** Dipilih agar batas maksimal 2 sesi dan fitur *force logout* dari admin dapat mencabut akses secara instan di setiap request melalui validasi tabel `sessions`.
- **Standar Library Go (`net/http` Go 1.26):** Menggunakan routing bawaan Go terbaru sehingga ringan, minim dependency eksternal, dan mudah dirawat.
- **Hashing Token Sesi:** Token acak (`crypto/rand`) dikirim ke klien, sedangkan yang disimpan di database adalah hash SHA-256 (`middleware.HashToken`) agar jika database bocor, token mentah tidak langsung dapat dipakai.

## Catatan Implementasi

1. **Bagaimana kata sandi disimpan dalam sistem Anda, dan mengapa Anda memilih cara tersebut?**
   Kata sandi tidak pernah disimpan dalam bentuk teks biasa, melainkan di-hash menggunakan algoritma `bcrypt` (`golang.org/x/crypto/bcrypt` dengan `bcrypt.DefaultCost`) pada fungsi `Register` di `backend/internal/handlers/auth_handler.go` dan `SeedAdmin` di `backend/internal/database/database.go`. `bcrypt` dipilih karena secara otomatis menyertakan *salt* acak per pengguna dan memiliki faktor biaya (*adaptive cost*) yang dirancang lambat untuk menahan serangan *brute-force*.

2. **Bagaimana sistem Anda mendefinisikan sebuah "sesi", dan pada berkas atau fungsi mana batas 2 sesi ditegakkan?**
   Sebuah sesi didefinisikan sebagai satu baris di tabel `sessions` (`backend/migrations/001_init.sql`) yang menyimpan `user_id`, `token_hash` (SHA-256 dari token acak 32-byte), `user_agent`, `ip_address`, `created_at`, dan `expires_at`. Batas maksimal 2 sesi ditegakkan secara atomik di dalam transaksi database pada fungsi `CreateSessionWithLimit` di `backend/internal/repository/auth_repo.go`: sistem membersihkan sesi kedaluwarsa, mengunci baris sesi aktif milik user dengan `FOR UPDATE` terurut dari `created_at ASC`, menghapus sesi terlama jika jumlahnya `>= 2`, lalu menyisipkan sesi baru.

3. **Apabila token atau sesi seorang pengguna dicuri, apa yang terjadi pada sistem Anda dan apa yang dapat dilakukan admin?**
   Selama token tersebut masih ada di tabel `sessions` dan belum melewati `expires_at`, penyerang dapat mengakses endpoint yang membutuhkan autentikasi (seperti `/api/profile`) karena middleware `RequireAuth` di `backend/internal/middleware/auth.go` memvalidasi hash token terhadap database. Sebagai tindakan mitigasi, admin dapat memanggil endpoint `POST /api/admin/users/{id}/force-logout` (atau klik tombol **Force Logout** di dashboard admin) yang menjalankan `DeleteAllSessionsByUserID` untuk menghapus seluruh sesi aktif pengguna tersebut, sehingga token yang dicuri langsung ditolak (`401 Unauthorized`) pada request berikutnya.

4. **Sebutkan dua kekurangan atau celah yang Anda sadari masih terdapat pada hasil kerja Anda.**
   Pertama, token autentikasi di sisi frontend masih disimpan di `localStorage` (`frontend/index.html`) sehingga berpotensi rentan terhadap serangan XSS dibandingkan penyimpanan menggunakan cookie `HttpOnly` + `Secure` + `SameSite`. Kedua, belum tersedia mekanisme *rate limiting* pada endpoint `/api/auth/login` dan `/api/auth/register` untuk mencegah percobaan *brute-force* berulang secara otomatis.

5. **Apabila diminta menambahkan fitur "pengguna dapat keluar dari seluruh perangkat sekaligus", bagian kode mana yang akan Anda ubah?**
   Saya akan menambahkan handler baru (misalnya `LogoutAll`) di `backend/internal/handlers/auth_handler.go` yang mengambil `user.ID` dari context (`middleware.UserContextKey`) lalu memanggil fungsi repository yang sudah tersedia yaitu `DeleteAllSessionsByUserID` di `backend/internal/repository/auth_repo.go`. Kemudian rute baru `POST /api/auth/logout-all` didaftarkan dengan `middleware.RequireAuth` di `backend/cmd/api/main.go`, serta ditambahkan satu tombol **Logout Semua Perangkat** di halaman profil pada `frontend/index.html`.

## Penggunaan AI
Pengembangan proyek ini dibantu menggunakan **Gemini dan claude** untuk perancangan struktur repositori, penyusunan boilerplate backend Go (termasuk logika transaksi batas 2 sesi), konfigurasi Docker Compose, antarmuka frontend Bootstrap, dan perapian dokumentasi `README.md`. Seluruh kode telah diuji dan dipahami cara kerjanya.