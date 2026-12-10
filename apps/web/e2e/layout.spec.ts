import { test, expect } from '@playwright/test';

test.describe('layout publik', () => {
  test('beranda menampilkan logo, menu header, dan email kontak footer dari API', async ({ page }) => {
    await page.goto('/id');
    const header = page.locator('header').first();
    await expect(header.locator('img[src*="logo"]').first()).toBeAttached();
    const nav = header.locator('nav.tp-main-menu-content');
    for (const [label, href] of [
      ['Beranda', '/id'],
      ['Tentang', '/id/tentang'],
      ['Jurnal', '/id/jurnal'],
      ['Berita', '/id/berita'],
      ['Kontak', '/id/kontak'],
    ]) {
      await expect(nav.getByRole('link', { name: label, exact: true })).toHaveAttribute('href', href);
    }
    const footer = page.locator('footer');
    await expect(footer).toContainText('info@apri.test');
    await expect(footer.locator('a[href="mailto:info@apri.test"]')).toBeVisible();
    await expect(footer.getByRole('link', { name: 'FAQ' })).toHaveAttribute('href', '/id/faq');
    // external footer link opens in a new tab safely
    const ext = footer.getByRole('link', { name: 'Situs Rujukan' });
    await expect(ext).toHaveAttribute('target', '_blank');
    await expect(ext).toHaveAttribute('rel', /noopener/);
  });

  test('halaman non-beranda memakai header inner (header-two), beranda memakai header-one', async ({ page }) => {
    await page.goto('/id');
    await expect(page.locator('header.tp-header-transparent')).toHaveCount(1);
    await expect(page.locator('#header-sticky.tp-header-1')).toHaveCount(1);
    await page.goto('/id/tentang'); // 404 page for now, still wrapped in the inner layout
    await expect(page.locator('#header-sticky.tp-header-2')).toHaveCount(1);
    await expect(page.locator('#header-sticky.tp-header-1')).toHaveCount(0);
    await expect(page.locator('header nav.tp-main-menu-content').getByRole('link', { name: 'Jurnal', exact: true })).toHaveAttribute('href', '/id/jurnal');
    await expect(page.locator('footer')).toContainText('info@apri.test');
  });

  test('locale EN memakai label menu bahasa Inggris', async ({ page }) => {
    await page.goto('/en');
    const nav = page.locator('header nav.tp-main-menu-content');
    await expect(nav.getByRole('link', { name: 'Journals', exact: true })).toHaveAttribute('href', '/en/jurnal');
  });

  test('pemilih bahasa menjaga path dan query', async ({ page }) => {
    await page.goto('/id/jurnal?page=2');
    await page.getByRole('link', { name: 'EN', exact: true }).first().click();
    await expect(page).toHaveURL(/\/en\/jurnal\?page=2$/);
  });
});
