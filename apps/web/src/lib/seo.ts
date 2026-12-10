import type { Metadata } from 'next';
import { mediaUrl } from './media';

export const SITE_URL = (process.env.NEXT_PUBLIC_SITE_URL || 'http://localhost:3000').replace(/\/+$/, '');

export const LOCALES = ['id', 'en'] as const;

/** Makes a media/URL value absolute against SITE_URL; undefined if empty or unsafe. */
export function absoluteUrl(p: string | null | undefined): string | undefined {
  const u = mediaUrl(p);
  if (!u) return undefined;
  return /^https?:\/\//i.test(u) ? u : `${SITE_URL}${u}`;
}

/** HTML -> plain text (tags and common entities removed, whitespace collapsed), cut to ~max chars at a word boundary. */
export function plainText(html: string | null | undefined, max = 160): string | undefined {
  if (!html) return undefined;
  const text = html
    .replace(/<[^>]*>/g, ' ')
    .replace(/&nbsp;/g, ' ')
    .replace(/&lt;/g, '<')
    .replace(/&gt;/g, '>')
    .replace(/&quot;/g, '"')
    .replace(/&#39;/g, "'")
    .replace(/&amp;/g, '&')
    .replace(/\s+/g, ' ')
    .trim();
  if (!text) return undefined;
  if (text.length <= max) return text;
  const cut = text.slice(0, max - 1);
  const sp = cut.lastIndexOf(' ');
  return (sp > max * 0.6 ? cut.slice(0, sp) : cut).trimEnd() + '…';
}

export function localeUrl(locale: string, path: string): string {
  return `${SITE_URL}/${locale}${path}`;
}

export type MetadataInput = {
  locale: string;
  /** path without locale, '' for home, e.g. '/jurnal/abc' */
  path: string;
  title: string;
  description?: string | null;
  /** media path or URL; made absolute */
  image?: string | null;
  siteName?: string | null;
};

export function buildMetadata({ locale, path, title, description, image, siteName }: MetadataInput): Metadata {
  const url = localeUrl(locale, path);
  const img = absoluteUrl(image);
  const desc = description || undefined;
  return {
    title,
    description: desc,
    alternates: {
      canonical: url,
      languages: { id: localeUrl('id', path), en: localeUrl('en', path), 'x-default': localeUrl('id', path) },
    },
    openGraph: {
      type: 'website',
      title,
      description: desc,
      url,
      siteName: siteName || 'APRI',
      locale: locale === 'en' ? 'en_US' : 'id_ID',
      ...(img ? { images: [{ url: img }] } : {}),
    },
    twitter: { card: 'summary_large_image', title, description: desc, ...(img ? { images: [img] } : {}) },
  };
}
