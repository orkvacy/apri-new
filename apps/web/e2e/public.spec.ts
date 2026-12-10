import { test, expect, type Page } from '@playwright/test';

type Dir = { base: string; active: [string, string]; hidden: string; slugs: [string, string, string]; q: string };

const dirs: Dir[] = [
  { base: 'jurnal', active: ['Jurnal Aktif 1', 'Jurnal Aktif 2'], hidden: 'Jurnal Nonaktif', slugs: ['jurnal-aktif-1', 'jurnal-aktif-2', 'jurnal-nonaktif'], q: 'Aktif 1' },
  { base: 'penelitian', active: ['Riset Aktif 1', 'Riset Aktif 2'], hidden: 'Riset Nonaktif', slugs: ['riset-aktif-1', 'riset-aktif-2', 'riset-nonaktif'], q: 'Aktif 2' },
  { base: 'kerjasama', active: ['Kolaborasi Aktif 1', 'Kolaborasi Aktif 2'], hidden: 'Kolaborasi Nonaktif', slugs: ['kolaborasi-aktif-1', 'kolaborasi-aktif-2', 'kolaborasi-nonaktif'], q: 'Aktif 1' },
  { base: 'aktivitas', active: ['Kegiatan Aktif 1', 'Kegiatan Aktif 2'], hidden: 'Kegiatan Nonaktif', slugs: ['kegiatan-aktif-1', 'kegiatan-aktif-2', 'kegiatan-nonaktif'], q: 'Aktif 2' },
  { base: 'anggota', active: ['Anggota Aktif 1', 'Anggota Aktif 2'], hidden: 'Anggota Nonaktif', slugs: ['anggota-aktif-1', 'anggota-aktif-2', 'anggota-nonaktif'], q: 'Aktif 1' },
  { base: 'berita', active: ['Berita Terbit 1', 'Berita Terbit 2'], hidden: 'Berita Draft', slugs: ['berita-terbit-1', 'berita-terbit-2', 'berita-draft'], q: 'Terbit 2' },
];

// the news sidebar also lists recent posts, so scope assertions to the result list
const results = (page: Page, d: Dir) => page.locator(d.base === 'berita' ? '.tp-postbox-wrapper' : 'main');

for (const d of dirs) {
  test.describe(`/${d.base}`, () => {
    test('list menampilkan 2 item aktif, bukan yang nonaktif', async ({ page }) => {
      await page.goto(`/id/${d.base}`);
      const main = results(page, d);
      for (const t of d.active) await expect(main.getByRole('link', { name: t }).first()).toBeVisible();
      await expect(main).not.toContainText(d.hidden);
    });

    test('filter ?q= mempersempit hasil', async ({ page }) => {
      await page.goto(`/id/${d.base}?q=${encodeURIComponent(d.q)}`);
      const main = results(page, d);
      const want = d.active.find((t) => t.includes(d.q))!;
      const other = d.active.find((t) => !t.includes(d.q))!;
      await expect(main.getByRole('link', { name: want }).first()).toBeVisible();
      await expect(main).not.toContainText(other);
    });

    test('detail item aktif 200 dengan judulnya', async ({ page }) => {
      const res = await page.goto(`/id/${d.base}/${d.slugs[0]}`);
      expect(res?.status()).toBe(200);
      await expect(page.locator('main h1, main h3, main h4').filter({ hasText: d.active[0] }).first()).toBeVisible();
    });

    test('detail nonaktif/draft menampilkan 404 Acadia', async ({ page }) => {
      const res = await page.goto(`/id/${d.base}/${d.slugs[2]}`);
      expect(res?.status()).toBe(404);
      await expect(page.locator('.tp-error-area')).toBeVisible();
    });
  });
}

test('EN dengan title_en kosong menampilkan judul ID', async ({ page }) => {
  await page.goto('/en/jurnal/jurnal-aktif-2');
  await expect(page.locator('main')).toContainText('Jurnal Aktif 2');
  await page.goto('/en/jurnal/jurnal-aktif-1');
  await expect(page.locator('main')).toContainText('Active Journal 1');
});

test('detail jurnal: tombol Kunjungi Jurnal aman', async ({ page }) => {
  await page.goto('/id/jurnal/jurnal-aktif-1');
  const a = page.getByRole('link', { name: 'Kunjungi Jurnal' });
  await expect(a).toHaveAttribute('href', 'https://journal.example.com/aktif-1');
  await expect(a).toHaveAttribute('target', '_blank');
  await expect(a).toHaveAttribute('rel', /noopener/);
});

test('halaman statis p/[slug]: terbit 200, draft 404', async ({ page }) => {
  const ok = await page.goto('/id/p/visi-misi');
  expect(ok?.status()).toBe(200);
  await expect(page.locator('main')).toContainText('Isi visi misi.');
  const draft = await page.goto('/id/p/halaman-draft');
  expect(draft?.status()).toBe(404);
});

test('faq menampilkan 2 pertanyaan aktif', async ({ page }) => {
  await page.goto('/id/faq');
  const main = page.locator('main');
  await expect(main).toContainText('Apa itu APRI?');
  await expect(main).toContainText('Bagaimana cara bergabung?');
  await expect(main).not.toContainText('Pertanyaan Nonaktif');
});

test('beranda dan tentang memuat data API', async ({ page }) => {
  await page.goto('/id');
  const main = page.locator('main');
  await expect(main.getByText('Berita Terbit 1').first()).toBeVisible();
  await expect(main.getByText('Kegiatan Aktif 1').first()).toBeAttached();
  await expect(main.getByText('Segera hadir').first()).toBeVisible();
  const res = await page.goto('/id/tentang');
  expect(res?.status()).toBe(200);
});

test('berita: sidebar kategori dan filter kategori', async ({ page }) => {
  await page.goto('/id/berita?kategori=umum');
  await expect(page.locator('main')).toContainText('Berita Terbit 1');
  await page.goto('/id/berita?kategori=tidak-ada');
  await expect(page.locator('.tp-postbox-wrapper')).not.toContainText('Berita Terbit 1');
});

test('form kontak sukses menampilkan pesan terima kasih', async ({ page }) => {
  await page.goto('/id/kontak');
  await page.locator('input[name="name"]').fill('Ani');
  await page.locator('input[name="email"]').fill('ani@test.id');
  await page.locator('input[name="subject"]').fill('Halo');
  await page.locator('textarea[name="message"]').fill('Isi pesan uji');
  await expect(page.locator('input[name="website"]')).not.toBeInViewport();
  await page.getByRole('button', { name: 'Kirim Pesan' }).click();
  await expect(page.getByText('Pesan Anda telah terkirim.')).toBeVisible();
});

test('form kontak menampilkan galat field dari 422', async ({ page }) => {
  await page.goto('/id/kontak');
  await page.locator('input[name="name"]').fill('Ani');
  await page.locator('input[name="email"]').fill('bukan-email');
  await page.locator('input[name="subject"]').fill('Halo');
  await page.locator('textarea[name="message"]').fill('Isi');
  await page.getByRole('button', { name: 'Kirim Pesan' }).click();
  await expect(page.locator('.tp-contact-input .err-msg, .tp-contact-input [role="alert"]').first()).toBeVisible();
});
