import { test, expect } from '@playwright/test';

test.describe('redirect URL lama', () => {
  test('/jurnal/tidak-ada: satu 301 ke /id/jurnal/tidak-ada, lalu 404', async ({ request }) => {
    const r = await request.get('/jurnal/tidak-ada', { maxRedirects: 0 });
    expect(r.status()).toBe(301);
    const loc = new URL(r.headers()['location'], 'http://x');
    expect(loc.pathname).toBe('/id/jurnal/tidak-ada');
    const next = await request.get(loc.pathname, { maxRedirects: 0 });
    expect(next.status()).toBe(404);
  });

  const cases: [string, string][] = [
    ['/about', '/id/tentang'],
    ['/p/jurnal', '/id/jurnal'],
    ['/p/halaman-x', '/id/p/halaman-x'],
    ['/posts/abc', '/id/berita/abc'],
    ['/category/umum', '/id/berita?kategori=umum'],
    ['/tags/jurnal', '/id/berita?tag=jurnal'],
    ['/authors/redaksi-apri', '/id/berita?penulis=redaksi-apri'],
    ['/privacy-policy', '/id/p/kebijakan-privasi'],
    ['/classic', '/id'],
    ['/storage/uploads/a.jpg', '/media/uploads/a.jpg'],
    ['/id/p/tentang', '/id/tentang'],
    ['/en/p/tentang', '/en/tentang'],
  ];
  for (const [from, to] of cases) {
    test(`${from} -> 301 ${to}`, async ({ request }) => {
      const r = await request.get(from, { maxRedirects: 0 });
      expect(r.status()).toBe(301);
      const loc = new URL(r.headers()['location'], 'http://x');
      expect(loc.pathname + loc.search).toBe(to);
    });
  }

  for (const from of ['/artikel', '/search']) {
    test(`${from}?q= mempertahankan q`, async ({ request }) => {
      const r = await request.get(`${from}?q=halo`, { maxRedirects: 0 });
      expect(r.status()).toBe(301);
      const loc = new URL(r.headers()['location'], 'http://x');
      expect(loc.pathname).toBe('/id/berita');
      expect(loc.searchParams.get('q')).toBe('halo');
    });
  }

  test('redirect dari tabel redirects (DB) berjalan', async ({ request }) => {
    const r = await request.get('/lama-uji', { maxRedirects: 0 });
    expect(r.status()).toBe(301);
    expect(new URL(r.headers()['location'], 'http://x').pathname).toBe('/id/tentang');
  });
});

test.describe('matcher proxy', () => {
  test('/administrasi mendapat routing locale (redirect ke /id/administrasi), bukan dikecualikan', async ({ request }) => {
    const r = await request.get('/administrasi', { maxRedirects: 0 });
    expect([307, 308]).toContain(r.status());
    expect(new URL(r.headers()['location'], 'http://x').pathname).toBe('/id/administrasi');
  });
});

test.describe('sitemap, robots, feed', () => {
  test('sitemap memuat item aktif di kedua locale, bukan draft/nonaktif', async ({ request }) => {
    const r = await request.get('/sitemap.xml');
    expect(r.status()).toBe(200);
    const xml = await r.text();
    for (const loc of ['id', 'en']) {
      for (const p of ['', '/tentang', '/jurnal/jurnal-aktif-1', '/penelitian/riset-aktif-2', '/aktivitas/kegiatan-aktif-1', '/kerjasama/kolaborasi-aktif-1', '/anggota/anggota-aktif-1', '/berita/berita-terbit-1']) {
        expect(xml).toContain(`/${loc}${p}</loc>`);
      }
    }
    expect(xml).not.toContain('/p/tentang</loc>');
    expect(xml).toContain('hreflang="en"');
    for (const hidden of ['jurnal-nonaktif', 'riset-nonaktif', 'kegiatan-nonaktif', 'kolaborasi-nonaktif', 'anggota-nonaktif', 'berita-draft', 'berita-terjadwal', 'halaman-draft']) {
      expect(xml).not.toContain(hidden);
    }
  });

  test('robots.txt', async ({ request }) => {
    const txt = await (await request.get('/robots.txt')).text();
    expect(txt).toContain('Disallow: /admin');
    expect(txt).toContain('Disallow: /api');
    expect(txt).toMatch(/Sitemap: .*\/sitemap\.xml/);
  });

  test('feed.xml: RSS, hanya post terbit (bukan draft/terjadwal)', async ({ request }) => {
    const r = await request.get('/feed.xml');
    expect(r.status()).toBe(200);
    expect(r.headers()['content-type']).toContain('application/rss+xml');
    const xml = await r.text();
    expect(xml).toContain('<rss version="2.0"');
    expect(xml).toContain('/id/berita/berita-terbit-1');
    expect(xml).toContain('/id/berita/berita-terbit-2');
    expect(xml).not.toContain('berita-terjadwal');
    expect(xml).not.toContain('berita-draft');
  });
});

test.describe('metadata halaman', () => {
  test('detail jurnal: canonical, hreflang, og, twitter', async ({ page }) => {
    await page.goto('/id/jurnal/jurnal-aktif-1');
    const base = new URL(page.url()).origin;
    await expect(page.locator('link[rel="canonical"]')).toHaveAttribute('href', `${base}/id/jurnal/jurnal-aktif-1`);
    await expect(page.locator('link[rel="alternate"][hreflang="en"]')).toHaveAttribute('href', `${base}/en/jurnal/jurnal-aktif-1`);
    await expect(page.locator('link[rel="alternate"][hreflang="x-default"]')).toHaveAttribute('href', `${base}/id/jurnal/jurnal-aktif-1`);
    await expect(page.locator('meta[property="og:title"]')).toHaveAttribute('content', 'Jurnal Aktif 1');
    await expect(page.locator('meta[property="og:locale"]')).toHaveAttribute('content', 'id_ID');
    await expect(page.locator('meta[name="twitter:card"]')).toHaveAttribute('content', 'summary_large_image');
  });
});
