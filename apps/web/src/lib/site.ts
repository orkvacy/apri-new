import { apiGet, type ApiLocale } from './api';
import type { MenuItem, Settings } from '@/types/api';
import { fallbackSettings } from './settings-fallback';

/** Resolves to the API data, or `fallback` (with a warning) if the API is unreachable, so static pages still build. */
export async function safe<T>(p: Promise<{ data: T }>, fallback: T, what: string): Promise<T> {
  try {
    return (await p).data;
  } catch (e) {
    console.warn(`[site] failed to load ${what}:`, e instanceof Error ? e.message : e);
    return fallback;
  }
}

/** Settings plus header/footer menus for the public layout. Falls back to empty data if the API is down. */
export async function getSiteChrome(locale: ApiLocale): Promise<{
  settings: Settings;
  headerMenu: MenuItem[];
  footerMenu: MenuItem[];
}> {
  const [settings, headerMenu, footerMenu] = await Promise.all([
    safe(apiGet<{ data: Settings }>('/api/public/settings', { locale }), fallbackSettings, 'settings'),
    safe(apiGet<{ data: MenuItem[] }>('/api/public/menus/header', { locale }), [], 'header menu'),
    safe(apiGet<{ data: MenuItem[] }>('/api/public/menus/footer', { locale }), [], 'footer menu'),
  ]);
  return { settings, headerMenu, footerMenu };
}

/** Settings only (for SEO metadata); falls back to defaults if the API is down. */
export async function getSettings(locale: ApiLocale): Promise<Settings> {
  return safe(apiGet<{ data: Settings }>('/api/public/settings', { locale }), fallbackSettings, 'settings');
}
