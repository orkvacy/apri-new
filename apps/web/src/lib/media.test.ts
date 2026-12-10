import { describe, it, expect } from 'vitest';
import { mediaUrl } from './media';

describe('mediaUrl', () => {
  it('accepts relative and http(s) paths', () => {
    expect(mediaUrl('/media/2026/12/a.png')).toBe('/media/2026/12/a.png');
    expect(mediaUrl('2026/12/a.png')).toBe('/media/2026/12/a.png');
    expect(mediaUrl('https://x.test/a.png')).toBe('https://x.test/a.png');
  });
  it('rejects dangerous values', () => {
    for (const v of ['javascript:alert(1)', 'data:text/html,x', '//evil.test/a', '/media/../x', '', null, undefined, 'a b']) {
      expect(mediaUrl(v as string)).toBeNull();
    }
  });
});
