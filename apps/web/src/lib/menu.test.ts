import { describe, expect, it } from 'vitest';
import { classifyUrl, safeExternalUrl } from './menu';

describe('classifyUrl', () => {
  it('treats site-relative paths as internal', () => {
    expect(classifyUrl('/')).toBe('internal');
    expect(classifyUrl('/jurnal')).toBe('internal');
    expect(classifyUrl('/jurnal?page=2#x')).toBe('internal');
  });
  it('treats http and https as external', () => {
    expect(classifyUrl('https://example.com/a')).toBe('external');
    expect(classifyUrl('http://example.com')).toBe('external');
  });
  it('rejects every other scheme and tricks', () => {
    for (const u of ['javascript:alert(1)', 'JaVaScRiPt:alert(1)', 'data:text/html,x', 'mailto:a@b.c',
      '//evil.com', '/\\evil.com', 'jurnal', '', 'ftp://x.y', ' javascript:1', 'https://']) {
      expect(classifyUrl(u)).toBe('none');
    }
  });
});

describe('safeExternalUrl', () => {
  it('passes only http(s)', () => {
    expect(safeExternalUrl('https://ig.test/apri')).toBe('https://ig.test/apri');
    expect(safeExternalUrl('javascript:alert(1)')).toBeNull();
    expect(safeExternalUrl(null)).toBeNull();
  });
});
