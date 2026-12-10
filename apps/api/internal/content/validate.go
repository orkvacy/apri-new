package content

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/mail"
	"net/url"
	"slices"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/jmoiron/sqlx"
)

// input is a validated admin write: column values to store, refs relations
// to replace, and the raw slug the client asked for (nil when absent).
type input struct {
	cols []string
	vals []any
	refs map[string][]int64 // refs field name → ids (only fields present in the body)
	slug *string
}

func (in *input) set(col string, v any) {
	in.cols = append(in.cols, col)
	in.vals = append(in.vals, v)
}

// value returns the value being written to col.
func (in *input) value(col string) (any, bool) {
	for i, c := range in.cols {
		if c == col {
			return in.vals[i], true
		}
	}
	return nil, false
}

const (
	msgRequired = "wajib diisi"
	msgNotFound = "data tidak ditemukan"
)

var datetimeLayouts = []string{time.RFC3339, "2006-01-02T15:04:05", "2006-01-02T15:04", "2006-01-02 15:04:05", "2006-01-02 15:04"}

// parseInput validates a JSON object body against res. On create, required
// fields must be present (Default fills absent ones); on update, only keys in
// the body are written. selfID is the row being updated (0 on create).
// Keys that are not descriptor fields (id, created_at, …) are ignored.
func parseInput(ctx context.Context, db sqlx.QueryerContext, res Resource, body map[string]json.RawMessage, create bool, selfID int64) (*input, map[string]string, error) {
	in := &input{refs: map[string][]int64{}}
	errs := map[string]string{}

	for _, f := range res.Fields {
		if f.Kind == KindRefs {
			raw, ok := body[f.Name]
			if !ok {
				continue
			}
			ids, msg := parseIDList(raw)
			if msg != "" {
				errs[f.Name] = msg
				continue
			}
			in.refs[f.Name] = ids
			continue
		}

		raw, present := body[f.Name]
		switch {
		case present:
			v, empty, msg := convert(f, raw)
			switch {
			case msg != "":
				errs[f.Name] = msg
			case empty && f.Required:
				errs[f.Name] = msgRequired
			case empty:
				in.set(f.Name, nil)
			default:
				in.set(f.Name, v)
			}
		case create && f.Required && f.Default != nil:
			in.set(f.Name, f.Default)
		case create && f.Required:
			errs[f.Name] = msgRequired
		}

		if f.Translatable {
			if raw, ok := body[f.Name+"_en"]; ok {
				v, empty, msg := convert(f, raw)
				switch {
				case msg != "":
					errs[f.Name+"_en"] = msg
				case empty:
					in.set(f.Name+"_en", nil)
				default:
					in.set(f.Name+"_en", v)
				}
			}
		}
	}

	if res.HasSlug {
		if raw, ok := body["slug"]; ok {
			var s string
			if !isNull(raw) && json.Unmarshal(raw, &s) != nil {
				errs["slug"] = "harus berupa teks"
			} else if strings.TrimSpace(s) != "" && Slugify(s) == "" {
				errs["slug"] = "tidak valid"
			} else {
				in.slug = &s
			}
		}
	}

	if res.Name == "redirects" {
		validateRedirect(in, errs)
	}
	if err := checkRefsExist(ctx, db, res, in, errs, selfID); err != nil {
		return nil, nil, err
	}
	if len(errs) > 0 {
		return nil, errs, nil
	}
	return in, nil, nil
}

// checkRefsExist adds an error for every ref/refs id that has no target row.
func checkRefsExist(ctx context.Context, db sqlx.QueryerContext, res Resource, in *input, errs map[string]string, selfID int64) error {
	for _, f := range res.Fields {
		if errs[f.Name] != "" {
			continue
		}
		target, ok := Lookup(f.Ref)
		if !ok {
			continue
		}
		var ids []int64
		switch f.Kind {
		case KindRef:
			v, ok := in.value(f.Name)
			id, isID := v.(int64)
			if !ok || !isID {
				continue
			}
			if f.Ref == res.Name && id == selfID {
				errs[f.Name] = "tidak boleh merujuk dirinya sendiri"
				continue
			}
			ids = []int64{id}
		case KindRefs:
			ids = in.refs[f.Name]
		}
		if len(ids) == 0 {
			continue
		}
		query, args, err := sqlx.In("SELECT COUNT(*) FROM "+qi(target.Table)+" WHERE `id` IN (?)", ids)
		if err != nil {
			return err
		}
		var n int
		if err := sqlx.GetContext(ctx, db, &n, query, args...); err != nil {
			return err
		}
		if n != len(ids) {
			errs[f.Name] = msgNotFound
		}
	}
	return nil
}

func isNull(raw json.RawMessage) bool {
	return len(bytes.TrimSpace(raw)) == 0 || string(bytes.TrimSpace(raw)) == "null"
}

// convert decodes one JSON value for field f. empty reports null/blank;
// msg is a validation message.
func convert(f Field, raw json.RawMessage) (v any, empty bool, msg string) {
	if isNull(raw) {
		return nil, true, ""
	}
	switch f.Kind {
	case KindInt, KindRef:
		n, blank, ok := parseIntJSON(raw)
		if blank {
			return nil, true, ""
		}
		if !ok || (f.Kind == KindRef && n <= 0) {
			return nil, false, "harus berupa angka bulat"
		}
		return n, false, ""
	case KindBool:
		var b bool
		if json.Unmarshal(raw, &b) == nil {
			return b, false, ""
		}
		var s string
		if json.Unmarshal(raw, &s) == nil {
			if b, ok := parseBoolString(strings.TrimSpace(s)); ok {
				return b, false, ""
			}
		}
		var n json.Number
		if json.Unmarshal(raw, &n) == nil {
			switch n.String() {
			case "0":
				return false, false, ""
			case "1":
				return true, false, ""
			}
		}
		return nil, false, "harus berupa boolean"
	case KindList:
		var items []string
		if err := json.Unmarshal(raw, &items); err != nil {
			return nil, false, "harus berupa daftar teks"
		}
		clean := []string{}
		for _, it := range items {
			if it = strings.TrimSpace(it); it != "" {
				clean = append(clean, it)
			}
		}
		b, _ := json.Marshal(clean)
		return string(b), false, ""
	}

	var s string
	if err := json.Unmarshal(raw, &s); err != nil {
		return nil, false, "harus berupa teks"
	}
	trimmed := strings.TrimSpace(s)
	if trimmed == "" {
		return nil, true, ""
	}
	if f.Kind != KindTextarea && f.Kind != KindHTML {
		s = trimmed
	}
	if maxN := f.maxLen(); maxN > 0 && utf8.RuneCountInString(s) > maxN {
		return nil, false, fmt.Sprintf("maksimal %d karakter", maxN)
	}
	switch f.Kind {
	case KindURL:
		u, err := url.Parse(s)
		if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" || strings.ContainsAny(s, " \t\n") {
			return nil, false, "harus berupa URL http/https yang valid"
		}
	case KindEmail:
		a, err := mail.ParseAddress(s)
		if err != nil || a.Address != s {
			return nil, false, "harus berupa alamat email yang valid"
		}
	case KindEnum:
		if !slices.Contains(f.Options, s) {
			return nil, false, "pilihan tidak valid"
		}
	case KindDate:
		if _, err := time.Parse("2006-01-02", s); err != nil {
			return nil, false, "format tanggal harus YYYY-MM-DD"
		}
	case KindDatetime:
		for _, layout := range datetimeLayouts {
			if t, err := time.Parse(layout, s); err == nil {
				return t.UTC(), false, ""
			}
		}
		return nil, false, "format tanggal-waktu tidak valid (gunakan RFC3339)"
	}
	return s, false, ""
}

// parseIntJSON accepts a JSON integer or a string holding one.
func parseIntJSON(raw json.RawMessage) (n int64, blank, ok bool) {
	var num json.Number
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.UseNumber()
	var v any
	if err := dec.Decode(&v); err != nil {
		return 0, false, false
	}
	switch x := v.(type) {
	case json.Number:
		num = x
	case string:
		x = strings.TrimSpace(x)
		if x == "" {
			return 0, true, false
		}
		num = json.Number(x)
	default:
		return 0, false, false
	}
	n, err := strconv.ParseInt(num.String(), 10, 64)
	return n, false, err == nil
}

// parseIDList decodes a JSON array of positive ids, dropping duplicates.
func parseIDList(raw json.RawMessage) ([]int64, string) {
	if isNull(raw) {
		return []int64{}, ""
	}
	var items []json.RawMessage
	if err := json.Unmarshal(raw, &items); err != nil {
		return nil, "harus berupa daftar id"
	}
	ids := []int64{}
	for _, it := range items {
		n, _, ok := parseIntJSON(it)
		if !ok || n <= 0 {
			return nil, "harus berupa daftar id"
		}
		if !slices.Contains(ids, n) {
			ids = append(ids, n)
		}
	}
	return ids, ""
}

// validRedirectPath reports whether p is a site-local path: one leading "/", not "//" or "/\\", no scheme.
func validRedirectPath(p string) bool {
	if !strings.HasPrefix(p, "/") || strings.HasPrefix(p, "//") || strings.HasPrefix(p, "/\\") {
		return false
	}
	return !strings.ContainsAny(p, "\\ \t\r\n")
}

// validateRedirect enforces redirect rules: local paths, from != to, status in {301,302,307,308}.
func validateRedirect(in *input, errs map[string]string) {
	const msgPath = "harus berupa path yang diawali satu '/'"
	from, _ := in.value("from_path")
	to, _ := in.value("to_path")
	fs, fok := from.(string)
	ts, tok := to.(string)
	if fok && errs["from_path"] == "" && !validRedirectPath(fs) {
		errs["from_path"] = msgPath
	}
	if tok && errs["to_path"] == "" && !validRedirectPath(ts) {
		errs["to_path"] = msgPath
	}
	if fok && tok && fs == ts && errs["to_path"] == "" {
		errs["to_path"] = "tidak boleh sama dengan path asal"
	}
	if code, ok := in.value("status_code"); ok && errs["status_code"] == "" {
		if n, isInt := code.(int64); isInt && !slices.Contains([]int64{301, 302, 307, 308}, n) {
			errs["status_code"] = "harus salah satu dari 301, 302, 307, 308"
		}
	}
}
