import { NextResponse, type NextRequest } from 'next/server';
import { revalidatePath } from 'next/cache';

const apiBase = () => (process.env.API_INTERNAL_URL || 'http://127.0.0.1:8080').replace(/\/+$/, '');

// Served by Next itself (a filesystem route wins over the /api/:path* rewrite to the Go API).
export async function POST(request: NextRequest) {
  if (request.headers.get('x-requested-with') !== 'apri') {
    return NextResponse.json({ error: 'csrf', message: 'Permintaan ditolak' }, { status: 403 });
  }
  const cookie = request.headers.get('cookie');
  if (!cookie) return NextResponse.json({ error: 'unauthorized', message: 'Belum masuk' }, { status: 401 });

  let role: string | null = null;
  try {
    const res = await fetch(`${apiBase()}/api/auth/me`, { headers: { cookie }, cache: 'no-store' });
    if (res.ok) role = ((await res.json()) as { data?: { user?: { role?: string } | null } }).data?.user?.role ?? null;
  } catch {
    role = null;
  }
  if (role !== 'admin' && role !== 'super_admin') {
    return NextResponse.json({ error: 'unauthorized', message: 'Belum masuk' }, { status: 401 });
  }

  revalidatePath('/[locale]', 'layout');
  revalidatePath('/sitemap.xml');
  revalidatePath('/feed.xml');
  return NextResponse.json({ data: { ok: true } });
}
