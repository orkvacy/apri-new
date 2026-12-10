# Cutover Fase 1: Laravel lama ke Next.js + Go

Dokumen ini adalah checklist berurutan. Jangan melompati langkah. Domain contoh: `apri.example` (ganti dengan domain asli). Berkas konfigurasi ada di `deploy/`.

## 0. Persiapan VPS (sekali)

```bash
sudo useradd --system --home /opt/apri --shell /usr/sbin/nologin apri
sudo mkdir -p /opt/apri /etc/apri /var/lib/apri/storage /var/backups/apri /var/www/certbot
# deploy kode ke /opt/apri (git clone), lalu salin env DULU dan isi nilai aslinya:
sudo cp /opt/apri/deploy/api.env.example /etc/apri/api.env
sudo cp /opt/apri/deploy/web.env.example /etc/apri/web.env
sudo chown root:apri /etc/apri/*.env && sudo chmod 640 /etc/apri/*.env
sudo nano /etc/apri/api.env /etc/apri/web.env
sudo chown -R apri:apri /var/lib/apri /opt/apri
sudo chmod +x /opt/apri/deploy/backup.sh

# build API
cd /opt/apri/apps/api && go build -o /opt/apri/bin/apri-api ./cmd/api \
  && go build -o /opt/apri/bin/create-admin ./cmd/create-admin \
  && go build -o /opt/apri/bin/migrate-legacy ./cmd/migrate-legacy

# build web: npm ci TANPA NODE_ENV=production (devDependencies seperti typescript dibutuhkan build);
# lalu ekspor hanya 3 variabel ini, karena rewrite & URL situs tertanam saat build.
cd /opt/apri/apps/web && npm ci
export API_INTERNAL_URL=http://127.0.0.1:8080 NEXT_PUBLIC_SITE_URL=https://apri.example PUBLIC_BASE_URL=https://apri.example
npm run build
```

Buat database `new-apri` (utf8mb4, collation `utf8mb4_unicode_ci`) dan user MySQL khusus. Isi `DATABASE_DSN`, `PUBLIC_BASE_URL`, `WEB_ORIGIN` di `/etc/apri/api.env`, serta `NEXT_PUBLIC_SITE_URL` dan `PUBLIC_BASE_URL` di `/etc/apri/web.env` (nilai sama dengan yang diekspor saat build). `APP_ENV=production` membuat cookie sesi `Secure` (wajib HTTPS). `TRUST_PROXY=true` hanya benar bila Nginx dipasang sesuai `deploy/nginx-apri.conf` (menimpa `X-Real-IP`, `True-Client-IP`, `X-Forwarded-For`).

Nginx dan TLS (alur webroot; ini langkah VPS, belum bisa diuji di mesin pengembangan):

```bash
sudo cp /opt/apri/deploy/nginx-apri.conf /etc/nginx/sites-available/apri   # ganti apri.example
# 1. Bootstrap: aktifkan HANYA blok port 80 (komentari dua blok `listen 443`), lalu:
sudo ln -s /etc/nginx/sites-available/apri /etc/nginx/sites-enabled/apri
sudo nginx -t && sudo systemctl reload nginx
# 2. Terbitkan sertifikat:
sudo certbot certonly --webroot -w /var/www/certbot -d apri.example -d www.apri.example
# 3. Aktifkan kembali blok 443, lalu:
sudo nginx -t && sudo systemctl reload nginx
```

Pasang unit systemd: `sudo cp /opt/apri/deploy/apri-*.service /etc/systemd/system/ && sudo systemctl daemon-reload`.

## 1. Backup data Laravel (DB dan storage)

```bash
mysqldump --single-transaction --default-character-set=utf8mb4 -u USER -p laravel_lama | gzip > ~/laravel-lama-$(date +%F).sql.gz
tar -czf ~/laravel-storage-$(date +%F).tar.gz -C /var/www/laravel storage/app/public public
```

Simpan salinan di luar VPS. Situs lama tetap berjalan dan tidak diubah.

## 2. Jalankan API dengan migrasi skema pada `new-apri`

`migrate-legacy` menulis ke database baru yang skemanya harus sudah ada. Terapkan skema lebih dulu: set `AUTO_MIGRATE=true` di `/etc/apri/api.env`, lalu

```bash
sudo systemctl enable --now apri-api
journalctl -u apri-api -n 20      # harus ada "AUTO_MIGRATE=true: menjalankan migrasi" dan "listening on"
curl -s http://127.0.0.1:8080/healthz
```

Setelah skema terbentuk, kembalikan `AUTO_MIGRATE=false` dan `sudo systemctl restart apri-api`.

## 3. `migrate-legacy -dry-run` dan review laporan

Siapkan `/etc/apri/legacy.env` (hapus setelah cutover) dari contoh `deploy/legacy.env.example`:

```bash
sudo cp /opt/apri/deploy/legacy.env.example /etc/apri/legacy.env
sudo chown root:apri /etc/apri/legacy.env && sudo chmod 640 /etc/apri/legacy.env
sudo nano /etc/apri/legacy.env
```

Isinya (nilai diapit tanda kutip tunggal karena DSN memuat `(`, `)`, `&`):

```
LEGACY_DSN='user-baca-saja:PASSWORD@tcp(127.0.0.1:3306)/laravel_lama?parseTime=true'
LEGACY_STORAGE_DIR='/var/www/laravel/storage/app/public'
LEGACY_PUBLIC_DIR='/var/www/laravel/public'
LEGACY_BASE_URL='https://www.domain-lama.or.id'
```

`LEGACY_BASE_URL` harus domain produksi lama yang sebenarnya (bukan `apri.example`); dipakai untuk menulis ulang URL absolut di konten. `DATABASE_DSN` (harus berbeda dari `LEGACY_DSN`) dan `STORAGE_DIR` (wajib) datang dari `/etc/apri/api.env`.

```bash
sudo -u apri bash -c 'set -a; . /etc/apri/api.env; . /etc/apri/legacy.env; set +a; exec /opt/apri/bin/migrate-legacy -dry-run' | tee ~/migrate-dry-run.txt
```

Dry-run tidak menulis data dan tidak menyalin berkas. **Pemilik situs harus mereview laporan** (jumlah per entitas, berkas hilang, halaman dilewati, peringatan) dan menyetujui sebelum lanjut. Bila ada masalah, perbaiki di sumber atau laporkan ke developer, lalu ulangi dry-run.

## 4. Jalankan migrasi sungguhan

Perintah sama dengan langkah 3 tanpa `-dry-run`, yaitu `... exec /opt/apri/bin/migrate-legacy` (tetap meng-source `api.env` dan `legacy.env`). Hapus `legacy.env` setelah selesai. Simpan keluarannya (`| tee ~/migrate-run.txt`). Bila gagal di tengah, lihat bagian Rollback.

## 5. Buat admin

Password dibaca dari stdin (minimal 10 karakter), bukan dari argumen:

```bash
sudo -u apri bash -c 'set -a; . /etc/apri/api.env; set +a; exec /opt/apri/bin/create-admin -email admin@apri.example -name "Admin APRI" -role super_admin'
```

Jalankan service web: `sudo systemctl enable --now apri-web`. Uji dari VPS lewat Nginx sementara (mis. hosts file lokal / `curl --resolve`), login di `/admin/login`, cek konten hasil migrasi.

## 6. Cek 20 URL lama acak

Pilih 20 URL dari situs lama (campuran: `/jurnal/<slug>`, `/penelitian/<slug>`, `/aktivitas/<slug>`, `/kerjasama/<slug>`, `/anggota/<slug>`, `/posts/<slug>`, `/p/<slug>`, `/category/<slug>`, `/tags/<slug>`, `/about`, `/contact`, `/artikel`, `/search?q=...`, halaman statis lama). Tabel pemetaan (kanonik di `apps/web/src/lib/legacy-redirects.ts`):

| URL lama | Tujuan baru (301) |
|---|---|
| `/about`, `/editorial-guidelines`, `/advertise`, `/p/about` | `/id/tentang` |
| `/contact` | `/id/kontak` |
| `/jurnal`, `/penelitian`, `/aktivitas`, `/kerjasama`, `/anggota` (dan `/p/<seksi>`) | `/id/<seksi>` |
| `/<seksi>/:slug` | `/id/<seksi>/:slug` |
| `/p/:slug` | `/id/p/:slug` |
| `/p/privacy-policy`, `/privacy-policy` | `/id/p/kebijakan-privasi` |
| `/p/terms-of-service`, `/terms-of-service` | `/id/p/syarat-ketentuan` |
| `/posts/:slug` | `/id/berita/:slug` |
| `/category`, `/artikel`, `/search` | `/id/berita` |
| `/category/:slug`, `/tags/:slug`, `/authors/:slug` | `/id/berita?kategori=` / `?tag=` / `?penulis=` |
| `/storage/<path>` (berkas lama) | `/media/<path>` (juga ditangani Nginx tanpa Next) |
| `/p/tentang`, `/id/p/tentang`, `/en/p/tentang` | `/id/tentang`, `/id/tentang`, `/en/tentang` (halaman `tentang` punya rute sendiri; tidak masuk sitemap) |
| `/blog-single`, `/blog-single-alt`, `/classic`, `/minimal`, `/personal`, `/personal-alt` | `/id` |

Untuk tiap URL: `curl -sI https://apri.example/<path-lama>` harus 301 ke tujuan yang benar lalu 200 (setelah DNS beralih; sebelum itu uji dengan `curl --resolve apri.example:443:IP-VPS`). Catat URL yang gagal; tambahkan baris di tabel `redirects` lewat admin bila perlu.

**Urutan redirect (penting untuk aturan admin).** Redirect legacy di `next.config` (`legacy-redirects.ts`) dijalankan SEBELUM redirect tabel `redirects` (DB, di `proxy.ts`). Akibatnya aturan admin dengan `from_path` yang cocok pola legacy (`/posts/x`, `/jurnal/x`, `/p/x`, `/about`, ...) tidak akan pernah tercapai. Untuk memetakan slug lama yang sudah diubah, pakai path BARU sebagai `from_path`, mis. `/id/berita/slug-lama` (bukan `/posts/slug-lama`). Pencocokan `from_path` DB hanya untuk path persis, dan path yang mengandung titik (`/file.pdf`) tidak melewati `proxy.ts` sama sekali (dikecualikan matcher), jadi redirect DB tidak bisa dipakai untuk path bertitik; gunakan Nginx untuk itu.

**Cek pasca-cutover** (setelah DNS beralih):

```bash
# redirect apa pun harus ke URL absolut https (bukan http/localhost)
curl -sI https://apri.example/posts/<slug-ada>        # 301, Location: https://apri.example/id/berita/<slug>
curl -sI https://apri.example/<path-aturan-DB>        # 301/302, Location: https://...
curl -sI https://apri.example/storage/<berkas-yang-ada>   # 301, Location: /media/<berkas>
curl -sI https://apri.example/                        # 307/308 ke /id, Location: https://apri.example/id
```

## 7. Ganti server block domain ke Next/Go

1. Turunkan TTL DNS beberapa jam sebelumnya.
2. Pastikan `nginx -t` lulus dan sertifikat Let's Encrypt terbit untuk domain asli.
3. Ganti server block domain di Nginx ke `deploy/nginx-apri.conf` (nonaktifkan server block Laravel/PHP-FPM, jangan hapus), `sudo systemctl reload nginx`.
4. Arahkan DNS ke VPS bila server berbeda. Verifikasi `/`, `/id`, `/api/public/settings`, `/media/...`, login admin (cookie `Secure`), dan kirim formulir kontak.
5. Pasang cron backup: `15 2 * * * /opt/apri/deploy/backup.sh >> /var/log/apri-backup.log 2>&1` (jalankan sekali manual dan cek berkas di `/var/backups/apri`). Cron ini dipasang di crontab **root** (`sudo crontab -e`): skrip membaca `/etc/apri/api.env` dan menulis ke `/var/backups/apri`. Salin backup secara rutin ke lokasi **off-site** (mis. `rclone`/`rsync` ke penyimpanan lain); backup di VPS yang sama tidak melindungi dari kehilangan server.

## 8. Submit sitemap

Google Search Console: tambahkan/verifikasi properti domain, lalu submit `https://apri.example/sitemap.xml`. Feed RSS ada di `/feed.xml`.

## 9. Pantau 404 selama seminggu

```bash
sudo awk '$9==404 {print $7}' /var/log/nginx/access.log | sort | uniq -c | sort -rn | head -50
```

Untuk URL lama yang sah dan masih sering diminta, tambahkan baris di tabel `redirects` (admin) atau di `legacy-redirects.ts`. Tabel `redirects` di-cache 5 menit oleh Next.

## Rollback

- Sebelum langkah 7 (DNS/Nginx belum diganti): situs lama tidak tersentuh. Cukup hentikan `apri-api`/`apri-web`; bila migrasi perlu diulang: `DROP DATABASE \`new-apri\`; CREATE DATABASE ...`, kosongkan `/var/lib/apri/storage`, ulangi dari langkah 2.
- Setelah langkah 7: kembalikan server block Nginx ke konfigurasi Laravel (`sites-enabled`), `nginx -t && systemctl reload nginx`, dan kembalikan DNS bila diubah. Data Laravel tidak diubah oleh migrasi (sumber dibuka read-only), jadi situs lama langsung berfungsi lagi. Konten yang dibuat di admin baru setelah cutover tidak otomatis kembali ke Laravel; ekspor manual bila perlu.
- Pemulihan dari backup: `gunzip -c db-STAMP.sql.gz | mysql new-apri` dan `tar -xzf storage-STAMP.tar.gz -C /var/lib/apri`.
