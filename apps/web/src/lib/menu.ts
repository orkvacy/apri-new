export type UrlKind = 'internal' | 'external' | 'none';

/**
 * Classifies an admin-supplied menu URL. Only site-relative paths ("/x") and
 * http(s) URLs are linkable; anything else (javascript:, data:, "//host",
 * backslash tricks, relative junk) is rendered as plain text.
 */
export function classifyUrl(url: string): UrlKind {
  const u = url.trim();
  if (/^\/(?![/\\])/.test(u) && !/[\s\\]/.test(u)) return 'internal';
  if (/^https?:\/\/[^\s/]+/i.test(u)) return 'external';
  return 'none';
}

/** Returns a safe absolute http(s) URL or null (for social links). */
export function safeExternalUrl(url: string | null | undefined): string | null {
  if (!url) return null;
  return classifyUrl(url) === 'external' ? url.trim() : null;
}
