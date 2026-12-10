import type { AdminList } from '@/types/admin';

/** 422 from the API: field name (or `<name>_en`, `slug`) -> message. */
export class ValidationError extends Error {
  fields: Record<string, string>;
  constructor(message: string, fields: Record<string, string>) {
    super(message);
    this.name = 'ValidationError';
    this.fields = fields;
  }
}

export class AdminApiError extends Error {
  status: number;
  code: string;
  constructor(status: number, code: string, message: string) {
    super(message);
    this.name = 'AdminApiError';
    this.status = status;
    this.code = code;
  }
}

let unauthorizedHandler: () => void = () => {
  if (typeof window !== 'undefined') window.location.replace('/admin/login');
};

/** The admin shell registers `router.replace('/admin/login')` here. */
export function setUnauthorizedHandler(fn: (() => void) | null) {
  unauthorizedHandler = fn ?? (() => window.location.replace('/admin/login'));
}

export type AdminFetchInit = Omit<RequestInit, 'body'> & { json?: unknown; body?: BodyInit | null };

/**
 * Same-origin call to the Go API through the Next rewrite (`/api/...`).
 * Always sends the session cookie and the CSRF header. 401 -> login, 422 -> ValidationError.
 */
export async function adminFetch<T = unknown>(path: string, init: AdminFetchInit = {}): Promise<T> {
  const { json, headers, ...rest } = init;
  const h = new Headers(headers);
  h.set('X-Requested-With', 'apri');
  let body = rest.body;
  if (json !== undefined) {
    h.set('Content-Type', 'application/json');
    body = JSON.stringify(json);
  }
  const res = await fetch(path, { ...rest, body, headers: h, credentials: 'include', cache: 'no-store' });
  if (res.status === 204) return undefined as T;
  let payload: Record<string, unknown> | null = null;
  try {
    payload = (await res.json()) as Record<string, unknown>;
  } catch {
    payload = null;
  }
  if (res.ok) return payload as T;
  const code = typeof payload?.error === 'string' ? payload.error : 'error';
  const message = typeof payload?.message === 'string' ? payload.message : `Permintaan gagal (${res.status})`;
  if (res.status === 401 && !path.startsWith('/api/auth/login')) {
    unauthorizedHandler();
  }
  if (res.status === 422) {
    const fields = (payload?.fields ?? {}) as Record<string, string>;
    throw new ValidationError(message, fields);
  }
  throw new AdminApiError(res.status, code, message);
}

export const CONFLICT_MESSAGE = 'Data masih dipakai oleh data lain';

/** Ask Next to drop the cached public pages. Never throws. */
export async function revalidateSite(): Promise<void> {
  try {
    await fetch('/api/revalidate', {
      method: 'POST',
      credentials: 'include',
      headers: { 'X-Requested-With': 'apri' },
    });
  } catch {
    /* best effort */
  }
}

export function listPath(resource: string, params: { page?: number; perPage?: number; q?: string } = {}) {
  const sp = new URLSearchParams();
  sp.set('page', String(params.page ?? 1));
  sp.set('per_page', String(params.perPage ?? 20));
  if (params.q) sp.set('q', params.q);
  return `/api/admin/${resource}?${sp.toString()}`;
}

export function fetchList(resource: string, params: { page?: number; perPage?: number; q?: string } = {}) {
  return adminFetch<AdminList>(listPath(resource, params));
}

/** Display text of an item: first non-empty of name, title, label, question, from_path. */
export function itemLabel(item: Record<string, unknown>): string {
  for (const k of ['name', 'title', 'label', 'question', 'from_path']) {
    const v = item[k];
    if (typeof v === 'string' && v) return v;
  }
  return `#${String(item.id)}`;
}
