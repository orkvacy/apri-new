import { describe, it, expect, vi } from 'vitest';

vi.mock('next-intl/middleware', () => ({ default: () => () => null }));

import { config } from './proxy';

// Next compiles the matcher to an anchored regex; emulate that.
const re = new RegExp('^' + config.matcher[0] + '$');
const matches = (p: string) => re.test(p);

describe('proxy matcher', () => {
  it.each(['/', '/id', '/id/berita', '/administrasi', '/media-partner', '/apiary', '/admins'])('routes %s', (p) => {
    expect(matches(p)).toBe(true);
  });
  it.each(['/api/public/x', '/media/a.jpg', '/admin', '/admin/login', '/_next/static/x.js', '/assets/a.css', '/robots.txt', '/feed.xml'])(
    'excludes %s',
    (p) => {
      expect(matches(p)).toBe(false);
    },
  );
});
