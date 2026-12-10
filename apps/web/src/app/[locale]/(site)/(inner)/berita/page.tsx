import type { Metadata } from "next";
import { getTranslations, setRequestLocale } from "next-intl/server";
import BreadcrumbOne from "@/components/breadcrumb/breadcrumb-one";
import BlogStandardArea from "@/components/blog/blog-standard-area";
import { apiGet, type ApiLocale } from "@/lib/api";
import { first, hrefWith, pageOf, PER_PAGE, type SearchParams } from "@/lib/directory";
import { getNewsSidebar } from "@/lib/news";
import type { Paged, PostListItem } from "@/types/api";
import { buildMetadata } from "@/lib/seo";
import { getSettings } from "@/lib/site";

type Props = { params: Promise<{ locale: string }>; searchParams: Promise<SearchParams> };

export async function generateMetadata({ params }: Pick<Props, "params">): Promise<Metadata> {
  const { locale } = await params;
  const t = await getTranslations({ locale, namespace: "news" });
  const settings = await getSettings(locale as ApiLocale);
  return buildMetadata({ locale, path: "/berita", title: t("title"), image: settings.default_og_image, siteName: settings.site_name });
}

export default async function NewsPage({ params, searchParams }: Props) {
  const { locale } = await params;
  setRequestLocale(locale);
  const sp = await searchParams;
  const t = await getTranslations("news");
  const page = pageOf(sp);
  // URL params (Indonesian) -> API filters
  const active = { q: first(sp.q), kategori: first(sp.kategori), tag: first(sp.tag), penulis: first(sp.penulis) };
  const [posts, sidebar] = await Promise.all([
    apiGet<Paged<PostListItem>>("/api/public/posts", {
      locale: locale as ApiLocale,
      query: { q: active.q, category: active.kategori, tag: active.tag, author: active.penulis, page, per_page: PER_PAGE },
    }),
    getNewsSidebar(locale as ApiLocale),
  ]);
  return (
    <main>
      <BreadcrumbOne subtitle={t("title")} title={t("title")} />
      <BlogStandardArea
        locale={locale}
        posts={posts.data}
        page={page}
        perPage={PER_PAGE}
        total={posts.meta.total}
        hrefFor={(p) => hrefWith("/berita", { ...active, page: p })}
        categories={sidebar.categories}
        tags={sidebar.tags}
        recent={sidebar.recent}
        q={active.q}
      />
    </main>
  );
}
