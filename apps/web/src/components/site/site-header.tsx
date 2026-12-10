import HeaderOne from "@/components/header/header-one";
import HeaderTwo from "@/components/header/header-two";
import type { MenuItem, Settings } from "@/types/api";

type IProps = {
  menu: MenuItem[];
  settings: Settings;
  locale: string;
  /** home: transparent header-one over the hero; inner: header-two for all other pages */
  variant?: "home" | "inner";
};

/** Server wrapper around Acadia's headers, fed by the API menu and settings. */
export default function SiteHeader({ menu, settings, locale, variant = "inner" }: IProps) {
  if (variant === "home") return <HeaderOne menu={menu} settings={settings} locale={locale} />;
  return <HeaderTwo inner menu={menu} settings={settings} />;
}
