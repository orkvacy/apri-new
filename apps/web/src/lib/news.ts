import { apiGet, type ApiLocale } from './api';
import type { Category, Paged, PostListItem, Tag } from '@/types/api';

/** Data for the news sidebar: categories, tags and the 3 most recent posts. */
export async function getNewsSidebar(locale: ApiLocale): Promise<{ categories: Category[]; tags: Tag[]; recent: PostListItem[] }> {
  const [categories, tags, recent] = await Promise.all([
    apiGet<Paged<Category>>('/api/public/categories', { locale, query: { per_page: 50 } }),
    apiGet<Paged<Tag>>('/api/public/tags', { locale, query: { per_page: 50 } }),
    apiGet<Paged<PostListItem>>('/api/public/posts', { locale, query: { per_page: 3 } }),
  ]);
  return { categories: categories.data, tags: tags.data, recent: recent.data };
}
