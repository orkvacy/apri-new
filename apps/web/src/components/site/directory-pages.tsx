import { notFound } from "next/navigation";
import type { Metadata } from "next";
import { getTranslations, setRequestLocale } from "next-intl/server";
import { apiGet, NotFoundError, type ApiLocale } from "@/lib/api";
import { directories, loadDirectory, pageOf, type DirectoryKey, type Rec, type SearchParams } from "@/lib/directory";
import DirectoryList from "./directory-list";
import DirectoryDetail from "./directory-detail";

type ListProps = { params: Promise<{ locale: string }>; searchParams: Promise<SearchParams> };
type DetailProps = { params: Promise<{ locale: string; slug: string }> };

/**
 * Page factories shared by the five directory resources (journals, researches, activities,
 * collaborations, members). Each route file re-exports `generateMetadata` and `Page`.
 * Task 10 replaces the basic metadata here.
 */
export function directoryListPage(key: DirectoryKey) {
  const cfg = directories[key];
  return {
    async generateMetadata({ params }: Pick<ListProps, "params">): Promise<Metadata> {
      const { locale } = await params;
      const t = await getTranslations({ locale, namespace: cfg.ns });
      return { title: t("title") };
    },
    async Page({ params, searchParams }: ListProps) {
      const { locale } = await params;
      setRequestLocale(locale);
      const sp = await searchParams;
      const data = await loadDirectory(cfg, locale as ApiLocale, sp);
      return <DirectoryList cfg={cfg} data={data} locale={locale} page={pageOf(sp)} />;
    },
  };
}

async function loadOne(key: DirectoryKey, locale: string, slug: string): Promise<Rec> {
  try {
    return (await apiGet<{ data: Rec }>(`/api/public/${key}/${encodeURIComponent(slug)}`, { locale: locale as ApiLocale })).data;
  } catch (e) {
    if (e instanceof NotFoundError) notFound();
    throw e;
  }
}

export function directoryDetailPage(key: DirectoryKey) {
  const cfg = directories[key];
  return {
    async generateMetadata({ params }: DetailProps): Promise<Metadata> {
      const { locale, slug } = await params;
      const item = await loadOne(key, locale, slug);
      return { title: String(item[cfg.titleField] ?? "") };
    },
    async Page({ params }: DetailProps) {
      const { locale, slug } = await params;
      setRequestLocale(locale);
      const item = await loadOne(key, locale, slug);
      return <DirectoryDetail cfg={cfg} item={item} locale={locale} />;
    },
  };
}
