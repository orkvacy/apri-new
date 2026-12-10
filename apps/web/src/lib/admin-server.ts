import { cache } from 'react';
import { cookies } from 'next/headers';
import { redirect } from 'next/navigation';
import type { AdminResource, AdminUser } from '@/types/admin';

const base = () => (process.env.API_INTERNAL_URL || 'http://127.0.0.1:8080').replace(/\/+$/, '');

/** Server-side call to the Go API forwarding the visitor's cookies. */
export async function serverApi(path: string): Promise<Response> {
  const cookie = (await cookies()).toString();
  return fetch(`${base()}${path}`, { headers: { cookie }, cache: 'no-store' });
}

/** The signed-in admin, or a redirect to /admin/login. */
export const requireAdmin = cache(async (): Promise<AdminUser> => {
  let user: AdminUser | null = null;
  try {
    const res = await serverApi('/api/auth/me');
    if (res.ok) user = ((await res.json()) as { data?: { user?: AdminUser | null } }).data?.user ?? null;
  } catch {
    user = null;
  }
  if (!user || (user.role !== 'admin' && user.role !== 'super_admin')) redirect('/admin/login');
  return user;
});

export const getSchema = cache(async (): Promise<AdminResource[]> => {
  const res = await serverApi('/api/admin/schema');
  if (res.status === 401 || res.status === 403) redirect('/admin/login');
  if (!res.ok) throw new Error(`schema ${res.status}`);
  return ((await res.json()) as { data: AdminResource[] }).data;
});

export async function getResource(name: string): Promise<AdminResource | null> {
  return (await getSchema()).find((r) => r.name === name) ?? null;
}
