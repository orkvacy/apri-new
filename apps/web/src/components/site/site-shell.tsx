import { setRequestLocale } from "next-intl/server";
import MainProvider from "@/components/provider/main-provider";
import BackToTop from "@/components/back-to-top";
import SiteHeader from "./site-header";
import SiteFooter from "./site-footer";
import { getSiteChrome } from "@/lib/site";

type IProps = {
  children: React.ReactNode;
  params: Promise<{ locale: string }>;
  variant: "home" | "inner";
};

/** Shared public chrome (header, footer, providers) used by the (home) and (inner) layouts. */
export default async function SiteShell({ children, params, variant }: IProps) {
  const { locale } = await params;
  setRequestLocale(locale);
  const { settings, headerMenu, footerMenu } = await getSiteChrome(locale as "id" | "en");
  return (
    <MainProvider>
      <SiteHeader menu={headerMenu} settings={settings} locale={locale} variant={variant} />
      {children}
      <SiteFooter menu={footerMenu} settings={settings} locale={locale} />
      <BackToTop />
    </MainProvider>
  );
}
