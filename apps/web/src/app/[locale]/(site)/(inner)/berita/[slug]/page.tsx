import { notFound } from "next/navigation";
import type { Metadata } from "next";
import { getTranslations, setRequestLocale } from "next-intl/server";
import DetailBreadcrumb from "@/components/site/detail-breadcrumb";
import BlogDetailsArea from "@/components/blog/details/blog-details-area";
import BlogDetailsRelatedBlogs from "@/components/blog/details/blog-details-related-blogs";
import { apiGet, NotFoundError, type ApiLocale } from "@/lib/api";
import { getNewsSidebar } from "@/lib/news";
import type { Post } from "@/types/api";
import { buildMetadata, plainText } from "@/lib/seo";
import { getSettings } from "@/lib/site";

type Props = { params: Promise<{ locale: string; slug: string }> };

async function loadPost(locale: string, slug: string): Promise<Post> {
  try {
    return (await apiGet<{ data: Post }>(`/api/public/posts/${encodeURIComponent(slug)}`, { locale: locale as ApiLocale })).data;
  } catch (e) {
    if (e instanceof NotFoundError) notFound();
    throw e;
  }
}

export async function generateMetadata({ params }: Props): Promise<Metadata> {
  const { locale, slug } = await params;
  const [post, settings] = await Promise.all([loadPost(locale, slug), getSettings(locale as ApiLocale)]);
  return buildMetadata({
    locale,
    path: `/berita/${slug}`,
    title: post.meta_title || post.title,
    description: post.meta_description || post.excerpt || plainText(post.content_html),
    image: post.featured_image || settings.default_og_image,
    siteName: settings.site_name,
  });
}

export default async function NewsDetailPage({ params }: Props) {
  const { locale, slug } = await params;
  setRequestLocale(locale);
  const t = await getTranslations("news");
  const [post, sidebar] = await Promise.all([loadPost(locale, slug), getNewsSidebar(locale as ApiLocale)]);
  return (
    <main>
      <DetailBreadcrumb parentLabel={t("title")} parentHref="/berita" title={post.title} />
      <BlogDetailsArea post={post} locale={locale} categories={sidebar.categories} tags={sidebar.tags} recent={sidebar.recent} />
      <BlogDetailsRelatedBlogs posts={post.related} locale={locale} />
    </main>
  );
}
