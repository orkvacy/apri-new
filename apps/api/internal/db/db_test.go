package db_test

import (
	"testing"

	"apri/api/internal/db"
	"apri/api/internal/testdb"
)

var wantTables = []string{
	"users", "sessions", "admin_activity_logs",
	"journals", "researches", "activities", "collaborations", "members", "faqs",
	"pages", "authors", "categories", "tags", "posts", "post_tag",
	"site_settings", "menu_items", "redirects", "contact_messages", "media_assets",
}

func TestMigrateCreatesTables(t *testing.T) {
	d := testdb.New(t)
	var got []string
	if err := d.Select(&got, "SHOW TABLES"); err != nil {
		t.Fatal(err)
	}
	have := map[string]bool{}
	for _, g := range got {
		have[g] = true
	}
	for _, w := range wantTables {
		if !have[w] {
			t.Errorf("missing table %s", w)
		}
	}
	var color string
	if err := d.Get(&color, "SELECT primary_color FROM site_settings WHERE id=1"); err != nil {
		t.Fatal(err)
	}
	if color != "#2F8E4A" {
		t.Errorf("primary_color = %q", color)
	}
}

func TestMigrateIsIdempotent(t *testing.T) {
	d := testdb.New(t)
	if err := db.Migrate(d); err != nil {
		t.Fatal(err)
	}
	if err := db.Migrate(d); err != nil {
		t.Fatal(err)
	}
}

func TestMigrateDownUp(t *testing.T) {
	d := testdb.New(t)
	if err := db.MigrateDown(d); err != nil {
		t.Fatal(err)
	}
	var got []string
	if err := d.Select(&got, "SHOW TABLES"); err != nil {
		t.Fatal(err)
	}
	for _, g := range got {
		if g != "schema_migrations" {
			t.Errorf("table %s left after down", g)
		}
	}
	if err := db.Migrate(d); err != nil {
		t.Fatal(err)
	}
	var n int
	if err := d.Get(&n, "SELECT COUNT(*) FROM site_settings WHERE id=1"); err != nil || n != 1 {
		t.Fatalf("site_settings row: n=%d err=%v", n, err)
	}
}

func TestTablesUseUnicodeCI(t *testing.T) {
	d := testdb.New(t)
	var rows []struct {
		Name string `db:"table_name"`
		Coll string `db:"table_collation"`
	}
	if err := d.Select(&rows, "SELECT table_name, table_collation FROM information_schema.tables WHERE table_schema = DATABASE()"); err != nil {
		t.Fatal(err)
	}
	if len(rows) == 0 {
		t.Fatal("no tables")
	}
	for _, r := range rows {
		if r.Coll != "utf8mb4_unicode_ci" {
			t.Errorf("table %s collation = %q", r.Name, r.Coll)
		}
	}
}

func TestOpenSessionTimeZoneUTC(t *testing.T) {
	d := testdb.New(t)
	var tz string
	if err := d.Get(&tz, "SELECT @@session.time_zone"); err != nil {
		t.Fatal(err)
	}
	if tz != "+00:00" {
		t.Fatalf("session time_zone = %q, want +00:00", tz)
	}
}
