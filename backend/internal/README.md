# backend/internal

Folder ini akan berisi paket internal sesuai modul fitur PRD:

```
internal/
├── auth/         # register, login, JWT, Google OAuth
├── keys/         # API key generate, hash, revoke
├── ocr/          # wrapper Tesseract, parser hasil
├── history/      # ocr_jobs CRUD & query
├── templates/    # custom response template
├── ratelimit/    # middleware rate limit
├── storage/      # filesystem / MinIO
└── http/         # router, middleware, response helpers
```

Diisi pada milestone M1–M5. Lihat `docs/PRD.md`.
