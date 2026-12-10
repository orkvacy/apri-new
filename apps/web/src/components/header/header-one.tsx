import React from "react";
import { Link } from "@/i18n/navigation";
import NavMenus from "./navbar/nav-menus";
import HeaderTopArea from "./header-top/header-top-area";
import HeaderStickyWrapper from "./header-sticky-provider/header-sticky-wrapper";
import OffcanvasButton from "./button/offcanvas-btn";
import SiteLogo from "@/components/site/site-logo";
import type { MenuItem, Settings } from "@/types/api";

type IProps = {
  menu: MenuItem[];
  settings: Settings;
  locale: string;
};

export default function HeaderOne({ menu, settings }: IProps) {
  const logo = settings.logo_path ?? settings.logo_alt_path;
  const logoSticky = settings.logo_alt_path ?? settings.logo_path;
  return (
    <>
      <header className="header-area tp-header-transparent p-relative">

        {/* header top start*/}
        <HeaderTopArea settings={settings} />
        {/* header top end */}

        <HeaderStickyWrapper>
          <div className="container">
            <div className="row align-items-center">
              <div className="col-xxl-3 col-xl-3 col-lg-6 col-md-6 col-6">
                <div className="tp-header-logo-1 tp-header-logo">
                  <Link href="/">
                    <SiteLogo className="logo-1" src={logo} alt={settings.site_name} />
                    <SiteLogo className="logo-2" src={logoSticky} alt={settings.site_name} />
                  </Link>
                </div>
              </div>
              <div className="col-xxl-8 col-xl-8 d-none d-xl-block">
                <div className="main-menu text-end">
                  {/* nav menus start */}
                  <NavMenus menu={menu} />
                  {/* nav menus end */}
                </div>
              </div>
              <div className="col-xxl-1 col-xl-1 col-lg-6 col-md-6 col-6">
                <div className="tp-header-contact d-flex align-items-center justify-content-end">
                  <div className="tp-header-bar d-xl-none ml-30">
                    <OffcanvasButton menu={menu} settings={settings} />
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
