import { notFound } from "next/navigation";
import type { Metadata } from "next";
import { setRequestLocale } from "next-intl/server";
import SafeHtml from "@/components/site/safe-html";
import { apiGet, NotFoundError, type ApiLocale } from "@/lib/api";
import type { Page } from "@/types/api";

type Props = { params: Promise<{ locale: string; slug: string }> };

async function loadPage(locale: string, slug: string): Promise<Page> {
  try {
    return (await apiGet<{ data: Page }>(`/api/public/pages/${encodeURIComponent(slug)}`, { locale: locale as ApiLocale })).data;
  } catch (e) {
    if (e instanceof NotFoundError) notFound();
    throw e;
  }
}

// Basic metadata; Task 10 replaces it with full SEO.
export async function generateMetadata({ params }: Props): Promise<Metadata> {
  const { locale, slug } = await params;
  const page = await loadPage(locale, slug);
  return { title: page.meta_title || page.title, description: page.meta_description || page.excerpt || undefined };
}

export default async function StaticPage({ params }: Props) {
  const { locale, slug } = await params;
  setRequestLocale(locale);
  const page = await loadPage(locale, slug);
  return (
    <main>
      <section className="tp-privacy-area pt-120 pb-120" style={{ backgroundColor: "#EAECF3" }}>
        <div className="container">
          <div className="row justify-content-center">
            <div className="col-lg-10">
              <div className="tp-privacy-heading">
                <h1 className="tp-privacy-title">{page.title}</h1>
              </div>
            </div>
            <div className="col-lg-10">
              <div className="tp-privacy-box">
                <SafeHtml className="tp-privacy-content" html={page.body_html} />
              </div>
            </div>
          </div>
        </div>
      </section>
    </main>
  );
}
