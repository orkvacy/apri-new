# PRD & Desain — Platform APRI (Next.js + Go)

- Tanggal: 2026-12-10
- Status: Draft, menunggu persetujuan
- Pemilik produk: APRI (Association for Research and Informatics Studies)
- Keterangan: poin bertanda **[usulan]** adalah keputusan penulis dokumen yang belum dikonfirmasi eksplisit — silakan dikoreksi.

---

## 1. Latar belakang & tujuan

APRI adalah satu organisasi yang menaungi beberapa unit layanan. Saat ini APRI punya situs Laravel (CMS editorial + jurnal, penelitian, aktivitas, kerja sama, anggota) di `D:\apri`. Situs itu akan **diganti total** oleh platform baru berbasis **Next.js (frontend) + Go (backend API) + MySQL**.

Platform baru adalah **"rumah" APRI**: satu situs yang memuat:

1. **Profil APRI** — organisasi, visi-misi, anggota, kerja sama, penelitian, aktivitas, berita/artikel.
2. **E-Learning** — course (mandiri & live) dan webinar (gratis & berbayar), dengan sertifikat.
3. **Penerbitan Buku** — layanan untuk penulis: kirim naskah, pilih paket (ISBN, layout, cetak), bayar, pantau proses.
4. **Jurnal** — direktori jurnal dengan tautan langsung ke situs jurnal masing-masing (OJS dsb.).
5. **Pembayaran** online via **Midtrans**.

### Kenapa
- Menyatukan semua unit APRI di satu identitas dan satu akun pengguna.
- Pendaftaran & pembayaran pelatihan/webinar/penerbitan bisa dilakukan sendiri lewat web (bukan manual), terlihat profesional.

### Ukuran sukses
- Profil APRI live di stack baru tanpa kehilangan konten & URL lama (SEO tidak turun).
- Peserta bisa daftar akun → ikut course/webinar → bayar → belajar → unduh sertifikat **tanpa campur tangan admin**.
- Penulis bisa mengajukan naskah dan memantau status sendiri.

## 2. Tujuan, non-tujuan, anti-tujuan

**Tujuan**
- Reuse template **Acadia (Next.js 16, React 19, Bootstrap 5, SCSS)** semaksimal mungkin — jangan membangun ulang UI yang sudah ada.
- Dwibahasa **Indonesia (utama) & Inggris**.
- Satu akun untuk semua layanan; login email/password, **Google**, **Apple**.
- Sertifikat dengan kode unik dan halaman verifikasi publik.

**Non-tujuan (tidak dibangun)**
- Bagi hasil / saldo / penarikan dana instruktur — honor instruktur diurus APRI di luar sistem.
- Toko buku (jual buku fisik/e-book, ongkir, stok). Buku terbitan hanya ditampilkan sebagai etalase.
- Manajemen naskah jurnal (submission/review artikel) — itu tetap di OJS/situs jurnal masing-masing.
- Hosting video sendiri.
- Aplikasi mobile native.

**Anti-tujuan (gagal walaupun "jalan")**
- Konten/URL lama hilang atau 404 setelah migrasi.
- Akses course terbuka tanpa pembayaran terverifikasi, atau pembayaran sukses tapi akses tidak terbuka.
- Course tayang tanpa persetujuan admin APRI.
- Template Acadia ditulis ulang dari nol / tampilan jadi tidak konsisten antar bagian.

## 3. Pengguna & peran

| Peran | Siapa | Bisa apa |
|---|---|---|
| Pengunjung | Publik | Lihat profil, berita, katalog course/webinar, jurnal, paket penerbitan, verifikasi sertifikat |
| Peserta | Siapa pun yang mendaftar akun | Ikut course/webinar, bayar, belajar, sertifikat, ajukan naskah buku, lihat pesanan |
| Instruktur | Peserta yang disetujui admin (pengajar APRI maupun luar) | Buat & kelola materi course/webinar miliknya, lihat peserta & progres, jawab Q&A |
| Admin | Tim APRI | Semua konten, persetujuan instruktur & course, harga, webinar, penerbitan, pesanan, pengguna, pengaturan |
| Super Admin | Pengelola sistem | Admin + kelola akun admin & pengaturan sistem |

**[usulan]** Peran admin dibuat cukup satu level "Admin" + "Super Admin" di fase awal; peran per-unit (mis. admin penerbitan saja) ditambahkan nanti bila perlu.

## 4. Lingkup fitur

### 4.1 Profil APRI (Fase 1 — prioritas utama)
Halaman (reuse Acadia):
- **Beranda** — reuse salah satu varian home Acadia **[usulan: `home-online-course` atau home utama]**; berisi hero APRI, ringkasan 4 unit (Profil/E-Learning/Penerbitan/Jurnal), course & webinar terbaru, berita terbaru, mitra, angka statistik.
- **Tentang** (`about`), visi-misi (komponen `mission`), sejarah, struktur organisasi (komponen `instructor`/team).
- **Anggota** — daftar + filter (tipe keanggotaan, wilayah) + detail.
- **Kerja Sama** — daftar + filter + detail (dokumen MoU/LoA opsional).
- **Penelitian** — daftar + filter + detail.
- **Aktivitas / Kegiatan** — reuse `event` & `event-details`.
- **Berita / Artikel** — reuse `blog-*`; kategori, tag, penulis, pencarian.
- **Jurnal** — direktori jurnal (sampul, nama, institusi, akreditasi/SINTA, periode, indeksasi) + tombol "Kunjungi Jurnal" ke `journal_url`.
- **Halaman dinamis** (`/p/{slug}`), Kontak, FAQ, Kebijakan Privasi, Syarat & Ketentuan.
- SEO: meta per halaman, Open Graph, `sitemap.xml`, `robots.txt`, RSS `feed.xml`, hreflang id/en.

### 4.2 Akun & autentikasi
- Daftar/login email + password (verifikasi email, lupa password).
- **Login Google** (OAuth) dan **Login Apple** (Sign in with Apple — butuh akun Apple Developer berbayar; bila belum siap, Apple menyusul tanpa mengubah desain).
- Satu akun bisa terhubung ke beberapa metode login (email + Google + Apple) berdasarkan email terverifikasi.
- Profil: nama lengkap (dipakai di sertifikat), instansi, WhatsApp, foto.

### 4.3 E-Learning — Course
- **Tipe course**: *mandiri* (self-paced), *live* (sesi terjadwal), atau *campuran*.
- Struktur: Course → Bab (section) → Pelajaran (lesson). Jenis pelajaran: video, dokumen/PDF, teks, kuis, sesi live (jadwal + link Zoom/Meet, link muncul hanya untuk peserta terdaftar), rekaman sesi.
- **Video**: tidak disimpan di server. **[usulan]** Fase awal mendukung embed YouTube (unlisted) dan Vimeo/Bunny Stream; field per pelajaran = provider + ID video. Catatan: YouTube unlisted bisa bocor jika link disebar.
- **Kuis**: pilihan ganda, nilai minimum lulus per kuis.
- **Progres**: per pelajaran (selesai/belum), persentase per course.
- **Sertifikat course**: otomatis setelah semua pelajaran wajib selesai & kuis lulus.
- **Masa akses**: course yang sudah dibeli/diikuti dapat diakses **selamanya** (tanpa tanggal kedaluwarsa). Akses hanya dicabut jika admin mencatat refund.
- **Harga**: ditetapkan admin (gratis atau berbayar; harga coret/diskon opsional). Instruktur hanya mengusulkan lewat catatan.
- Katalog: reuse `course-with-filter`/`course-categories`; detail reuse `course-details`; ruang belajar reuse `course-lesson`.
- Ulasan & rating dari peserta; Q&A per course.

### 4.4 E-Learning — Webinar
- Webinar = acara satu kali/beberapa sesi dengan tanggal, waktu, pembicara, link meeting, kuota (opsional).
- **Gratis atau berbayar.** Semua peserta **wajib punya akun** (alur sama dengan course; tanpa langkah bayar bila gratis).
- Link meeting tampil di dashboard peserta + dikirim email (H-1 dan H-1 jam **[usulan]**).
- **Sertifikat webinar**: **[usulan]** terbuka setelah peserta mengisi presensi/feedback yang dibuka admin pada saat/setelah acara (mencegah yang tidak hadir dapat sertifikat). Admin juga bisa menerbitkan manual.
- Rekaman webinar opsional ditautkan setelah acara.
- Reuse tampilan `event` / `event-details` / `up-coming`.

### 4.5 Sertifikat
- Dibuat sebagai **PDF** oleh backend dari template desain per course/webinar (latar gambar + posisi nama, judul, tanggal, nomor, QR).
- Nomor unik + **halaman verifikasi publik** `/sertifikat/{kode}` (QR di sertifikat mengarah ke sini).
- Admin bisa mencabut sertifikat.

### 4.6 Penerbitan Buku (layanan penulis)
- Halaman **Penerbitan**: penjelasan layanan + **paket** (dikelola admin: nama, isi layanan, harga mulai, apakah harga final perlu konfirmasi).
- Alur:
  1. Penulis (login) pilih paket → isi formulir: judul, jenis buku, nama penulis/kontributor, perkiraan halaman, jumlah eksemplar (jika cetak), catatan → **unggah naskah** (DOC/DOCX/PDF, maks. **[usulan]** 50 MB).
  2. Paket harga tetap → langsung bayar. Paket bervariasi (cetak) → **admin menerbitkan tagihan** final → penulis bayar dari dashboard.
  3. Admin mengubah status: *Diterima → Review → Layout → Revisi Penulis → Pengajuan ISBN → Cetak → Dikirim → Selesai* (atau *Ditolak/Dibatalkan*).
  4. Admin unggah file (proof layout, sertifikat ISBN, dsb.); penulis bisa memberi catatan revisi & unggah ulang naskah.
  5. Setiap perubahan status → notifikasi email.
- **Katalog "Buku Terbitan APRI"** (etalase): sampul, judul, penulis, ISBN, sinopsis, tautan beli eksternal opsional. Reuse `shop-grid`/`shop-details` tanpa keranjang.

### 4.7 Pembayaran (Midtrans)
- **Midtrans Snap** untuk course, webinar berbayar, dan tagihan penerbitan.
- Satu model **Order** untuk semua jenis item (course, webinar, invoice penerbitan).
- Akses/status hanya berubah berdasarkan **notifikasi (webhook) Midtrans** yang diverifikasi signature-nya — bukan dari redirect browser.
- Status order: `pending`, `paid`, `expired`, `failed`, `refunded` (refund dicatat manual oleh admin).
- Kode voucher/diskon: **[usulan]** fase berikutnya, bukan MVP.
- Invoice/kuitansi PDF dapat diunduh peserta.
- Mode Sandbox dan Production diatur lewat env.

### 4.8 Dashboard Peserta (reuse `dashboard/(student)`)
- Ringkasan: course aktif, webinar mendatang, naskah dalam proses.
- Course saya (progres, lanjutkan belajar), Webinar saya (jadwal, link, rekaman).
- Sertifikat saya (unduh, salin link verifikasi).
- Naskah saya (status, file, tagihan, catatan revisi).
- Pesanan & pembayaran (status, bayar ulang yang pending, invoice).
- Pengaturan profil & metode login terhubung.
- Tombol **"Menjadi Instruktur"** (reuse `become-instructor`).

### 4.9 Dashboard Instruktur (reuse `dashboard/(instructor)`, dipangkas)
- Pengajuan menjadi instruktur: CV, keahlian, contoh materi → disetujui admin. Admin juga bisa mengangkat langsung.
- Course/webinar saya: buat & edit (bab, pelajaran, video, kuis, jadwal live) — reuse `create-new-course`.
- Alur status course: *Draft → Diajukan → Disetujui (Tayang) / Dikembalikan dengan catatan*. Perubahan pada course yang sudah tayang **[usulan]**: materi baru/edit langsung tampil, perubahan judul/harga/deskripsi lewat persetujuan admin.
- Peserta & progres, Q&A, ulasan, pengumuman ke peserta.
- **Dihapus dari Acadia**: earning, order, withdrawal, my-bundle.

### 4.10 Panel Admin (`/admin`, dalam aplikasi Next.js yang sama, memakai komponen dashboard Acadia)
- Konten profil: halaman, berita (kategori/tag/penulis), anggota, kerja sama, penelitian, aktivitas, jurnal, FAQ, menu, pengaturan situs (logo, warna, sosial media, SEO default).
- E-Learning: kategori, course (review & setujui, harga), webinar, presensi webinar, template sertifikat, ulasan.
- Instruktur: pengajuan, daftar, nonaktifkan.
- Penerbitan: paket, naskah masuk & perubahan status, tagihan, katalog buku terbitan.
- Pesanan & pembayaran: daftar, filter, detail, tandai refund, ekspor CSV.
- Pengguna: daftar, peran, nonaktifkan.
- Redirect URL (301) untuk SEO.
- Log aktivitas admin.
- Konten dwibahasa: setiap form konten punya tab **ID / EN**.

### 4.11 Notifikasi email (SMTP, disediakan APRI)
Verifikasi email, reset password, pembayaran berhasil/kedaluwarsa, pendaftaran course/webinar, pengingat webinar, sertifikat terbit, perubahan status naskah, tagihan penerbitan baru, status pengajuan instruktur/course. Template dwibahasa mengikuti bahasa pilihan pengguna.

## 5. Dwibahasa (ID/EN)
- URL berprefiks bahasa: `/id/...` dan `/en/...`; `/` mengarah ke `/id` (atau sesuai bahasa browser **[usulan]**). Pemilih bahasa di header.
- Teks antarmuka (label, tombol) di file terjemahan Next.js (**[usulan]** `next-intl`).
- Konten dari database: setiap entitas yang tampil publik punya field terjemahan ID & EN. **Jika EN kosong, tampilkan ID** (fallback), sehingga admin tidak wajib menerjemahkan semuanya.
- Slug **[usulan]**: satu slug per konten (tidak diterjemahkan) untuk menyederhanakan redirect & tautan.
- SEO: `hreflang` dan sitemap per bahasa.

## 6. Migrasi dari situs Laravel lama
Sumber: database MySQL situs Laravel + folder `storage/public`. Target: database MySQL **`new-apri`**.

| Data lama | Ke entitas baru | Catatan |
|---|---|---|
| `posts`, `categories`, `tags`, `post_tag`, `authors` | Berita/Artikel | `content_html` dipertahankan; status non-published ikut sebagai draft |
| `pages` | Halaman dinamis | |
| `journals` | Jurnal | termasuk `journal_url`, indeksasi, akreditasi, dokumen kerja sama |
| `researches` | Penelitian | |
| `activities` | Aktivitas | |
| `collaborations` | Kerja Sama | |
| `members` | Anggota | |
| `site_settings`, `menus`, `menu_items` | Pengaturan situs & menu | warna brand lama `#2F8E4A` dipakai sebagai warna utama **[usulan]** |
| `redirects` | Redirect | |
| `comments` | — | Tidak dimigrasi; fitur komentar artikel tidak dilanjutkan (diputuskan APRI) |
| `users` (admin/editor/writer) | — | akun admin dibuat ulang; password lama tidak dibawa |
| File unggahan (gambar, PDF) | Storage baru | path diperbarui |

- Konten lama yang berbahasa campur dimasukkan ke field sesuai bahasanya bila jelas; jika tidak, masuk ke field ID.
- **Redirect URL lama** (permanen 301): `/jurnal/{slug}` → `/id/jurnal/{slug}`, `/penelitian/...`, `/aktivitas/...`, `/kerjasama/...`, `/anggota/...`, `/posts/{slug}` → `/id/berita/{slug}`, `/category/{slug}`, `/tags/{slug}`, `/authors/{slug}`, `/p/{slug}`, `/about`, `/contact`, `/artikel`, `/search`, dan redirect `/p/jurnal` dsb. yang sudah ada.
- Migrasi berupa **skrip Go satu kali** (idempoten, bisa diulang) yang membaca DB lama dan menulis ke `new-apri`.

## 7. Arsitektur (pendekatan A — disetujui)

### 7.1 Pendekatan yang dipertimbangkan
| | Pendekatan | Trade-off | Keputusan |
|---|---|---|---|
| **A** | Satu aplikasi Next.js (publik + dashboard peserta + instruktur + `/admin`) + satu Go API | Satu basis kode & gaya, reuse Acadia maksimal, deploy 2 service; admin ikut terdampak jika app bermasalah | **Dipilih** — paling sesuai "reuse, jangan rebuild" |
| B | Dua app Next.js (publik & admin terpisah) + Go API | Admin terisolasi, tapi dua proyek, komponen disalin dua kali | Ditolak |
| C | Next.js publik + admin dirender Go memakai HTML Edudash | Dapat UI admin lengkap, tapi dua teknologi tampilan & konversi Blade manual, i18n dobel | Ditolak |

### 7.2 Komponen
```
[Browser] ──> Next.js (Acadia, App Router, SSR/ISR)  ──REST/JSON──>  Go API  ──> MySQL (new-apri)
                                                                    ├─> Storage file (lokal VPS / S3-compatible)
                                                                    ├─> Midtrans (Snap + webhook)
                                                                    ├─> SMTP
                                                                    └─> Google / Apple OAuth
```
- **Frontend**: Next.js dari template Acadia (Next 16, React 19, TypeScript, Bootstrap 5, SCSS). Halaman publik di-render server (SEO), dashboard client-side. Data dummy Acadia (`src/data`) diganti panggilan API.
- **Backend**: Go, REST JSON API. **[usulan]** router `chi`, akses DB `sqlc` atau `sqlx`, migrasi skema `golang-migrate`, PDF sertifikat/invoice dengan library PDF Go.
- **Database**: MySQL, database `new-apri` (sudah dibuat).
- **Auth**: sesi berbasis cookie httpOnly yang diterbitkan Go (bukan token di localStorage); OAuth Google/Apple ditangani Go. Kontrol akses berbasis peran di API.
- **File**: naskah, materi PDF, gambar, sertifikat. **[usulan]** mulai di disk VPS di balik interface storage, agar bisa pindah ke S3-compatible (Cloudflare R2) tanpa ubah kode. File privat (naskah, materi berbayar) hanya diunduh lewat API dengan cek hak akses.
- **Job latar**: pengingat webinar, kedaluwarsa order, kirim email — **[usulan]** worker di dalam proses Go (antrean berbasis tabel DB), tanpa Redis di fase awal.

### 7.3 Struktur repo **[usulan]**
Monorepo baru di repo `apri` yang sama:
```
apps/web/   ← salinan template Acadia, dirapikan (hapus halaman yang tidak dipakai)
apps/api/   ← Go API + worker + skrip migrasi data lama
docs/
legacy/     ← kode Laravel lama dipindah ke sini sampai cutover, lalu dihapus
```

### 7.4 Deploy (VPS)
- Dua service (systemd atau Docker **[usulan: systemd + binary Go & `next start`]**) di belakang reverse proxy Nginx/Apache (Virtualmin) dengan HTTPS.
- `/{id|en}/*` → Next.js; `/api/*` → Go (satu domain, sehingga cookie sesi tidak lintas domain).
- Env terpisah untuk staging dan production (kunci Midtrans sandbox vs production).

## 8. Reuse template Acadia — pemetaan
| Kebutuhan | Halaman/komponen Acadia |
|---|---|
| Beranda | `(home)` — pilih satu varian |
| Tentang, visi-misi | `(pages)/about`, `components/mission`, `components/about` |
| Struktur/anggota | `(pages)/instructor`, `components/author` |
| Berita | `(blog)/*` |
| Aktivitas, Webinar | `(pages)/event`, `event-details`, `up-coming` |
| Katalog & detail course | `(courses)/course-with-filter`, `course-categories`, `(course-details)/course-details` |
| Ruang belajar | `course-lesson`, `course-with-sidebar` |
| Login/daftar | `(login-register)/*` |
| Checkout | `(shop)/checkout` (disederhanakan → Midtrans Snap) |
| Paket penerbitan | `(pages)/membership-plans`, `components/pricing` |
| Katalog buku terbitan | `(shop)/shop-grid`, `shop-details` (tanpa keranjang) |
| Dashboard peserta | `dashboard/(student)/*` |
| Dashboard instruktur & admin | `dashboard/(instructor)/*`, `create-new-course` |
| FAQ, kebijakan privasi, kontak | `(pages)/faq`, `privacy-policy`, `contact` |

Tidak dipakai: varian home gym/kids/high-school, grup `(university)`, cart/wishlist toko, halaman earning/withdrawal/bundle.
Template lain (Edurock, Eduport, Edudash) hanya rujukan visual; kodenya tidak dipakai.

## 9. Fase rilis
1. **Fase 1 — Profil + fondasi**: setup monorepo, Go API dasar, skema konten profil, dwibahasa, panel admin konten, migrasi data lama + redirect, SEO. **Cutover** dari Laravel di akhir fase ini.
2. **Fase 2 — Akun + E-Learning + Midtrans**: auth (email, Google, Apple), course, webinar, order & Midtrans, dashboard peserta & instruktur, sertifikat, email.
3. **Fase 3 — Penerbitan**: paket, pengajuan naskah, tagihan, status, katalog buku terbitan.
4. **Berikutnya**: voucher/diskon, peran admin per unit, transfer otomatis, dsb.

## 10. Kebutuhan non-fungsional
- Keamanan: password di-hash (bcrypt/argon2), cookie httpOnly+Secure+SameSite, CSRF untuk aksi yang mengubah data, rate limit login/daftar, verifikasi signature webhook Midtrans, validasi tipe & ukuran file unggahan, file privat tidak bisa diakses langsung.
- Performa: halaman publik di-cache/ISR; gambar dioptimasi (`next/image`).
- Aksesibilitas & responsif: mengikuti Acadia (mobile-friendly).
- Backup harian database & folder file **[usulan]**.
- Log & audit: log aktivitas admin, log webhook pembayaran.

## 11. Yang dibutuhkan dari APRI
- Kredensial SMTP.
- Akun & kunci Midtrans (sandbox lalu production).
- Google OAuth client; akun Apple Developer untuk Sign in with Apple.
- Akses VPS + domain; akses ke database & file situs Laravel lama untuk migrasi.
- Logo, warna brand final, desain template sertifikat, daftar paket penerbitan & harga.
- Konten teks Inggris (bila ada).

## 12. Diserahkan ke builder
Pemilihan library spesifik di luar yang disebut, desain skema tabel rinci, struktur endpoint API, pemilihan varian beranda Acadia, rincian UI tiap form admin — selama sesuai dokumen ini dan memakai komponen Acadia yang ada.
