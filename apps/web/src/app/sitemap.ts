import type { MetadataRoute } from 'next';
import { LOCALES, localeUrl } from '@/lib/seo';
import { fetchAll, isIndexablePage } from '@/lib/sitemap-data';

export const revalidate = 600;

const STATIC = ['', '/tentang', '/jurnal', '/penelitian', '/aktivitas', '/kerjasama', '/anggota', '/berita', '/faq', '/kontak'];

// API resource -> public route segment
const RESOURCES: [api: string, base: string][] = [
  ['journals', 'jurnal'],
  ['researches', 'penelitian'],
  ['activities', 'aktivitas'],
  ['collaborations', 'kerjasama'],
  ['members', 'anggota'],
  ['posts', 'berita'],
  ['pages', 'p'],
];

function entry(path: string, lastModified?: string): MetadataRoute.Sitemap {
  const languages = Object.fromEntries(LOCALES.map((l) => [l, localeUrl(l, path)]));
  return LOCALES.map((l) => ({
    url: localeUrl(l, path),
    ...(lastModified && !Number.isNaN(new Date(lastModified).getTime()) ? { lastModified: new Date(lastModified) } : {}),
    alternates: { languages },
  }));
}

export default async function sitemap(): Promise<MetadataRoute.Sitemap> {
  const lists = await Promise.all(RESOURCES.map(([api]) => fetchAll(`/api/public/${api}`)));
  const items = RESOURCES.flatMap(([, base], i) =>
    lists[i]
      .filter((it) => it.slug && (base !== 'p' || isIndexablePage(it.slug)))
      .flatMap((it) => entry(`/${base}/${it.slug}`, it.updated_at)),
  );
  return [...STATIC.flatMap((p) => entry(p)), ...items];
}
