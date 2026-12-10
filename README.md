# APRI Platform

Situs APRI (Next.js + Go + MySQL). Lihat `docs/superpowers/specs/` untuk PRD dan `docs/superpowers/plans/` untuk rencana kerja.

## Menjalankan

API (Go 1.22, `apps/api`):

```
cd apps/api
go run ./cmd/api          # env: HTTP_ADDR (:8080), DATABASE_DSN (opsional), STORAGE_DIR, dst.
go test -p 1 ./...
```

Cek: `GET http://localhost:8080/healthz` -> `{"data":{"status":"ok"}}`.

Web (Next.js, `apps/web`):

```
cd apps/web
npm install
npm run dev               # pengembangan
npm run build             # build produksi
```

## Pengembangan lokal

1. MySQL 8 lokal, buat database `new_apri` (dev) dan `new_apri_test` (e2e). Salin `.env` di root repo (tidak di-commit): `DATABASE_DSN`, `APRI_TEST_DSN`.
2. API: `cd apps/api && AUTO_MIGRATE=true go run ./cmd/api` (migrasi skema saat start; env lain lihat `deploy/api.env.example`).
3. Admin pertama: `go run ./cmd/create-admin -email a@b.co -name "Admin" -role super_admin` (password lewat stdin).
4. Web: `cd apps/web && cp .env.example .env.local && npm run dev`.
5. Tes: `cd apps/api && go test -p 1 ./...`; e2e: `cd apps/web && APRI_TEST_DSN=... npx playwright test` (menyalakan API :8081 dan Next :3100 sendiri). Untuk build produksi: `PW_PROD=1 npx playwright test` (lihat `playwright.config.ts`).

## Deploy (VPS)

Berkas di `deploy/`: `apri-api.service`, `apri-web.service` (systemd, user `apri`, env di `/etc/apri/*.env`), `nginx-apri.conf` (HTTPS; `/api/` dan `/media/` ke Go :8080, `/api/revalidate` dan sisanya ke Next :3000), `api.env.example`, `web.env.example`, `backup.sh` (dump `new-apri` + arsip storage, simpan 14 hari). Variabel penting: `APP_ENV=production` (cookie sesi Secure), `TRUST_PROXY=true` (di belakang Nginx), `AUTO_MIGRATE=true` (migrasi skema saat start; matikan setelahnya).

Langkah lengkap peralihan dari Laravel: [`docs/cutover-fase-1.md`](docs/cutover-fase-1.md).
