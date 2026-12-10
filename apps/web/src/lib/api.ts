export type ApiLocale = 'id' | 'en';

export class ApiError extends Error {
  constructor(
    public status: number,
    public code: string,
    message?: string,
  ) {
    super(message ?? `API error ${status} (${code})`);
    this.name = 'ApiError';
  }
}

export class NotFoundError extends ApiError {
  constructor(message?: string) {
    super(404, 'not_found', message);
    this.name = 'NotFoundError';
  }
}

export type ApiGetOptions = {
  locale?: ApiLocale;
  revalidate?: number;
  query?: Record<string, string | number | undefined>;
};

/** Server-side GET against the Go API (API_INTERNAL_URL). Returns the parsed JSON body. */
export async function apiGet<T>(path: string, opts: ApiGetOptions = {}): Promise<T> {
  const base = (process.env.API_INTERNAL_URL || 'http://127.0.0.1:8080').replace(/\/+$/, '');
  const params = new URLSearchParams();
  if (opts.locale) params.set('locale', opts.locale);
  for (const [k, v] of Object.entries(opts.query ?? {})) {
    if (v !== undefined && v !== '') params.set(k, String(v));
  }
  const qs = params.toString();
  const url = `${base}${path.startsWith('/') ? path : `/${path}`}${qs ? `?${qs}` : ''}`;

  const res = await fetch(url, {
    headers: { Accept: 'application/json' },
    next: { revalidate: opts.revalidate ?? 60 },
  });

  if (res.status === 404) throw new NotFoundError();
  if (res.status >= 400) {
    let code = 'error';
    let message: string | undefined;
    try {
      const body = (await res.json()) as { error?: string; message?: string };
      code = body.error ?? code;
      message = body.message;
    } catch {
      /* non-JSON error body */
    }
    throw new ApiError(res.status, code, message);
  }
  return (await res.json()) as T;
}
