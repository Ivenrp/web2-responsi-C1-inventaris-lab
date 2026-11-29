# Inventaris Laboratorium
> Aplikasi web untuk mengelola data barang, kategori, dan peminjaman di laboratorium.

---

## 📌 Informasi Kelompok
- **Nomor Kelompok:** Kelompok C1
- **Shift Praktikum:** [isi shift]

---

## 👥 Anggota Kelompok

| No | Nama Lengkap | NIM | Shift Awal | Shift Akhir | Jobdesk / Kontribusi | Link Video Penjelasan |
|---|---|---|---|---|---|---|
| 1 | Iven Rival Pangestu | H1H024013 | A | C | CRUD Kategori + autentikasi & middleware (register, login, profil, logout, JWT, role). Endpoint `/api/kategori/*`, `/api/auth/*`; halaman `kategori.html`, `login.html`, `register.html` | [YouTube](https://...) |
| 2 | Alfian Iskandar Zulkarnain | H1H024034 | A | C | CRUD Barang (relasi ke Kategori dengan Preload). Endpoint `/api/barang/*`; halaman `dashboard.html` | [YouTube](https://...) |
| 3 | Windi Sulaiman Ismansa | H1H024005 | A | C | CRUD Peminjaman (relasi ke Barang & User, pagination + filter status). Endpoint `/api/peminjaman/*`; halaman `peminjaman.html` | [YouTube](https://...) |

---

## 📖 Deskripsi Aplikasi
**Inventaris Laboratorium** membantu pengelola lab mencatat barang, mengelompokkannya per kategori, dan memantau peminjaman barang oleh mahasiswa. Admin mengelola kategori dan barang serta menyetujui, menolak, atau menandai pengembalian peminjaman. Mahasiswa dapat melihat barang, mengajukan peminjaman, dan melihat peminjaman miliknya sendiri.

Dibuat untuk Responsi Praktikum Pemrograman Web 2, Teknik Komputer, UNSOED.

---

## 🌐 Deployment

- **Frontend:** https://cc1.athafa.cloud/
- **Backend API:** https://cc1.athafa.cloud/api (cek: `GET /api/status`)
- **Video presentasi (YouTube, Public/Unlisted):** [belum diunggah](https://...)

### Akun Uji (Demo)

| Role | Email | Password |
|---|---|---|
| admin | admin@unsoed.ac.id | diberikan lewat form pengumpulan / laporan |
| mahasiswa | amba.imut@mhs.unsoed.ac.id | `amba.imut@mhs.unsoed.ac.id` |

---

## ⚙️ Penjelasan Teknis

### 1. Teknologi (Tech Stack)
- **Backend:** Go + Fiber v3
- **Frontend:** HTML, CSS, JavaScript (vanilla)
- **Database:** MySQL / MariaDB
- **ORM:** GORM
- **Library / Package:** go-playground/validator, golang-jwt/jwt v5, bcrypt (`golang.org/x/crypto`), godotenv

### 2. Fitur Utama & Modul
- **Autentikasi & Otorisasi:** registrasi, login, profil, logout; JWT dengan masa kedaluwarsa; 2 role (`admin`, `mahasiswa`) dengan middleware `AuthRequired` dan `HanyaPeran`. Registrasi publik selalu menghasilkan role `mahasiswa`.
- **Kategori:** CRUD kategori barang (mis. Elektronik, Alat Ukur). Kategori yang masih dipakai barang tidak dapat dihapus.
- **Barang:** CRUD barang dengan relasi ke Kategori (`Preload`), pagination, pencarian, dan filter kategori.
- **Peminjaman:** pengajuan, persetujuan/penolakan/pengembalian oleh admin, relasi ke Barang & User (`Preload`), pagination, dan filter status.

Hak akses:
- **admin:** kelola kategori, kelola barang, approve/reject/kembalikan peminjaman
- **mahasiswa:** lihat barang, ajukan dan lihat peminjaman miliknya sendiri

### 3. Skema Data Singkat
- `kategori` (1 : N) `barang`
- `barang` (1 : N) `peminjaman`
- `users` (1 : N) `peminjaman`

### 4. Struktur Proyek

```
backend/
  cmd/api/main.go        -> entry point server
  cmd/seed/main.go       -> seeder akun admin pertama & data demo
  internal/
    config/              -> load .env, koneksi DB, migrasi
    model/               -> struct GORM (User, Kategori, Barang, Peminjaman)
    dto/                 -> request body + validasi
    handler/             -> logic tiap endpoint
    middleware/          -> auth JWT & role check
    router/              -> daftar semua route
    utils/               -> response helper, JWT helper, validator helper
frontend/
  index.html, login.html, register.html,
  dashboard.html (barang), kategori.html, peminjaman.html
  css/style.css
  js/ (config, api helper, navbar)
```

---

## 🚀 Panduan Instalasi Lokal

### Backend

```bash
# Clone repository
git clone <URL_REPOSITORY>
cd web2-responsi-C1-inventaris-lab/backend

# Konfigurasi environment
cp .env.example .env
# edit .env: isi DB_PASSWORD dan JWT_SECRET (string acak & panjang), dll.

# Install dependensi & jalankan server
go mod tidy
go run ./cmd/api
```

Server berjalan di `http://localhost:3000` (atau sesuai `PORT`/`APP_PORT` di `.env`).
Cek: `GET http://localhost:3000/api/status` harus membalas `200`.

### Buat akun admin pertama

Registrasi publik (`/api/auth/register`) selalu membuat akun role `mahasiswa`. Untuk membuat admin pertama, jalankan seeder dan ikuti prompt nama, email, dan password:

```bash
go run ./cmd/seed
```

Untuk data contoh (akun admin & mahasiswa, kategori, barang, peminjaman):

```bash
SEED_PASSWORD='password-kuat-anda' go run ./cmd/seed --demo
```

Jika `SEED_PASSWORD` tidak diisi, password default adalah `password123`. Aman dijalankan berulang kali, tetapi jangan dipakai di database produksi dengan password default.

### Frontend

```bash
cd ../frontend
npx serve . -l 5500   # port 5500 supaya cocok dengan CORS (FRONTEND_URL)
```

Edit `frontend/js/config.js` untuk mengarahkan `API_BASE_URL` ke backend (contoh lokal: `http://localhost:3000/api`).

---

## 📚 Dokumentasi API

Format respons konsisten:

```json
{ "success": true, "message": "...", "data": {...}, "meta": {...} }
```

atau saat error:

```json
{ "success": false, "message": "...", "errors": {...} }
```

Header untuk endpoint yang butuh login: `Authorization: Bearer <token>`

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
| DELETE | `/api/peminjaman/:id` | Batalkan/hapus peminjaman | ✔ | admin, atau pemilik (jika status masih `diajukan`) |

---

## 🔒 Catatan Keamanan

- Password di-hash dengan bcrypt dan tidak pernah dikembalikan di respons (`json:"-"` di model User).
- JWT punya masa kedaluwarsa (`JWT_EXP_HOURS` di `.env`, default 24 jam).
- Role admin tidak bisa dibuat lewat endpoint publik, hanya lewat `cmd/seed` atau diubah manual di database.
- `.env` tidak ikut di-commit (lihat `.gitignore`).
