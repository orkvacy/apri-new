import type { Redirect } from '@/types/api';

export const REDIRECTS_TTL_MS = 5 * 60 * 1000;

type Cache = { at: number; map: Map<string, Redirect> };
let cache: Cache | null = null;

export function normalizePath(p: string): string {
  return p.length > 1 ? p.replace(/\/+$/, '') : p;
}

/**
 * Redirect rules from the API (`GET /api/public/redirects`), cached in module memory for 5 minutes.
 * On fetch failure returns the last good cache (or an empty map); never throws.
 */
export async function loadRedirects(now = Date.now(), fetcher: typeof fetch = fetch): Promise<Map<string, Redirect>> {
  if (cache && now - cache.at < REDIRECTS_TTL_MS) return cache.map;
  try {
    const base = (process.env.API_INTERNAL_URL || 'http://127.0.0.1:8080').replace(/\/+$/, '');
    const res = await fetcher(`${base}/api/public/redirects`, { headers: { Accept: 'application/json' }, signal: AbortSignal.timeout(2000) });
    if (!res.ok) throw new Error(`status ${res.status}`);
    const body = (await res.json()) as { data?: Redirect[] };
    const map = new Map<string, Redirect>();
    for (const r of body.data ?? []) map.set(normalizePath(r.from), r);
    cache = { at: now, map };
    return map;
  } catch {
    // keep serving the last good cache; retry after a short back-off instead of every request
    if (cache) cache = { at: now - REDIRECTS_TTL_MS + 30_000, map: cache.map };
    return cache?.map ?? new Map();
  }
}

export function resetRedirectsCache(): void {
  cache = null;
}
