package legacy

import (
	"net/url"
	"regexp"
	"strings"
)

// legacyHost returns "host[:port]" of a base URL ("" when unusable).
func legacyHost(base string) string {
	base = strings.TrimSpace(base)
	if base == "" {
		return ""
	}
	if !strings.Contains(base, "://") {
		base = "http://" + base
	}
	u, err := url.Parse(base)
	if err != nil {
		return ""
	}
	return u.Host
}

// hostPattern matches an optional absolute prefix of the legacy site:
// "http(s)://[www.]host", "//[www.]host" (the www variant is accepted whether
// or not the configured host has it). Empty when no host is configured.
func hostPattern(base string) string {
	h := strings.TrimPrefix(strings.ToLower(legacyHost(base)), "www.")
	if h == "" {
		return ""
	}
	return `(?:(?:https?:)?//(?:www\.)?` + regexp.QuoteMeta(h) + `)?`
}

// Path classes after "/storage/". Quoted attributes may contain any character
// but the quote, "?", "#" and whitespace; srcset also stops at a comma, CSS
// url() at ")".
const (
	storagePath       = `/storage/([^"'?#\s]*)`
	storagePathSrcset = `/storage/([^"'?#\s,]*)`
	storagePathCSS    = `/storage/([^"'?#\s)]*)`
)

type rewriter struct {
	attr, srcset, cand, css *regexp.Regexp
	leftover                *regexp.Regexp
	host                    string
}

func newRewriter(base string) *rewriter {
	pre := hostPattern(base)
	h := strings.TrimPrefix(strings.ToLower(legacyHost(base)), "www.")
	return &rewriter{
		attr:     regexp.MustCompile(`(?i)((?:src|href|poster|data-src)\s*=\s*["'])` + pre + storagePath),
		srcset:   regexp.MustCompile(`(?i)(srcset\s*=\s*)("[^"]*"|'[^']*')`),
		cand:     regexp.MustCompile(`(?i)(^|[\s,"'])` + pre + storagePathSrcset),
		css:      regexp.MustCompile(`(?i)(url\(\s*["']?)` + pre + storagePathCSS),
		leftover: regexp.MustCompile(`(?i)([^"'\s(=,<>]*)/storage/[^"'\s)<>]*`),
		host:     h,
	}
}

// RewriteHTML turns links to legacy storage files into /media/ links. It
// handles src/href/poster/data-src attributes, srcset candidate lists and CSS
// url(...), for "/storage/..." and for absolute links to the legacy host
// (http, https or scheme-relative, with or without www.).
func RewriteHTML(html, legacyBaseURL string) string {
	rw := newRewriter(legacyBaseURL)
	html = rw.attr.ReplaceAllString(html, "${1}/media/${2}")
	html = rw.srcset.ReplaceAllStringFunc(html, func(m string) string {
		return rw.cand.ReplaceAllString(m, "${1}/media/${2}")
	})
	return rw.css.ReplaceAllString(html, "${1}/media/${2}")
}

// StoragePaths lists, in order of first appearance and without duplicates, the
// URL-decoded storage-relative paths that RewriteHTML rewrites.
func StoragePaths(html, legacyBaseURL string) []string {
	rw := newRewriter(legacyBaseURL)
	var out []string
	seen := map[string]bool{}
	add := func(p string) {
		if d, err := url.PathUnescape(p); err == nil {
			p = d
		}
		if p != "" && !seen[p] {
			seen[p] = true
			out = append(out, p)
		}
	}
	type hit struct {
		pos int
		p   string
	}
	var hits []hit
	for _, m := range rw.attr.FindAllStringSubmatchIndex(html, -1) {
		hits = append(hits, hit{m[0], html[m[4]:m[5]]})
	}
	for _, m := range rw.srcset.FindAllStringIndex(html, -1) {
		for _, c := range rw.cand.FindAllStringSubmatch(html[m[0]:m[1]], -1) {
			hits = append(hits, hit{m[0], c[2]})
		}
	}
	for _, m := range rw.css.FindAllStringSubmatchIndex(html, -1) {
		hits = append(hits, hit{m[0], html[m[4]:m[5]]})
	}
	// stable order of appearance
	for i := 1; i < len(hits); i++ {
		for j := i; j > 0 && hits[j].pos < hits[j-1].pos; j-- {
			hits[j], hits[j-1] = hits[j-1], hits[j]
		}
	}
	for _, h := range hits {
		add(h.p)
	}
	return out
}

// LeftoverStorage returns the references to the legacy "/storage/" path that
// are still present in html (typically after RewriteHTML): relative, or
// absolute to the legacy host (http/https/scheme-relative, www. or not).
// Links to other sites are ignored.
func LeftoverStorage(html, legacyBaseURL string) []string {
	rw := newRewriter(legacyBaseURL)
	own := regexp.MustCompile(`(?i)^(?:(?:https?:)?//(?:www\.)?` + regexp.QuoteMeta(rw.host) + `)?$`)
	if rw.host == "" {
		own = regexp.MustCompile(`^$`)
	}
	var out []string
	seen := map[string]bool{}
	for _, m := range rw.leftover.FindAllStringSubmatch(html, -1) {
		if !own.MatchString(m[1]) || seen[m[0]] {
			continue
		}
		seen[m[0]] = true
		out = append(out, m[0])
	}
	return out
}
