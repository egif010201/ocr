# Product Requirements Document (PRD) — OCR API Platform

| Field | Value |
|---|---|
| **Nama Produk** | OCR API Platform (kerja: *OcrFlow*) |
| **Versi Dokumen** | 1.0 |
| **Tanggal** | 5 Juni 2026 |
| **Status** | Draft |
| **Pemilik** | (isi nama Anda) |

---

## 1. Ringkasan Eksekutif

OCR API Platform adalah layanan berbasis web yang memungkinkan pengguna mengunggah gambar/dokumen dan mengekstrak teks darinya menggunakan **Tesseract OCR**. Pengguna dapat mendaftar, login (termasuk via Google), membuat **API key**, mengakses **OCR REST API** secara terprogram, **menyesuaikan format JSON** hasil OCR, serta melihat **riwayat** hasil pemrosesan.

Sistem berjalan sepenuhnya di atas **Docker** dengan arsitektur frontend **Next.js** dan backend **Golang**.

---

## 2. Latar Belakang & Masalah

Banyak developer dan bisnis membutuhkan kemampuan ekstraksi teks dari gambar (struk, KTP, faktur, dokumen scan) tanpa harus membangun dan memelihara infrastruktur OCR sendiri. Tesseract adalah engine OCR open-source yang andal, tetapi:

- Sulit dipasang dan dikonfigurasi konsisten di berbagai environment.
- Tidak menyediakan API siap pakai, autentikasi, kuota, maupun riwayat.
- Tidak ada UI untuk mengelola hasil dan kredensial.

**Solusi:** membungkus Tesseract menjadi layanan API yang terkelola, aman, dan mudah diintegrasikan, lengkap dengan dashboard pengguna.

---

## 3. Tujuan & Sasaran

### 3.1 Tujuan Produk
- Menyediakan API OCR yang mudah diakses dengan API key.
- Memberi pengguna kontrol penuh atas format output JSON.
- Menyediakan dashboard untuk mengelola key, melihat riwayat, dan kuota.

### 3.2 Sasaran Terukur (Success Metrics)
| Metrik | Target |
|---|---|
| Waktu pemrosesan OCR (gambar 1MB, single page) | < 5 detik (p95) |
| Uptime API | ≥ 99.5% |
| Akurasi OCR (dokumen cetak bahasa Inggris/Indonesia) | ≥ 90% pada dataset uji internal |
| Waktu onboarding (daftar → API call pertama) | < 5 menit |

### 3.3 Non-Goals (di luar cakupan v1)
- Pelatihan model OCR kustom.
- Pemrosesan video.
- Anotasi manual / koreksi hasil OCR oleh manusia.
- Billing/pembayaran berbayar (disiapkan strukturnya, tetapi tidak diimplementasi penuh di v1).

---

## 4. Target Pengguna (Personas)

1. **Developer Integrasi** — ingin menambahkan OCR ke aplikasinya via API key, butuh dokumentasi dan format output fleksibel.
2. **Operasional Bisnis Kecil** — mengunggah dokumen via dashboard, butuh hasil cepat tanpa coding.
3. **Admin Platform** — mengelola pengguna, memantau penggunaan, dan menjaga kesehatan sistem.

---

## 5. Fitur & Kebutuhan Fungsional

Prioritas: **P0** = wajib v1, **P1** = penting, **P2** = nice-to-have.

### 5.1 Autentikasi & Akun

| ID | Fitur | Prioritas | Deskripsi |
|---|---|---|---|
| AUTH-1 | Registrasi | P0 | Daftar dengan **email**, **username**, **password**. Validasi unik untuk email & username. Password di-hash (bcrypt/argon2). |
| AUTH-2 | Verifikasi email | P1 | Kirim email verifikasi (link token) sebelum akun aktif penuh. |
| AUTH-3 | Login email/password | P0 | Login dengan email atau username + password. |
| AUTH-4 | Login dengan Google | P0 | OAuth 2.0 / OpenID Connect via Google. Auto-provision akun jika belum ada. |
| AUTH-5 | Logout | P0 | Invalidasi sesi/refresh token. |
| AUTH-6 | Lupa password & reset | P1 | Reset via email token. |
| AUTH-7 | Manajemen profil | P1 | Ubah username, password, avatar. |
| AUTH-8 | Sesi berbasis JWT | P0 | Access token (umur pendek) + refresh token (umur panjang). |

**Catatan akun yang didaftarkan via Google:** tidak punya password lokal kecuali pengguna mengatur satu nanti.

### 5.2 API Key Management

| ID | Fitur | Prioritas | Deskripsi |
|---|---|---|---|
| KEY-1 | Generate API key | P0 | Buat API key baru. Key ditampilkan **sekali** saat dibuat; sistem menyimpan **hash**-nya saja. |
| KEY-2 | Daftar & revoke key | P0 | Lihat daftar key (prefix + label + tanggal), nonaktifkan/hapus. |
| KEY-3 | Label & metadata key | P1 | Beri nama/label, lihat `last_used_at`. |
| KEY-4 | Scope/permission key | P2 | Batasi key ke endpoint tertentu (mis. hanya OCR read). |
| KEY-5 | Rotasi key | P2 | Buat key baru sambil menonaktifkan yang lama dengan grace period. |

### 5.3 OCR Engine & API

| ID | Fitur | Prioritas | Deskripsi |
|---|---|---|---|
| OCR-1 | Endpoint OCR (file upload) | P0 | `POST /v1/ocr` menerima multipart file (PNG, JPG, JPEG, TIFF, BMP, PDF*). |
| OCR-2 | Endpoint OCR (base64/URL) | P1 | Terima gambar via base64 atau URL publik. |
| OCR-3 | Pilihan bahasa | P0 | Parameter `lang` (mis. `eng`, `ind`, `eng+ind`) sesuai language pack Tesseract. |
| OCR-4 | Pilihan engine/PSM/OEM | P1 | Parameter Page Segmentation Mode & OCR Engine Mode Tesseract. |
| OCR-5 | Output detail | P1 | Opsi sertakan bounding box, confidence per kata/baris (TSV/hOCR Tesseract). |
| OCR-6 | Pemrosesan async | P2 | Untuk file besar/PDF multi-halaman, gunakan job queue + polling/webhook. |
| OCR-7 | Batas ukuran & validasi | P0 | Validasi tipe & ukuran file (mis. maks 10MB v1). |

\*PDF memerlukan langkah konversi halaman → gambar sebelum OCR.

### 5.4 Custom Response JSON

| ID | Fitur | Prioritas | Deskripsi |
|---|---|---|---|
| RESP-1 | Template output JSON | P0 | Pengguna mendefinisikan struktur JSON keluaran (field mapping) yang diinginkan. |
| RESP-2 | Pilihan field | P0 | Pilih field yang disertakan: `text`, `confidence`, `language`, `blocks`, `words`, `processing_time`, `meta`. |
| RESP-3 | Penamaan field kustom | P1 | Ubah nama key (mis. `text` → `hasil_teks`). |
| RESP-4 | Simpan beberapa template | P1 | Pengguna punya beberapa preset template per akun/key. |
| RESP-5 | Default template | P1 | Tetapkan template default yang dipakai bila request tidak menyebut template. |

**Contoh penggunaan:** request menyertakan `template_id`, atau key terikat ke template tertentu.

### 5.5 Riwayat (History)

| ID | Fitur | Prioritas | Deskripsi |
|---|---|---|---|
| HIST-1 | Catat setiap request OCR | P0 | Simpan metadata: timestamp, key/pengguna, bahasa, ukuran file, durasi, status, ringkasan hasil. |
| HIST-2 | Daftar riwayat + filter | P0 | Filter berdasarkan tanggal, status, API key. Paginasi. |
| HIST-3 | Detail hasil | P0 | Lihat output lengkap sebuah job (sesuai retensi data). |
| HIST-4 | Hapus & ekspor | P1 | Hapus entri, ekspor CSV/JSON. |
| HIST-5 | Kebijakan retensi | P1 | Hasil teks disimpan X hari; file asli opsional dihapus segera setelah diproses (privasi). |

### 5.6 Dashboard & Fitur Standar yang Direkomendasikan

| ID | Fitur | Prioritas | Deskripsi |
|---|---|---|---|
| STD-1 | Dashboard ringkasan | P0 | Statistik penggunaan: total request, sukses/gagal, sisa kuota. |
| STD-2 | Rate limiting & kuota | P0 | Batas request per menit/hari per key/pengguna; respons `429` saat terlampaui. |
| STD-3 | Usage analytics | P1 | Grafik penggunaan harian/mingguan. |
| STD-4 | Dokumentasi API interaktif | P0 | Halaman docs + spesifikasi OpenAPI/Swagger. |
| STD-5 | Webhook notifikasi | P2 | Notifikasi saat job async selesai. |
| STD-6 | Notifikasi email | P1 | Verifikasi, reset password, peringatan kuota. |
| STD-7 | Role & Admin panel | P1 | Role `user`/`admin`; admin lihat semua pengguna & metrik. |
| STD-8 | Audit log | P1 | Catat aksi sensitif (buat/revoke key, ganti password). |
| STD-9 | Health & readiness endpoint | P0 | `/healthz`, `/readyz` untuk orkestrasi & monitoring. |
| STD-10 | Dark/light mode | P2 | Preferensi tampilan. |

---

## 6. Kebutuhan Non-Fungsional

| Kategori | Kebutuhan |
|---|---|
| **Performa** | OCR single image < 5s (p95); API overhead (non-OCR) < 200ms. |
| **Skalabilitas** | Worker OCR dapat di-scale horizontal; backend stateless di belakang load balancer. |
| **Keamanan** | HTTPS wajib; password & API key di-hash; rate limiting; validasi input; proteksi OWASP Top 10. |
| **Privasi** | File asli tidak disimpan permanen secara default; kebijakan retensi jelas; mematuhi prinsip minimisasi data. |
| **Reliabilitas** | Uptime ≥ 99.5%; graceful shutdown; retry pada kegagalan transien. |
| **Observability** | Structured logging, metrics (Prometheus), tracing dasar, health checks. |
| **Maintainability** | Kode modular, test coverage memadai, CI/CD. |
| **Portabilitas** | Seluruh stack berjalan via Docker / docker-compose. |
| **i18n** | UI minimal EN; siap ditambah bahasa lain. |

---

## 7. Arsitektur Teknis

### 7.1 Diagram Komponen (high-level)

```
                         ┌──────────────────────┐
                         │   Browser (User)     │
                         └─────────┬────────────┘
                                   │ HTTPS
                         ┌─────────▼────────────┐
                         │  Frontend (Next.js)  │  ← UI, dashboard, docs
                         └─────────┬────────────┘
                                   │ REST / JSON (JWT)
                         ┌─────────▼────────────┐
                         │  Backend API (Go)    │  ← auth, keys, history,
                         │  - HTTP server       │     template, rate limit
                         │  - Auth (JWT+OAuth)  │
                         └───┬──────────┬───────┘
                             │          │ enqueue job
              ┌──────────────▼──┐   ┌───▼─────────────────┐
              │  PostgreSQL     │   │  Queue (Redis)      │
              │  users, keys,   │   └───┬─────────────────┘
              │  history, tmpl  │       │ consume
              └─────────────────┘   ┌───▼─────────────────┐
                                    │  OCR Worker (Go +   │
              ┌─────────────────┐   │  Tesseract binary)  │
              │ Object Storage  │◄──┤  panggil tesseract  │
              │ (file sementara)│   └─────────────────────┘
              └─────────────────┘
```

> Untuk v1 sederhana, OCR bisa dijalankan **inline** (sinkron) di dalam container backend yang sudah berisi Tesseract, tanpa queue. Queue + worker terpisah direkomendasikan saat butuh skala/async (OCR-6).

### 7.2 Tech Stack

| Lapisan | Teknologi |
|---|---|
| Frontend | **Next.js** (App Router), TypeScript, Tailwind CSS, shadcn/ui, TanStack Query |
| Backend | **Golang** (mis. Gin / Echo / chi), `golang-jwt`, `golang.org/x/oauth2` |
| OCR Engine | **Tesseract OCR** (https://github.com/tesseract-ocr/tesseract) via binary di container + language packs (`eng`, `ind`) |
| Database | PostgreSQL |
| Cache/Queue | Redis (rate limit + job queue async) |
| Object Storage | MinIO / volume lokal (file sementara) |
| Auth eksternal | Google OAuth 2.0 / OIDC |
| Containerization | **Docker** + docker-compose |
| Reverse Proxy | Nginx / Traefik (TLS termination) |
| Observability | Prometheus + Grafana, structured logs (zerolog/zap) |
| CI/CD | GitHub Actions |

### 7.3 Integrasi Tesseract

- Container backend/worker meng-install Tesseract beserta `tesseract-ocr-eng` dan `tesseract-ocr-ind`.
- Backend memanggil Tesseract melalui CLI (mis. `tesseract input output -l <lang> --psm <n> --oem <n> tsv`) atau via wrapper Go (mis. `gosseract`, yang mem-bind libtesseract).
- Output mentah Tesseract (plain text / TSV / hOCR) di-parse menjadi struktur internal, lalu dipetakan ke template JSON pengguna.
- Build Tesseract dari source (repo yang Anda tunjuk) dimungkinkan untuk versi/optimasi tertentu; alternatif lebih cepat adalah paket distro. Keputusan ini dicatat di tahap implementasi.

---

## 8. Model Data (ringkas)

```
users
  id (uuid, pk)
  email (unique)
  username (unique)
  password_hash (nullable, untuk akun Google)
  auth_provider (local | google)
  google_sub (nullable)
  email_verified (bool)
  role (user | admin)
  created_at, updated_at

api_keys
  id (uuid, pk)
  user_id (fk → users)
  label
  key_prefix
  key_hash
  scopes (jsonb)
  status (active | revoked)
  last_used_at
  created_at, revoked_at

ocr_jobs (history)
  id (uuid, pk)
  user_id (fk)
  api_key_id (fk, nullable)
  status (pending | processing | success | failed)
  language
  source_type (upload | base64 | url)
  file_size, file_type
  processing_time_ms
  result_text (nullable, sesuai retensi)
  result_meta (jsonb: confidence, blocks, dll.)
  error_message (nullable)
  template_id (fk, nullable)
  created_at, completed_at

response_templates
  id (uuid, pk)
  user_id (fk)
  name
  is_default (bool)
  definition (jsonb)   -- mapping field → output
  created_at, updated_at

usage_counters
  id, user_id, period (day/minute), count, window_start
```

---

## 9. Desain API (ringkas)

Base path: `/v1`. Autentikasi: **Bearer JWT** (dashboard) atau **API key** (`Authorization: ApiKey <key>` atau header `X-API-Key`).

| Method | Endpoint | Auth | Deskripsi |
|---|---|---|---|
| POST | `/auth/register` | – | Daftar (email, username, password). |
| POST | `/auth/login` | – | Login email/username + password. |
| GET | `/auth/google` | – | Mulai OAuth Google. |
| GET | `/auth/google/callback` | – | Callback OAuth. |
| POST | `/auth/refresh` | refresh token | Perbarui access token. |
| POST | `/auth/logout` | JWT | Logout. |
| GET | `/me` | JWT | Profil pengguna. |
| POST | `/keys` | JWT | Buat API key (return key sekali). |
| GET | `/keys` | JWT | Daftar API key. |
| DELETE | `/keys/{id}` | JWT | Revoke API key. |
| POST | `/ocr` | API key | Proses OCR (multipart/base64/url). |
| GET | `/ocr/jobs` | JWT/API key | Riwayat job (filter, paginasi). |
| GET | `/ocr/jobs/{id}` | JWT/API key | Detail hasil job. |
| GET/POST | `/templates` | JWT | Kelola template response. |
| PUT/DELETE | `/templates/{id}` | JWT | Ubah/hapus template. |
| GET | `/usage` | JWT | Statistik penggunaan & kuota. |
| GET | `/healthz` `/readyz` | – | Health check. |

**Contoh request OCR:**
```bash
curl -X POST https://api.ocrflow.example/v1/ocr \
  -H "X-API-Key: sk_live_xxx" \
  -F "file=@struk.jpg" \
  -F "lang=ind" \
  -F "template_id=tmpl_123"
```

**Contoh response (template default):**
```json
{
  "job_id": "9f1c...",
  "status": "success",
  "language": "ind",
  "text": "Total: Rp 45.000\nTanggal: 05/06/2026",
  "confidence": 92.4,
  "processing_time_ms": 1830,
  "created_at": "2026-06-05T10:00:00Z"
}
```

---

## 10. Strategi Docker

- **`frontend`** — image Next.js (multi-stage build, `node:alpine` → output standalone).
- **`backend`** — image Go (multi-stage; final image berbasis Debian slim agar Tesseract & libtesseract tersedia).
- **`worker`** *(opsional, untuk async)* — Go + Tesseract.
- **`db`** — PostgreSQL.
- **`redis`** — cache, rate limit, queue.
- **`minio`** *(opsional)* — object storage.
- **`proxy`** — Nginx/Traefik untuk TLS & routing.

Disediakan `docker-compose.yml` untuk dev lokal dan konfigurasi siap-produksi (env terpisah, healthcheck, volume persisten untuk DB).

---

## 11. Keamanan & Privasi

- Password: hash dengan bcrypt/argon2 + salt.
- API key: simpan **hash** (mis. SHA-256), tampilkan plaintext hanya sekali.
- JWT: access token umur pendek (≤15 mnt) + refresh token; rotasi & blacklist saat logout.
- Rate limiting per IP & per key.
- Validasi & sanitasi semua input; batasi tipe/ukuran file; pindai konten dasar.
- File upload disimpan sementara dan dihapus setelah diproses (default).
- HTTPS wajib; secret via environment / secret manager (bukan di repo).
- CORS dikonfigurasi ketat untuk domain frontend.
- Audit log untuk aksi sensitif.

---

## 12. Roadmap / Milestone

| Fase | Lingkup | Estimasi |
|---|---|---|
| **M0 — Setup** | Repo, docker-compose, skeleton Next.js + Go, CI. | Minggu 1 |
| **M1 — Auth** | Register, login, JWT, Google OAuth, profil. | Minggu 2–3 |
| **M2 — OCR Core** | Integrasi Tesseract, endpoint `/ocr` sinkron, validasi. | Minggu 3–4 |
| **M3 — API Key & History** | Generate/revoke key, pencatatan & tampilan riwayat. | Minggu 5 |
| **M4 — Custom Response** | Template JSON, preset, default. | Minggu 6 |
| **M5 — Dashboard & Standar** | Statistik, rate limit/kuota, docs API, admin dasar. | Minggu 7 |
| **M6 — Hardening** | Observability, security review, async (opsional), rilis. | Minggu 8 |

---

## 13. Risiko & Mitigasi

| Risiko | Dampak | Mitigasi |
|---|---|---|
| Akurasi OCR rendah pada gambar buruk | Hasil tidak berguna | Preprocessing (deskew, denoise, threshold), saran kualitas gambar ke user. |
| OCR lambat untuk file besar/PDF | Timeout, UX buruk | Proses async + queue + worker scalable. |
| Penyalahgunaan API / abuse | Biaya & beban | Rate limit, kuota, deteksi anomali, revoke key. |
| Kepatuhan privasi data dokumen | Risiko hukum | Retensi minimal, enkripsi, hapus file asli. |
| Build Tesseract dari source kompleks | Delay | Gunakan paket distro sebagai default, source build opsional. |

---

## 14. Pertanyaan Terbuka

1. Apakah perlu dukungan **PDF multi-halaman** di v1?
2. Bahasa OCR apa saja yang wajib didukung selain `eng` dan `ind`?
3. Berapa lama hasil OCR & file disimpan (kebijakan retensi pasti)?
4. Apakah perlu **billing/paket berbayar** di roadmap dekat?
5. Apakah perlu **webhook** sejak v1 atau cukup polling?

---

## 15. Lampiran — Glosarium

- **OCR**: Optical Character Recognition.
- **PSM / OEM**: Page Segmentation Mode / OCR Engine Mode pada Tesseract.
- **hOCR / TSV**: format output Tesseract yang memuat posisi & confidence.
- **API Key**: kredensial untuk akses API secara terprogram.


---

## 16. User Flow

### 16.1 Flow Registrasi & Onboarding (Email/Password)

```
[Landing Page] → [Klik "Daftar"] → [Form: email, username, password]
   → [Submit] → [Backend validasi unik & strength password]
   → [Buat user (status: unverified)] → [Kirim email verifikasi]
   → [User klik link di email] → [Verifikasi token] → [Akun aktif]
   → [Auto-login] → [Onboarding: buat API key pertama]
   → [Dashboard]
```

### 16.2 Flow Login dengan Google

```
[Landing] → [Klik "Login dengan Google"] → [Redirect ke Google OAuth consent]
   → [User setujui] → [Google redirect ke /auth/google/callback?code=...]
   → [Backend tukar code → access token + userinfo]
   → [Cek user by google_sub atau email]
        ├─ ada → login
        └─ tidak ada → buat akun (auto-provision, email_verified=true)
   → [Issue JWT access + refresh token] → [Dashboard]
```

### 16.3 Flow Penggunaan OCR via API

```
[Developer punya API key] → [Kirim POST /v1/ocr dengan file + lang + template_id]
   → [Backend: auth API key → cek rate limit & kuota]
   → [Simpan file sementara] → [Panggil Tesseract]
   → [Parse output → terapkan template JSON pengguna]
   → [Catat ke ocr_jobs (history)] → [Hapus file sementara]
   → [Response JSON sesuai template]
```

### 16.4 Flow Pembuatan API Key

```
[Dashboard] → [Menu "API Keys"] → [Klik "Generate Key"]
   → [Form: label, scope (opsional)] → [Submit]
   → [Backend buat key acak, simpan hash, tampilkan key plaintext]
   → [User salin & simpan key (hanya muncul sekali)]
   → [Konfirmasi sudah disalin] → [Key muncul di daftar (prefix saja)]
```

### 16.5 Flow Custom Response Template

```
[Dashboard] → [Menu "Templates"] → [Klik "New Template"]
   → [Editor: pilih field, ubah nama key, atur urutan]
   → [Preview JSON dengan dummy data] → [Simpan]
   → [Set sebagai default (opsional)]
   → [Saat OCR call, sertakan template_id atau gunakan default]
```

---

## 17. UI/UX — Halaman & Wireframe Tekstual

### 17.1 Daftar Halaman Frontend (Next.js App Router)

| Path | Auth | Deskripsi |
|---|---|---|
| `/` | Public | Landing page (value proposition, CTA daftar/login). |
| `/login` | Public | Form login + tombol "Login dengan Google". |
| `/register` | Public | Form daftar (email, username, password). |
| `/verify-email` | Public | Halaman konfirmasi token verifikasi. |
| `/forgot-password` `/reset-password` | Public | Reset password. |
| `/dashboard` | Auth | Ringkasan: usage chart, kuota, request terakhir, shortcut. |
| `/keys` | Auth | Daftar & manajemen API key. |
| `/playground` | Auth | Coba OCR di UI (upload file → lihat hasil). |
| `/templates` | Auth | CRUD template response JSON. |
| `/history` | Auth | Daftar job + filter + detail. |
| `/history/[id]` | Auth | Detail satu job. |
| `/usage` | Auth | Grafik penggunaan & kuota. |
| `/settings` | Auth | Profil, password, preferensi. |
| `/admin/*` | Admin | Panel admin (users, metrik global). |
| `/docs` | Public/Auth | Dokumentasi API (OpenAPI/Swagger UI). |

### 17.2 Wireframe Tekstual — `/dashboard`

```
+-------------------------------------------------------------+
| OcrFlow      [ Dashboard | Keys | History | Docs ]   [User]|
+-------------------------------------------------------------+
| Halo, {username}!                                           |
|                                                             |
|  ┌── Total Requests ──┐  ┌── Sukses ──┐  ┌── Sisa Kuota ──┐ |
|  │      1,248         │  │   97.3%    │  │   3,752 / 5K   │ |
|  └────────────────────┘  └────────────┘  └────────────────┘ |
|                                                             |
|  Penggunaan 7 hari terakhir                                 |
|  [Line chart placeholder]                                   |
|                                                             |
|  Request Terakhir                                           |
|  ┌────────────┬─────────┬──────────┬───────────┐           |
|  │ Time       │ Status  │ Lang     │ Latency   │           |
|  │ 10:02      │ success │ ind      │ 1.8s      │           |
|  │ ...        │ ...     │ ...      │ ...       │           |
|  └────────────┴─────────┴──────────┴───────────┘           |
+-------------------------------------------------------------+
```

### 17.3 Wireframe Tekstual — `/playground`

```
+-------------------------------------------------------------+
| Upload gambar/PDF:  [ Pilih File ]  ukuran max 10MB         |
| Bahasa: [ ind ▾ ]   PSM: [ Auto ▾ ]   Template: [ default ▾]|
| [   Jalankan OCR   ]                                        |
+-------------------------------------------------------------+
| Hasil:                                                      |
|  ┌──────────────────────────┬────────────────────────────┐  |
|  │ Preview Gambar           │ Output JSON                 │  |
|  │ [thumbnail + bounding    │ {                           │  |
|  │  boxes overlay]          │   "text": "...",            │  |
|  │                          │   "confidence": 92.1,       │  |
|  │                          │   ...                       │  |
|  │                          │ }                           │  |
|  └──────────────────────────┴────────────────────────────┘  |
+-------------------------------------------------------------+
```

---

## 18. Acceptance Criteria (per fitur kunci)

### AUTH-1 — Registrasi (Gherkin)
```
Given pengunjung berada di halaman /register
When mereka mengisi email valid, username unik, password ≥ 8 karakter, lalu submit
Then sistem membuat akun dengan status email_verified=false
 And sistem mengirim email verifikasi
 And menampilkan pesan "Periksa email Anda"

Given email atau username sudah dipakai
When user submit
Then sistem menolak dengan HTTP 409 dan pesan jelas tanpa membocorkan field mana yang ada
```

### AUTH-4 — Login dengan Google
```
Given user belum punya akun
When user login via Google dan menyetujui consent
Then sistem auto-membuat akun dengan email & nama dari Google
 And email_verified=true
 And user diarahkan ke /dashboard dengan sesi aktif
```

### KEY-1 — Generate API Key
```
Given user terotentikasi di /keys
When user klik "Generate Key" dan memberi label
Then sistem mengembalikan key plaintext (mis. sk_live_xxx) sekali saja
 And menyimpan hanya hash + prefix
 And key muncul di daftar dengan label dan tanggal
```

### OCR-1 — Endpoint OCR
```
Given user memiliki API key aktif dan belum melebihi kuota
When user POST /v1/ocr dengan file gambar valid dan lang=ind
Then sistem mengembalikan 200 dengan body JSON sesuai template default
 And sebuah ocr_job tercatat dengan status=success
 And processing_time_ms terisi

Given file melebihi 10MB
Then sistem mengembalikan 413 Payload Too Large

Given API key tidak valid/dicabut
Then sistem mengembalikan 401 Unauthorized
```

### RESP-1 — Template Output JSON
```
Given user memiliki template dengan field { "teks": text, "skor": confidence }
When OCR call menyertakan template_id tersebut
Then response JSON hanya berisi key "teks" dan "skor" sesuai mapping
```

### HIST-2 — Daftar Riwayat
```
Given user punya 50 job dalam 30 hari
When membuka /history dengan filter status=success dan tanggal 7 hari terakhir
Then daftar hanya menampilkan job yang sesuai, paginasi 20 per halaman
```

### STD-2 — Rate Limit
```
Given API key dibatasi 60 req/menit
When request ke-61 datang dalam 1 menit
Then server mengembalikan 429 dengan header Retry-After
```

---

## 19. Strategi Testing & Quality

| Lapisan | Pendekatan | Tools |
|---|---|---|
| Unit (backend) | Logika auth, hash key, parser output Tesseract, penerapan template. | `testing` Go, `testify`, `gomock` |
| Integration | Auth flow, DB interaksi, endpoint OCR end-to-end (dengan Tesseract terinstal di image test). | `testcontainers-go`, Postgres test container |
| API contract | Validasi spec OpenAPI vs implementasi. | `oapi-codegen` / Schemathesis |
| Frontend unit | Komponen UI, hook, util. | Vitest / Jest + Testing Library |
| Frontend e2e | Daftar → login → buat key → OCR → lihat history. | Playwright |
| Performance | Latensi OCR, throughput rate limiter. | k6 / vegeta |
| Security | Dependency scan, container scan, dasar OWASP. | `gosec`, `npm audit`, Trivy |
| OCR akurasi | Dataset uji terkurasi (dokumen ID & EN), bandingkan WER/CER. | Skrip evaluasi internal |

**Definition of Done untuk setiap PR:** lint pass, test pass, coverage tidak turun signifikan, dokumentasi diperbarui, tidak ada secret di repo, image build sukses di CI.

---

## 20. Environment Variables (kontrak)

### Backend (Go)
```
APP_ENV=production|development
APP_PORT=8080
APP_BASE_URL=https://api.example.com

POSTGRES_DSN=postgres://user:pass@db:5432/ocrflow?sslmode=disable
REDIS_URL=redis://redis:6379/0

JWT_ACCESS_SECRET=...
JWT_REFRESH_SECRET=...
JWT_ACCESS_TTL=15m
JWT_REFRESH_TTL=720h

GOOGLE_OAUTH_CLIENT_ID=...
GOOGLE_OAUTH_CLIENT_SECRET=...
GOOGLE_OAUTH_REDIRECT_URL=https://api.example.com/v1/auth/google/callback

SMTP_HOST=...
SMTP_PORT=587
SMTP_USERNAME=...
SMTP_PASSWORD=...
SMTP_FROM="OcrFlow <noreply@example.com>"

STORAGE_BACKEND=local|minio
STORAGE_LOCAL_PATH=/data/uploads
MINIO_ENDPOINT=minio:9000
MINIO_ACCESS_KEY=...
MINIO_SECRET_KEY=...
MINIO_BUCKET=ocrflow

TESSERACT_BIN=/usr/bin/tesseract
TESSERACT_LANGS=eng,ind
OCR_MAX_FILE_SIZE_MB=10

RATE_LIMIT_PER_MIN=60
RATE_LIMIT_PER_DAY=5000
```

### Frontend (Next.js)
```
NEXT_PUBLIC_API_BASE_URL=https://api.example.com/v1
NEXT_PUBLIC_APP_NAME=OcrFlow
NEXTAUTH_URL=https://app.example.com   # jika menggunakan NextAuth
```

---

## 21. Struktur Repository (usulan monorepo)

```
ocrflow/
├── docker-compose.yml
├── docker-compose.prod.yml
├── .env.example
├── docs/
│   ├── PRD.md
│   └── openapi.yaml
├── frontend/                # Next.js
│   ├── Dockerfile
│   ├── package.json
│   └── src/
│       ├── app/
│       ├── components/
│       ├── lib/
│       └── styles/
├── backend/                 # Go
│   ├── Dockerfile
│   ├── go.mod
│   ├── cmd/
│   │   └── api/main.go
│   ├── internal/
│   │   ├── auth/
│   │   ├── keys/
│   │   ├── ocr/
│   │   ├── history/
│   │   ├── templates/
│   │   ├── ratelimit/
│   │   ├── storage/
│   │   └── http/
│   └── migrations/
└── deploy/
    ├── nginx/
    └── grafana/
```

---

## 22. Contoh `docker-compose.yml` (dev)

```yaml
version: "3.9"
services:
  db:
    image: postgres:16-alpine
    environment:
      POSTGRES_USER: ocrflow
      POSTGRES_PASSWORD: ocrflow
      POSTGRES_DB: ocrflow
    volumes: [ "pgdata:/var/lib/postgresql/data" ]
    ports: [ "5432:5432" ]

  redis:
    image: redis:7-alpine
    ports: [ "6379:6379" ]

  backend:
    build: ./backend
    env_file: .env
    depends_on: [ db, redis ]
    ports: [ "8080:8080" ]
    volumes:
      - ./backend:/app
      - uploads:/data/uploads

  frontend:
    build: ./frontend
    env_file: .env
    depends_on: [ backend ]
    ports: [ "3000:3000" ]
    volumes:
      - ./frontend:/app

volumes:
  pgdata:
  uploads:
```

---

## 23. Contoh `Dockerfile` Backend (Go + Tesseract)

```dockerfile
# ---------- builder ----------
FROM golang:1.22-bookworm AS builder
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -o /out/api ./cmd/api

# ---------- runtime ----------
FROM debian:bookworm-slim
RUN apt-get update \
 && apt-get install -y --no-install-recommends \
      tesseract-ocr \
      tesseract-ocr-eng \
      tesseract-ocr-ind \
      ca-certificates \
 && rm -rf /var/lib/apt/lists/*
COPY --from=builder /out/api /usr/local/bin/api
EXPOSE 8080
ENTRYPOINT ["/usr/local/bin/api"]
```

> Catatan: untuk membangun Tesseract dari source repo `tesseract-ocr/tesseract`, ganti instalasi `apt` dengan langkah `git clone`, `./autogen.sh`, `./configure`, `make`, `make install`, dan unduh `tessdata` bahasa yang dibutuhkan. Tetapi untuk v1, paket distro lebih cepat dan stabil.

---

## 24. Deployment & Operasi

| Aspek | Pilihan v1 |
|---|---|
| Lingkungan | Single VPS / Docker host (mis. DigitalOcean, AWS Lightsail, Hetzner). |
| Orkestrasi | docker-compose. (Migrasi ke Kubernetes opsional di v2.) |
| TLS | Caddy/Nginx + Let's Encrypt. |
| DB backup | `pg_dump` harian → object storage. |
| Rilis | Tag git → CI build image → push registry → SSH deploy / `compose pull && up -d`. |
| Migrations | `golang-migrate` dijalankan saat startup atau langkah CI terpisah. |
| Rollback | Pin versi image; simpan 3 versi terakhir. |

---

## 25. Monitoring, Logging & Alerting

- **Logs:** structured JSON (level, request_id, user_id, key_id, latency, status).
- **Metrics (Prometheus):**
  - `http_requests_total{route,status}`
  - `ocr_jobs_total{status,lang}`
  - `ocr_processing_seconds_bucket{lang}` (histogram)
  - `rate_limit_rejections_total{key_prefix}`
- **Dashboard (Grafana):** RPS, p50/p95 latency, error rate, OCR queue depth (jika async).
- **Alerts:**
  - Error rate > 5% selama 5 menit.
  - p95 OCR latency > 8 detik selama 10 menit.
  - DB unreachable.
  - Disk uploads > 80%.

---

## 26. Estimasi Biaya Awal (indikatif)

| Item | Estimasi/bulan (USD) |
|---|---|
| VPS 4 vCPU / 8GB RAM | $24–40 |
| Object storage 50GB | $1–5 |
| Domain + TLS | $1–2 (TLS gratis via Let's Encrypt) |
| SMTP transaksional (Resend/SES) | $0–10 (tier gratis kecil) |
| Monitoring (self-host Grafana) | $0 |
| **Total** | **±$30–60** |

> Estimasi kasar untuk skala awal (≤ ratusan ribu request/bulan). Akan naik signifikan dengan PDF besar atau worker terpisah.

---

## 27. Compliance, Legal & Etika

- **Terms of Service** & **Privacy Policy** wajib tersedia sebelum rilis publik.
- Dokumentasikan **kebijakan retensi data**: berapa lama file & teks disimpan, hak hapus.
- Hormati **GDPR/UU PDP Indonesia** untuk data pribadi: hak akses, hak hapus, dasar pemrosesan.
- Jangan memproses dokumen yang melanggar hukum (KTP/dokumen identitas pihak ketiga tanpa izin).
- Lisensi: Tesseract di-lisensi **Apache 2.0**; sertakan atribusi.
- Lisensi proyek sendiri: ditentukan pemilik (saran: MIT atau proprietary).

---

## 28. Definition of Done (Produk v1)

Produk dianggap **selesai untuk v1** ketika:

- [ ] Semua fitur P0 di Bagian 5 terimplementasi dan lulus acceptance criteria.
- [ ] Seluruh sistem dapat dijalankan dengan `docker compose up` di mesin baru tanpa langkah manual lain.
- [ ] Dokumentasi API OpenAPI tersedia dan akurat.
- [ ] CI menjalankan lint + test + build image untuk frontend & backend.
- [ ] Test e2e jalur kritis (daftar → login Google → buat key → OCR → history) lulus di CI.
- [ ] Health check, metrics, dan structured logs aktif di staging.
- [ ] Audit keamanan dasar (dependency scan, container scan) clean atau risiko diterima.
- [ ] Privacy policy & ToS dipublikasi.
- [ ] Runbook operasional ditulis (deploy, rollback, restore DB).

---

## 29. Stakeholders & Approval

| Peran | Nama | Tanggung Jawab |
|---|---|---|
| Product Owner | (isi) | Menyetujui PRD & prioritas. |
| Tech Lead | (isi) | Arsitektur & review teknis. |
| Frontend Engineer | (isi) | Implementasi Next.js. |
| Backend Engineer | (isi) | Implementasi Go + integrasi Tesseract. |
| DevOps | (isi) | Docker, CI/CD, monitoring. |
| QA | (isi) | Strategi & eksekusi testing. |
| Security Reviewer | (isi) | Review keamanan sebelum rilis. |

**Persetujuan PRD:**
- [ ] Product Owner — tanggal: __________
- [ ] Tech Lead — tanggal: __________
- [ ] Security — tanggal: __________

---

## 30. Riwayat Revisi

| Versi | Tanggal | Penulis | Catatan |
|---|---|---|---|
| 1.0 | 5 Juni 2026 | Kiro (draft awal) | Versi pertama: scope v1, fitur inti, arsitektur, roadmap. |
| 1.1 | 5 Juni 2026 | Kiro | Tambahan: user flow, wireframe, acceptance criteria, testing, env vars, contoh Docker, deployment, monitoring, biaya, compliance, DoD, stakeholder. |

---

> **Catatan:** Dokumen ini hidup. Setiap perubahan scope, prioritas, atau keputusan teknis penting harus dicatat di Bagian 30 (Riwayat Revisi) beserta alasannya.
