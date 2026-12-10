import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { apiGet, ApiError, NotFoundError } from './api';

const fetchMock = vi.fn();

beforeEach(() => {
  vi.stubGlobal('fetch', fetchMock);
  delete process.env.API_INTERNAL_URL;
});
afterEach(() => {
  fetchMock.mockReset();
  vi.unstubAllGlobals();
});

const json = (body: unknown, status = 200) =>
  new Response(JSON.stringify(body), { status, headers: { 'content-type': 'application/json' } });

describe('apiGet', () => {
  it('builds the URL from path, locale and query and returns parsed JSON', async () => {
    fetchMock.mockResolvedValue(json({ data: [], meta: { page: 2, per_page: 12, total: 0 } }));
    const res = await apiGet('/api/public/journals', {
      locale: 'en',
      query: { page: 2, q: undefined },
    });
    expect(res).toEqual({ data: [], meta: { page: 2, per_page: 12, total: 0 } });
    const [url, init] = fetchMock.mock.calls[0];
    expect(url).toBe('http://127.0.0.1:8080/api/public/journals?locale=en&page=2');
    expect(init.next).toEqual({ revalidate: 60 });
  });

  it('honours API_INTERNAL_URL and revalidate', async () => {
    process.env.API_INTERNAL_URL = 'http://api:9000/';
    fetchMock.mockResolvedValue(json({ data: {} }));
    await apiGet('/api/public/stats', { revalidate: 0 });
    const [url, init] = fetchMock.mock.calls[0];
    expect(url).toBe('http://api:9000/api/public/stats');
    expect(init.next).toEqual({ revalidate: 0 });
  });

  it('throws NotFoundError on 404', async () => {
    fetchMock.mockResolvedValue(json({ error: 'not_found', message: 'x' }, 404));
    await expect(apiGet('/api/public/posts/nope')).rejects.toBeInstanceOf(NotFoundError);
  });

  it('throws ApiError with status and code on other errors', async () => {
    fetchMock.mockResolvedValue(json({ error: 'internal', message: 'boom' }, 500));
    const err = (await apiGet('/api/public/posts').catch((e) => e)) as ApiError;
    expect(err).toBeInstanceOf(ApiError);
    expect(err.status).toBe(500);
    expect(err.code).toBe('internal');
  });
});
