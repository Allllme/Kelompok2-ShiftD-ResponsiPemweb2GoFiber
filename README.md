# RuangBunyi
> Manajemen koleksi dan peminjaman alat musik untuk komunitas band/sanggar

---

## 📌 Informasi Kelompok
- **Nomor Kelompok:** Kelompok 2
- **Shift Praktikum:** Shift D

---

## 👥 Anggota Kelompok

| No | Nama Lengkap | NIM | Shift Awal | Shift Akhir | Jobdesk / Kontribusi | Link Video Penjelasan |
|---|---|---|---|---|---|---|
| 1 | Alma Maida Wirastuti | H1H024021 | Shift A | Shift D | CRUD Alat Musik & Autentikasi | [YouTube](https://youtu.be/AsbPJ9V_3gs) |
| 2 | Ramadhanu Isnaera Ahnaf Wibawa | H1H024061 | Shift C | Shift D | Autentikasi & CRUD Anggota | [YouTube](https://youtu.be/sxi7j3SRyQI) |
| 3 | Thufail Labib Asshidqi | H1H024037 | Shift A | Shift D | CRUD Peminjaman Alat | [YouTube](https://youtu.be/5NvFUQH8I3E) |

---

## 📖 Deskripsi Aplikasi
RuangBunyi adalah aplikasi web untuk membantu komunitas band atau sanggar mengelola koleksi alat musik dan peminjamannya. Pencatatan peminjaman yang masih manual membuat sulit diketahui siapa yang sedang membawa alat, kapan harus kembali, dan apakah stok masih tersedia. Pada RuangBunyi, anggota mengajukan peminjaman alat dan memantau statusnya (diajukan, dipinjam, dikembalikan, atau ditolak), sedangkan admin sanggar mengelola data alat dan anggota serta memproses peminjaman. Target pengguna adalah pengurus dan anggota komunitas band atau sanggar seni.

---

## ⚙️ Penjelasan Teknis

### 1. Teknologi (Tech Stack)
- **Backend:** Go dan Fiber v3
- **Frontend:** React (Vite) / JavaScript
- **Database:** MySQL (PostgreSQL didukung lewat `DB_DRIVER=postgres`)
- **Library / Package:** GORM, go-playground/validator, golang-jwt/jwt v5, bcrypt, Axios, React Router

### 2. Fitur Utama & Modul
- **Autentikasi & Otorisasi:** Registrasi, login, profil, logout dengan JWT. Role `admin` dan `anggota`, dibatasi middleware role.
- **Alat Musik:** CRUD data alat (jenis, kondisi, stok), pagination, dan pencarian berdasarkan jenis.
- **Anggota:** CRUD data keanggotaan sanggar.
- **Peminjaman Alat:** CRUD peminjaman dengan alur status `diajukan` → `dipinjam` → `dikembalikan` atau `ditolak`, serta filter berdasarkan status.

### 3. Skema Data Singkat
- `alat_musik` (1 : N) `peminjaman_alat`
- `anggota` (1 : N) `peminjaman_alat`
- `pengguna` (1 : 1) `anggota`

### 4. Ketentuan Teknis yang Dipenuhi
- Minimal 3 CRUD (Alat Musik, Anggota, Peminjaman Alat) dengan relasi dan `Preload` pada data peminjaman.
- Pagination, pencarian, dan filter pada daftar data.
- Autentikasi JWT dengan masa berlaku token, password di-hash dengan bcrypt.
- Dua role (`admin`, `anggota`). Akses di luar peran dijawab **403**, tanpa token dijawab **401**.
- Validasi di server dengan go-playground/validator, galat dijawab **422** per field.
- Middleware recover, logger, dan CORS.
- Frontend: halaman login, registrasi, dan CRUD. Respons 401 mengalihkan ke halaman login, dan pesan validasi server ditampilkan di form.

### 5. Format Respons API
Sukses:
```json
{ "sukses": true, "data": [], "meta": { "halaman": 1, "per_halaman": 10, "total": 0, "total_halaman": 0 } }
```
Galat umum:
```json
{ "sukses": false, "pesan": "Anda belum login" }
```
Galat validasi (422):
```json
{ "sukses": false, "pesan": "Data tidak valid", "galat": [ { "field": "nama", "pesan": "nama wajib diisi" } ] }
```

| Kode | Arti |
|---|---|
| 200 / 201 | Berhasil / data dibuat |
| 400 | Format permintaan atau ID tidak valid |
| 401 | Belum login atau token tidak valid |
| 403 | Peran tidak berwenang |
| 404 | Data tidak ditemukan |
| 409 | Konflik (mis. data masih dipakai relasi) |
| 422 | Validasi gagal |

### 6. Struktur Folder
```
.
├── backend/                 # Go Fiber v3
│   ├── cmd/api/             # titik masuk aplikasi
│   └── internal/            # config, database, model, repository, handler, middleware, router, validasi, auth
├── frontend/                # React (Vite)
│   └── src/                 # api, components, pages
├── Dockerfile
└── README.md
```

---

## 🌐 Deployment
Link Deploy: http://dd2.athafa.cloud/

---

**Akun Uji**

| Role | Email | Kata Sandi |
|---|---|---|
| admin | admin@ruangbunyi.test | Admin12345 |
| anggota | anggota@ruangbunyi.test | Anggota12345 |

---

## 📚 Dokumentasi API

| Method | Endpoint | Keterangan | Auth | Role |
|---|---|---|---|---|
| GET | `/api/status` | Cek layanan | Tidak | - |
| GET | `/api/alat-musik` | Daftar alat musik (pagination, `cari`, `jenis`) | Ya | semua |
| GET | `/api/alat-musik/:id` | Detail alat musik | Ya | semua |
| POST | `/api/alat-musik` | Tambah alat musik | Ya | admin |
| PUT | `/api/alat-musik/:id` | Ubah alat musik | Ya | admin |
| DELETE | `/api/alat-musik/:id` | Hapus alat musik | Ya | admin |
| POST | `/api/auth/registrasi` | Daftar akun baru (peran selalu `anggota`) | Tidak | - |
| POST | `/api/auth/login` | Login, menghasilkan JWT | Tidak | - |
| GET | `/api/auth/profil` | Profil akun yang login | Ya | semua |
| POST | `/api/auth/logout` | Logout (token dihapus di frontend) | Ya | semua |
| GET | `/api/anggota` | Daftar anggota (pagination, `cari`, `status`) | Ya | admin |
| GET | `/api/anggota/:id` | Detail anggota | Ya | admin |
| POST | `/api/anggota` | Tambah anggota | Ya | admin |
| PUT | `/api/anggota/:id` | Ubah anggota | Ya | admin |
| DELETE | `/api/anggota/:id` | Hapus anggota beserta akunnya | Ya | admin |
| GET | `/api/peminjaman` | Daftar peminjaman (filter `status`, pagination) | Ya | semua |
| GET | `/api/peminjaman/:id` | Detail peminjaman (anggota hanya miliknya) | Ya | semua |
| POST | `/api/peminjaman` | Ajukan peminjaman alat | Ya | anggota |
| PUT | `/api/peminjaman/:id` | Ubah pengajuan atau proses status | Ya | pemilik/admin |
| DELETE | `/api/peminjaman/:id` | Hapus pengajuan (admin dapat menghapus selain yang sedang dipinjam) | Ya | pemilik/admin |

>Anggota mengirim `alat_musik_id`, `jumlah`, dan `tanggal_rencana_kembali` (format `YYYY-MM-DD`) saat membuat atau mengubah pengajuan. Admin mengirim `status` saat memproses peminjaman: `dipinjam`, `ditolak`, atau `dikembalikan`. Persetujuan mengurangi stok alat dan pengembalian menambahnya kembali.

---

## 🚀 Panduan Instalasi Lokal

```bash
# Clone repository
git clone https://github.com/Allllme/Kelompok2-ShiftD-ResponsiPemweb2GoFiber.git
cd Kelompok2-ShiftD-ResponsiPemweb2GoFiber

# Backend
cd backend
cp .env.example .env
# Isi koneksi database dan JWT_SECRET di file .env
go mod download
go run ./cmd/api

# Frontend (terminal baru)
cd frontend
cp .env.example .env
npm install
npm run dev
```

Buka `http://localhost:5173`. Akun demo dibuat otomatis saat backend pertama kali jalan (lihat `SEED_*` di `.env`).

### Variabel Environment (backend/.env)

| Variabel | Keterangan | Contoh |
|---|---|---|
| `PORT` | Port server | `3000` |
| `DB_DRIVER` | `mysql` (bawaan) atau `postgres` | `mysql` |
| `DB_HOST`, `DB_PORT`, `DB_USER`, `DB_PASSWORD`, `DB_NAME` | Koneksi database | `127.0.0.1`, `3306`, `root`, ..., `ruangbunyi` |
| `DATABASE_URL` | Alternatif koneksi PostgreSQL (diutamakan bila diisi) | kosong |
| `DB_SSLMODE` | Mode SSL PostgreSQL | `disable` |
| `JWT_SECRET` | Teks acak minimal 32 karakter | wajib diisi |
| `JWT_TTL_MENIT` | Masa berlaku token (menit) | `120` |
| `FRONTEND_DIR` | Folder hasil build frontend | `../frontend/dist` |
| `SEED_*` | Email dan kata sandi akun demo admin dan anggota | lihat `.env.example` |

Berkas `.env` tidak ikut repository. Salin dari `.env.example`.

### Build Produksi

```bash
cd frontend
npm install
npm run build        # menghasilkan frontend/dist

cd ../backend
go build -o bin/api ./cmd/api
./bin/api            # melayani /api dan frontend dari satu port
```

Atau dengan Docker (berkas `Dockerfile` ada di root):

```bash
docker build -t ruangbunyi .
docker run -p 3000:3000 --env-file backend/.env ruangbunyi
```
