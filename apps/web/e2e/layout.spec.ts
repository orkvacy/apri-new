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
