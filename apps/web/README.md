# apps/web: APRI Platform (Next.js)

Frontend APRI dari template Acadia (Next.js 16, React 19, Bootstrap 5, SCSS, next-intl).

- Setup, env, tes, dan e2e: [`../../docs/setup.md`](../../docs/setup.md)
- Aturan kerja: [`../../CLAUDE.md`](../../CLAUDE.md)
- Kode di `src/` (publik: `src/app/[locale]/(site)`, admin: `src/app/admin`), teks UI di `messages/`, e2e di `e2e/`,
  halaman Acadia yang belum dipakai di `template-pages/`.

```bash
cp .env.example .env.local
npm install
npm run dev      # http://localhost:3000/id
```
