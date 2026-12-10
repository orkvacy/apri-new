import type { Metadata } from "next";
import { getTranslations, setRequestLocale } from "next-intl/server";
import ContactArea from "@/components/contact/contact-area";
import ContactInfoArea from "@/components/contact/contact-info-area";
import { getSiteChrome } from "@/lib/site";
import type { ApiLocale } from "@/lib/api";

export const revalidate = 60;

type Props = { params: Promise<{ locale: string }> };

// Basic metadata; Task 10 replaces it with full SEO.
export async function generateMetadata({ params }: Props): Promise<Metadata> {
  const { locale } = await params;
  const t = await getTranslations({ locale, namespace: "contact" });
  return { title: t("title") };
}

export default async function ContactPage({ params }: Props) {
  const { locale } = await params;
  setRequestLocale(locale);
  const { settings } = await getSiteChrome(locale as ApiLocale);
  // The API only accepts https embeds, but re-check before putting it in an iframe.
  const map = settings.maps_embed_url && /^https:\/\/[^\s]+$/i.test(settings.maps_embed_url) ? settings.maps_embed_url : null;
  return (
    <main>
      <ContactArea />
      <ContactInfoArea settings={settings} />
      {map && (
        <div className="tp-map-area">
          <div className="tp-contact-map-content">
            <iframe src={map} width={600} height={450} style={{ border: 0 }} allowFullScreen loading="lazy" referrerPolicy="no-referrer-when-downgrade" title="Map"></iframe>
          </div>
        </div>
      )}
    </main>
  );
}
