import { apiGet } from '@/lib/api';
import { SITE_URL, localeUrl } from '@/lib/seo';
import type { Paged, PostListItem, Settings } from '@/types/api';

export const revalidate = 600;

function esc(s: string): string {
  return s
    .replace(/[\u0000-\u0008\u000B\u000C\u000E-\u001F]/g, '')
    .replace(/&/g, '&amp;')
    .replace(/</g, '&lt;')
    .replace(/>/g, '&gt;')
    .replace(/"/g, '&quot;')
    .replace(/'/g, '&apos;');
}

export async function GET() {
  let posts: PostListItem[] = [];
  let settings: Pick<Settings, 'site_name' | 'tagline'> = { site_name: 'APRI', tagline: null };
  try {
    [posts, settings] = await Promise.all([
      apiGet<Paged<PostListItem>>('/api/public/posts', { locale: 'id', query: { per_page: 20 }, revalidate: 300 }).then((r) => r.data),
      apiGet<{ data: Settings }>('/api/public/settings', { locale: 'id', revalidate: 300 }).then((r) => r.data),
    ]);
  } catch (e) {
    console.warn('[feed] failed to load:', e instanceof Error ? e.message : e);
  }
  posts = posts.slice(0, 20);

  const items = posts
    .map((p) => {
      const link = localeUrl('id', `/berita/${encodeURIComponent(p.slug)}`);
      return [
        '<item>',
        `<title>${esc(p.title)}</title>`,
        `<link>${esc(link)}</link>`,
        `<guid isPermaLink="true">${esc(link)}</guid>`,
        p.published_at ? `<pubDate>${new Date(p.published_at).toUTCString()}</pubDate>` : '',
        p.category ? `<category>${esc(p.category.name)}</category>` : '',
        p.excerpt ? `<description>${esc(p.excerpt)}</description>` : '',
        '</item>',
      ]
        .filter(Boolean)
        .join('');
    })
    .join('');

  const last = posts[0]?.published_at ? new Date(posts[0].published_at).toUTCString() : new Date().toUTCString();
  const xml =
    '<?xml version="1.0" encoding="UTF-8"?>' +
    '<rss version="2.0" xmlns:atom="http://www.w3.org/2005/Atom"><channel>' +
    `<title>${esc(settings.site_name)}</title>` +
    `<link>${esc(localeUrl('id', '/berita'))}</link>` +
    `<description>${esc(settings.tagline || settings.site_name)}</description>` +
    '<language>id</language>' +
    `<lastBuildDate>${last}</lastBuildDate>` +
    `<atom:link href="${esc(`${SITE_URL}/feed.xml`)}" rel="self" type="application/rss+xml"/>` +
    items +
    '</channel></rss>';

  return new Response(xml, { headers: { 'Content-Type': 'application/rss+xml; charset=utf-8' } });
}
