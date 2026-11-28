# Inventaris Laboratorium

Aplikasi web manajemen inventaris laboratorium (backend Go Fiber v3 + frontend HTML/CSS/JS vanilla).
Dibuat untuk Responsi Praktikum Pemrograman Web 2 — Teknik Komputer, UNSOED.

## Anggota & Job Desk

| Nama | NIM | Job Desk | Endpoint / Halaman yang dikerjakan |
|---|---|---|---|
| Iven Rival Pangestu | H1H024013 | CRUD Kategori + autentikasi & middleware (register, login, profil, logout, JWT, role) | `/api/kategori/*`, `/api/auth/*`, halaman `kategori.html`, `login.html`, `register.html` |
| Alfian Iskandar Zulkarnain | H1H024034 | CRUD Barang (relasi ke Kategori dengan Preload) | `/api/barang/*`, halaman `dashboard.html` |
| Windi Sulaiman Ismansa | H1H024005 | CRUD Peminjaman (relasi ke Barang & User, pagination + filter status) | `/api/peminjaman/*`, halaman `peminjaman.html` |

> Isi NIM Alfian & Windi yang benar sebelum pengumpulan. Pembagian ini memberi tiap anggota satu CRUD; autentikasi, deployment, dan integrasi akhir dikerjakan bersama.
> Setiap anggota wajib mengerjakan kode dan membuat commit melalui akun GitHub masing-masing.

## Teknologi

| Bagian | Teknologi |
|---|---|
| Backend | Go + Fiber v3 |
| ORM | GORM |
| Database | MySQL / MariaDB |
| Validasi & Auth | go-playground/validator, golang-jwt/jwt v5, bcrypt |
| Frontend | HTML, CSS, JavaScript (vanilla) |

## Tema & Resource

**Inventaris Laboratorium** — mengelola data barang lab, kategori barang, dan peminjaman barang oleh mahasiswa.

3 resource CRUD utama:
1. **Kategori** — kategori barang (mis. Elektronik, Alat Ukur)
2. **Barang** — punya relasi `belongs to` ke Kategori (ditampilkan dengan `Preload`)
3. **Peminjaman** — punya relasi ke Barang & User (ditampilkan dengan `Preload`), punya pagination + filter status

2 role:
- **admin** — kelola kategori, kelola barang, approve/reject/kembalikan peminjaman
- **mahasiswa** — lihat barang, ajukan & lihat peminjaman miliknya sendiri

## Cara Menjalankan (Lokal)

### Backend

```bash
cd backend
cp .env.example .env
# edit .env: isi DB_PASSWORD, JWT_SECRET (string acak & panjang), dll.

go mod tidy
go run ./cmd/api
```

Server berjalan di `http://localhost:3000` (atau sesuai `APP_PORT`/`PORT` di `.env`).
Cek: `GET http://localhost:3000/api/status` harus membalas `200`.

### Buat akun admin pertama

Registrasi publik (`/api/auth/register`) selalu membuat akun role `mahasiswa` (sesuai ketentuan soal: registrasi publik tidak boleh bisa memilih role admin). Untuk membuat admin pertama, jalankan seeder:

```bash
cd backend
go run ./cmd/seed
```

Ikuti prompt untuk isi nama, email, password admin.

Untuk data contoh (akun admin & mahasiswa, kategori, barang, peminjaman), jalankan:

```bash
go run ./cmd/seed --demo   # password default: password123, ganti lewat env SEED_PASSWORD
```

Aman dijalankan berulang kali. Jangan dipakai di database produksi.

### Frontend

Buka folder `frontend/` dengan live server apa saja (VS Code Live Server, `npx serve`, dll), misalnya:

```bash
cd frontend
npx serve . -l 5500   # port 5500 supaya cocok dengan CORS (FRONTEND_URL)
```

Edit `frontend/js/config.js` untuk mengarahkan `API_BASE_URL` ke backend (default: `http://localhost:3000/api`).

## Akun Uji (Demo)

Akun berikut dibuat oleh seeder demo. Password default-nya `password123`, atau nilai `SEED_PASSWORD` jika environment variable itu diatur.

| Role | Email | Password |
|---|---|---|
| admin | admin@unsoed.ac.id | `password123` |
| mahasiswa | mahasiswa@unsoed.ac.id | `password123` |

## Deployment & Video Presentasi

Isi URL aktif sebelum pengumpulan:

- Frontend produksi: belum di-deploy
- Backend API produksi: belum di-deploy
- Video presentasi YouTube (Public/Unlisted): belum diunggah

## Dokumentasi API

Format respons konsisten:
```json
{ "success": true, "message": "...", "data": {...}, "meta": {...} }
```
atau saat error:
```json
{ "success": false, "message": "...", "errors": {...} }
```

| Method | Endpoint | Keterangan | Auth | Role |
|---|---|---|---|---|
| GET | `/api/status` | Cek API hidup | - | - |
| POST | `/api/auth/register` | Registrasi (selalu role mahasiswa) | - | - |
| POST | `/api/auth/login` | Login, dapat JWT | - | - |
| GET | `/api/auth/profile` | Lihat profil sendiri | ✔ | semua |
| POST | `/api/auth/logout` | Logout (hapus token di client) | ✔ | semua |
| GET | `/api/kategori` | Daftar kategori | ✔ | semua |
| GET | `/api/kategori/:id` | Detail kategori | ✔ | semua |
| POST | `/api/kategori` | Tambah kategori | ✔ | admin |
| PUT | `/api/kategori/:id` | Edit kategori | ✔ | admin |
| DELETE | `/api/kategori/:id` | Hapus kategori | ✔ | admin |
| GET | `/api/barang?page=&per_page=&search=&kategori_id=` | Daftar barang (pagination + search + filter) | ✔ | semua |
| GET | `/api/barang/:id` | Detail barang | ✔ | semua |
| POST | `/api/barang` | Tambah barang | ✔ | admin |
| PUT | `/api/barang/:id` | Edit barang | ✔ | admin |
| DELETE | `/api/barang/:id` | Hapus barang | ✔ | admin |
| GET | `/api/peminjaman?page=&per_page=&status=` | Daftar peminjaman (pagination + filter status) | ✔ | semua (mahasiswa hanya lihat miliknya) |
| GET | `/api/peminjaman/:id` | Detail peminjaman | ✔ | semua (dengan cek kepemilikan) |
| POST | `/api/peminjaman` | Ajukan peminjaman | ✔ | semua |
| PUT | `/api/peminjaman/:id/status` | Approve/reject/kembalikan | ✔ | admin |
| DELETE | `/api/peminjaman/:id` | Batalkan/hapus peminjaman | ✔ | admin, atau pemilik (kalau masih status `diajukan`) |

Header untuk endpoint yang butuh login: `Authorization: Bearer <token>`

## Checklist Sebelum Deployment

- [ ] `GET /api/status` di URL produksi membalas 200
- [ ] Frontend produksi memanggil URL API produksi (edit `js/config.js`), bukan localhost
- [ ] CORS backend (`FRONTEND_URL` di `.env`) diarahkan ke URL frontend produksi
- [ ] Frontend & backend pakai HTTPS
- [ ] Database produksi tersambung, migrasi (auto-migrate) sudah jalan
- [ ] `JWT_SECRET` di hosting adalah string acak & panjang (bukan nilai default di `.env.example`)
- [ ] Hosting baca port dari `PORT` (banyak hosting pakai ini, bukan `APP_PORT`) — kode sudah handle keduanya
- [ ] Versi Go di hosting sesuai `go.mod` (Fiber v3 terbaru bisa minta Go lebih baru dari 1.23)
- [ ] Sudah tes registrasi, login, 3 CRUD, dan penolakan role (403) dari URL produksi — termasuk di jendela incognito

## Struktur Proyek

```
backend/
  cmd/api/main.go        -> entry point server
  cmd/seed/main.go        -> seeder akun admin pertama
  internal/
    config/               -> load .env, koneksi DB, migrasi
    model/                 -> struct GORM (User, Kategori, Barang, Peminjaman)
    dto/                    -> request body + validasi
    handler/                -> logic tiap endpoint
    middleware/             -> auth JWT & role check
    router/                 -> daftar semua route
    utils/                  -> response helper, JWT helper, validator helper
frontend/
  index.html, login.html, register.html,
  dashboard.html (barang), kategori.html, peminjaman.html
  css/style.css
  js/ (config, api helper, navbar)
```

## Catatan Keamanan

- Password di-hash dengan bcrypt, tidak pernah dikembalikan di response (`json:"-"` di model User).
- JWT punya masa kedaluwarsa (`JWT_EXP_HOURS` di `.env`, default 24 jam).
- Role admin **tidak bisa** dibuat lewat endpoint publik — hanya lewat `cmd/seed` atau diubah manual di database.
- `.env` tidak ikut di-commit (lihat `.gitignore`).
