# Product Overview: APRI Platform

Ringkasan produk. Detail lengkap per fitur ada di spec:
[`specs/2026-12-10-apri-platform-design.md`](specs/2026-12-10-apri-platform-design.md).

Terakhir diperbarui: 2026-12-11.

## Apa ini

APRI (Association for Research and Informatics Studies) adalah organisasi yang menaungi beberapa unit layanan.
Platform ini menggantikan situs Laravel lama dan menjadi "rumah" APRI dalam satu situs dan satu akun:

1. **Profil APRI**: organisasi, visi-misi, anggota, kerja sama, penelitian, aktivitas, berita.
2. **E-Learning**: course (mandiri & live) dan webinar (gratis & berbayar), dengan sertifikat.
3. **Penerbitan Buku**: penulis kirim naskah, pilih paket (ISBN, layout, cetak), bayar, pantau proses.
4. **Jurnal**: direktori jurnal dengan tautan ke situs jurnal masing-masing (OJS dsb.).
5. **Pembayaran** online via Midtrans.

## Ukuran sukses

- Profil APRI live di stack baru tanpa kehilangan konten dan URL lama (SEO tidak turun).
- Peserta bisa daftar → ikut course/webinar → bayar → belajar → unduh sertifikat tanpa campur tangan admin.
- Penulis bisa mengajukan naskah dan memantau status sendiri.

## Pengguna dan peran

| Peran | Bisa apa |
|---|---|
| Pengunjung | Lihat profil, berita, katalog, jurnal, paket penerbitan, verifikasi sertifikat |
| Peserta | Ikut course/webinar, bayar, belajar, sertifikat, ajukan naskah, lihat pesanan |
| Instruktur | Kelola materi course/webinar miliknya, lihat peserta dan progres, jawab Q&A |
| Admin | Semua konten, persetujuan instruktur dan course, harga, pesanan, pengguna |
| Super Admin | Admin + kelola akun admin dan pengaturan sistem |

## Fase

| Fase | Isi | Status |
|---|---|---|
| 1 | Profil + fondasi: monorepo, Go API, konten profil, dwibahasa, admin konten, migrasi data lama, redirect, SEO, cutover | Kode selesai (lihat `status.md`) |
| 2 | Akun + E-Learning + Midtrans: auth email/Google/Apple, course, webinar, order, dashboard, sertifikat, email | **Planned** |
| 3 | Penerbitan: paket, pengajuan naskah, tagihan, status, katalog buku terbitan | **Planned** |
| Berikutnya | Voucher/diskon, admin per unit, transfer otomatis | **Planned** |

## Out of scope

- Bagi hasil, saldo, atau penarikan dana instruktur (honor diurus APRI di luar sistem).
- Toko buku (jual buku fisik/e-book, ongkir, stok); buku terbitan hanya etalase.
- Manajemen naskah jurnal (submission/review); tetap di OJS masing-masing.
- Hosting video sendiri. Aplikasi mobile native.

## Anti-tujuan (gagal walaupun "jalan")

- Konten/URL lama hilang atau 404 setelah migrasi.
- Akses course terbuka tanpa pembayaran terverifikasi, atau bayar sukses tapi akses tidak terbuka.
- Course tayang tanpa persetujuan admin.
- Template Acadia ditulis ulang dari nol sehingga tampilan tidak konsisten.
