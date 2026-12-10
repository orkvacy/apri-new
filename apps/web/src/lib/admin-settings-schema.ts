import type { AdminField } from '@/types/admin';

const f = (name: string, label: string, kind: AdminField['kind'], o: Partial<AdminField> = {}): AdminField => ({
  name, label, kind, translatable: false, required: false, filterable: false, searchable: false, ...o,
});

/** Columns of site_settings as an admin field list (rendered by the same FieldInput components). */
export const settingsFields: AdminField[] = [
  f('site_name', 'Nama Situs', 'text', { required: true }),
  f('tagline', 'Tagline', 'text', { translatable: true }),
  f('logo_path', 'Logo', 'file'),
  f('logo_alt_path', 'Logo Alternatif (header lengket/footer)', 'file'),
  f('favicon_path', 'Favicon', 'file'),
  f('default_og_image', 'Gambar OG Bawaan', 'file'),
  f('primary_color', 'Warna Utama', 'text'),
  f('contact_email', 'Email Kontak', 'email'),
  f('contact_phone', 'Telepon Kontak', 'text'),
  f('address', 'Alamat', 'textarea', { translatable: true }),
  f('maps_embed_url', 'URL Embed Peta', 'url'),
  f('hero_title', 'Judul Hero', 'text', { translatable: true }),
  f('hero_subtitle', 'Subjudul Hero', 'textarea', { translatable: true }),
  f('hero_image', 'Gambar Hero', 'file'),
  f('about_summary', 'Ringkasan Tentang', 'textarea', { translatable: true }),
  f('meta_title', 'Meta Title', 'text', { translatable: true }),
  f('meta_description', 'Meta Description', 'textarea', { translatable: true }),
];

export const SOCIAL_KEYS = ['instagram', 'facebook', 'x', 'youtube', 'linkedin', 'tiktok'] as const;
