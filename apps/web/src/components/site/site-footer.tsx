import FooterOne from "@/components/footer/footer-one";
import type { MenuItem, Settings } from "@/types/api";

type IProps = { menu: MenuItem[]; settings: Settings; locale: string };

/** Server wrapper around Acadia's footer-one, fed by the API footer menu and settings. */
export default function SiteFooter({ menu, settings, locale }: IProps) {
  return <FooterOne menu={menu} settings={settings} locale={locale} />;
}
