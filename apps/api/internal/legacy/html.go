package legacy

import (
	"net/url"
	"regexp"
	"strings"
)

// storageRE builds a regexp matching src/href attributes that point to the
// Laravel public disk: "/storage/<path>" or "<scheme>://<host>/storage/<path>"
// (http or https) when the host equals the legacy base URL's host.
// Groups: 1 = attribute and opening quote, 2 = path after "/storage/".
func storageRE(legacyBaseURL string) *regexp.Regexp {
	host := legacyHost(legacyBaseURL)
	prefix := `(?:https?://` + regexp.QuoteMeta(host) + `)?`
	if host == "" {
		prefix = ``
	}
	return regexp.MustCompile(`(?i)((?:src|href)\s*=\s*["'])` + prefix + `/storage/([^"'?#\s]*)`)
}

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

// RewriteHTML turns links to legacy storage files into /media/ links.
func RewriteHTML(html, legacyBaseURL string) string {
	return storageRE(legacyBaseURL).ReplaceAllString(html, "${1}/media/${2}")
}

// StoragePaths lists, in order of first appearance and without duplicates, the
// URL-decoded storage-relative paths referenced by RewriteHTML's pattern.
func StoragePaths(html, legacyBaseURL string) []string {
	var out []string
	seen := map[string]bool{}
	for _, m := range storageRE(legacyBaseURL).FindAllStringSubmatch(html, -1) {
		p := m[2]
		if d, err := url.PathUnescape(p); err == nil {
			p = d
		}
		if p == "" || seen[p] {
			continue
		}
		seen[p] = true
		out = append(out, p)
	}
	return out
}
