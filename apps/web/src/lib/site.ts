import { apiGet, type ApiLocale } from './api';
import type { MenuItem, Settings } from '@/types/api';

export const fallbackSettings: Settings = {
  site_name: 'APRI',
  tagline: null,
  logo_path: null,
  logo_alt_path: null,
  favicon_path: null,
  default_og_image: null,
  primary_color: '#2F8E4A',
  social_links: {},
  contact_email: null,
  contact_phone: null,
  address: null,
  maps_embed_url: null,
  hero_title: null,
  hero_subtitle: null,
  hero_image: null,
  about_summary: null,
  meta_title: null,
  meta_description: null,
};

async function safe<T>(p: Promise<{ data: T }>, fallback: T, what: string): Promise<T> {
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
