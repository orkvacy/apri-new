// Mirrors the public JSON of apps/api (GET /api/public/*). Dates are RFC3339 (datetime) or YYYY-MM-DD (date).

export type Locale = 'id' | 'en';

export type Paged<T> = {
  data: T[];
  meta: { page: number; per_page: number; total: number };
};

export type Ref = { id: number; slug?: string };

export type Category = { id: number; slug: string; updated_at: string; name: string; description: string | null; parent: (Ref & { name: string }) | null; sort_order: number; is_active: boolean };
export type Tag = { id: number; slug: string; updated_at: string; name: string };
export type Author = { id: number; slug: string; updated_at: string; name: string; bio: string | null; avatar_image: string | null; is_active: boolean };

export type Journal = {
  id: number; slug: string; updated_at: string;
  title: string;
  institution_name: string | null;
  journal_type: string | null;
  accreditation_level: string | null;
  publication_period: string | null;
  journal_url: string | null;
  indexing_platforms: string[];
  cover_image: string | null;
  collaboration_letter_path: string | null;
  collaboration_certificate_path: string | null;
  description: string | null;
  contact_person: string | null;
  contact_phone: string | null;
  sort_order: number;
  is_active: boolean;
};

export type Research = {
  id: number; slug: string; updated_at: string;
  title: string;
  institution_name: string | null;
  research_category: string | null;
  status: string | null;
  year_label: string | null;
  location: string | null;
  research_url: string | null;
  keywords: string[];
  cover_image: string | null;
  proposal_document_path: string | null;
  report_document_path: string | null;
  description: string | null;
  lead_researcher: string | null;
  contact_person: string | null;
  contact_phone: string | null;
  sort_order: number;
  is_active: boolean;
};

export type Activity = {
  id: number; slug: string; updated_at: string;
  title: string;
  organizer_name: string | null;
  activity_type: string | null;
  status: string | null;
  schedule_label: string | null;
  event_date: string | null;
  location: string | null;
  activity_url: string | null;
  tags: string[];
  cover_image: string | null;
  document_path: string | null;
  gallery_link: string | null;
  description: string | null;
  contact_person: string | null;
  contact_phone: string | null;
  sort_order: number;
  is_active: boolean;
};

export type Collaboration = {
  id: number; slug: string; updated_at: string;
  title: string;
  partner_name: string | null;
  collaboration_type: string | null;
  status: string | null;
  period_label: string | null;
  location: string | null;
  collaboration_url: string | null;
  focus_areas: string[];
  cover_image: string | null;
  mou_document_path: string | null;
  loa_document_path: string | null;
  description: string | null;
  contact_person: string | null;
  contact_phone: string | null;
  sort_order: number;
  is_active: boolean;
};

export type Member = {
  id: number; slug: string; updated_at: string;
  name: string;
  role_title: string | null;
  institution_name: string | null;
  membership_type: string | null;
  expertise_area: string | null;
  region: string | null;
  profile_url: string | null;
  avatar_image: string | null;
  cv_document_path: string | null;
  bio: string | null;
  /** detail only: omitted from list responses */
  contact_email?: string | null;
  contact_phone?: string | null;
  sort_order: number;
  is_active: boolean;
};

/** FAQ has no slug (and no detail endpoint). */
export type Faq = {
  id: number; updated_at: string;
  question: string;
  answer: string;
  sort_order: number;
  is_active: boolean;
};

export type PostStatus = 'draft' | 'published' | 'archived';

/** Page list items omit body_html; the detail includes it. */
export type Page = {
  id: number; slug: string; updated_at: string;
  title: string;
  excerpt: string | null;
  body_html?: string | null;
  meta_title: string | null;
  meta_description: string | null;
  og_image: string | null;
  status: PostStatus;
  published_at: string | null;
};

/** Post list item (no content_html, no related). */
export type PostListItem = {
  id: number; slug: string; updated_at: string;
  title: string;
  author: { id: number; slug: string; name: string } | null;
  category: { id: number; slug: string; name: string } | null;
  tags: { id: number; slug: string; name: string }[];
  excerpt: string | null;
  featured_image: string | null;
  is_featured: boolean;
  meta_title: string | null;
  meta_description: string | null;
  canonical_url: string | null;
  reading_time: number;
  status: PostStatus;
  published_at: string | null;
};

/** Post detail: list item plus content_html and up to 3 related posts. */
export type Post = PostListItem & {
  content_html: string | null;
  related: PostListItem[];
};

export type Settings = {
  site_name: string;
  tagline: string | null;
  logo_path: string | null;
  logo_alt_path: string | null;
  favicon_path: string | null;
  default_og_image: string | null;
  primary_color: string;
  social_links: Record<string, string>;
  contact_email: string | null;
  contact_phone: string | null;
  address: string | null;
  maps_embed_url: string | null;
  hero_title: string | null;
  hero_subtitle: string | null;
  hero_image: string | null;
  about_summary: string | null;
  meta_title: string | null;
  meta_description: string | null;
};

export type MenuItem = {
  label: string;
  url: string;
  open_new_tab: boolean;
  children: MenuItem[];
};

export type Stats = {
  members: number;
  journals: number;
  collaborations: number;
  researches: number;
  activities: number;
};

export type Redirect = { from: string; to: string; code: number };

export type ContactInput = {
  name: string; email: string; phone?: string; subject: string; message: string;
  /** honeypot, must stay empty */
  website?: string;
};

/** Flat API error body: {"error": code, "message": text}; 422 adds `fields`. */
export type ApiErrorBody = { error: string; message: string; fields?: Record<string, string> };
