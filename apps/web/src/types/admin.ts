export type Kind =
  | 'text' | 'textarea' | 'html' | 'int' | 'bool' | 'list' | 'file' | 'url' | 'email'
  | 'date' | 'datetime' | 'enum' | 'ref' | 'refs';

export type AdminField = {
  name: string;
  label: string;
  kind: Kind;
  translatable: boolean;
  required: boolean;
  filterable: boolean;
  searchable: boolean;
  options?: string[];
  ref?: string;
  default?: unknown;
  max_len?: number;
};

export type AdminResource = {
  name: string;
  label: string;
  fields: AdminField[];
  has_slug: boolean;
  slug_from?: string;
  visibility: string;
  admin_only: boolean;
};

export type AdminUser = { id: number; name: string; email: string; role: string };

export type AdminMeta = { page: number; per_page: number; total: number };
export type AdminList<T = Record<string, unknown>> = { data: T[]; meta: AdminMeta };
export type AdminItem = Record<string, unknown>;
