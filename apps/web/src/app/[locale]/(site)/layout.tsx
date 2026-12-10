import { setRequestLocale } from "next-intl/server";
import MainProvider from "@/components/provider/main-provider";
import BackToTop from "@/components/back-to-top";
import SiteHeader from "@/components/site/site-header";
import SiteFooter from "@/components/site/site-footer";
import { getSiteChrome } from "@/lib/site";

// Header/footer data is cached by apiGet; also refresh the prerendered shell.
export const revalidate = 60;

export default async function SiteLayout({
  children,
  params,
}: {
  children: React.ReactNode;
  params: Promise<{ locale: string }>;
}) {
  const { locale } = await params;
  setRequestLocale(locale);
  const { settings, headerMenu, footerMenu } = await getSiteChrome(locale as "id" | "en");

  return (
    <MainProvider>
      <SiteHeader menu={headerMenu} settings={settings} locale={locale} />
      {children}
      <SiteFooter menu={footerMenu} settings={settings} locale={locale} />
      <BackToTop />
    </MainProvider>
  );
}
