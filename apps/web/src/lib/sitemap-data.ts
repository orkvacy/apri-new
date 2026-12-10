import { apiGet } from './api';
import type { Paged } from '@/types/api';

export type Entry = { slug?: string; updated_at: string };

/** Collects every item of a public list endpoint (per_page max 50). Never throws: returns what it has. */
export async function fetchAll(path: string): Promise<Entry[]> {
  const out: Entry[] = [];
  try {
    for (let page = 1; page <= 200; page++) {
      const r = await apiGet<Paged<Entry>>(path, { query: { page, per_page: 50 }, revalidate: 300 });
      out.push(...r.data);
      if (out.length >= r.meta.total || r.data.length === 0) break;
    }
  } catch (e) {
    console.warn(`[sitemap] failed to load ${path}:`, e instanceof Error ? e.message : e);
  }
  return out;
}

/** CMS page slugs that have their own dedicated route; /p/<slug> redirects there, so keep them out of the sitemap. */
export const PAGE_SLUGS_WITH_OWN_ROUTE: readonly string[] = ['tentang'];

export function isIndexablePage(slug: string | undefined): slug is string {
  return !!slug && !PAGE_SLUGS_WITH_OWN_ROUTE.includes(slug);
}
