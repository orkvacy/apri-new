import { NextResponse, type NextRequest } from 'next/server';
import createMiddleware from 'next-intl/middleware';
import { routing } from './i18n/routing';
import { loadRedirects, normalizePath, safeTarget } from './lib/db-redirects';

const intl = createMiddleware(routing);

export async function proxy(request: NextRequest) {
  // Admin-managed redirects (exact path match) run before locale routing.
  const rule = (await loadRedirects()).get(normalizePath(request.nextUrl.pathname));
  const target = rule ? safeTarget(rule, request.nextUrl.origin) : null;
  if (rule && target) {
    const code = [301, 302, 307, 308].includes(rule.code) ? rule.code : 301;
    return NextResponse.redirect(target, code);
  }
  return intl(request);
}

export const config = {
  // Exclude /api/*, /media/*, /admin(/*), /_next, /assets and any path containing a dot (files).
  // Segment-anchored so /administrasi or /media-partner still get locale routing.
  matcher: ['/((?!api/|media/|admin(?:/|$)|_next|assets|.*\\..*).*)'],
};
