// Command seed-e2e resets a *_test database to a deterministic fixture set for
// Playwright tests. It refuses to run against any database whose name does not
// end with "_test". See the Task 8 report for the list of fixtures.
package main

import (
	"context"
	"fmt"
	"log"
	"os"

	"apri/api/internal/auth"
	"apri/api/internal/db"

	"github.com/jmoiron/sqlx"
)

const (
	adminEmail    = "admin@apri.test"
	adminPassword = "password1234"
)

var truncate = []string{
	"post_tag", "posts", "tags", "categories", "authors", "pages", "faqs", "members",
	"collaborations", "activities", "researches", "journals", "menu_items", "redirects",
	"contact_messages", "media_assets", "admin_activity_logs", "sessions", "users",
}

func main() {
	dsn := os.Getenv("DATABASE_DSN")
	if dsn == "" {
		log.Fatal("DATABASE_DSN is required")
	}
	if err := db.RequireTestDatabase(dsn); err != nil {
		log.Fatal(err)
	}
	d, err := db.Open(dsn)
	if err != nil {
		log.Fatalf("database: %v", err)
	}
	defer d.Close()
	if err := db.Migrate(d); err != nil {
		log.Fatalf("migrate: %v", err)
	}
	if err := seed(d); err != nil {
		log.Fatalf("seed: %v", err)
	}
	fmt.Println("seed-e2e: OK")
}

func seed(d *sqlx.DB) error {
	ctx := context.Background()
	conn, err := d.Connx(ctx)
	if err != nil {
		return err
	}
	defer conn.Close()
	exec := func(q string, args ...any) error {
		if _, err := conn.ExecContext(ctx, q, args...); err != nil {
			return fmt.Errorf("%s: %w", q, err)
		}
		return nil
	}
	if err := exec("SET FOREIGN_KEY_CHECKS=0"); err != nil {
		return err
	}
	for _, t := range truncate {
		if err := exec("TRUNCATE TABLE `" + t + "`"); err != nil {
			return err
		}
	}
	if err := exec("SET FOREIGN_KEY_CHECKS=1"); err != nil {
		return err
	}

	hash, err := auth.HashPassword(adminPassword)
	if err != nil {
		return err
	}
	stmts := []struct {
		q    string
		args []any
	}{
		{`INSERT INTO users (name, email, password_hash, role, is_active, email_verified_at)
		  VALUES ('Admin E2E', ?, ?, 'super_admin', 1, UTC_TIMESTAMP())`, []any{adminEmail, hash}},

		{`UPDATE site_settings SET site_name='APRI', tagline='Asosiasi Peneliti dan Pengelola Jurnal Indonesia',
		  tagline_en='Indonesian Association of Researchers and Journal Managers',
		  logo_path='/assets/img/logo/logo.png', logo_alt_path='/assets/img/logo/logo-black.png',
		  contact_email='info@apri.test', contact_phone='+62 812 0000 1111',
		  address='Jl. Pendidikan No. 1, Jakarta', address_en='1 Education St., Jakarta',
		  social_links=JSON_OBJECT('instagram','https://instagram.com/apri.test','facebook','https://facebook.com/apri.test')
		  WHERE id = 1`, nil},

		// Header menu.
		{`INSERT INTO menu_items (location, label, label_en, url, sort_order) VALUES
		  ('header','Beranda','Home','/',1),
		  ('header','Tentang','About','/tentang',2),
		  ('header','Jurnal','Journals','/jurnal',3),
		  ('header','Berita','News','/berita',4),
		  ('header','Kontak','Contact','/kontak',5)`, nil},
		// Footer menu (includes an external link).
		{`INSERT INTO menu_items (location, label, label_en, url, sort_order, open_new_tab) VALUES
		  ('footer','FAQ','FAQ','/faq',1,0),
		  ('footer','Kontak','Contact','/kontak',2,0),
		  ('footer','Situs Rujukan','Reference Site','https://example.com/apri',3,1)`, nil},

		// Each resource: aktif-1 has EN fields, aktif-2 has none, nonaktif is hidden.
		{`INSERT INTO journals (title, title_en, slug, institution_name, journal_type, accreditation_level, journal_url, description, description_en, sort_order, is_active) VALUES
		  ('Jurnal Aktif 1','Active Journal 1','jurnal-aktif-1','Universitas Contoh','Ilmiah','Sinta 2','https://journal.example.com/aktif-1','Deskripsi jurnal aktif satu','Description of active journal one',1,1),
		  ('Jurnal Aktif 2',NULL,'jurnal-aktif-2','Institut Contoh','Ilmiah','Sinta 3',NULL,'Deskripsi jurnal aktif dua',NULL,2,1),
		  ('Jurnal Nonaktif',NULL,'jurnal-nonaktif','Institut Tersembunyi','Ilmiah','Sinta 4',NULL,'Tidak tampil',NULL,3,0)`, nil},

		{`INSERT INTO researches (title, title_en, slug, institution_name, research_category, status, year_label, description, description_en, sort_order, is_active) VALUES
		  ('Riset Aktif 1','Active Research 1','riset-aktif-1','Universitas Contoh','Sosial','berjalan','2025','Deskripsi riset satu','Description of research one',1,1),
		  ('Riset Aktif 2',NULL,'riset-aktif-2','Institut Contoh','Teknologi','selesai','2024','Deskripsi riset dua',NULL,2,1),
		  ('Riset Nonaktif',NULL,'riset-nonaktif','Institut Tersembunyi','Sosial','berjalan','2023','Tidak tampil',NULL,3,0)`, nil},

		{`INSERT INTO activities (title, title_en, slug, organizer_name, activity_type, status, schedule_label, schedule_label_en, event_date, location, description, description_en, sort_order, is_active) VALUES
		  ('Kegiatan Aktif 1','Active Activity 1','kegiatan-aktif-1','APRI','Seminar','akan datang','Januari 2027','January 2027','2027-01-15','Jakarta','Deskripsi kegiatan satu','Description of activity one',1,1),
		  ('Kegiatan Aktif 2',NULL,'kegiatan-aktif-2','APRI','Pelatihan','selesai','Maret 2026',NULL,'2026-03-10','Bandung','Deskripsi kegiatan dua',NULL,2,1),
		  ('Kegiatan Nonaktif',NULL,'kegiatan-nonaktif','APRI','Seminar','selesai','Mei 2025',NULL,'2025-05-01','Medan','Tidak tampil',NULL,3,0)`, nil},

		{`INSERT INTO collaborations (title, title_en, slug, partner_name, collaboration_type, status, period_label, period_label_en, location, description, description_en, sort_order, is_active) VALUES
		  ('Kolaborasi Aktif 1','Active Collaboration 1','kolaborasi-aktif-1','Mitra Satu','MoU','aktif','2025-2027','2025-2027','Jakarta','Deskripsi kolaborasi satu','Description of collaboration one',1,1),
		  ('Kolaborasi Aktif 2',NULL,'kolaborasi-aktif-2','Mitra Dua','LoA','aktif','2026',NULL,'Surabaya','Deskripsi kolaborasi dua',NULL,2,1),
		  ('Kolaborasi Nonaktif',NULL,'kolaborasi-nonaktif','Mitra Tiga','MoU','selesai','2022',NULL,'Medan','Tidak tampil',NULL,3,0)`, nil},

		{`INSERT INTO members (name, slug, role_title, role_title_en, institution_name, membership_type, expertise_area, expertise_area_en, region, bio, bio_en, sort_order, is_active) VALUES
		  ('Anggota Aktif 1','anggota-aktif-1','Ketua','Chair','Universitas Contoh','pengurus','Manajemen Jurnal','Journal Management','DKI Jakarta','Bio anggota satu','Bio of member one',1,1),
		  ('Anggota Aktif 2','anggota-aktif-2','Anggota',NULL,'Institut Contoh','anggota','Bibliometrik',NULL,'Jawa Barat','Bio anggota dua',NULL,2,1),
		  ('Anggota Nonaktif','anggota-nonaktif','Anggota',NULL,'Institut Tersembunyi','anggota','Lainnya',NULL,'Sumatera Utara','Tidak tampil',NULL,3,0)`, nil},

		{`INSERT INTO faqs (question, question_en, answer, answer_en, sort_order, is_active) VALUES
		  ('Apa itu APRI?','What is APRI?','APRI adalah asosiasi peneliti dan pengelola jurnal.','APRI is an association of researchers and journal managers.',1,1),
		  ('Bagaimana cara bergabung?',NULL,'Hubungi kami melalui halaman kontak.',NULL,2,1),
		  ('Pertanyaan Nonaktif',NULL,'Tidak tampil.',NULL,3,0)`, nil},

		{`INSERT INTO pages (title, title_en, slug, excerpt, excerpt_en, body_html, body_html_en, status, published_at) VALUES
		  ('Tentang APRI','About APRI','tentang','Ringkasan tentang','About summary','<p>Isi halaman tentang.</p>','<p>About page content.</p>','published','2026-01-01 00:00:00'),
		  ('Visi dan Misi',NULL,'visi-misi','Ringkasan visi',NULL,'<p>Isi visi misi.</p>',NULL,'published','2026-01-02 00:00:00'),
		  ('Halaman Draft',NULL,'halaman-draft','Draft',NULL,'<p>Draft.</p>',NULL,'draft',NULL)`, nil},

		{`INSERT INTO authors (name, slug, bio, is_active) VALUES ('Redaksi APRI','redaksi-apri','Tim redaksi',1)`, nil},
		{`INSERT INTO categories (name, name_en, slug, sort_order, is_active) VALUES ('Umum','General','umum',1,1)`, nil},
		{`INSERT INTO tags (name, name_en, slug) VALUES ('Jurnal','Journals','jurnal')`, nil},

		{`INSERT INTO posts (author_id, category_id, title, title_en, slug, excerpt, excerpt_en, content_html, content_html_en, is_featured, reading_time, status, published_at) VALUES
		  (1,1,'Berita Terbit 1','Published News 1','berita-terbit-1','Ringkasan berita satu','Summary of news one','<p>Isi berita satu.</p>','<p>Content of news one.</p>',1,2,'published','2026-06-01 08:00:00'),
		  (1,1,'Berita Terbit 2',NULL,'berita-terbit-2','Ringkasan berita dua',NULL,'<p>Isi berita dua.</p>',NULL,0,1,'published','2026-06-02 08:00:00'),
		  (1,1,'Berita Draft',NULL,'berita-draft','Draft',NULL,'<p>Draft.</p>',NULL,0,1,'draft',NULL),
		  (1,1,'Berita Terjadwal',NULL,'berita-terjadwal','Terjadwal',NULL,'<p>Terjadwal.</p>',NULL,0,1,'published','2099-01-01 00:00:00')`, nil},
		{`INSERT INTO post_tag (post_id, tag_id) VALUES (1,1),(2,1)`, nil},

		// seo.spec: DB-managed redirect (/lama-uji -> /id/tentang, 301) handled by the web proxy.
		{`INSERT INTO redirects (from_path, to_path, status_code, is_active) VALUES ('/lama-uji','/id/tentang',301,1)`, nil},
	}
	for _, s := range stmts {
		if err := exec(s.q, s.args...); err != nil {
			return err
		}
	}
	return nil
}
