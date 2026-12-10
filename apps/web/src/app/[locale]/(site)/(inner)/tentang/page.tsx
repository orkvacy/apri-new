import type { Metadata } from "next";
import { getTranslations, setRequestLocale } from "next-intl/server";
import AboutBanner from "@/components/about/banner/about-banner";
import CounterSix from "@/components/counter/counter-six";
import MissionArea from "@/components/mission/mission-area";
import TeamArea from "@/components/team/team-area";
import SafeHtml from "@/components/site/safe-html";
import { apiGet, NotFoundError, type ApiLocale } from "@/lib/api";
import { getSettings, getSiteChrome, safe } from "@/lib/site";
import type { Member, Page, Paged, Stats } from "@/types/api";
import { buildMetadata } from "@/lib/seo";

export const revalidate = 60;

type Props = { params: Promise<{ locale: string }> };

export async function generateMetadata({ params }: Props): Promise<Metadata> {
  const { locale } = await params;
  const t = await getTranslations({ locale, namespace: "about" });
  const settings = await getSettings(locale as ApiLocale);
  return buildMetadata({
    locale,
    path: "/tentang",
    title: t("title"),
    description: settings.about_summary || settings.tagline,
    image: settings.default_og_image,
    siteName: settings.site_name,
  });
}

/** Optional editorial page with slug "tentang"; the about page works without it. */
async function loadAboutPage(locale: ApiLocale): Promise<Page | null> {
  try {
    return (await apiGet<{ data: Page }>("/api/public/pages/tentang", { locale })).data;
  } catch (e) {
    if (!(e instanceof NotFoundError)) console.warn("[tentang] page:", e instanceof Error ? e.message : e);
    return null;
  }
}

export default async function AboutPage({ params }: Props) {
  const { locale } = await params;
  setRequestLocale(locale);
  const loc = locale as ApiLocale;
  const t = await getTranslations("about");
  const s = await getTranslations("stats");
  const [{ settings }, stats, board, page] = await Promise.all([
    getSiteChrome(loc),
    safe(apiGet<{ data: Stats }>("/api/public/stats", { locale: loc }), { members: 0, journals: 0, collaborations: 0, researches: 0, activities: 0 }, "stats"),
    safe(apiGet<Paged<Member>>("/api/public/members", { locale: loc, query: { membership_type: "Pengurus", per_page: 50 } }), [] as Member[], "members"),
    loadAboutPage(loc),
  ]);
  return (
    <main>
      <AboutBanner
        subtitle={t("bannerSubtitle")}
        title={settings.tagline || settings.site_name}
        text={settings.about_summary}
        ctaLabel={t("meetTeam")}
        ctaHref="/anggota"
        badgeCount={stats.members}
        badgeLabel={s("members")}
      />
      <CounterSix
        items={[
          { endValue: stats.members, label: s("members") },
          { endValue: stats.journals, label: s("journals") },
          { endValue: stats.researches, label: s("researches") },
          { endValue: stats.collaborations, label: s("collaborations") },
        ]}
      />
      <MissionArea top_cls="pt-120 pb-120" title={page?.title || t("missionTitle")} description={page ? page.excerpt : settings.about_summary}>
        <SafeHtml html={page?.body_html} />
      </MissionArea>
      {board.length > 0 && <TeamArea members={board} subtitle={t("teamSubtitle")} title={t("teamTitle")} />}
    </main>
  );
}
