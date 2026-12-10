import { describe, it, expect, beforeEach, vi } from 'vitest';
import { loadRedirects, resetRedirectsCache, REDIRECTS_TTL_MS } from './db-redirects';

const ok = (data: unknown) => vi.fn(async () => new Response(JSON.stringify({ data }), { status: 200 })) as unknown as typeof fetch;

describe('loadRedirects', () => {
  beforeEach(() => resetRedirectsCache());

  it('caches for 5 minutes', async () => {
    const f = ok([{ from: '/lama/', to: '/baru', code: 301 }]);
    const m = await loadRedirects(0, f);
    expect(m.get('/lama')?.to).toBe('/baru');
    await loadRedirects(REDIRECTS_TTL_MS - 1, f);
    expect(f).toHaveBeenCalledTimes(1);
    await loadRedirects(REDIRECTS_TTL_MS + 1, f);
    expect(f).toHaveBeenCalledTimes(2);
  });

  it('keeps the last good cache on failure, and never throws', async () => {
    await loadRedirects(0, ok([{ from: '/a', to: '/b', code: 302 }]));
    const bad = vi.fn(async () => { throw new Error('down'); }) as unknown as typeof fetch;
    const m = await loadRedirects(REDIRECTS_TTL_MS + 1, bad);
    expect(m.get('/a')?.code).toBe(302);
  });

  it('returns empty when never fetched and API is down', async () => {
    const bad = vi.fn(async () => new Response('x', { status: 500 })) as unknown as typeof fetch;
    expect((await loadRedirects(0, bad)).size).toBe(0);
  });
});
