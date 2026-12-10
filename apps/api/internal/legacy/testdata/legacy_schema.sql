-- Subset of the legacy Laravel (MariaDB) schema, columns as in D:\apri\database\migrations.
CREATE TABLE authors (
  id BIGINT UNSIGNED NOT NULL AUTO_INCREMENT PRIMARY KEY,
  user_id BIGINT UNSIGNED NOT NULL,
  display_name VARCHAR(120) NOT NULL,
  slug VARCHAR(255) NOT NULL,
  bio TEXT NULL,
  avatar_path VARCHAR(255) NULL,
  social_links JSON NULL,
  is_featured TINYINT(1) NOT NULL DEFAULT 0,
  created_at TIMESTAMP NULL,
  updated_at TIMESTAMP NULL,
  UNIQUE KEY authors_user_id_unique (user_id),
  UNIQUE KEY authors_slug_unique (slug)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

CREATE TABLE categories (
  id BIGINT UNSIGNED NOT NULL AUTO_INCREMENT PRIMARY KEY,
  parent_id BIGINT UNSIGNED NULL,
  name VARCHAR(120) NOT NULL,
  slug VARCHAR(255) NOT NULL,
  description VARCHAR(255) NULL,
  meta_title VARCHAR(180) NULL,
  meta_description VARCHAR(320) NULL,
  og_image VARCHAR(255) NULL,
  is_active TINYINT(1) NOT NULL DEFAULT 1,
  sort_order INT UNSIGNED NOT NULL DEFAULT 0,
  created_at TIMESTAMP NULL,
  updated_at TIMESTAMP NULL,
  UNIQUE KEY categories_slug_unique (slug)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

CREATE TABLE tags (
  id BIGINT UNSIGNED NOT NULL AUTO_INCREMENT PRIMARY KEY,
  name VARCHAR(80) NOT NULL,
  slug VARCHAR(255) NOT NULL,
  created_at TIMESTAMP NULL,
  updated_at TIMESTAMP NULL,
  UNIQUE KEY tags_slug_unique (slug)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

CREATE TABLE posts (
  id BIGINT UNSIGNED NOT NULL AUTO_INCREMENT PRIMARY KEY,
  author_id BIGINT UNSIGNED NOT NULL,
  category_id BIGINT UNSIGNED NULL,
  secondary_type VARCHAR(64) NULL,
  title VARCHAR(180) NOT NULL,
  slug VARCHAR(255) NOT NULL,
  excerpt TEXT NULL,
  content_json JSON NULL,
  content_html LONGTEXT NOT NULL,
  status VARCHAR(32) NOT NULL DEFAULT 'draft',
  is_featured TINYINT(1) NOT NULL DEFAULT 0,
  featured_image VARCHAR(255) NULL,
  meta_title VARCHAR(180) NULL,
  meta_description VARCHAR(320) NULL,
  canonical_url VARCHAR(255) NULL,
  focus_keyword VARCHAR(120) NULL,
  reading_time INT UNSIGNED NOT NULL DEFAULT 1,
  views_count BIGINT UNSIGNED NOT NULL DEFAULT 0,
  published_at TIMESTAMP NULL,
  scheduled_at TIMESTAMP NULL,
  created_at TIMESTAMP NULL,
  updated_at TIMESTAMP NULL,
  deleted_at TIMESTAMP NULL,
  UNIQUE KEY posts_slug_unique (slug)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

CREATE TABLE post_tag (
  id BIGINT UNSIGNED NOT NULL AUTO_INCREMENT PRIMARY KEY,
  post_id BIGINT UNSIGNED NOT NULL,
  tag_id BIGINT UNSIGNED NOT NULL,
  created_at TIMESTAMP NULL,
  updated_at TIMESTAMP NULL,
  UNIQUE KEY post_tag_post_id_tag_id_unique (post_id, tag_id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

CREATE TABLE pages (
  id BIGINT UNSIGNED NOT NULL AUTO_INCREMENT PRIMARY KEY,
  title VARCHAR(180) NOT NULL,
  slug VARCHAR(255) NOT NULL,
  status VARCHAR(32) NOT NULL DEFAULT 'draft',
  excerpt TEXT NULL,
  body_html LONGTEXT NULL,
  meta_title VARCHAR(180) NULL,
  meta_description VARCHAR(320) NULL,
  canonical_url VARCHAR(255) NULL,
  og_image VARCHAR(255) NULL,
  header_variant VARCHAR(40) NOT NULL DEFAULT 'default',
  canvas_variant VARCHAR(40) NOT NULL DEFAULT 'default',
  published_at TIMESTAMP NULL,
  created_at TIMESTAMP NULL,
  updated_at TIMESTAMP NULL,
  UNIQUE KEY pages_slug_unique (slug)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

CREATE TABLE journals (
  id BIGINT UNSIGNED NOT NULL AUTO_INCREMENT PRIMARY KEY,
  title VARCHAR(255) NOT NULL,
  slug VARCHAR(255) NOT NULL,
  institution_name VARCHAR(255) NOT NULL,
  journal_type VARCHAR(255) NULL,
  accreditation_level VARCHAR(255) NULL,
  publication_period VARCHAR(255) NULL,
  journal_url VARCHAR(255) NULL,
  indexing_platforms JSON NULL,
  cover_image VARCHAR(255) NULL,
  collaboration_letter_path VARCHAR(255) NULL,
  collaboration_certificate_path VARCHAR(255) NULL,
  description TEXT NULL,
  contact_person VARCHAR(255) NULL,
  contact_phone VARCHAR(255) NULL,
  sort_order INT NOT NULL DEFAULT 0,
  is_active TINYINT(1) NOT NULL DEFAULT 1,
  created_at TIMESTAMP NULL,
  updated_at TIMESTAMP NULL,
  UNIQUE KEY journals_slug_unique (slug)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

CREATE TABLE researches (
  id BIGINT UNSIGNED NOT NULL AUTO_INCREMENT PRIMARY KEY,
  title VARCHAR(255) NOT NULL,
  slug VARCHAR(255) NOT NULL,
  institution_name VARCHAR(255) NOT NULL,
  research_category VARCHAR(255) NULL,
  status VARCHAR(255) NULL,
  year_label VARCHAR(255) NULL,
  location VARCHAR(255) NULL,
  research_url VARCHAR(255) NULL,
  keywords JSON NULL,
  cover_image VARCHAR(255) NULL,
  proposal_document_path VARCHAR(255) NULL,
  report_document_path VARCHAR(255) NULL,
  description TEXT NULL,
  lead_researcher VARCHAR(255) NULL,
  contact_person VARCHAR(255) NULL,
  contact_phone VARCHAR(255) NULL,
  sort_order INT NOT NULL DEFAULT 0,
  is_active TINYINT(1) NOT NULL DEFAULT 1,
  created_at TIMESTAMP NULL,
  updated_at TIMESTAMP NULL,
  UNIQUE KEY researches_slug_unique (slug)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

CREATE TABLE activities (
  id BIGINT UNSIGNED NOT NULL AUTO_INCREMENT PRIMARY KEY,
  title VARCHAR(255) NOT NULL,
  slug VARCHAR(255) NOT NULL,
  organizer_name VARCHAR(255) NOT NULL,
  activity_type VARCHAR(255) NULL,
  status VARCHAR(255) NULL,
  schedule_label VARCHAR(255) NULL,
  location VARCHAR(255) NULL,
  activity_url VARCHAR(255) NULL,
  tags JSON NULL,
  cover_image VARCHAR(255) NULL,
  document_path VARCHAR(255) NULL,
  gallery_link VARCHAR(255) NULL,
  description TEXT NULL,
  contact_person VARCHAR(255) NULL,
  contact_phone VARCHAR(255) NULL,
  sort_order INT NOT NULL DEFAULT 0,
  is_active TINYINT(1) NOT NULL DEFAULT 1,
  created_at TIMESTAMP NULL,
  updated_at TIMESTAMP NULL,
  UNIQUE KEY activities_slug_unique (slug)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

CREATE TABLE collaborations (
  id BIGINT UNSIGNED NOT NULL AUTO_INCREMENT PRIMARY KEY,
  title VARCHAR(255) NOT NULL,
  slug VARCHAR(255) NOT NULL,
  partner_name VARCHAR(255) NOT NULL,
  collaboration_type VARCHAR(255) NULL,
  status VARCHAR(255) NULL,
  period_label VARCHAR(255) NULL,
  location VARCHAR(255) NULL,
  collaboration_url VARCHAR(255) NULL,
  focus_areas JSON NULL,
  cover_image VARCHAR(255) NULL,
  mou_document_path VARCHAR(255) NULL,
  loa_document_path VARCHAR(255) NULL,
  description TEXT NULL,
  contact_person VARCHAR(255) NULL,
  contact_phone VARCHAR(255) NULL,
  sort_order INT NOT NULL DEFAULT 0,
  is_active TINYINT(1) NOT NULL DEFAULT 1,
  created_at TIMESTAMP NULL,
  updated_at TIMESTAMP NULL,
  UNIQUE KEY collaborations_slug_unique (slug)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

CREATE TABLE members (
  id BIGINT UNSIGNED NOT NULL AUTO_INCREMENT PRIMARY KEY,
  name VARCHAR(255) NOT NULL,
  slug VARCHAR(255) NOT NULL,
  role_title VARCHAR(255) NULL,
  institution_name VARCHAR(255) NULL,
  membership_type VARCHAR(255) NULL,
  expertise_area VARCHAR(255) NULL,
  region VARCHAR(255) NULL,
  profile_url VARCHAR(255) NULL,
  avatar_image VARCHAR(255) NULL,
  cv_document_path VARCHAR(255) NULL,
  bio TEXT NULL,
  contact_email VARCHAR(255) NULL,
  contact_phone VARCHAR(255) NULL,
  sort_order INT NOT NULL DEFAULT 0,
  is_active TINYINT(1) NOT NULL DEFAULT 1,
  created_at TIMESTAMP NULL,
  updated_at TIMESTAMP NULL,
  UNIQUE KEY members_slug_unique (slug)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

CREATE TABLE site_settings (
  id BIGINT UNSIGNED NOT NULL AUTO_INCREMENT PRIMARY KEY,
  site_name VARCHAR(120) NOT NULL DEFAULT 'Apri Magazine',
  site_tagline VARCHAR(180) NULL,
  default_meta_description VARCHAR(255) NULL,
  home_meta_title VARCHAR(180) NULL,
  home_meta_description VARCHAR(320) NULL,
  logo_path VARCHAR(255) NULL,
  logo_alt_path VARCHAR(255) NULL,
  favicon_path VARCHAR(255) NULL,
  default_og_image_path VARCHAR(255) NULL,
  home_og_image_path VARCHAR(255) NULL,
  primary_color VARCHAR(20) NOT NULL DEFAULT '#2F8E4A',
  secondary_color VARCHAR(20) NOT NULL DEFAULT '#43B14D',
  accent_color VARCHAR(20) NOT NULL DEFAULT '#F2FAF3',
  density_mode VARCHAR(32) NOT NULL DEFAULT 'comfortable',
  card_style_preset VARCHAR(32) NOT NULL DEFAULT 'soft',
  content_width_preset VARCHAR(32) NOT NULL DEFAULT 'balanced',
  heading_font VARCHAR(120) NOT NULL DEFAULT 'Poppins',
  body_font VARCHAR(120) NOT NULL DEFAULT 'Poppins',
  navbar_cta_label VARCHAR(80) NULL,
  navbar_cta_url VARCHAR(255) NULL,
  navbar_cta_new_tab TINYINT(1) NOT NULL DEFAULT 0,
  navbar_sticky TINYINT(1) NOT NULL DEFAULT 1,
  navbar_style_preset VARCHAR(32) NOT NULL DEFAULT 'clean',
  show_social_links TINYINT(1) NOT NULL DEFAULT 1,
  social_links JSON NULL,
  created_at TIMESTAMP NULL,
  updated_at TIMESTAMP NULL
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

CREATE TABLE menus (
  id BIGINT UNSIGNED NOT NULL AUTO_INCREMENT PRIMARY KEY,
  name VARCHAR(120) NOT NULL,
  location VARCHAR(60) NOT NULL,
  description VARCHAR(255) NULL,
  is_active TINYINT(1) NOT NULL DEFAULT 1,
  created_at TIMESTAMP NULL,
  updated_at TIMESTAMP NULL,
  UNIQUE KEY menus_location_unique (location)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

CREATE TABLE menu_items (
  id BIGINT UNSIGNED NOT NULL AUTO_INCREMENT PRIMARY KEY,
  menu_id BIGINT UNSIGNED NOT NULL,
  parent_id BIGINT UNSIGNED NULL,
  label VARCHAR(120) NOT NULL,
  type VARCHAR(32) NOT NULL DEFAULT 'custom_url',
  url VARCHAR(255) NULL,
  route_name VARCHAR(120) NULL,
  linked_category_id BIGINT UNSIGNED NULL,
  linked_post_id BIGINT UNSIGNED NULL,
  open_in_new_tab TINYINT(1) NOT NULL DEFAULT 0,
  is_active TINYINT(1) NOT NULL DEFAULT 1,
  sort_order INT UNSIGNED NOT NULL DEFAULT 0,
  created_at TIMESTAMP NULL,
  updated_at TIMESTAMP NULL
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

CREATE TABLE redirects (
  id BIGINT UNSIGNED NOT NULL AUTO_INCREMENT PRIMARY KEY,
  from_path VARCHAR(255) NOT NULL,
  to_url VARCHAR(2048) NOT NULL,
  status_code SMALLINT UNSIGNED NOT NULL DEFAULT 301,
  preserve_query TINYINT(1) NOT NULL DEFAULT 1,
  notes TEXT NULL,
  is_active TINYINT(1) NOT NULL DEFAULT 1,
  hits_count BIGINT UNSIGNED NOT NULL DEFAULT 0,
  last_hit_at TIMESTAMP NULL,
  created_at TIMESTAMP NULL,
  updated_at TIMESTAMP NULL,
  UNIQUE KEY redirects_from_path_unique (from_path)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;
