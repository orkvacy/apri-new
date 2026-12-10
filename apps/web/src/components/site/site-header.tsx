import HeaderOne from "@/components/header/header-one";
import type { MenuItem, Settings } from "@/types/api";

type IProps = { menu: MenuItem[]; settings: Settings; locale: string };

/** Server wrapper around Acadia's header-one, fed by the API menu and settings. */
export default function SiteHeader({ menu, settings, locale }: IProps) {
  return <HeaderOne menu={menu} settings={settings} locale={locale} />;
}
