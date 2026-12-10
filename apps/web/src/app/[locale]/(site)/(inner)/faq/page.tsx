import type { Metadata } from "next";
import { getTranslations, setRequestLocale } from "next-intl/server";
import BreadcrumbOne from "@/components/breadcrumb/breadcrumb-one";
import FaqArea from "@/components/faq/faq-area";
import { apiGet, type ApiLocale } from "@/lib/api";
import { safe } from "@/lib/site";
import type { Faq, Paged } from "@/types/api";

export const revalidate = 60;

type Props = { params: Promise<{ locale: string }> };

// Basic metadata; Task 10 replaces it with full SEO.
export async function generateMetadata({ params }: Props): Promise<Metadata> {
  const { locale } = await params;
  const t = await getTranslations({ locale, namespace: "faq" });
  return { title: t("title") };
}

export default async function FaqPage({ params }: Props) {
  const { locale } = await params;
  setRequestLocale(locale);
  const t = await getTranslations("faq");
  const c = await getTranslations("common");
  const faqs = await safe(apiGet<Paged<Faq>>("/api/public/faqs", { locale: locale as ApiLocale, query: { per_page: 50 } }).then((r) => ({ data: r.data })), [], "faqs");
  return (
    <main>
      <BreadcrumbOne title={t("title")} subtitle={t("title")} color="color" />
      <FaqArea faqs={faqs} emptyLabel={c("noResults")} />
    </main>
  );
}
