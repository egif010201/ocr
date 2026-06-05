# OcrFlow — OCR API Platform

Layanan OCR berbasis web yang membungkus [Tesseract OCR](https://github.com/tesseract-ocr/tesseract) menjadi REST API dengan dashboard pengguna.

> **Status:** Bootstrap / skeleton. Lihat [`docs/PRD.md`](docs/PRD.md) untuk spesifikasi lengkap.

## Stack

| Layer | Tech |
|---|---|
| Frontend | Next.js (App Router), TypeScript, Tailwind |
| Backend | Go (chi router), JWT, OAuth Google |
| OCR | Tesseract OCR (eng + ind) |
| Database | PostgreSQL |
| Cache / Queue | Redis |
| Infra | Docker + docker-compose |

## Struktur Repository

```
ocr/
├── docs/PRD.md             # Product Requirements Document
├── backend/                # Go API + integrasi Tesseract
├── frontend/               # Next.js dashboard
├── docker-compose.yml      # Dev environment
└── .env.example            # Template environment variables
```

## Quick Start (Dev)

Prasyarat: Docker & Docker Compose.

```bash
# 1. Clone
git clone https://github.com/egif010201/ocr.git
cd ocr

# 2. Siapkan env
cp .env.example .env
# (edit .env sesuai kebutuhan, terutama secret JWT & Google OAuth)

# 3. Jalankan seluruh stack
docker compose up --build

# 4. Akses
# Frontend: http://localhost:3000
# Backend:  http://localhost:8080
# Health:   http://localhost:8080/healthz
```

## Endpoint Awal (skeleton)

| Method | Path | Deskripsi |
|---|---|---|
| GET | `/healthz` | Liveness check |
| GET | `/readyz` | Readiness check |
| GET | `/v1/version` | Versi API |

Endpoint lengkap (auth, keys, ocr, history, templates) akan diimplementasi sesuai roadmap di PRD.

## Roadmap (ringkas)

Lihat [PRD §12 Roadmap](docs/PRD.md#12-roadmap--milestone). Milestone: M0 Setup → M1 Auth → M2 OCR Core → M3 Keys & History → M4 Custom Response → M5 Dashboard → M6 Hardening.

## Lisensi

Tesseract OCR © Apache 2.0. Lisensi proyek ini akan ditentukan kemudian.
