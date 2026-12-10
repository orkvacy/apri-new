package testdb

import "testing"

func TestCheckTestDBName(t *testing.T) {
	if err := checkTestDBName("root:@tcp(127.0.0.1:3306)/new-apri"); err == nil {
		t.Error("expected error for new-apri")
	}
	if err := checkTestDBName("root:@tcp(127.0.0.1:3306)/new_apri_test"); err != nil {
		t.Errorf("unexpected: %v", err)
	}
	if err := checkTestDBName("root:@tcp(127.0.0.1:3306)/"); err == nil {
		t.Error("expected error for empty db")
	}
}
