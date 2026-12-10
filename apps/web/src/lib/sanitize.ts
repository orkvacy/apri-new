import DOMPurify from 'isomorphic-dompurify';

/** Sanitizes admin-authored HTML (body_html, content_html, description) before rendering. */
export function sanitizeHtml(html: string | null | undefined): string {
  if (!html) return '';
  return DOMPurify.sanitize(html, { USE_PROFILES: { html: true } });
}
