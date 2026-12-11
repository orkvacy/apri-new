# Architecture: APRI Platform

Arsitektur saat ini (Fase 1 terbangun) dan arah untuk fase berikutnya. Alasan tiap pilihan ada di `decision.md`.

Terakhir diperbarui: 2026-12-11.

## 1. Komponen

```
Browser ──> Nginx (HTTPS)
             ├─ /api/*, /media/*   ──> Go API :8080 ──> MySQL `new-apri`
             │                                  ├─> Storage file (disk VPS, STORAGE_DIR)
             │                                  ├─> Midtrans (Planned, Fase 2)
             │                                  ├─> SMTP (Planned, Fase 2)
             │                                  └─> Google / Apple OAuth (Planned, Fase 2)
             └─ /api/revalidate, sisanya ──> Next.js :3000 (SSR/ISR, memanggil Go via API_INTERNAL_URL)
```

- Satu domain untuk web dan API, sehingga cookie sesi tidak lintas domain.
- Halaman publik di-render server (SEO); admin dan dashboard client-side.

## 2. Struktur repo

```
apps/
  api/                       Go API (module apri/api)
    cmd/api/                 server HTTP
    cmd/create-admin/        buat akun admin (password via stdin)
    cmd/migrate-legacy/      migrasi data + file dari Laravel lama (-dry-run tersedia)
    cmd/seed-e2e/            data untuk tes e2e
    migrations/              NNNN_*.up.sql / .down.sql, di-embed ke binary
    internal/
      auth/                  login, sesi cookie, middleware, bcrypt
      config/                env → Config
      content/               mesin resource berbasis deskriptor (publik + admin)
      db/, testdb/           koneksi, migrasi, DB tes bersih
      httpx/                 JSON helper, CSRF, rate limit, real IP
      legacy/                pemetaan & migrasi Laravel
      media/                 unggah, simpan, layani /media
      server/                router
      site/                  settings, menu, redirect, statistik, kontak
  web/                       Next.js 16 (dari template Acadia)
    src/app/[locale]/(site)/ halaman publik /id dan /en
    src/app/admin/           panel admin (Bahasa Indonesia saja)
    src/app/api/revalidate/  revalidasi ISR dari API
    src/app/sitemap.ts, robots.ts, feed.xml/
    messages/id.json, en.json  teks UI (next-intl)
    template-pages/          halaman Acadia yang belum dipakai (referensi reuse)
    e2e/                     tes Playwright
deploy/                      systemd, Nginx, contoh env, backup.sh
docs/                        dokumentasi
```

## 3. Mesin resource konten

Konten profil yang bentuknya seragam (jurnal, penelitian, aktivitas, kerja sama, anggota, FAQ, halaman, berita dan
taksonominya) dilayani **satu mesin resource berbasis deskriptor** di `internal/content` (`registry.go`,
`resource.go`). Admin web membangun **form generik** dari skema deskriptor itu.

Menambah jenis konten baru = tambah deskriptor + migrasi tabel, bukan bikin handler dan form baru.

## 4. Database

MySQL 8, database `new-apri`, `utf8mb4` / `utf8mb4_unicode_ci`. Skema hanya berubah lewat `apps/api/migrations`.

| Migrasi | Tabel |
|---|---|
| 0001_auth | `users` (peran sudah termasuk `participant`, `instructor`), `sessions`, `admin_activity_logs` |
| 0002_content | `journals`, `researches`, `activities`, `collaborations`, `members`, `faqs`, `pages`, `authors`, `categories`, `tags`, `posts`, `post_tag` |
| 0003_site | `site_settings`, `menu_items`, `redirects`, `contact_messages`, `media_assets` |

## 5. Aturan lintas bagian

**API**
- Respons: `{ "data": ... }` atau `{ "error": "<kode>", "message": "<teks>" }`.
- Publik di `/api/public/*`, admin di `/api/admin/*`, auth di `/api/auth/*`.

**Dwibahasa**
- Bahasa `id` (default) dan `en`. `/` → `/id`. Segmen rute nama Indonesia untuk kedua bahasa (`/en/jurnal/...`);
  slug tidak diterjemahkan.
- Kolom `<field>` = ID, `<field>_en` = EN (nullable). API publik fallback **per field** ke ID.

**Keamanan**
- Sesi: cookie `apri_session`, httpOnly, `SameSite=Lax`, `Secure` saat `APP_ENV=production`, umur 7 hari.
- CSRF: mutasi ke `/api/admin/*` dan `/api/auth/*` wajib header `X-Requested-With: apri`, selain itu 403.
- Rate limit pada login.
- Unggahan: hanya `jpg, jpeg, png, webp, gif, svg, pdf, doc, docx`, maks 10 MB, nama file diacak, disimpan di
  `STORAGE_DIR/YYYY/MM/`, dilayani di `/media/...`. SVG dengan `Content-Security-Policy: sandbox`.

**Konten tidak publik**
- Item draft / nonaktif / terjadwal di masa depan → 404 lewat slug, tidak muncul di daftar, sitemap, dan feed.

**URL lama**
- URL Laravel lama → satu kali 301 ke `/id/...` (tabel `redirects` + aturan di web). Tidak boleh rantai redirect.

## 6. Arah Fase 2+ (Planned)

- Auth peserta: email + password (verifikasi email, lupa password), Google, Apple; ditangani Go.
- Midtrans Snap + webhook dengan verifikasi signature.
- Job latar (pengingat webinar, kedaluwarsa order, email) sebagai worker di proses Go dengan antrean tabel DB,
  tanpa Redis di awal.
- File privat (naskah, materi berbayar) hanya diunduh lewat API dengan cek hak akses.
- Storage di balik interface agar bisa pindah ke S3-compatible tanpa ubah kode.
