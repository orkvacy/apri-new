import createMiddleware from 'next-intl/middleware';
import { routing } from './i18n/routing';

export const proxy = createMiddleware(routing);

export const config = {
  // Exclude /api, /media, /admin, /_next, /assets and any path containing a dot (files).
  matcher: ['/((?!api|media|admin|_next|assets|.*\\..*).*)'],
};
