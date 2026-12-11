# APRI Platform

Situs APRI (Association for Research and Informatics Studies): profil organisasi, e-learning, penerbitan buku, dan
direktori jurnal. Stack: Next.js 16 (template Acadia) + Go API + MySQL.

## Mulai cepat

```bash
# API (Go 1.22)
cd apps/api
AUTO_MIGRATE=true go run ./cmd/api     # http://localhost:8080/healthz

# Web (Next.js)
cd apps/web
cp .env.example .env.local
npm install && npm run dev
```

Langkah lengkap (MySQL, admin pertama, tes, e2e): [`docs/setup.md`](docs/setup.md).

## Dokumentasi

| Untuk | Baca |
|---|---|
| Developer / AI baru | [`CLAUDE.md`](CLAUDE.md), lalu [`docs/README.md`](docs/README.md) |
| Apa yang dibangun | [`docs/product-overview.md`](docs/product-overview.md) |
| Bagaimana dibangun | [`docs/architecture.md`](docs/architecture.md), [`docs/build-spec.md`](docs/build-spec.md) |
| Status sekarang | [`docs/status.md`](docs/status.md) |
| Cara berkontribusi | [`CONTRIBUTING.md`](CONTRIBUTING.md) |
| Deploy ke VPS | [`docs/setup.md#deploy-vps`](docs/setup.md#deploy-vps), [`docs/cutover-fase-1.md`](docs/cutover-fase-1.md) |
