package httpx

import (
	"encoding/json"
	"net/http"
)

// JSON writes v wrapped in {"data": v} with the given status.
func JSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(map[string]any{"data": v})
}

// Error writes {"error":"<code>","message":"<msg>"} with the given status.
func Error(w http.ResponseWriter, status int, code, msg string) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(map[string]string{
		"error":   code,
		"message": msg,
	})
}

// PageMeta is the pagination block of list responses.
type PageMeta struct {
	Page    int `json:"page"`
	PerPage int `json:"per_page"`
	Total   int `json:"total"`
}

// JSONPage writes 200 {"data": data, "meta": meta}.
func JSONPage(w http.ResponseWriter, data any, meta PageMeta) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(http.StatusOK)
	_ = json.NewEncoder(w).Encode(map[string]any{"data": data, "meta": meta})
}

// ValidationError writes 422 {"error":"validation","message":"Data tidak valid",
// "fields":{"<field>":"<pesan>"}}.
func ValidationError(w http.ResponseWriter, fields map[string]string) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(http.StatusUnprocessableEntity)
	_ = json.NewEncoder(w).Encode(map[string]any{
		"error":   "validation",
		"message": "Data tidak valid",
		"fields":  fields,
	})
}
