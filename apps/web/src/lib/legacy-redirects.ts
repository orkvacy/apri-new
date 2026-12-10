/**
 * Old Laravel URLs -> new URLs. Used by next.config.mjs `redirects()`.
 * statusCode 301 (not `permanent: true`, which Next serves as 308). Order matters: the
 * `/p/<section>` rules come before `/p/:slug`. Destinations never match another source (no chains).
 * Next keeps the incoming query string (e.g. `?q=`) on the redirect.
 */
export type LegacyRedirect = { source: string; destination: string; statusCode: 301 };

const r = (source: string, destination: string): LegacyRedirect => ({ source, destination, statusCode: 301 });

const sections = ['jurnal', 'penelitian', 'aktivitas', 'kerjasama', 'anggota'] as const;

export const legacyRedirects: LegacyRedirect[] = [
  // Old Laravel file URLs (/storage/<rel>) -> Go media handler. Keep FIRST.
  r('/storage/:path*', '/media/:path*'),
  // /p/tentang duplicates the dedicated /tentang route (no chain with /p/tentang below)
  r('/id/p/tentang', '/id/tentang'),
  r('/en/p/tentang', '/en/tentang'),
  r('/about', '/id/tentang'),
  r('/contact', '/id/kontak'),
  ...sections.flatMap((s) => [r(`/${s}`, `/id/${s}`), r(`/${s}/:slug`, `/id/${s}/:slug`)]),
  // before /p/:slug
  ...sections.map((s) => r(`/p/${s}`, `/id/${s}`)),
  // pages renamed by the data migration (before /p/:slug)
  r('/p/about', '/id/tentang'),
  r('/p/tentang', '/id/tentang'),
  r('/p/privacy-policy', '/id/p/kebijakan-privasi'),
  r('/p/terms-of-service', '/id/p/syarat-ketentuan'),
  r('/p/:slug', '/id/p/:slug'),
  r('/posts/:slug', '/id/berita/:slug'),
  r('/category/:slug', '/id/berita?kategori=:slug'),
  r('/category', '/id/berita'),
  r('/artikel', '/id/berita'),
  r('/search', '/id/berita'),
  r('/tags/:slug', '/id/berita?tag=:slug'),
  r('/authors/:slug', '/id/berita?penulis=:slug'),
  r('/privacy-policy', '/id/p/kebijakan-privasi'),
  r('/terms-of-service', '/id/p/syarat-ketentuan'),
  r('/editorial-guidelines', '/id/tentang'),
  r('/advertise', '/id/tentang'),
  ...['/blog-single', '/blog-single-alt', '/classic', '/minimal', '/personal', '/personal-alt'].map((p) => r(p, '/id')),
];
