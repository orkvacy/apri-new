# Fase 1 — Profil APRI + Fondasi: Implementation Plan

> **Status: Selesai (kode), di-merge di `a69dc0e`.** Task 1–12 dicentang berdasarkan kode yang sudah ada di `main`. Task 13 Step 1–2 (build dan uji di VPS/staging) belum dikonfirmasi, lihat `docs/open-question.md` Q-001.

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Situs profil APRI dwibahasa (ID/EN) di Next.js (template Acadia) + Go API + MySQL `new-apri`, dengan panel admin konten, migrasi data dari situs Laravel lama, redirect URL lama, dan SEO — siap menggantikan situs Laravel (cutover).

**Architecture:** Monorepo: `apps/web` (Next.js 16 dari Acadia, App Router, rute `/[locale]/...` + `/admin`) memanggil `apps/api` (Go, REST JSON). Konten profil yang bentuknya seragam (jurnal, penelitian, aktivitas, kerja sama, anggota, FAQ, halaman, berita & taksonominya) dilayani satu **mesin resource berbasis deskriptor** di Go, dan diedit di admin lewat **form generik** yang dibangun dari skema deskriptor itu. Kolom terjemahan: kolom `<field>` = Bahasa Indonesia, kolom `<field>_en` = Inggris (nullable), fallback per-field ke ID di API publik.

**Tech Stack:** Go 1.22, `go-chi/chi/v5`, `jmoiron/sqlx`, `go-sql-driver/mysql`, `golang-migrate/migrate/v4` (source `iofs`, migrasi di-embed), `golang.org/x/crypto/bcrypt`, `gosimple/slug`; Next.js 16 / React 19 / TypeScript / Bootstrap 5 / SCSS (Acadia), `next-intl` v4, `@tiptap/react` + `@tiptap/starter-kit`, Vitest, Playwright.

**Spec:** `docs/specs/2026-12-10-apri-platform-design.md` (bagian 4.1, 4.10, 5, 6, 7, 8, 9 Fase 1, 10).

## Global Constraints

- Bahasa: `id` (default) dan `en`. Semua rute publik berprefiks `/id` atau `/en`; `/` → `/id`. Segmen rute memakai nama Indonesia untuk kedua bahasa (mis. `/en/jurnal/...`); slug tidak diterjemahkan.
- Konten EN kosong ⇒ tampilkan ID, **per field**.
- Database: MySQL, nama `new-apri` (pakai backtick di SQL mentah). Charset `utf8mb4`, collation `utf8mb4_unicode_ci`.
- Tes Go integrasi memakai MySQL dari env `APRI_TEST_DSN` (database `new_apri_test`); `testdb.New` **gagal** (bukan skip) bila env kosong.
- Komentar artikel **tidak** dimigrasi dan tidak ada fitur komentar.
- Akun admin lama tidak dimigrasi; admin dibuat dengan `go run ./cmd/create-admin`.
- Warna utama brand `#2F8E4A` (dari `site_settings.primary_color` lama).
- Admin panel hanya Bahasa Indonesia; form konten punya tab **ID / EN**.
- Sesi: cookie `apri_session`, httpOnly, `SameSite=Lax`, `Secure` saat `APP_ENV=production`, umur 7 hari.
- CSRF: semua request mutasi (`POST/PUT/PATCH/DELETE`) ke `/api/admin/*` dan `/api/auth/*` wajib header `X-Requested-With: apri`, selain itu 403.
- Unggahan: hanya `jpg, jpeg, png, webp, gif, svg, pdf, doc, docx`; maks 10 MB; nama file diacak; disimpan di `STORAGE_DIR/YYYY/MM/`, dilayani di `/media/...`. SVG dilayani dengan `Content-Security-Policy: sandbox` dan `Content-Type: image/svg+xml`.
- Template Acadia dipakai ulang; jangan menulis ulang komponen yang sudah ada — ubah sumber datanya (props) dari data dummy ke API.
- Go: semua handler mengembalikan JSON `{ "data": ... }` atau `{ "error": "<kode>", "message": "<teks>" }`.

## Prasyarat & lokasi

- Repo kode baru: `https://github.com/asyaress/apri-new.git`, di-clone ke `D:\apri\apri-new` (root repo = folder ini). Situs Laravel lama **tetap** di `D:\apri` (repo terpisah) dan hanya dibaca: skema di `D:\apri\database\migrations`, data di DB lamanya, file di `D:\apri\storage\app\public`.
- Template Acadia sumber: `D:\apri\template\acadia-education-template-for-react-next-js-2025-11-23-04-25-44-utc\acadia`.
- MySQL lokal `127.0.0.1:3306`, user `root`, password kosong: `DATABASE_DSN=root:@tcp(127.0.0.1:3306)/new-apri`, `APRI_TEST_DSN=root:@tcp(127.0.0.1:3306)/new_apri_test` (keduanya sudah dibuat). Nilai disimpan di `D:\apri\apri-new\.env` (di-gitignore).

## Review Focus

1. **Konten EN sebagian terisi** (mis. `title_en` ada, `description_en` kosong) → halaman `/en/...` menampilkan judul EN dan deskripsi ID; tidak pernah field kosong. Diuji di Task 4.
2. **Item draft / nonaktif / dijadwalkan di masa depan** diakses lewat slug publik → 404, dan tidak muncul di daftar, sitemap, maupun feed. Diuji di Task 4, 5, 10.
3. **URL lama dengan slug yang sudah tidak ada** (`/jurnal/tidak-ada`) → satu kali 301 ke `/id/jurnal/tidak-ada` lalu halaman 404 berbahasa Indonesia (bukan 500, bukan rantai redirect). Diuji di Task 10.
4. **HTML konten lama berisi `/storage/...` atau `http(s)://<domain-lama>/storage/...`** → ditulis ulang ke `/media/...` saat migrasi; gambar tetap tampil. Diuji di Task 12.
5. **Unggahan berbahaya/kebesaran** (`shell.php`, `x.jpg.php`, gambar 15 MB) → ditolak 400/413 dan tidak ada file yang tersimpan. Diuji di Task 6.

---

## Struktur file

```
D:\apri\apri-new                 ← repo github asyaress/apri-new
├── apps/
│   ├── api/
│   │   ├── go.mod               (module apri/api)
│   │   ├── cmd/api/main.go
│   │   ├── cmd/create-admin/main.go
│   │   ├── cmd/migrate-legacy/main.go
│   │   ├── migrations/          (0001_*.up.sql/.down.sql …, di-embed)
│   │   └── internal/
│   │       ├── config/          env → Config
│   │       ├── db/              Open, Migrate (embed)
│   │       ├── testdb/          New(t) → *sqlx.DB bersih
│   │       ├── httpx/           JSON helper, error, CSRF, rate limit
│   │       ├── auth/            users, sessions, login/logout/me, RequireRole
│   │       ├── content/         deskriptor Resource + registry + handler publik/admin
│   │       ├── media/           Storage interface, upload handler, serve /media
│   │       ├── site/            settings, menus, stats, contact, redirects
│   │       ├── server/          NewRouter(deps) http.Handler
│   │       └── legacy/          migrasi data Laravel → new-apri
│   └── web/                     ← salinan acadia/ yang dipangkas
│       ├── messages/{id,en}.json
│       ├── src/i18n/{routing,request,navigation}.ts
│       ├── src/proxy.ts         (next-intl + redirect DB)
│       ├── src/lib/api.ts, seo.ts, legacy-redirects.ts
│       ├── src/app/[locale]/…   rute publik
│       ├── src/app/admin/…      panel admin
│       ├── src/components/admin/ form & tabel generik
│       ├── template-pages/      halaman Acadia untuk Fase 2/3 (di luar app/, tidak dirutekan)
│       └── e2e/                 Playwright
└── deploy/                      systemd, nginx, env contoh
```

---

### Task 1: Kerangka repo & aplikasi

**Files:**
- Create: `apps/web/` (salin folder template Acadia sumber — lihat Prasyarat — tanpa `node_modules`, `.next`)
- Create: `apps/api/go.mod`, `apps/api/cmd/api/main.go`, `apps/api/internal/config/config.go`, `apps/api/internal/server/router.go`, `apps/api/internal/httpx/json.go`
- Test: `apps/api/internal/server/router_test.go`
- Modify: `.gitignore` (sudah ada; tambah bila perlu `apps/web/node_modules`, `apps/web/.next`, `apps/api/bin`, `storage-new/`, `.env*` kecuali `*.env.example`/`.env.example`), `README.md` (cara menjalankan api & web)

**Interfaces:**
- Produces: `config.Load() (Config, error)` dengan field `AppEnv, HTTPAddr, DatabaseDSN, StorageDir, PublicBaseURL, WebOrigin, LegacyDSN, LegacyStorageDir, LegacyBaseURL string`; env: `APP_ENV`(default `development`), `HTTP_ADDR`(`:8080`), `DATABASE_DSN`, `STORAGE_DIR`(`./storage-new`), `PUBLIC_BASE_URL`, `WEB_ORIGIN`, `LEGACY_DSN`, `LEGACY_STORAGE_DIR`, `LEGACY_BASE_URL`.
- Produces: `server.Deps{DB *sqlx.DB; Cfg config.Config; Storage media.Storage}` dan `server.NewRouter(d Deps) http.Handler`; `httpx.JSON(w, status int, v any)`, `httpx.Error(w, status int, code, msg string)`.

- [x] **Step 1:** Di branch `feat/fase-1-profil` (sudah dibuat), salin Acadia ke `apps/web`. Verifikasi: `apps/web/package.json` ada, tidak ada `node_modules`/`.next` yang ikut ter-stage.
- [x] **Step 2: Tes gagal** — `TestHealthz`: `GET /healthz` → 200, body `{"data":{"status":"ok"}}` (router dibuat dengan `Deps{}` kosong; healthz tidak menyentuh DB).
- [x] **Step 3:** `cd apps/api && go test ./...` → FAIL (paket belum ada).
- [x] **Step 4:** Implement `config.Load`, `httpx.JSON/Error`, `server.NewRouter` (chi, middleware `Recoverer`, `RequestID`, `RealIP`), `cmd/api/main.go` (load config → open DB bila DSN ada → listen).
- [x] **Step 5:** `go test ./...` → PASS. `cd apps/web && npm install && npm run build` → build sukses (Acadia apa adanya).
- [x] **Step 6:** Commit `chore: kerangka apps/api dan apps/web`.

---

### Task 2: Skema database & helper tes

**Files:**
- Create: `apps/api/migrations/0001_auth.up.sql/.down.sql`, `0002_content.up.sql/.down.sql`, `0003_site.up.sql/.down.sql`
- Create: `apps/api/internal/db/db.go` (`//go:embed` migrasi), `apps/api/internal/testdb/testdb.go`
- Test: `apps/api/internal/db/db_test.go`

**Interfaces:**
- Produces: `db.Open(dsn string) (*sqlx.DB, error)` (menambah `parseTime=true&charset=utf8mb4&loc=UTC` bila belum ada), `db.Migrate(d *sqlx.DB) error` (up), `testdb.New(t *testing.T) *sqlx.DB` (drop semua tabel di `APRI_TEST_DSN`, jalankan `Migrate`, `t.Cleanup` menutup koneksi).

**Skema (kolom wajib; semua tabel punya `id BIGINT UNSIGNED PK AI`, `created_at`, `updated_at` DATETIME):**

`0001_auth`: `users(name, email UNIQUE, password_hash NULL, role ENUM('participant','instructor','admin','super_admin') DEFAULT 'participant', is_active BOOL DEFAULT 1, email_verified_at NULL)`; `sessions(token_hash CHAR(64) UNIQUE, user_id FK, expires_at, ip, user_agent)`; `admin_activity_logs(user_id FK, action, resource, resource_id NULL, created_at)`.

`0002_content` — kolom `X` = ID, `X_en` = EN nullable untuk field bertanda †. Semua slug `VARCHAR(191) UNIQUE`.

| Tabel | Kolom |
|---|---|
| `journals` | title†, slug, institution_name, journal_type, accreditation_level, publication_period, journal_url, indexing_platforms JSON, cover_image, collaboration_letter_path, collaboration_certificate_path, description† TEXT, contact_person, contact_phone, sort_order INT, is_active BOOL |
| `researches` | title†, slug, institution_name, research_category, status, year_label, location, research_url, keywords JSON, cover_image, proposal_document_path, report_document_path, description† TEXT, lead_researcher, contact_person, contact_phone, sort_order, is_active |
| `activities` | title†, slug, organizer_name, activity_type, status, schedule_label†, event_date DATE NULL, location, activity_url, tags JSON, cover_image, document_path, gallery_link, description† TEXT, contact_person, contact_phone, sort_order, is_active |
| `collaborations` | title†, slug, partner_name, collaboration_type, status, period_label†, location, collaboration_url, focus_areas JSON, cover_image, mou_document_path, loa_document_path, description† TEXT, contact_person, contact_phone, sort_order, is_active |
| `members` | name, slug, role_title†, institution_name, membership_type, expertise_area†, region, profile_url, avatar_image, cv_document_path, bio† TEXT, contact_email, contact_phone, sort_order, is_active |
| `faqs` | question†, answer† TEXT, sort_order, is_active (tanpa slug) |
| `pages` | title†, slug, excerpt† TEXT, body_html† LONGTEXT, meta_title†, meta_description†, og_image, status ENUM('draft','published','archived'), published_at NULL |
| `authors` | name, slug, bio† TEXT, avatar_image, is_active |
| `categories` | name†, slug, description† TEXT, parent_id NULL FK self, sort_order, is_active |
| `tags` | name†, slug |
| `posts` | author_id FK, category_id NULL FK, title†, slug, excerpt† TEXT, content_html† LONGTEXT, featured_image, is_featured BOOL, meta_title†, meta_description†, canonical_url, reading_time INT, status ENUM('draft','published','archived'), published_at NULL; index (status, published_at) |
| `post_tag` | post_id, tag_id (PK gabungan, cascade) |

`0003_site`: `site_settings` (satu baris, id=1): site_name, tagline†, logo_path, logo_alt_path, favicon_path, default_og_image, primary_color DEFAULT '#2F8E4A', social_links JSON, contact_email, contact_phone, address† TEXT, maps_embed_url, hero_title†, hero_subtitle† TEXT, hero_image, about_summary† TEXT, meta_title†, meta_description†; `menu_items(location ENUM('header','footer'), parent_id NULL, label†, url, sort_order, open_new_tab BOOL)`; `redirects(from_path VARCHAR(191) UNIQUE, to_path, status_code SMALLINT DEFAULT 301, is_active)`; `contact_messages(name, email, phone, subject, message TEXT, ip, is_read BOOL, created_at)`; `media_assets(path UNIQUE, original_name, mime, size_bytes, uploaded_by FK users NULL)`. Migrasi juga meng-insert baris `site_settings` id=1 dengan `site_name='APRI'`.

- [x] **Step 1: Tes gagal** — `TestMigrateCreatesTables`: setelah `testdb.New(t)`, `SHOW TABLES` memuat ke-20 tabel di atas dan `SELECT primary_color FROM site_settings WHERE id=1` = `#2F8E4A`. `TestMigrateIsIdempotent`: memanggil `db.Migrate` dua kali → error nil.
- [x] **Step 2:** `APRI_TEST_DSN=… go test ./internal/db/` → FAIL.
- [x] **Step 3:** Tulis file migrasi + `db.Open/Migrate` + `testdb.New`.
- [x] **Step 4:** Tes → PASS; `migrate down` semua lalu up lagi lewat tes `TestMigrateDownUp` → PASS.
- [x] **Step 5:** Commit `feat(api): skema database fase 1`.

---

### Task 3: Autentikasi admin & keamanan dasar

**Files:**
- Create: `apps/api/internal/auth/{password.go,session.go,handler.go,middleware.go}`, `apps/api/internal/httpx/{csrf.go,ratelimit.go}`, `apps/api/cmd/create-admin/main.go`
- Modify: `apps/api/internal/server/router.go`
- Test: `apps/api/internal/auth/handler_test.go`, `apps/api/internal/httpx/csrf_test.go`

**Interfaces:**
- Produces: `auth.User{ID int64; Name, Email, Role string; IsActive bool}`; `auth.CurrentUser(r *http.Request) (*auth.User, bool)`; `auth.RequireRole(roles ...string) func(http.Handler) http.Handler` (401 `unauthenticated` tanpa sesi, 403 `forbidden` peran salah); `auth.LoadSession(db) func(http.Handler) http.Handler` (membaca cookie, menaruh user ke context).
- Produces: `httpx.RequireCSRFHeader` middleware; `httpx.RateLimit(perMinute int)` (per IP, in-memory, 429 `too_many_requests`).
- Endpoint: `POST /api/auth/login {email,password}` → 200 `{data:{user}}` + cookie; `POST /api/auth/logout` → 204, sesi dihapus; `GET /api/auth/me` → 200 user / 401.
- Token sesi: 32 byte acak (base64url) di cookie; DB menyimpan SHA-256 hex.
- `create-admin`: `go run ./cmd/create-admin -email a@b -name "X" -role super_admin` meminta password lewat stdin (tidak di argumen), minimal 10 karakter.

- [x] **Step 1: Tes gagal** —
  - `TestLoginSuccessSetsCookie`: user admin aktif → 200, `Set-Cookie: apri_session=…; HttpOnly; SameSite=Lax`, baris `sessions` bertambah 1.
  - `TestLoginWrongPassword` dan `TestLoginUnknownEmail` → keduanya 401 `invalid_credentials` (pesan identik).
  - `TestLoginInactiveUser` → 401 `invalid_credentials`.
  - `TestMeWithExpiredSession` → 401.
  - `TestLogoutDeletesSession` → 204, `me` sesudahnya 401.
  - `TestRequireRoleParticipantForbidden`: handler uji yang dibungkus `LoadSession` + `RequireRole("admin","super_admin")`, dipanggil dengan sesi peran `participant` → 403; tanpa sesi → 401.
  - `TestLoginRateLimited`: percobaan ke-11 dalam 1 menit dari IP sama → 429.
  - `TestCSRFHeaderMissing`: `POST /api/auth/login` tanpa `X-Requested-With: apri` → 403 `csrf`.
- [x] **Step 2:** `go test ./internal/auth/ ./internal/httpx/` → FAIL.
- [x] **Step 3:** Implement (bcrypt cost 12; login membandingkan hash dummy bila email tak ada agar waktu respons setara; rate limit login 10/menit/IP).
- [x] **Step 4:** Tes → PASS.
- [x] **Step 5:** Commit `feat(api): login admin berbasis sesi cookie`.

---

### Task 4: Mesin resource konten (publik + admin)

**Files:**
- Create: `apps/api/internal/content/{resource.go,registry.go,query.go,validate.go,slug.go,public_handler.go,admin_handler.go}`
- Modify: `apps/api/internal/server/router.go`
- Test: `apps/api/internal/content/{public_handler_test.go,admin_handler_test.go,slug_test.go}`

**Interfaces:**
```go
type Kind string // "text","textarea","html","int","bool","list","file","url","email","date","datetime","enum","ref","refs"
type Field struct {
    Name string; Label string; Kind Kind
    Translatable, Required, Filterable, Searchable bool
    Options []string        // untuk enum
    Ref string              // nama resource target untuk ref/refs
    JoinTable, JoinFK, JoinRefFK string // untuk refs
}
type Visibility int // VisActiveFlag (is_active=1) | VisPublished (status='published' AND published_at<=NOW()) | VisAlways
type Resource struct {
    Name, Table, Label string
    Fields []Field
    HasSlug bool; SlugFrom string   // field sumber slug
    Visibility Visibility
    DefaultOrder string             // mis. "sort_order ASC, id DESC"
}
func Registry() map[string]Resource
```
- Resource terdaftar: `journals, researches, activities, collaborations, members, faqs, pages, posts, categories, tags, authors, menu_items, redirects` (kolom sesuai Task 2; `posts.author_id` = ref `authors`, `posts.category_id` = ref `categories`, `posts.tags` = refs `tags` via `post_tag`). `menu_items` & `redirects` hanya admin (tidak di rute publik generik).
- Publik: `GET /api/public/{resource}?locale=id|en&page=1&per_page=12&q=&<filterField>=<value>` → `{data:[item], meta:{page,per_page,total}}`, `per_page` maks 50. `GET /api/public/{resource}/{slug}?locale=` → `{data:item}` atau 404 `not_found`. Item publik: field terjemahan sudah di-resolve (tanpa suffix `_en`), plus `id`, `slug`, `updated_at`; ref di-expand jadi `{id, slug, name|title}`; refs jadi array itu.
- Admin (wajib `admin`/`super_admin`): `GET /api/admin/schema` (semua deskriptor sebagai JSON), `GET /api/admin/{resource}?page&q` (item mentah, termasuk `_en`), `GET /api/admin/{resource}/{id}`, `POST`, `PUT /{id}`, `DELETE /{id}` → 204. Error validasi: 422 `{error:"validation", fields:{name:"pesan"}}`. Setiap mutasi menulis `admin_activity_logs`.
- `content.Slugify(s string) string` (huruf kecil, ASCII, `-`), `content.UniqueSlug(db, table, base string, excludeID int64) (string, error)` (menambah `-2`, `-3`, …).

- [x] **Step 1: Tes gagal** —
  - `TestPublicListOnlyActive`: 2 jurnal aktif + 1 nonaktif → `total=2`.
  - `TestPublicDetailInactiveIs404`.
  - `TestPublicPostsVisibility`: post `published` dengan `published_at` kemarin muncul; `draft`, `archived`, dan `published` dengan `published_at` besok → tidak muncul di list dan detail 404.
  - `TestLocaleFallbackPerField`: jurnal `title_en='Journal A'`, `description_en=NULL`, `description='Deskripsi'` → `locale=en` memberi `title='Journal A'`, `description='Deskripsi'`; `locale=id` memberi `title` versi ID.
  - `TestInvalidLocaleDefaultsToID`: `locale=fr` → hasil sama dengan `id`.
  - `TestFilterAndSearch`: `members?membership_type=Individu&q=budi` → hanya baris yang cocok keduanya; `q` mencari di field `Searchable` (ID dan EN).
  - `TestPagination`: 30 item, `page=2&per_page=12` → 12 item, `total=30`; `per_page=500` → dipotong 50.
  - `TestUnknownResource404` untuk `GET /api/public/users`.
  - `TestAdminCreateGeneratesUniqueSlug`: dua jurnal dengan judul `Jurnal Teknologi & Informatika` → slug `jurnal-teknologi-informatika` dan `jurnal-teknologi-informatika-2`.
  - `TestAdminValidation`: tanpa `title` → 422 `fields.title`; `journal_url='bukan url'` → 422; enum di luar `Options` → 422.
  - `TestAdminPostTagsRoundTrip`: create post dengan `tags:[1,2]`, update ke `[2]` → `post_tag` berisi satu baris; publik detail mengembalikan `tags:[{id:2,…}]`.
  - `TestAdminRequiresAuth`: tanpa sesi → 401.
  - `TestSlugify`: `"Kolaborasi Riset: AI & Data 2026"` → `"kolaborasi-riset-ai-data-2026"`.
- [x] **Step 2:** `go test ./internal/content/` → FAIL.
- [x] **Step 3:** Implement. Query dibangun dari deskriptor dengan whitelist nama kolom (nama kolom tidak pernah diambil dari input mentah); nilai selalu parameter `?`. Field `list` disimpan JSON array string.
- [x] **Step 4:** Tes → PASS.
- [x] **Step 5:** Commit `feat(api): mesin resource konten publik dan admin`.

---

### Task 5: Berita — filter kategori/tag/penulis & feed data

**Files:**
- Modify: `apps/api/internal/content/{registry.go,query.go}`
- Test: `apps/api/internal/content/posts_test.go`

**Interfaces:**
- `GET /api/public/posts` menerima `category=<slug>`, `tag=<slug>`, `author=<slug>`, `featured=1`; urutan default `published_at DESC`. Item list menyertakan `excerpt`, `featured_image`, `published_at`, `reading_time`, `author{slug,name}`, `category{slug,name}`.
- `GET /api/public/posts/{slug}` menyertakan `content_html`, `tags`, dan `related` (maks 3 post published lain dari kategori sama).

- [x] **Step 1: Tes gagal** — `TestPostsFilterByCategorySlug`, `TestPostsFilterByTagSlug`, `TestPostsFilterByAuthorSlug` (masing-masing hanya post yang cocok & terlihat publik); `TestPostDetailRelatedExcludesSelfAndDrafts`; `TestCategoryNameFallbackEN` (kategori tanpa `name_en` → nama ID pada `locale=en`).
- [x] **Step 2:** FAIL. **Step 3:** Implement filter sebagai `Filter` khusus pada deskriptor `posts` (join via slug). **Step 4:** PASS.
- [x] **Step 5:** Commit `feat(api): filter dan detail berita`.

---

### Task 6: Media, pengaturan situs, menu, statistik, kontak, redirect

**Files:**
- Create: `apps/api/internal/media/{storage.go,upload.go,serve.go}`, `apps/api/internal/site/{settings.go,menus.go,stats.go,contact.go,redirects.go}`
- Modify: `apps/api/internal/server/router.go`
- Test: `apps/api/internal/media/upload_test.go`, `apps/api/internal/site/site_test.go`

**Interfaces:**
- `media.Storage` interface: `Save(ctx, relPath string, r io.Reader) error`, `Open(relPath string) (io.ReadSeekCloser, error)`, `Delete(relPath string) error`; `media.NewDiskStorage(root string) Storage`.
- `POST /api/admin/media` (multipart `file`) → 201 `{data:{url:"/media/2026/12/<acak>.<ext>", path, mime, size}}`; tipe dicek dari ekstensi **dan** sniff konten (`http.DetectContentType`; docx/doc/svg diterima berdasarkan ekstensi + magic zip/OLE/`<svg`).
- `GET /media/*` melayani file (`Cache-Control: public, max-age=31536000, immutable`), path traversal → 404.
- `GET /api/public/settings?locale=` → settings ter-resolve; `GET/PUT /api/admin/settings` (mentah).
- `GET /api/public/menus/{location}?locale=` → pohon `[{label,url,open_new_tab,children:[…]}]`.
- `GET /api/public/stats` → `{members, journals, collaborations, researches, activities}` (hanya yang aktif).
- `POST /api/public/contact {name,email,phone?,subject,message}` → 201; rate limit 5/menit/IP; field `website` (honeypot) terisi → 201 tanpa menyimpan. Admin: resource-like `GET /api/admin/contact-messages`, `PUT /api/admin/contact-messages/{id}/read`.
- `GET /api/public/redirects` → `[{from,to,code}]` aktif (dipakai proxy web, di-cache).

- [x] **Step 1: Tes gagal** —
  - `TestUploadAcceptsPNG` (201, file ada di disk, baris `media_assets`).
  - `TestUploadRejectsPHP` (`shell.php` → 400 `file_type`), `TestUploadRejectsDoubleExtension` (`x.jpg.php` → 400), `TestUploadRejectsSpoofedImage` (`x.jpg` berisi `<?php` → 400), `TestUploadTooLarge` (11 MB → 413); keempatnya: tidak ada file baru di `STORAGE_DIR`.
  - `TestServeMediaTraversal` (`/media/../go.mod` → 404).
  - `TestSettingsFallbackEN`, `TestMenuTreeOrder` (anak urut `sort_order`), `TestStatsCountsActiveOnly`.
  - `TestContactValidation` (email tidak valid → 422), `TestContactHoneypot` (tidak tersimpan), `TestContactRateLimit` (ke-6 → 429).
- [x] **Step 2:** FAIL. **Step 3:** Implement. **Step 4:** PASS.
- [x] **Step 5:** Commit `feat(api): media, settings, menu, statistik, kontak, redirect`.

---

### Task 7: Web — fondasi i18n, pemangkasan Acadia, brand, klien API

**Files:**
- Create: `apps/web/src/i18n/{routing.ts,request.ts,navigation.ts}`, `apps/web/src/proxy.ts`, `apps/web/messages/{id.json,en.json}`, `apps/web/src/lib/api.ts`, `apps/web/vitest.config.ts`, `apps/web/src/lib/api.test.ts`, `apps/web/.env.example`
- Move: `apps/web/src/app/(…)/*` publik → `apps/web/src/app/[locale]/(…)/*`; halaman course/dashboard/shop/event/membership/become-instructor/login-register → `apps/web/template-pages/` (referensi Fase 2/3)
- Delete: `src/app/(university)`, `(home)/home-gym-coaching`, `home-kids-education`, `home-high-school`, `home-books-shop`, `home-online-course`, `(shop)/cart`, `wishlist`, `my-account`
- Modify: `apps/web/next.config.mjs` (plugin next-intl; `rewrites` `/api/:path*` & `/media/:path*` → `API_INTERNAL_URL`; `images.remotePatterns` untuk `PUBLIC_BASE_URL`), `apps/web/public/assets/scss/utils/_colors.scss` (`--tp-theme-primary: #2F8E4A` dan turunan hijau yang selaras), `src/app/layout.tsx` → `src/app/[locale]/layout.tsx` (`<html lang={locale}>`, `NextIntlClientProvider`), `package.json` (scripts `test`, `test:e2e`)

**Interfaces:**
- `routing = defineRouting({ locales: ['id','en'], defaultLocale: 'id', localePrefix: 'always' })`.
- `apiGet<T>(path: string, opts?: { locale?: 'id'|'en'; revalidate?: number; query?: Record<string,string|number|undefined> }): Promise<T>` — server-side memakai `API_INTERNAL_URL` (default `http://127.0.0.1:8080`), `next: { revalidate: opts.revalidate ?? 60 }`; 404 melempar `NotFoundError` (halaman memanggil `notFound()`), status lain ≥400 melempar `ApiError(status, code)`.
- Tipe di `src/types/api.ts`: `Paged<T> = { data: T[]; meta: { page: number; per_page: number; total: number } }`, `Journal`, `Research`, `Activity`, `Collaboration`, `Member`, `Faq`, `Page`, `Post`, `PostListItem`, `Category`, `Tag`, `Author`, `Settings`, `MenuItem`, `Stats` — field persis sama dengan JSON publik Task 4–6.
- Pesan UI (`messages/*.json`) memakai namespace `nav`, `common`, `home`, `journals`, `researches`, `activities`, `collaborations`, `members`, `news`, `contact`, `faq`, `notFound`.

- [x] **Step 1: Tes gagal** (Vitest) — `apiGet` membangun URL `…/api/public/journals?locale=en&page=2` dari `query`; melempar `NotFoundError` pada 404; melempar `ApiError` dengan `status=500`.
- [x] **Step 2:** `npm test` → FAIL. **Step 3:** Implement + pindahkan/pangkas rute + i18n. **Step 4:** `npm test` → PASS; `npm run build` sukses; `npm run dev` lalu `/` → 307 ke `/id`, `/en` merender home Acadia dengan `<html lang="en">`.
- [x] **Step 5:** Commit `feat(web): fondasi i18n, pangkas template, klien API`.

---

### Task 8: Web — header, footer, layout publik dari API

**Files:**
- Create: `apps/web/src/app/[locale]/(site)/layout.tsx`, `apps/web/src/components/site/{site-header.tsx,site-footer.tsx,language-switcher.tsx}`, `apps/web/playwright.config.ts`, `apps/web/e2e/layout.spec.ts`, `apps/api/cmd/seed-e2e/main.go`
- Modify: komponen Acadia `components/header/header-one.tsx` / `header-two.tsx` / navbar & `components/footer/footer-one.tsx` agar menerima props `menu: MenuItem[]`, `settings: Settings` (data dummy `menu-data.ts`/`footer-links.ts` tidak lagi dipakai di rute publik)

**Interfaces:**
- `SiteHeader({ menu, settings, locale })`, `SiteFooter({ menu, settings, locale })` — server component pembungkus yang memanggil komponen Acadia.
- `LanguageSwitcher` — client; mengganti prefiks locale pada path aktif, mempertahankan query.

- [x] **Step 1:** Playwright `e2e/layout.spec.ts` (gagal dulu): `/id` menampilkan logo dari settings, item menu header dari API, footer berisi email kontak; klik `EN` di `/id/jurnal?page=2` → URL `/en/jurnal?page=2`.
- [x] **Step 2:** Jalankan → FAIL. **Step 3:** Implement. **Step 4:** PASS.
- [x] **Step 5:** Commit `feat(web): header dan footer dinamis + pemilih bahasa`.

> Playwright berjalan terhadap `go run ./cmd/api` (DB `new_apri_test` di-seed oleh `apps/api/cmd/seed-e2e`, dibuat di task ini: 1 admin `admin@apri.test`, 3 data per resource termasuk satu nonaktif/draft, settings, menu) dan `next dev`. Konfigurasi `webServer` di `playwright.config.ts` menyalakan keduanya.

---

### Task 9: Web — halaman profil publik

**Files (semua di `apps/web/src/app/[locale]/(site)/`, memakai komponen Acadia yang disebut):**

| Rute | Komponen Acadia yang dipakai ulang | Data |
|---|---|---|
| `page.tsx` (beranda) | `hero-area-one`, `service-one` (4 unit: Profil, E-Learning*, Penerbitan*, Jurnal; *badge "Segera hadir" tanpa tautan), `about-one`, `counter-one`, `event-area`, `blog-one`, `brand/brand-area` (logo mitra = `collaborations.cover_image`), `cta-one` | settings, stats, activities (4 terbaru), posts (3 terbaru), collaborations |
| `tentang/page.tsx` | `about-banner`, `mission-area`, `counter-six`, `team-area` (anggota `membership_type='Pengurus'` bila ada) | settings, stats, members |
| `jurnal/page.tsx`, `jurnal/[slug]/page.tsx` | kartu `course` grid + `breadcrumb-one`; detail: tombol "Kunjungi Jurnal" (`target=_blank rel="noopener"`) ke `journal_url` | journals |
| `penelitian/…`, `kerjasama/…`, `aktivitas/…` | list: grid kartu + filter (komponen filter `course-with-filter`) ; detail: layout `event-details` | resource masing-masing |
| `anggota/…` | `instructor` (grid), detail: `author`/`instructor` detail | members |
| `berita/page.tsx`, `berita/[slug]/page.tsx` | `(blog)/blog-standard` + sidebar (kategori, tag, pencarian), `blog-details` | posts, categories, tags |
| `p/[slug]/page.tsx` | layout `privacy-policy` | pages |
| `faq/page.tsx` | `(pages)/faq` (accordion) | faqs |
| `kontak/page.tsx` | `contact` (form → `POST /api/public/contact`, honeypot `website`, pesan sukses/galat dari `messages`) | settings |
| `not-found.tsx` | `not-found` Acadia, teks dari `messages.notFound` | — |

**Interfaces:**
- Parameter list di URL: `page`, `q`, dan filter (`kategori`, `status`, `tipe`, `wilayah`, `tag`, `penulis`) dipetakan ke filter API (`category`, `status`, `<resource>_type`, `region`, `tag`, `author`).
- Konten HTML (`body_html`, `content_html`, `description`) dirender lewat `SafeHtml({ html })` yang menyanitasi dengan `isomorphic-dompurify`.

- [x] **Step 1:** Playwright `e2e/public.spec.ts` (gagal dulu): tiap rute list menampilkan 2 item aktif (bukan yang nonaktif); detail item aktif 200 dengan judulnya; detail nonaktif/draft → halaman 404 Acadia (status 404); `/en/jurnal/<slug>` dengan `title_en` kosong menampilkan judul ID; filter `?q=` mempersempit hasil; form kontak sukses menampilkan pesan terima kasih.
- [x] **Step 2:** FAIL. **Step 3:** Implement rute per baris tabel. **Step 4:** PASS; `npm run build` sukses.
- [x] **Step 5:** Commit per kelompok rute (beranda+tentang, direktori, berita, halaman statis+kontak).

---

### Task 10: Web — SEO & redirect URL lama

**Files:**
- Create: `apps/web/src/lib/seo.ts`, `apps/web/src/lib/legacy-redirects.ts`, `apps/web/src/lib/legacy-redirects.test.ts`, `apps/web/src/app/sitemap.ts`, `apps/web/src/app/robots.ts`, `apps/web/src/app/feed.xml/route.ts`
- Modify: `apps/web/next.config.mjs` (`redirects()` dari `legacyRedirects`), `apps/web/src/proxy.ts` (cek redirect DB sebelum next-intl), semua `page.tsx` publik (`generateMetadata` memakai `buildMetadata`)

**Interfaces:**
- `buildMetadata({ locale, path, title, description?, image? }): Metadata` — `alternates.canonical = ${SITE_URL}/${locale}${path}`, `alternates.languages = { id, en, 'x-default': id }`, Open Graph & Twitter.
- `legacyRedirects: { source: string; destination: string; permanent: true }[]`, persis:

| Lama | Baru |
|---|---|
| `/about` | `/id/tentang` |
| `/contact` | `/id/kontak` |
| `/jurnal`, `/jurnal/:slug` | `/id/jurnal`, `/id/jurnal/:slug` |
| `/penelitian(/:slug)`, `/aktivitas(/:slug)`, `/kerjasama(/:slug)`, `/anggota(/:slug)` | sama dengan prefiks `/id` |
| `/p/jurnal`, `/p/penelitian`, `/p/aktivitas`, `/p/kerjasama`, `/p/anggota` | `/id/jurnal` dst. (didaftarkan **sebelum** `/p/:slug`) |
| `/p/:slug` | `/id/p/:slug` |
| `/posts/:slug` | `/id/berita/:slug` |
| `/category/:slug` | `/id/berita?kategori=:slug` |
| `/category` , `/artikel`, `/search` | `/id/berita` (query `q` dipertahankan) |
| `/tags/:slug` | `/id/berita?tag=:slug` |
| `/authors/:slug` | `/id/berita?penulis=:slug` |
| `/privacy-policy` | `/id/p/kebijakan-privasi` |
| `/terms-of-service` | `/id/p/syarat-ketentuan` |
| `/editorial-guidelines`, `/advertise` | `/id/tentang` |
| `/blog-single`, `/blog-single-alt`, `/classic`, `/minimal`, `/personal`, `/personal-alt` | `/id` |

- Proxy: ambil `GET /api/public/redirects` (cache in-memory 5 menit), cocokkan path persis → redirect dengan `code`; lalu next-intl.
- `sitemap.ts`: semua item publik terlihat × 2 locale, dengan `alternates.languages`. `robots.ts`: allow `/`, disallow `/admin`, `/api`; sitemap URL. `feed.xml`: RSS 2.0, 20 post terbaru (ID).

- [x] **Step 1: Tes gagal** — Vitest: setiap baris tabel di atas cocok (`/jurnal/abc` → `/id/jurnal/abc`; `/p/jurnal` → `/id/jurnal`, bukan `/id/p/jurnal`); tidak ada `destination` yang juga cocok dengan `source` lain (tidak ada rantai). `buildMetadata` menghasilkan canonical & hreflang yang benar. Playwright `e2e/seo.spec.ts`: `GET /jurnal/tidak-ada` → satu respons 308/301 ke `/id/jurnal/tidak-ada` lalu status 404; `/sitemap.xml` memuat URL `/id/…` dan `/en/…` item aktif dan **tidak** memuat item draft/nonaktif; `/feed.xml` tidak memuat post terjadwal masa depan; redirect dari tabel `redirects` DB berjalan.
- [x] **Step 2:** FAIL. **Step 3:** Implement. **Step 4:** PASS.
- [x] **Step 5:** Commit `feat(web): seo, sitemap, feed, redirect url lama`.

---

### Task 11: Web — panel admin

**Files:**
- Create: `apps/web/src/app/admin/login/page.tsx`, `apps/web/src/app/admin/(panel)/layout.tsx`, `apps/web/src/app/admin/(panel)/page.tsx` (ringkasan: statistik + pesan kontak terbaru), `apps/web/src/app/admin/(panel)/[resource]/page.tsx`, `[resource]/new/page.tsx`, `[resource]/[id]/page.tsx`, `apps/web/src/app/admin/(panel)/settings/page.tsx`, `apps/web/src/app/admin/(panel)/contact-messages/page.tsx`
- Create: `apps/web/src/components/admin/{admin-sidebar.tsx,resource-table.tsx,resource-form.tsx,field-input.tsx,locale-tabs.tsx,rich-text.tsx,media-input.tsx,ref-select.tsx}`, `apps/web/src/lib/admin-api.ts`
- Reuse: kerangka `components/dashboard/dashboard-content-wrapper.tsx`, `dashboard-banner.tsx`, gaya tabel/form dari `dashboard/(instructor)` (dipindah ke `template-pages` di Task 7 — salin markup yang diperlukan ke komponen admin)

**Interfaces:**
- `admin-api.ts`: `adminFetch<T>(path, init?)` — selalu `credentials: 'include'`, header `X-Requested-With: apri`, 401 → `router.replace('/admin/login')`; 422 → melempar `ValidationError(fields: Record<string,string>)`.
- `(panel)/layout.tsx` server: memanggil `GET /api/auth/me` meneruskan cookie; bukan admin → `redirect('/admin/login')`.
- `ResourceForm({ schema: Resource, value?: Record<string,unknown> })` merender `FieldInput` per field berdasarkan `Kind`: `text/url/email` input, `textarea`, `html` → `RichText` (TipTap, tombol sisip gambar via `MediaInput`), `int`, `bool` switch, `list` input tag, `file` → `MediaInput` (unggah ke `/api/admin/media`, simpan `url`), `date/datetime`, `enum` select, `ref` / `refs` → `RefSelect` (memuat `GET /api/admin/{ref}`). Field `Translatable` dirender dua kali di dalam `LocaleTabs` (tab "Indonesia" wajib, tab "English" opsional, nama field `<name>_en`).
- Sidebar: Beranda, Berita (Post, Kategori, Tag, Penulis), Profil (Halaman, Anggota, Kerja Sama, Penelitian, Aktivitas, Jurnal, FAQ), Situs (Pengaturan, Menu, Redirect), Pesan Kontak, Keluar. Label dari `Resource.Label`.
- Setelah simpan: panggil `POST /api/revalidate` Next (route handler `src/app/api/revalidate/route.ts`, hanya menerima request dengan cookie admin valid) → `revalidatePath('/[locale]', 'layout')`. *(Catatan: `/api/revalidate` dilayani Next, bukan Go. Rewrite `/api/:path*` dari Task 7 bertipe default (afterFiles), jadi route handler Next ini didahulukan; Nginx produksi meneruskan path ini ke Next — lihat Task 13.)*

- [x] **Step 1:** Playwright `e2e/admin.spec.ts` (gagal dulu): `/admin` tanpa login → `/admin/login`; login salah menampilkan "Email atau password salah"; login benar → dashboard; buat jurnal dengan judul ID + EN + unggah sampul PNG → muncul di `/id/jurnal` dan `/en/jurnal` dengan judul masing-masing; simpan tanpa judul menampilkan pesan galat di bawah field; buat post dengan kategori & 2 tag, status published → tampil di `/id/berita`; ubah pengaturan `hero_title` → beranda berubah; keluar → kembali ke login.
- [x] **Step 2:** FAIL. **Step 3:** Implement. **Step 4:** PASS; `npm run build` sukses.
- [x] **Step 5:** Commit `feat(web): panel admin konten`.

---

### Task 12: Migrasi data dari Laravel

**Files:**
- Create: `apps/api/internal/legacy/{migrate.go,mapping.go,html.go,files.go}`, `apps/api/cmd/migrate-legacy/main.go`
- Test: `apps/api/internal/legacy/{migrate_test.go,html_test.go}`, fixture `apps/api/internal/legacy/testdata/legacy_schema.sql` (subset skema Laravel: tabel `posts, categories, tags, post_tag, authors, pages, journals, researches, activities, collaborations, members, site_settings, menus, menu_items, redirects` dengan kolom persis seperti migrasi Laravel di `D:\apri\database\migrations`)

**Interfaces:**
- `legacy.Run(ctx, src *sqlx.DB, dst *sqlx.DB, files FileCopier, opts Options) (Report, error)`; `Options{ LegacyBaseURL string; DryRun bool }`; `Report` berisi jumlah `inserted/updated/skipped` per tabel dan daftar file yang hilang.
- `legacy.RewriteHTML(html, legacyBaseURL string) string` — mengganti `src`/`href` yang diawali `/storage/` atau `<legacyBaseURL>/storage/` (http maupun https) menjadi `/media/`.
- `FileCopier.Copy(relPath string) (newURL string, err error)` — menyalin dari `LEGACY_STORAGE_DIR/<relPath>` ke storage baru dengan path relatif sama, mengembalikan `/media/<relPath>`; file tidak ada → dicatat di `Report.MissingFiles`, kolom diisi NULL.
- Pemetaan: upsert berdasarkan `slug` (`INSERT … ON DUPLICATE KEY UPDATE`) sehingga perintah bisa diulang; status post `draft,in_review,needs_revision,approved,scheduled` → `draft` kecuali `scheduled` dengan `scheduled_at` → `published` + `published_at=scheduled_at`; `published` → `published`; `archived` → `archived`. `posts.content_html` lama → `content_html` (ID). `site_settings` lama → kolom yang sama namanya; `site_name` tetap `APRI` bila lama berisi `Apri Magazine`. `comments` & `users` tidak disentuh. `menus/menu_items` lama → `menu_items` (location `header`/`footer` sesuai menu lama); URL internal disimpan **tanpa** prefiks locale dan dipetakan ke rute baru memakai fungsi Go `legacy.MapPath(old string) string` yang mengikuti tabel Task 10 tanpa `/id` (mis. `/posts/x` → `/berita/x`, `/about` → `/tentang`); komponen menu web menambahkan locale aktif ke URL yang diawali `/`. Tambah tes `TestMapPath` untuk lima contoh tersebut.
- CLI: `go run ./cmd/migrate-legacy [-dry-run]` membaca `LEGACY_DSN`, `DATABASE_DSN`, `LEGACY_STORAGE_DIR`, `STORAGE_DIR`, `LEGACY_BASE_URL`; mencetak `Report` sebagai tabel.

- [x] **Step 1: Tes gagal** —
  - `TestRewriteHTML`: `<img src="/storage/posts/a.jpg">`, `<img src="https://apri.or.id/storage/b.png">`, `<a href="http://apri.or.id/storage/c.pdf">` → `/media/posts/a.jpg`, `/media/b.png`, `/media/c.pdf`; `<img src="https://lain.com/storage/x.jpg">` tidak berubah.
  - `TestMigrateJournalsAndFiles`: 2 jurnal fixture (satu dengan `cover_image` yang ada, satu yang hilang) → 2 baris di `dst`, `cover_image='/media/journals/a.jpg'` dan file tersalin; yang hilang → NULL + tercatat di `MissingFiles`.
  - `TestMigratePostStatuses`: tiap status lama terpetakan seperti di atas; tag & kategori terhubung.
  - `TestMigrateIsIdempotent`: `Run` dua kali → jumlah baris sama, run kedua `inserted=0`.
  - `TestMigrateDryRunWritesNothing`.
- [x] **Step 2:** FAIL. **Step 3:** Implement (satu transaksi per tabel). **Step 4:** PASS.
- [x] **Step 5:** Uji coba ke salinan nyata: `go run ./cmd/migrate-legacy -dry-run` terhadap DB lama → laporan masuk akal (jumlah per tabel sama dengan `SELECT COUNT(*)` di DB lama untuk baris yang dimigrasi); tunjukkan laporan ke pemilik proyek sebelum run sungguhan.
- [x] **Step 6:** Commit `feat(api): migrasi data dari situs laravel`.

---

### Task 13: Deploy & cutover

**Files:**
- Create: `deploy/apri-api.service`, `deploy/apri-web.service` (systemd, user non-root, `Restart=always`, `EnvironmentFile=/etc/apri/*.env`), `deploy/nginx-apri.conf` (HTTPS; `/api/` dan `/media/` → Go `127.0.0.1:8080`, kecuali `/api/revalidate` → Next; sisanya → Next `127.0.0.1:3000`; `client_max_body_size 12m`), `deploy/api.env.example`, `deploy/web.env.example`, `deploy/backup.sh` (mysqldump `new-apri` + tar `STORAGE_DIR`, simpan 14 hari), `docs/cutover-fase-1.md`
- Modify: `README.md` (langkah dev & deploy)

**Interfaces:**
- `cmd/api` menjalankan `db.Migrate` saat start bila `AUTO_MIGRATE=true`.
- `docs/cutover-fase-1.md` berisi checklist: backup DB & storage Laravel → `migrate-legacy -dry-run` → review laporan → run → buat admin → cek 20 URL lama acak (lihat tabel Task 10) → ganti server block domain ke Next/Go → submit sitemap di Google Search Console → pantau 404 seminggu (log Nginx) dan tambahkan baris `redirects` bila perlu.

- [ ] **Step 1:** `go build -o bin/apri-api ./cmd/api` dan `npm run build` sukses; `nginx -t` terhadap file contoh (di VPS/staging) lulus.
- [ ] **Step 2:** Di staging: jalankan kedua service, jalankan seluruh suite Playwright terhadap URL staging (`BASE_URL=https://staging… npx playwright test`) → PASS.
- [x] **Step 3:** Commit `chore: konfigurasi deploy dan checklist cutover`.

---

## Catatan ruang lingkup

Tidak termasuk Fase 1 (sesuai spec bagian 9): akun peserta, login Google/Apple, course, webinar, Midtrans, sertifikat, email SMTP, penerbitan. Tabel `users` sudah menyiapkan peran `participant` & `instructor` agar Fase 2 tidak perlu mengubah skema auth.
