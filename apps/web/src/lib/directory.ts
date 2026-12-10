import { apiGet, type ApiLocale } from './api';
import type { Paged } from '@/types/api';

export type Rec = Record<string, unknown> & { id: number; slug: string };

export type DirectoryKey = 'journals' | 'researches' | 'activities' | 'collaborations' | 'members';

/** URL query param (Indonesian) -> API filter field. */
export type FilterDef = { param: string; field: string };

export type DirectoryConfig = {
  key: DirectoryKey;
  /** route segment, e.g. "jurnal" */
  base: string;
  /** next-intl namespace with the page title */
  ns: DirectoryKey;
  titleField: 'title' | 'name';
  imageField: 'cover_image' | 'avatar_image';
  descField: 'description' | 'bio';
  /** field whose value is shown as the card tag */
  tagField: string;
  /** fields shown on the card, in order */
  cardFields: string[];
  filters: FilterDef[];
  /** detail sidebar rows (scalar fields) */
  rows: string[];
  /** string[] fields shown as chips */
  lists: string[];
  /** admin-provided external URLs, rendered as buttons */
  links: string[];
  /** uploaded documents, rendered as buttons */
  docs: string[];
  /** contact fields (email/phone) */
  contacts: string[];
};

export const directories: Record<DirectoryKey, DirectoryConfig> = {
  journals: {
    key: 'journals', base: 'jurnal', ns: 'journals', titleField: 'title', imageField: 'cover_image', descField: 'description',
    tagField: 'journal_type', cardFields: ['institution_name', 'accreditation_level'],
    filters: [{ param: 'tipe', field: 'journal_type' }, { param: 'akreditasi', field: 'accreditation_level' }],
    rows: ['institution_name', 'journal_type', 'accreditation_level', 'publication_period', 'contact_person'],
    lists: ['indexing_platforms'], links: ['journal_url'],
    docs: ['collaboration_letter_path', 'collaboration_certificate_path'], contacts: ['contact_phone'],
  },
  researches: {
    key: 'researches', base: 'penelitian', ns: 'researches', titleField: 'title', imageField: 'cover_image', descField: 'description',
    tagField: 'research_category', cardFields: ['institution_name', 'status', 'year_label'],
    filters: [{ param: 'kategori', field: 'research_category' }, { param: 'status', field: 'status' }],
    rows: ['institution_name', 'research_category', 'status', 'year_label', 'location', 'lead_researcher', 'contact_person'],
    lists: ['keywords'], links: ['research_url'], docs: ['proposal_document_path', 'report_document_path'], contacts: ['contact_phone'],
  },
  activities: {
    key: 'activities', base: 'aktivitas', ns: 'activities', titleField: 'title', imageField: 'cover_image', descField: 'description',
    tagField: 'activity_type', cardFields: ['schedule_label', 'location'],
    filters: [{ param: 'tipe', field: 'activity_type' }, { param: 'status', field: 'status' }],
    rows: ['organizer_name', 'activity_type', 'status', 'schedule_label', 'event_date', 'location', 'contact_person'],
    lists: ['tags'], links: ['activity_url', 'gallery_link'], docs: ['document_path'], contacts: ['contact_phone'],
  },
  collaborations: {
    key: 'collaborations', base: 'kerjasama', ns: 'collaborations', titleField: 'title', imageField: 'cover_image', descField: 'description',
    tagField: 'collaboration_type', cardFields: ['partner_name', 'period_label'],
    filters: [{ param: 'tipe', field: 'collaboration_type' }, { param: 'status', field: 'status' }],
    rows: ['partner_name', 'collaboration_type', 'status', 'period_label', 'location', 'contact_person'],
    lists: ['focus_areas'], links: ['collaboration_url'], docs: ['mou_document_path', 'loa_document_path'], contacts: ['contact_phone'],
  },
  members: {
    key: 'members', base: 'anggota', ns: 'members', titleField: 'name', imageField: 'avatar_image', descField: 'bio',
    tagField: 'membership_type', cardFields: ['role_title', 'institution_name'],
    filters: [{ param: 'tipe', field: 'membership_type' }, { param: 'wilayah', field: 'region' }],
    rows: ['role_title', 'institution_name', 'membership_type', 'expertise_area', 'region'],
    lists: [], links: ['profile_url'], docs: ['cv_document_path'], contacts: ['contact_email', 'contact_phone'],
  },
};

export type SearchParams = Record<string, string | string[] | undefined>;

export function first(v: string | string[] | undefined): string | undefined {
  const s = Array.isArray(v) ? v[0] : v;
  return s && s.trim() ? s.trim() : undefined;
}

export function pageOf(sp: SearchParams): number {
  const n = parseInt(first(sp.page) ?? '1', 10);
  return Number.isFinite(n) && n >= 1 ? Math.min(n, 10000) : 1;
}

/** Builds "/base?x=1" from defined params only. */
export function hrefWith(base: string, params: Record<string, string | number | undefined>): string {
  const u = new URLSearchParams();
  for (const [k, v] of Object.entries(params)) if (v !== undefined && v !== '' && !(k === 'page' && v === 1)) u.set(k, String(v));
  const qs = u.toString();
  return qs ? `${base}?${qs}` : base;
}

export type FilterState = { param: string; field: string; value: string | undefined; options: string[] };

export type DirectoryList = {
  items: Rec[];
  meta: Paged<Rec>['meta'];
  q: string | undefined;
  filters: FilterState[];
  /** active filter/search params, without page */
  active: Record<string, string | undefined>;
};

export const PER_PAGE = 12;

/** Loads one page of a directory resource plus the distinct values for each filter (from up to 50 rows). */
export async function loadDirectory(cfg: DirectoryConfig, locale: ApiLocale, sp: SearchParams): Promise<DirectoryList> {
  const q = first(sp.q);
  const query: Record<string, string | number | undefined> = { q, page: pageOf(sp), per_page: PER_PAGE };
  const active: Record<string, string | undefined> = { q };
  for (const f of cfg.filters) {
    const v = first(sp[f.param]);
    query[f.field] = v;
    active[f.param] = v;
  }
  const [res, all] = await Promise.all([
    apiGet<Paged<Rec>>(`/api/public/${cfg.key}`, { locale, query }),
    cfg.filters.length ? apiGet<Paged<Rec>>(`/api/public/${cfg.key}`, { locale, query: { per_page: 50 } }) : Promise.resolve(null),
  ]);
  const filters = cfg.filters.map((f) => {
    const set = new Set<string>();
    for (const r of all?.data ?? []) {
      const v = r[f.field];
      if (typeof v === 'string' && v) set.add(v);
    }
    const value = active[f.param];
    if (value) set.add(value);
    return { ...f, value, options: [...set].sort((a, b) => a.localeCompare(b)) };
  });
  return { items: res.data, meta: res.meta, q, filters, active };
}
