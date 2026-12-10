import { Link } from "@/i18n/navigation";
import NavMenus from "./navbar/nav-menus";
import HeaderStickyWrapper from "./header-sticky-provider/header-sticky-wrapper";
import OffcanvasButton from "./button/offcanvas-btn";
import LanguageSwitcher from "@/components/site/language-switcher";
import SiteLogo from "@/components/site/site-logo";
import type { MenuItem, Settings } from "@/types/api";

// prop type
type IProps = {
  inner?: boolean;
  transparent?: boolean;
  menu: MenuItem[];
  settings: Settings;
};

/** Acadia inner-page header (dark text on light background), fed by the API menu. */
export default function HeaderTwo({ transparent, menu, settings }: IProps) {
  const logo = settings.logo_alt_path ?? settings.logo_path;
  return (
    <>
      <header className="header-area p-relative">
        <HeaderStickyWrapper cls={`tp-header-2 ${transparent ? 'tp-header-transparent' : ''}`}>
          <div className="container custom-container-larg">
            <div className="row align-items-center">
              <div className="col-xxl-3 col-xl-3 col-lg-6 col-6">
                <div className="tp-header-2-right d-flex align-items-center">
                  <div className="tp-header-inner-logo tp-header-logo">
                    <Link href="/">
                      <SiteLogo src={logo} alt={settings.site_name} />
                    </Link>
                  </div>
                </div>
              </div>
              <div className="col-xxl-7 col-xl-7 col-lg-6 d-none d-xl-block">
                <div className="main-menu text-xl-center d-none d-xl-block">
                  <NavMenus menu={menu} />
                </div>
              </div>
              <div className="col-xxl-2 col-xl-2 col-lg-6 col-6">
                <div className="tp-header-2-contact d-flex align-items-center justify-content-end">
                  <LanguageSwitcher />
                  <div className="offcanvas-btn d-xl-none ml-30">
                    <OffcanvasButton offcanvas_cls="offcanvas__2" menu={menu} settings={settings} />
                  </div>
                </div>
              </div>
            </div>
          </div>
        </HeaderStickyWrapper>
      </header>

      {/* mobile offcanvas */}
      <div id="offcanvas-sidebar"/>
      {/* mobile offcanvas */}
    </>
  );
}
