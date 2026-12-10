/**
 * Resolves an admin-provided file/image path to a URL that is safe to render:
 * site-relative "/media/..." paths, bare storage paths ("2026/12/x.png"), or http(s) URLs.
 * Any other scheme (javascript:, data:, ...) and protocol-relative "//host" yield null.
 */
export function mediaUrl(p: string | null | undefined): string | null {
  if (!p) return null;
  const v = p.trim();
  if (!v || /[\s\\]/.test(v)) return null;
  if (/^https?:\/\/[^/]/i.test(v)) return v;
  if (/^[a-z][a-z0-9+.-]*:/i.test(v)) return null;
  if (v.startsWith('//')) return null;
  if (v.includes('..')) return null;
  return v.startsWith('/') ? v : `/media/${v}`;
}
