# Decision Log: APRI Platform

Setiap keputusan teknis atau produk yang penting dicatat di sini, supaya manusia dan AI tidak membongkar ulang
sesuatu yang sengaja dibuat begitu. Keputusan tidak dihapus; bila berubah, tambah baris baru yang menggantikan
(`Menggantikan D-NNN`).

Keputusan D-001 s.d. D-012 diambil dari spec dan plan Fase 1 (2026-12-10). **Mohon dicek ulang oleh pemilik**,
terutama kolom "Oleh".

| ID | Tanggal | Keputusan | Alasan | Oleh |
|---|---|---|---|---|
| D-001 | 2026-12-10 | Situs Laravel lama diganti total oleh Next.js (frontend) + Go (API) + MySQL. | Menyatukan semua unit APRI dalam satu situs dan satu akun; pendaftaran dan pembayaran bisa mandiri. | Pemilik |
| D-002 | 2026-12-10 | Pendekatan arsitektur A: satu app Next.js (publik + dashboard + `/admin`) + satu Go API. Opsi B (dua app Next) dan C (admin dirender Go) ditolak. | Satu basis kode dan gaya, reuse Acadia maksimal, cukup deploy 2 service. | Pemilik |
| D-003 | 2026-12-10 | Monorepo `apps/web` + `apps/api` + `docs/` + `deploy/` di repo `asyaress/apri-new`. Laravel lama tetap di repo terpisah, hanya dibaca. | Web dan API berubah bersama dalam satu PR; kode lama tidak tercampur. | Pemilik |
| D-004 | 2026-12-10 | UI memakai template Acadia (Next 16, React 19, Bootstrap 5, SCSS) sebanyak mungkin; dilarang menulis ulang komponen yang sudah ada. | Hemat waktu dan tampilan konsisten. | Pemilik |
| D-005 | 2026-12-10 | Go: `chi` (router), `sqlx` (DB), `golang-migrate` dengan migrasi di-embed, `bcrypt`. | Ringan, umum dipakai, migrasi ikut dalam binary sehingga deploy cukup satu file. | Builder |
| D-006 | 2026-12-10 | MySQL 8, database `new-apri`, `utf8mb4_unicode_ci`. | Database sudah disiapkan; sama dengan situs lama sehingga migrasi data lebih mudah. | Pemilik |
| D-007 | 2026-12-10 | Konten profil yang seragam dilayani satu mesin resource berbasis deskriptor + form admin generik. | Menghindari handler dan form yang disalin berulang untuk tiap jenis konten. | Builder |
| D-008 | 2026-12-10 | Dwibahasa: kolom `<field>` (ID) + `<field>_en` (EN, nullable), fallback per field ke ID. Rute `/id`, `/en`; segmen rute nama Indonesia. Admin hanya Bahasa Indonesia. | Konten EN bisa diisi bertahap tanpa halaman kosong; satu set rute. | Pemilik |
| D-009 | 2026-12-10 | Auth berbasis sesi cookie httpOnly yang diterbitkan Go (bukan token di localStorage). CSRF lewat header `X-Requested-With: apri`. | Lebih aman dari XSS; satu domain membuat cookie sederhana. | Builder |
| D-010 | 2026-12-10 | File disimpan di disk VPS (`STORAGE_DIR`) di balik interface storage. | Sederhana untuk awal; bisa pindah ke S3-compatible tanpa ubah kode. | Builder |
| D-011 | 2026-12-10 | Deploy di VPS dengan systemd + Nginx (bukan Docker). | Sederhana untuk satu server; binary Go + `next start`. | Builder |
| D-012 | 2026-12-10 | Komentar artikel dan akun admin lama tidak dimigrasi. Admin dibuat ulang dengan `cmd/create-admin`. | Mengurangi risiko dan data sampah; jumlah admin sedikit. | Pemilik |
| D-013 | 2026-12-11 | Struktur dokumentasi baru: `CLAUDE.md` + `docs/` (status, decision, open-question, specs). Spec dan plan dipindah dari `docs/superpowers/` ke `docs/specs/`. | Supaya AI dan anggota tim membaca sumber yang sama dan tetap sinkron. | Nabil |
