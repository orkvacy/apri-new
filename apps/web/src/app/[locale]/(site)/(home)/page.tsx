import type { Metadata } from "next";
import { getTranslations, setRequestLocale } from "next-intl/server";
import HeroAreaOne from "@/components/hero-area/hero-area-one";
import ServiceOne, { type ServiceItem } from "@/components/service/service-one";
import AboutOne from "@/components/about/about-one";
import CounterOne from "@/components/counter/counter-one";
import EventArea, { type EventEntry } from "@/components/event/event-area";
import BlogOne from "@/components/blog/blog-one";
import BrandArea from "@/components/brand/brand-area";
import CtaOne from "@/components/cta/cta-one";
import ser_icon_1 from "@/assets/img/icon/service/service-icon-1.svg";
import ser_icon_2 from "@/assets/img/icon/service/service-icon-2.svg";
import ser_icon_3 from "@/assets/img/icon/service/service-icon-3.svg";
import ser_icon_4 from "@/assets/img/icon/service/service-icon-4.svg";
import { apiGet, type ApiLocale } from "@/lib/api";
import { getSettings, getSiteChrome, safe } from "@/lib/site";
import { mediaUrl } from "@/lib/media";
import type { Activity, Collaboration, Paged, PostListItem, Stats } from "@/types/api";
import { buildMetadata } from "@/lib/seo";

export const revalidate = 60;

type Props = { params: Promise<{ locale: string }> };

export async function generateMetadata({ params }: Props): Promise<Metadata> {
  const { locale } = await params;
  const settings = await getSettings(locale as ApiLocale);
  return buildMetadata({
    locale,
    path: "",
    title: settings.meta_title || settings.site_name,
    description: settings.meta_description || settings.tagline,
    image: settings.default_og_image,
    siteName: settings.site_name,
  });
}

const emptyStats: Stats = { members: 0, journals: 0, collaborations: 0, researches: 0, activities: 0 };

function eventDate(value: string | null, locale: string): { day: string; monthYear: string } {
  if (!value) return { day: "", monthYear: "" };
  const d = new Date(`${value}T00:00:00Z`);
  if (Number.isNaN(d.getTime())) return { day: "", monthYear: "" };
  const l = locale === "en" ? "en-GB" : "id-ID";
  return {
    day: new Intl.DateTimeFormat(l, { day: "2-digit", timeZone: "UTC" }).format(d),
    monthYear: new Intl.DateTimeFormat(l, { month: "long", year: "numeric", timeZone: "UTC" }).format(d),
  };
}

export default async function HomePage({ params }: Props) {
  const { locale } = await params;
  setRequestLocale(locale);
  const loc = locale as ApiLocale;
  const t = await getTranslations("home");
  const s = await getTranslations("stats");
  const c = await getTranslations("common");

  const [{ settings }, stats, activities, posts, partners] = await Promise.all([
    getSiteChrome(loc),
    safe(apiGet<{ data: Stats }>("/api/public/stats", { locale: loc }), emptyStats, "stats"),
    safe(apiGet<Paged<Activity>>("/api/public/activities", { locale: loc, query: { per_page: 4 } }), [] as Activity[], "activities"),
    safe(apiGet<Paged<PostListItem>>("/api/public/posts", { locale: loc, query: { per_page: 3 } }), [] as PostListItem[], "posts"),
    safe(apiGet<Paged<Collaboration>>("/api/public/collaborations", { locale: loc, query: { per_page: 12 } }), [] as Collaboration[], "collaborations"),
  ]);

  const services: ServiceItem[] = [
    { id: 1, icon: ser_icon_1, title: t("unitProfile"), text: t("unitProfileText"), href: "/tentang" },
    { id: 2, icon: ser_icon_2, title: t("unitElearning"), text: t("unitElearningText") },
    { id: 3, icon: ser_icon_3, title: t("unitPublishing"), text: t("unitPublishingText") },
    { id: 4, icon: ser_icon_4, title: t("unitJournal"), text: t("unitJournalText"), href: "/jurnal" },
  ];
  const events: EventEntry[] = activities.map((a) => ({
    id: a.id,
    slug: a.slug,
    title: a.title,
    image: mediaUrl(a.cover_image),
    ...eventDate(a.event_date, locale),
    time: a.schedule_label ?? "",
    location: a.location ?? "",
  }));
  const logos = partners
    .filter((p) => mediaUrl(p.cover_image))
    .map((p) => ({ id: p.id, src: p.cover_image as string, alt: p.partner_name || p.title }));

  return (
    <main>
      <HeroAreaOne
        slides={[
          {
            id: 1,
            subtitle: settings.hero_subtitle || t("heroSubtitle"),
            title: settings.hero_title || t("heroTitle"),
            bgImg: mediaUrl(settings.hero_image) ?? "/assets/img/hero/hero-bg-1.jpg",
          },
        ]}
        ctaLabel={t("heroCta")}
        ctaHref="/tentang"
      />
      <ServiceOne items={services} comingSoonLabel={c("comingSoon")} />
      <AboutOne
        subtitle={t("aboutSubtitle")}
        title={t("aboutTitle")}
        summary={settings.about_summary}
        ctaLabel={t("aboutCta")}
        ctaHref="/tentang"
        badgeCount={stats.members}
        badgeLabel={s("members")}
      />
      <CounterOne
        items={[
          { id: 1, count: stats.members, title: s("members") },
          { id: 2, count: stats.journals, title: s("journals") },
          { id: 3, count: stats.researches, title: s("researches") },
          { id: 4, count: stats.collaborations, title: s("collaborations") },
        ]}
      />
      {events.length > 0 && <EventArea events={events} title={t("eventsTitle")} ctaLabel={t("eventsCta")} ctaHref="/aktivitas" detailBase="/aktivitas" />}
      {posts.length > 0 && <BlogOne posts={posts} subtitle={t("newsSubtitle")} title={t("newsTitle")} locale={locale} />}
      {logos.length > 0 && <BrandArea logos={logos} title={t("partnersTitle")} text={t("partnersText")} ctaLabel={t("partnersCta")} ctaHref="/kerjasama" />}
      <CtaOne label={t("ctaLabel")} title={t("ctaTitle")} ctaLabel={t("ctaButton")} ctaHref="/kontak" />
    </main>
  );
}
