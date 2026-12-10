package httpx

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestJSON(t *testing.T) {
	rec := httptest.NewRecorder()
	JSON(rec, http.StatusCreated, map[string]string{"a": "b"})
	if rec.Code != http.StatusCreated {
		t.Fatalf("status = %d", rec.Code)
	}
	if ct := rec.Header().Get("Content-Type"); ct != "application/json; charset=utf-8" {
		t.Fatalf("content-type = %q", ct)
	}
	if got, want := rec.Body.String(), "{\"data\":{\"a\":\"b\"}}\n"; got != want {
		t.Fatalf("body = %q, want %q", got, want)
	}
}

func TestError(t *testing.T) {
	rec := httptest.NewRecorder()
	Error(rec, http.StatusNotFound, "not_found", "tidak ditemukan")
	if rec.Code != http.StatusNotFound {
		t.Fatalf("status = %d", rec.Code)
	}
	if ct := rec.Header().Get("Content-Type"); ct != "application/json; charset=utf-8" {
		t.Fatalf("content-type = %q", ct)
	}
	if got, want := rec.Body.String(), "{\"error\":\"not_found\",\"message\":\"tidak ditemukan\"}\n"; got != want {
		t.Fatalf("body = %q, want %q", got, want)
	}
}

func TestJSONPage(t *testing.T) {
	rec := httptest.NewRecorder()
	JSONPage(rec, []int{1}, PageMeta{Page: 2, PerPage: 12, Total: 13})
	if got, want := rec.Body.String(), "{\"data\":[1],\"meta\":{\"page\":2,\"per_page\":12,\"total\":13}}\n"; rec.Code != 200 || got != want {
		t.Fatalf("%d body = %q, want %q", rec.Code, got, want)
	}
}

func TestValidationError(t *testing.T) {
	rec := httptest.NewRecorder()
	ValidationError(rec, map[string]string{"title": "wajib diisi"})
	want := "{\"error\":\"validation\",\"fields\":{\"title\":\"wajib diisi\"},\"message\":\"Data tidak valid\"}\n"
	if rec.Code != http.StatusUnprocessableEntity || rec.Body.String() != want {
		t.Fatalf("%d body = %q", rec.Code, rec.Body)
	}
}
