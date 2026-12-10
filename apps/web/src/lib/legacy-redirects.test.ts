import { describe, it, expect } from 'vitest';
import { legacyRedirects } from './legacy-redirects';

/** Minimal matcher for Next-style sources: only `:name` segments are used. */
function toRegex(source: string): RegExp {
  return new RegExp('^' + source.replace(/:[A-Za-z]+\*/g, '.+').replace(/:[A-Za-z]+/g, '[^/]+') + '$');
}

/** First rule matching `path`, in declaration order (Next evaluates in order), with params substituted. */
function resolve(path: string): { rule: (typeof legacyRedirects)[number]; to: string } | null {
  for (const rule of legacyRedirects) {
    const names = [...rule.source.matchAll(/:([A-Za-z]+)/g)].map((m) => m[1]);
    const re = new RegExp('^' + rule.source.replace(/:[A-Za-z]+\*/g, '(.+)').replace(/:[A-Za-z]+/g, '([^/]+)') + '$');
    const m = re.exec(path);
    if (!m) continue;
    let to = rule.destination;
    names.forEach((n, i) => {
      to = to.replaceAll(`:${n}*`, m[i + 1]).replaceAll(`:${n}`, m[i + 1]);
    });
    return { rule, to };
  }
  return null;
}

const table: [string, string][] = [
  ['/id/p/tentang', '/id/tentang'],
  ['/en/p/tentang', '/en/tentang'],
  ['/p/tentang', '/id/tentang'],
  ['/storage/a.jpg', '/media/a.jpg'],
  ['/storage/uploads/2024/05/a b.pdf', '/media/uploads/2024/05/a b.pdf'],
  ['/about', '/id/tentang'],
  ['/contact', '/id/kontak'],
  ['/jurnal', '/id/jurnal'],
  ['/jurnal/abc', '/id/jurnal/abc'],
  ['/penelitian', '/id/penelitian'],
  ['/penelitian/abc', '/id/penelitian/abc'],
  ['/aktivitas', '/id/aktivitas'],
  ['/aktivitas/abc', '/id/aktivitas/abc'],
  ['/kerjasama', '/id/kerjasama'],
  ['/kerjasama/abc', '/id/kerjasama/abc'],
  ['/anggota', '/id/anggota'],
  ['/anggota/abc', '/id/anggota/abc'],
  ['/p/jurnal', '/id/jurnal'],
  ['/p/penelitian', '/id/penelitian'],
  ['/p/aktivitas', '/id/aktivitas'],
  ['/p/kerjasama', '/id/kerjasama'],
  ['/p/anggota', '/id/anggota'],
  ['/p/about', '/id/tentang'],
  ['/p/privacy-policy', '/id/p/kebijakan-privasi'],
  ['/p/terms-of-service', '/id/p/syarat-ketentuan'],
  ['/p/halaman-lain', '/id/p/halaman-lain'],
  ['/posts/abc', '/id/berita/abc'],
  ['/category/abc', '/id/berita?kategori=abc'],
  ['/category', '/id/berita'],
  ['/artikel', '/id/berita'],
  ['/search', '/id/berita'],
  ['/tags/abc', '/id/berita?tag=abc'],
  ['/authors/abc', '/id/berita?penulis=abc'],
  ['/privacy-policy', '/id/p/kebijakan-privasi'],
  ['/terms-of-service', '/id/p/syarat-ketentuan'],
  ['/editorial-guidelines', '/id/tentang'],
  ['/advertise', '/id/tentang'],
  ...['/blog-single', '/blog-single-alt', '/classic', '/minimal', '/personal', '/personal-alt'].map((p): [string, string] => [p, '/id']),
];

describe('legacyRedirects', () => {
  it.each(table)('%s -> %s', (from, to) => {
    expect(resolve(from)?.to).toBe(to);
  });

  it('uses statusCode 301 on every rule', () => {
    for (const r of legacyRedirects) expect(r).toMatchObject({ statusCode: 301 });
  });

  it('registers /p/<section> before /p/:slug', () => {
    const idx = (s: string) => legacyRedirects.findIndex((r) => r.source === s);
    for (const s of ['jurnal', 'penelitian', 'aktivitas', 'kerjasama', 'anggota', 'about', 'tentang', 'privacy-policy', 'terms-of-service']) {
      expect(idx(`/p/${s}`)).toBeGreaterThanOrEqual(0);
      expect(idx(`/p/${s}`)).toBeLessThan(idx('/p/:slug'));
    }
  });

  it('registers /storage/:path* first', () => {
    expect(resolve('/id/p/lain')).toBeNull();
    expect(legacyRedirects[0]).toMatchObject({ source: '/storage/:path*', destination: '/media/:path*', statusCode: 301 });
  });

  it('has no chains: no destination matches any source', () => {
    for (const r of legacyRedirects) {
      const path = r.destination.split('?')[0].replace(/:[A-Za-z]+/g, 'x');
      for (const other of legacyRedirects) {
        expect(toRegex(other.source).test(path), `${r.destination} matches ${other.source}`).toBe(false);
      }
    }
  });
});
