package legacy

import (
	"net/url"
	"strings"
)

// exactMap mirrors apps/web/src/lib/legacy-redirects.ts (Task 10) without the
// "/id" locale prefix: legacy path -> new path.
var exactMap = map[string]string{
	"/about":                "/tentang",
	"/p/about":              "/tentang",
	"/p/privacy-policy":     "/p/kebijakan-privasi",
	"/p/terms-of-service":   "/p/syarat-ketentuan",
	"/contact":              "/kontak",
	"/artikel":              "/berita",
	"/search":               "/berita",
	"/category":             "/berita",
	"/privacy-policy":       "/p/kebijakan-privasi",
	"/terms-of-service":     "/p/syarat-ketentuan",
	"/editorial-guidelines": "/tentang",
	"/advertise":            "/tentang",
	"/blog-single":          "/",
	"/blog-single-alt":      "/",
	"/classic":              "/",
	"/minimal":              "/",
	"/personal":             "/",
	"/personal-alt":         "/",
}

var sections = []string{"jurnal", "penelitian", "aktivitas", "kerjasama", "anggota"}

// pageSlugAlias renames legacy pages whose URL Task 10 redirects to a
// different page slug (so /privacy-policy -> /p/kebijakan-privasi resolves).
var pageSlugAlias = map[string]string{
	"about":            "tentang",
	"privacy-policy":   "kebijakan-privasi",
	"terms-of-service": "syarat-ketentuan",
}

// staticRouteSlugs are legacy page slugs that collide with static routes of
// the new site; such pages are imported as draft.
var staticRouteSlugs = map[string]bool{
	"home": true, "jurnal": true, "penelitian": true, "aktivitas": true, "kerjasama": true,
	"anggota": true, "contact": true, "kontak": true, "faq": true, "berita": true, "blog": true, "tentang": true,
}

// MapPath maps a legacy site path to the equivalent path of the new site,
// without locale prefix. Query strings are kept (appended to the mapped
// target's own query when it has one). Absolute URLs, fragments-only links
// and paths with no known mapping are returned unchanged (a trailing slash is
// dropped for mapped site paths).
func MapPath(old string) string {
	if !strings.HasPrefix(old, "/") || strings.HasPrefix(old, "//") {
		return old
	}
	path, query := old, ""
	if i := strings.IndexByte(path, '#'); i >= 0 {
		path = path[:i]
	}
	if i := strings.IndexByte(path, '?'); i >= 0 {
		path, query = path[:i], path[i+1:]
	}
	if len(path) > 1 {
		path = strings.TrimRight(path, "/")
		if path == "" {
			path = "/"
		}
	}
	mapped := mapClean(path)
	if mapped == "" {
		mapped = path
	}
	if query != "" {
		if strings.Contains(mapped, "?") {
			mapped += "&" + query
		} else {
			mapped += "?" + query
		}
	}
	return mapped
}

// mapClean returns the mapped path ("" if the path has no mapping).
func mapClean(path string) string {
	if v, ok := exactMap[path]; ok {
		return v
	}
	for _, s := range sections {
		if path == "/p/"+s {
			return "/" + s
		}
	}
	seg := strings.Split(strings.TrimPrefix(path, "/"), "/")
	if len(seg) == 2 && seg[1] != "" {
		slug := seg[1]
		switch seg[0] {
		case "posts":
			return "/berita/" + slug
		case "category":
			return "/berita?kategori=" + url.QueryEscape(unescape(slug))
		case "tags":
			return "/berita?tag=" + url.QueryEscape(unescape(slug))
		case "authors":
			return "/berita?penulis=" + url.QueryEscape(unescape(slug))
		case "p":
			if alias, ok := pageSlugAlias[slug]; ok {
				return "/p/" + alias
			}
			return path
		}
	}
	return ""
}

func unescape(s string) string {
	if d, err := url.PathUnescape(s); err == nil {
		return d
	}
	return s
}

// routePaths resolves a Laravel route name (menu_items.type = named_route) to
// the legacy path; the result still goes through MapPath.
var routePaths = map[string]string{
	"home":                 "/",
	"about":                "/about",
	"contact":              "/contact",
	"privacy.policy":       "/privacy-policy",
	"terms.service":        "/terms-of-service",
	"editorial.guidelines": "/editorial-guidelines",
	"advertise":            "/advertise",
	"journals.index":       "/jurnal",
	"researches.index":     "/penelitian",
	"activities.index":     "/aktivitas",
	"collaborations.index": "/kerjasama",
	"members.index":        "/anggota",
	"articles.index":       "/artikel",
	"search":               "/search",
	"category":             "/category",
	"blog.single":          "/blog-single",
	"blog.single-alt":      "/blog-single-alt",
	"classic":              "/classic",
	"minimal":              "/minimal",
	"personal":             "/personal",
	"personal.alt":         "/personal-alt",
}

// menuLocations maps legacy menus.location to the new menu_items.location.
// "primary" is the main navbar. "canvas" duplicates it and is skipped (reported);
// the footer menu is left for the admin to fill.
var menuLocations = map[string]string{
	"primary": "header",
	"header":  "header",
	"footer":  "footer",
}

// mapStatus maps a legacy post/page status to the new status enum.
// scheduled is handled by the caller (it needs scheduled_at).
func mapStatus(legacy string) string {
	switch legacy {
	case "published":
		return "published"
	case "archived":
		return "archived"
	default:
		return "draft"
	}
}
