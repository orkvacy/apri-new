import { describe, it, expect } from 'vitest';
import { isIndexablePage } from './sitemap-data';

describe('isIndexablePage', () => {
  it('excludes pages with their own route', () => {
    expect(isIndexablePage('tentang')).toBe(false);
    expect(isIndexablePage(undefined)).toBe(false);
  });
  it('keeps other pages', () => {
    expect(isIndexablePage('kebijakan-privasi')).toBe(true);
  });
});
