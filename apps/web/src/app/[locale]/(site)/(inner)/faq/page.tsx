import type { Metadata } from "next";
import { getTranslations, setRequestLocale } from "next-intl/server";
import BreadcrumbOne from "@/components/breadcrumb/breadcrumb-one";
import FaqArea from "@/components/faq/faq-area";
import { apiGet, type ApiLocale } from "@/lib/api";
import { getSettings, safe } from "@/lib/site";
import type { Faq, Paged } from "@/types/api";
import { buildMetadata } from "@/lib/seo";

export const revalidate = 60;

type Props = { params: Promise<{ locale: string }> };

export async function generateMetadata({ params }: Props): Promise<Metadata> {
  const { locale } = await params;
  const t = await getTranslations({ locale, namespace: "faq" });
  const settings = await getSettings(locale as ApiLocale);
  return buildMetadata({ locale, path: "/faq", title: t("title"), image: settings.default_og_image, siteName: settings.site_name });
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
