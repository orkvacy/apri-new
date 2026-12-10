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
