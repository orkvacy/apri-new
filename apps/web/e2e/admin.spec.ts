import path from 'node:path';
import { test, expect, type Page } from '@playwright/test';

const stamp = String(Date.now()).slice(-8);
const cover = path.resolve(__dirname, 'fixtures/cover.png');

async function login(page: Page) {
  await page.goto('/admin/login');
  await page.getByLabel('Email').fill('admin@apri.test');
  await page.getByLabel('Password').fill('password1234');
  await page.getByRole('button', { name: 'Masuk' }).click();
  await expect(page.getByRole('heading', { name: 'Ringkasan' })).toBeVisible();
}

test.describe('panel admin', () => {
  test('tanpa login diarahkan ke /admin/login', async ({ page }) => {
    await page.goto('/admin');
    await expect(page).toHaveURL(/\/admin\/login$/);
    await page.goto('/admin/journals');
    await expect(page).toHaveURL(/\/admin\/login$/);
  });

  test('login salah menampilkan pesan, login benar masuk dashboard, keluar kembali ke login', async ({ page }) => {
    await page.goto('/admin/login');
    await page.getByLabel('Email').fill('admin@apri.test');
    await page.getByLabel('Password').fill('salah-salah');
    await page.getByRole('button', { name: 'Masuk' }).click();
    await expect(page.getByText('Email atau password salah')).toBeVisible();
    await expect(page).toHaveURL(/\/admin\/login$/);

    await login(page);
    await expect(page).toHaveURL(/\/admin$/);
    await page.getByRole('link', { name: 'Keluar' }).click();
    await expect(page).toHaveURL(/\/admin\/login$/);
    await page.goto('/admin');
    await expect(page).toHaveURL(/\/admin\/login$/);
  });

  test('/api/revalidate hanya menerima POST dari admin dengan header', async ({ page, request }) => {
    expect((await request.post('/api/revalidate', { headers: { 'X-Requested-With': 'apri' } })).status()).toBe(401);
    expect((await request.get('/api/revalidate')).status()).toBe(405);
    await login(page);
    const noHeader = await page.request.post('/api/revalidate');
    expect(noHeader.status()).toBe(403);
    const ok = await page.request.post('/api/revalidate', { headers: { 'X-Requested-With': 'apri' } });
    expect(ok.status()).toBe(200);
  });

  test('simpan tanpa judul menampilkan galat di bawah field', async ({ page }) => {
    await login(page);
    await page.goto('/admin/journals/new');
    await page.getByRole('button', { name: 'Simpan' }).click();
    await expect(page.locator('[data-error="title"]')).toContainText('wajib diisi');
    await expect(page).toHaveURL(/\/admin\/journals\/new$/);
  });

  test('buat jurnal ID + EN dengan sampul, tampil di /id/jurnal dan /en/jurnal', async ({ page }) => {
    const idTitle = `Jurnal Uji ${stamp}`;
    const enTitle = `Test Journal ${stamp}`;
    await login(page);
    await page.goto('/admin/journals/new');
    await page.locator('input[name="title"]').fill(idTitle);
    await page.getByRole('tab', { name: 'English' }).first().click();
    await page.locator('input[name="title_en"]').fill(enTitle);
    await page.locator('[data-field="cover_image"] input[type="file"]').setInputFiles(cover);
    await expect(page.locator('[data-field="cover_image"] img')).toBeVisible();
    await page.getByRole('button', { name: 'Simpan' }).click();
    await expect(page).toHaveURL(/\/admin\/journals$/);
    await expect(page.getByRole('link', { name: idTitle })).toBeVisible();

    await expect(async () => {
      await page.goto(`/id/jurnal?q=${stamp}`);
      await expect(page.getByRole('link', { name: idTitle }).first()).toBeVisible({ timeout: 2000 });
    }).toPass();
    await expect(async () => {
      await page.goto(`/en/jurnal?q=${stamp}`);
      await expect(page.getByRole('link', { name: enTitle }).first()).toBeVisible({ timeout: 2000 });
    }).toPass();
  });

  test('buat post dengan kategori dan 2 tag, terbit, tampil di /id/berita', async ({ page }) => {
    const tagA = `Tag A ${stamp}`;
    const tagB = `Tag B ${stamp}`;
    const title = `Berita Uji ${stamp}`;
    await login(page);
    for (const name of [tagA, tagB]) {
      await page.goto('/admin/tags/new');
      await page.locator('input[name="name"]').fill(name);
      await page.getByRole('button', { name: 'Simpan' }).click();
      await expect(page).toHaveURL(/\/admin\/tags$/);
    }
    await page.goto('/admin/posts/new');
    await page.locator('input[name="title"]').fill(title);
    await page.locator('select[name="author_id"]').selectOption({ label: 'Redaksi APRI' });
    await page.locator('select[name="category_id"]').selectOption({ label: 'Umum' });
    await page.locator('[data-field="tags"]').getByLabel(tagA).check();
    await page.locator('[data-field="tags"]').getByLabel(tagB).check();
    const editor = page.locator('[data-field="content_html"] .ProseMirror').first();
    await editor.click();
    await page.keyboard.type(`Isi berita uji ${stamp}`);
    await page.locator('[data-field="content_html"]').getByRole('button', { name: 'Sisipkan gambar' }).first().click();
    await page.locator('[data-field="content_html"] input[type="file"]').first().setInputFiles(cover);
    await expect(editor.locator('img')).toBeVisible();
    await page.locator('select[name="status"]').selectOption('published');
    await page.locator('input[name="published_at"]').fill('2026-06-03T10:00');
    await page.getByRole('button', { name: 'Simpan' }).click();
    await expect(page).toHaveURL(/\/admin\/posts$/);
    await expect(page.getByRole('link', { name: title })).toBeVisible();

    await expect(async () => {
      await page.goto(`/id/berita?q=${stamp}`);
      await expect(page.locator('.tp-postbox-wrapper').getByRole('link', { name: title }).first()).toBeVisible({ timeout: 2000 });
    }).toPass();
    await page.goto(`/id/berita/berita-uji-${stamp}`);
    await expect(page.getByText(`Isi berita uji ${stamp}`)).toBeVisible();
  });

  test('ubah pengaturan hero_title mengubah beranda', async ({ page }) => {
    const hero = `Hero Uji ${stamp}`;
    await login(page);
    await page.goto('/admin/settings');
    await page.locator('input[name="hero_title"]').fill(hero);
    await page.getByRole('button', { name: 'Simpan' }).click();
    await expect(page.getByText('Pengaturan disimpan')).toBeVisible();
    await expect(async () => {
      await page.goto('/id');
      await expect(page.getByText(hero).first()).toBeVisible({ timeout: 2000 });
    }).toPass();
  });
});
