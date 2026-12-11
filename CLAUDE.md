# APRI Platform: aturan kerja untuk AI dan manusia

Baca file ini dulu. Sengaja dibuat pendek. Sebelum menambah aturan, cek dulu apakah sudah ada (ubah baris yang ada,
jangan bikin baris kedua).

## 1. Sebelum mulai

- Baca `docs/status.md` (sedang di mana, siapa mengerjakan apa), lalu `docs/README.md` untuk indeks dokumen.
- Belum paham produknya? `docs/product-overview.md` → `docs/architecture.md` → `docs/setup.md`.

## 2. Letak kode

- `apps/api` = Go API (chi + sqlx + MySQL). Handler di `internal/<domain>/`, migrasi di `migrations/`, CLI di `cmd/`.
- `apps/web` = Next.js 16 dari template Acadia. Halaman publik `src/app/[locale]/(site)`, admin `src/app/admin`,
  teks UI di `messages/id.json` + `messages/en.json`.
- `deploy/` = systemd, Nginx, contoh env produksi. `docs/` = dokumentasi.
- Kode baru taruh di tempat kode serupa berada. Folder, library, atau pola baru wajib punya alasan di `docs/decision.md`.

## 3. Cari dulu sebelum menulis

- Cari helper, komponen Acadia, resource, kunci i18n, nomor migrasi, dan dokumen yang sudah ada. Pakai ulang atau
  perluas; jangan bikin salinan kedua.
- **Reuse Acadia, jangan rebuild.** Ubah sumber datanya (props/API), bukan tulis ulang komponennya.

## 4. Tidak ada fitur tanpa spec dan plan

- Spec dan plan di `docs/specs/` (lihat `docs/specs/README.md`), disetujui pemilik sebelum kode ditulis.
- Yang belum dibangun ditandai **Planned** di dokumen.

## 5. Aturan teknis wajib (detail: `docs/architecture.md`, `docs/build-spec.md`)

- Respons API selalu `{ "data": ... }` atau `{ "error": "<kode>", "message": "<teks>" }`.
- Mutasi ke `/api/admin/*` dan `/api/auth/*` wajib header `X-Requested-With: apri` (CSRF).
- Konten dwibahasa: kolom `<field>` = ID, `<field>_en` = EN (nullable), fallback per field ke ID.
- Rute publik selalu berprefiks `/id` atau `/en`; segmen rute pakai nama Indonesia, slug tidak diterjemahkan.
- Skema DB hanya berubah lewat file migrasi baru (`NNNN_nama.up.sql` + `.down.sql`); jangan ubah migrasi lama.

## 6. Catat di tempat yang benar (satu tempat untuk tiap hal)

- Keputusan → `docs/decision.md` (`D-NNN`). Pertanyaan terbuka → `docs/open-question.md` (`Q-NNN`).
- Status kerja dan langkah berikutnya → `docs/status.md`. **Update di akhir setiap sesi.**
- Dokumen diperbarui di PR yang sama dengan kode yang dijelaskannya.

## 7. Git dan rahasia

- Jangan membaca, mencetak, atau commit `.env*` (kecuali `*.env.example`). Tidak ada rahasia di kode, tes, log, docs.
- Jangan `git add -A` / `git add .`; tambahkan file satu per satu. Conventional Commits (`feat:`, `fix:`, `docs:`,
  `chore:`, `test:`, `refactor:`).
- Kerja lewat branch + PR (`CONTRIBUTING.md`); tidak push langsung ke `main`.

## 8. Sebelum bilang "selesai"

- `cd apps/api && go test -p 1 ./...` hijau; `cd apps/web && npm run lint && npm test && npm run build` hijau;
  e2e Playwright hijau untuk fitur yang menyentuh UI. Laporkan kegagalan apa adanya, beserta output-nya.
- Definition of done di `docs/build-spec.md` terpenuhi.
