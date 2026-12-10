import { sanitizeHtml } from '@/lib/sanitize';

type IProps = { html: string | null | undefined; className?: string };

/** Renders admin-authored HTML after DOMPurify sanitization. */
export default function SafeHtml({ html, className }: IProps) {
  const clean = sanitizeHtml(html);
  if (!clean) return null;
  return <div className={className} dangerouslySetInnerHTML={{ __html: clean }} />;
}
