import type { Redirect } from '@/types/api';

export const REDIRECTS_TTL_MS = 5 * 60 * 1000;

type Cache = { at: number; ttl: number; map: Map<string, Redirect> };
let cache: Cache | null = null;
let inflight: Promise<Map<string, Redirect>> | null = null;
const FAIL_BACKOFF_MS = 30_000;

export function normalizePath(p: string): string {
  return p.length > 1 ? p.replace(/\/+$/, '') : p;
}

/**
 * Returns the absolute redirect target only if the rule is safe: `to` is a site-local path
 * (single leading "/", not "//" or "/\\"), resolves to `origin`, and differs from `from`. Otherwise null.
 */
export function safeTarget(rule: Redirect, origin: string): URL | null {
  const to = rule.to;
  if (typeof to !== 'string' || !to.startsWith('/') || to.startsWith('//') || to.startsWith('/\\')) return null;
  if (normalizePath(to.split(/[?#]/)[0]) === normalizePath(rule.from)) return null;
  try {
    const u = new URL(to, origin);
    return u.origin === new URL(origin).origin ? u : null;
  } catch {
    return null;
  }
}

async function fetchRules(fetcher: typeof fetch): Promise<Map<string, Redirect>> {
  const base = (process.env.API_INTERNAL_URL || 'http://127.0.0.1:8080').replace(/\/+$/, '');
  const res = await fetcher(`${base}/api/public/redirects`, { headers: { Accept: 'application/json' }, signal: AbortSignal.timeout(2000) });
  if (!res.ok) throw new Error(`status ${res.status}`);
  const body = (await res.json()) as { data?: Redirect[] };
  const map = new Map<string, Redirect>();
  for (const r of body.data ?? []) map.set(normalizePath(r.from), r);
  return map;
}

/**
 * Redirect rules from the API (`GET /api/public/redirects`), cached in module memory for 5 minutes.
 * On failure keeps the last good cache (or an empty map) and backs off 30s; concurrent callers
 * share one in-flight fetch. Never throws.
 */
export async function loadRedirects(now = Date.now(), fetcher: typeof fetch = fetch): Promise<Map<string, Redirect>> {
  if (cache && now - cache.at < cache.ttl) return cache.map;
  if (inflight) return inflight;
  inflight = (async () => {
    try {
      const map = await fetchRules(fetcher);
      cache = { at: now, ttl: REDIRECTS_TTL_MS, map };
      return map;
    } catch {
      const map = cache?.map ?? new Map<string, Redirect>();
      cache = { at: now, ttl: FAIL_BACKOFF_MS, map };
      return map;
    } finally {
      inflight = null;
    }
  })();
  return inflight;
}

export function resetRedirectsCache(): void {
  cache = null;
  inflight = null;
}
