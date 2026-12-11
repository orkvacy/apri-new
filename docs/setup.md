# Setup: APRI Platform

Terakhir diperbarui: 2026-12-11.

## Prasyarat

- Go 1.22+
- Node.js (LTS) + npm
- MySQL 8 di `127.0.0.1:3306`

## Setup lokal

1. **Database.** Buat dua database: `new-apri` (dev) dan `new_apri_test` (tes/e2e), charset `utf8mb4`.
2. **Env.** Salin `.env.example` jadi `.env` di root repo, sesuaikan `DATABASE_DSN` dan `APRI_TEST_DSN`.
   Go API **tidak** membaca `.env` otomatis, jadi ekspor dulu ke shell: `set -a; source .env; set +a` (bash), atau
   set variabelnya di terminal/IDE (Windows).
3. **API.**
   ```bash
   cd apps/api
   AUTO_MIGRATE=true go run ./cmd/api
   ```
   Cek: `GET http://localhost:8080/healthz` → `{"data":{"status":"ok"}}`.
4. **Admin pertama.**
   ```bash
   go run ./cmd/create-admin -email a@b.co -name "Admin" -role super_admin   # password lewat stdin
   ```
5. **Web.**
   ```bash
   cd apps/web
   cp .env.example .env.local
   npm install
   npm run dev
   ```
   Buka `http://localhost:3000/id`; admin di `http://localhost:3000/admin`.

## Tes

```bash
cd apps/api && go test -p 1 ./...                    # unit + integrasi (butuh APRI_TEST_DSN)
cd apps/web && npm run lint && npm test              # lint + Vitest
cd apps/web && APRI_TEST_DSN=... npx playwright test # e2e: menyalakan API :8081 dan Next :3100 sendiri
PW_PROD=1 npx playwright test                        # e2e terhadap build produksi
```

## Migrasi data dari Laravel lama

```bash
cd apps/api
go run ./cmd/migrate-legacy -dry-run   # baca laporan dulu
go run ./cmd/migrate-legacy            # migrasi sungguhan
```

Butuh `LEGACY_DSN`, `LEGACY_STORAGE_DIR`, `LEGACY_PUBLIC_DIR`, `LEGACY_BASE_URL` (lihat `deploy/legacy.env.example`).

## Deploy (VPS)

File di `deploy/`:

| File | Fungsi |
|---|---|
| `apri-api.service`, `apri-web.service` | systemd, user `apri`, env di `/etc/apri/*.env` |
| `nginx-apri.conf` | HTTPS; `/api/` dan `/media/` ke Go :8080, `/api/revalidate` dan sisanya ke Next :3000 |
| `api.env.example`, `web.env.example`, `legacy.env.example` | Contoh env produksi |
| `backup.sh` | Dump DB `new-apri` + arsip storage, simpan 14 hari |

Variabel penting: `APP_ENV=production`, `TRUST_PROXY=true`, `AUTO_MIGRATE=true` hanya saat ada migrasi baru.
Langkah peralihan dari Laravel: [`cutover-fase-1.md`](cutover-fase-1.md).

## Masalah umum

| Gejala | Penyebab / solusi |
|---|---|
| `go test` langsung gagal di `testdb.New` | `APRI_TEST_DSN` belum diekspor ke shell. |
| Tes Go saling bentrok / data aneh | Jalankan dengan `-p 1`. |
| Web build pakai URL API/situs lama | Nilai env tertanam saat build. Ekspor ulang lalu `npm run build`. |
| Request admin dapat 403 | Header `X-Requested-With: apri` tidak terkirim. |
| Cookie sesi tidak tersimpan di lokal | `APP_ENV=production` membuat cookie `Secure`; pakai `development` di lokal. |
