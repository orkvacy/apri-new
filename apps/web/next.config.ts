import path from 'node:path';
import { fileURLToPath } from 'node:url';
import type { NextConfig } from 'next';
import createNextIntlPlugin from 'next-intl/plugin';
import { legacyRedirects } from './src/lib/legacy-redirects';

const withNextIntl = createNextIntlPlugin('./src/i18n/request.ts');

const apiInternal = (process.env.API_INTERNAL_URL || 'http://127.0.0.1:8080').replace(/\/+$/, '');
const publicBase = process.env.PUBLIC_BASE_URL || process.env.NEXT_PUBLIC_SITE_URL || 'http://localhost:3000';

const remotePatterns: { protocol: 'http' | 'https'; hostname: string; port?: string; pathname: string }[] = [];
try {
  const u = new URL(publicBase);
  remotePatterns.push({
    protocol: u.protocol.replace(':', '') as 'http' | 'https',
    hostname: u.hostname,
    ...(u.port ? { port: u.port } : {}),
    pathname: '/media/**',
  });
} catch {
  /* invalid PUBLIC_BASE_URL: skip */
}

const nextConfig: NextConfig = {
  // A stray lockfile higher up can make Next infer the wrong workspace root.
  turbopack: { root: path.dirname(fileURLToPath(import.meta.url)) },
  images: { remotePatterns },
  async redirects() {
    return legacyRedirects;
  },
  async rewrites() {
    return [
      { source: '/api/:path*', destination: `${apiInternal}/api/:path*` },
      { source: '/media/:path*', destination: `${apiInternal}/media/:path*` },
    ];
  },
};

export default withNextIntl(nextConfig);
