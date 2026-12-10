import { describe, it, expect } from 'vitest';
import { buildMetadata, SITE_URL, plainText, absoluteUrl } from './seo';

describe('buildMetadata', () => {
  it('sets canonical and hreflang alternates', () => {
    const m = buildMetadata({ locale: 'en', path: '/jurnal/abc', title: 'T' });
    expect(m.alternates?.canonical).toBe(`${SITE_URL}/en/jurnal/abc`);
    expect(m.alternates?.languages).toEqual({
      id: `${SITE_URL}/id/jurnal/abc`,
      en: `${SITE_URL}/en/jurnal/abc`,
      'x-default': `${SITE_URL}/id/jurnal/abc`,
    });
  });

  it('handles the home path', () => {
    const m = buildMetadata({ locale: 'id', path: '', title: 'T' });
    expect(m.alternates?.canonical).toBe(`${SITE_URL}/id`);
  });

  it('fills open graph and twitter', () => {
    const m = buildMetadata({ locale: 'id', path: '/faq', title: 'FAQ', description: 'D', image: '/media/a.png', siteName: 'APRI' });
    expect(m.title).toBe('FAQ');
    expect(m.description).toBe('D');
    expect(m.openGraph).toMatchObject({ title: 'FAQ', description: 'D', url: `${SITE_URL}/id/faq`, siteName: 'APRI', locale: 'id_ID' });
    expect((m.openGraph as { images: { url: string }[] }).images[0].url).toBe(`${SITE_URL}/media/a.png`);
    expect(m.twitter).toMatchObject({ card: 'summary_large_image', title: 'FAQ' });
  });

  it('uses en_US and omits images when none', () => {
    const m = buildMetadata({ locale: 'en', path: '/faq', title: 'FAQ' });
    expect((m.openGraph as { locale: string }).locale).toBe('en_US');
    expect((m.openGraph as { images?: unknown }).images).toBeUndefined();
    expect(m.openGraph).toMatchObject({ siteName: 'APRI' });
  });
});

describe('helpers', () => {
  it('plainText strips tags/entities and truncates', () => {
    expect(plainText('<p>Halo <b>dunia</b>&nbsp;&amp; semua</p>')).toBe('Halo dunia & semua');
    const long = plainText('<p>' + 'a '.repeat(200) + '</p>');
    expect(long!.length).toBeLessThanOrEqual(160);
    expect(plainText(null)).toBeUndefined();
  });
  it('absoluteUrl keeps absolute urls and rejects unsafe ones', () => {
    expect(absoluteUrl('https://x.test/a.png')).toBe('https://x.test/a.png');
    expect(absoluteUrl('javascript:alert(1)')).toBeUndefined();
    expect(absoluteUrl('2026/12/x.png')).toBe(`${SITE_URL}/media/2026/12/x.png`);
  });
});
