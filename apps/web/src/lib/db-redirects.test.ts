import { describe, it, expect, beforeEach, vi } from 'vitest';
import { loadRedirects, resetRedirectsCache, safeTarget, REDIRECTS_TTL_MS } from './db-redirects';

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

describe('backoff and sharing', () => {
  beforeEach(() => resetRedirectsCache());

  it('cold start with API down: one fetch within the back-off window', async () => {
    const bad = vi.fn(async () => { throw new Error('down'); }) as unknown as typeof fetch;
    await loadRedirects(0, bad);
    await loadRedirects(1000, bad);
    await loadRedirects(29_000, bad);
    expect(bad).toHaveBeenCalledTimes(1);
    await loadRedirects(31_000, bad);
    expect(bad).toHaveBeenCalledTimes(2);
  });

  it('concurrent callers share one fetch', async () => {
    const f = ok([{ from: '/a', to: '/b', code: 301 }]);
    const [a, b, c] = await Promise.all([loadRedirects(0, f), loadRedirects(0, f), loadRedirects(0, f)]);
    expect(f).toHaveBeenCalledTimes(1);
    expect(a).toBe(b);
    expect(b).toBe(c);
  });
});

describe('safeTarget', () => {
  const origin = 'https://apri.test';
  const rule = (to: string, from = '/lama') => ({ from, to, code: 301 });

  it('accepts local paths with query', () => {
    expect(safeTarget(rule('/id/tentang?x=1'), origin)?.href).toBe('https://apri.test/id/tentang?x=1');
  });
  it.each(['https://evil.example', '//evil.example', '/\\evil.example', 'javascript:alert(1)', 'evil', '', 'mailto:a@b.c'])('rejects %s', (to) => {
    expect(safeTarget(rule(to), origin)).toBeNull();
  });
  it('rejects loops (to == from)', () => {
    expect(safeTarget(rule('/lama'), origin)).toBeNull();
    expect(safeTarget(rule('/lama/?a=1', '/lama'), origin)).toBeNull();
  });
});
