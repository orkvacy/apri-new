import { getTranslations } from "next-intl/server";
import { Link } from "@/i18n/navigation";
import { Email } from "../svg";
import MenuLink from "@/components/site/menu-link";
import SiteLogo from "@/components/site/site-logo";
import SocialLinks from "@/components/site/social-links";
import type { MenuItem, Settings } from "@/types/api";

type IProps = {
  menu: MenuItem[];
  settings: Settings;
  locale: string;
};

export default async function FooterOne({ menu, settings }: IProps) {
  const t = await getTranslations("footer");
  const logo = settings.logo_alt_path ?? settings.logo_path;
  const hasSocial = Object.keys(settings.social_links ?? {}).length > 0;
  return (
    <footer>
      <div className="tp-footer-main grey-bg pt-80 pb-55">
        <div className="container">
          <div className="row">
            <div className="col-xl-5 col-lg-5 col-sm-12">
              <div className="tp-footer-widget tp-footer-col-1 mb-30">
                <div className="tp-footer-widget-logo mb-20 tp-header-logo">
                  <Link href="/">
                    <SiteLogo src={logo} alt={settings.site_name} />
                  </Link>
                </div>
                {settings.tagline && (
                  <div className="tp-footer-widget-content">
                    <p>{settings.tagline}</p>
                  </div>
                )}
                {settings.contact_phone && (
                  <div className="tp-footer-contact">
                    <span>{t("callUs")}</span>
                    <a href={`tel:${settings.contact_phone.replace(/[^\d+]/g, "")}`}>{settings.contact_phone}</a>
                  </div>
                )}
                {settings.contact_email && (
                  <div className="tp-footer-contact-mail">
                    <a href={`mailto:${settings.contact_email}`}>
                      <span>
                        <Email />
                      </span>
                      {settings.contact_email}
                    </a>
                  </div>
                )}
              </div>
            </div>
            <div className="col-xl-3 col-lg-3 col-sm-6">
              <div className="tp-footer-widget tp-footer-col-2 mb-30">
                <h4 className="tp-footer-widget-title mb-20">{t("menu")}</h4>
                <div className="tp-footer-widget-link">
                  <ul>
                    {menu.map((it, i) => (
                      <li key={`${it.url}-${i}`}>
                        <MenuLink item={it} />
                      </li>
                    ))}
                  </ul>
                </div>
              </div>
            </div>
            <div className="col-xl-4 col-lg-4 col-sm-6">
              <div className="tp-footer-widget tp-footer-col-4 mb-30">
                {settings.address && (
                  <>
                    <h4 className="tp-footer-widget-title mb-20">{t("address")}</h4>
                    <p style={{ whiteSpace: "pre-line" }}>{settings.address}</p>
                  </>
                )}
                {hasSocial && (
                  <div className="tp-footer-newsletter-wrap mt-30">
                    <h4 className="tp-footer-widget-title mb-20">{t("followUs")}</h4>
                    <div className="tp-footer-newsletter-social">
                      <SocialLinks links={settings.social_links} />
                    </div>
                  </div>
                )}
              </div>
            </div>
          </div>
        </div>
      </div>
      <div className="tp-footer-bottom">
        <div className="container">
          <div className="row">
            <div className="col-lg-12">
              <div className="tp-footer-copyright text-center">
                <span>
                  © {new Date().getFullYear()} {settings.site_name}. {t("rights")}
                </span>
              </div>
            </div>
          </div>
        </div>
      </div>
    </footer>
  );
}
