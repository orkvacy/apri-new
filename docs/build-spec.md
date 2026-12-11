# Build Spec: APRI Platform

Standar build untuk seluruh project: stack, definition of done, environment, dan testing.

Terakhir diperbarui: 2026-12-11.

## 1. Prinsip build

- **Reuse Acadia, jangan rebuild.** Ubah sumber data komponen (dummy → API), bukan tulis ulang komponennya.
- Satu tempat untuk setiap hal: konfigurasi, aturan, dan dokumen tidak diduplikasi.
- Perubahan skema DB hanya lewat migrasi baru; migrasi yang sudah di-merge tidak diubah.
- Fitur baru butuh spec + plan yang disetujui (`docs/specs/`).

## 2. Stack

| Bagian | Teknologi | Versi |
|---|---|---|
| API | Go | 1.22 |
| Router | go-chi/chi/v5 | 5.1.0 |
| DB access | jmoiron/sqlx + go-sql-driver/mysql | 1.4.0 / 1.8.1 |
| Migrasi | golang-migrate/migrate/v4 (source `iofs`, embed) | 4.17.1 |
| Hash password | golang.org/x/crypto (bcrypt) | 0.31.0 |
| Database | MySQL | 8 |
| Web | Next.js / React | 16.0.3 / 19.2.0 |
| UI | Template Acadia: Bootstrap 5, SCSS | - |
| i18n | next-intl | 4.x |
| Editor konten | Tiptap | 3.x |
| Tes web | Vitest (unit), Playwright (e2e) | 5.x / 1.65.x |
| Server | VPS: systemd + Nginx | - |

Menambah dependency: catat alasan di `decision.md` bila itu library besar atau pola baru. Untuk Go, jalankan
`go mod tidy`; untuk web, commit `package-lock.json` yang ikut berubah.

## 3. Definition of done (setiap tugas / PR)

- [ ] Sesuai spec dan plan yang disetujui.
- [ ] `go vet ./...` dan `go test -p 1 ./...` hijau (dari `apps/api`).
- [ ] `npm run lint`, `npm test`, `npm run build` hijau (dari `apps/web`).
- [ ] E2E Playwright hijau bila menyentuh UI atau alur publik/admin.
- [ ] Teks UI baru ada di `messages/id.json` **dan** `messages/en.json`.
- [ ] Endpoint baru punya tes handler; aturan CSRF dan format respons diikuti.
- [ ] Migrasi baru punya `.up.sql` dan `.down.sql`.
- [ ] Tidak ada rahasia di kode, tes, log, atau docs.
- [ ] Dokumen terkait diperbarui di PR yang sama (`status.md`, `decision.md`, `architecture.md`, dll.).

## 4. Environment

| Env | Tujuan | Catatan |
|---|---|---|
| Lokal | Pengembangan | `.env` di root (dari `.env.example`), MySQL lokal, `AUTO_MIGRATE=true` |
| Tes | `go test` & e2e | Database `new_apri_test` via `APRI_TEST_DSN`; e2e menyalakan API :8081 dan Next :3100 sendiri |
| Staging | Uji sebelum produksi | **Planned** (lihat Q-004) |
| Produksi | VPS | `/etc/apri/*.env`, `APP_ENV=production`, `TRUST_PROXY=true`, `AUTO_MIGRATE` hanya saat ada migrasi baru |

Catatan build web: `API_INTERNAL_URL` dan `NEXT_PUBLIC_SITE_URL` tertanam saat `npm run build`; build ulang bila
nilainya berubah.

## 5. Testing

- Tes integrasi Go memakai MySQL sungguhan dari `APRI_TEST_DSN`; `testdb.New` **gagal** (bukan skip) bila env kosong.
- Jalankan Go test dengan `-p 1` (satu DB tes dipakai bersama).
- E2E: `npx playwright test` (dev) atau `PW_PROD=1 npx playwright test` (build produksi).
- Kasus wajib diuji (dari plan Fase 1): fallback EN per field, konten draft/terjadwal tidak bocor, redirect URL lama
  satu kali 301, rewrite `/storage/...` → `/media/...` saat migrasi, unggahan berbahaya/kebesaran ditolak.

## 6. CI

**Planned** (lihat Q-005). Target: GitHub Actions di setiap PR menjalankan cek definition of done di atas.
