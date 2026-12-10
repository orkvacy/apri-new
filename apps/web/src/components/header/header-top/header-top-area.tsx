import React from "react";
import LanguageSwitcher from "@/components/site/language-switcher";
import SocialLinks from "@/components/site/social-links";
import type { Settings } from "@/types/api";

type IProps = { settings: Settings };

export default function HeaderTopArea({ settings }: IProps) {
  return (
    <div className="tp-header-top theme-bg">
      <div className="container">
        <div className="row align-items-center">
          <div className="col-lg-8 col-md-8 col-8">
            <div className="tp-heder-info d-flex justify-content-start align-items-center">
              {settings.contact_phone && (
                <div className="tp-header-info-item">
                  <span>
                    <a href={`tel:${settings.contact_phone.replace(/[^\d+]/g, "")}`}>
                      <i className="fa-solid fa-phone"></i> {settings.contact_phone}
                    </a>
                  </span>
                </div>
              )}
              {settings.contact_email && (
                <div className="tp-header-info-item d-none d-md-block">
                  <span>
                    <a href={`mailto:${settings.contact_email}`}>
                      <i className="fa-regular fa-envelope"></i> {settings.contact_email}
                    </a>
                  </span>
                </div>
              )}
            </div>
          </div>
          <div className="col-lg-4 col-md-4 col-4">
            <div className="tp-header-right-list d-flex justify-content-end align-items-center" style={{ gap: 16 }}>
              <span className="d-none d-md-inline-flex" style={{ gap: 10 }}>
                <SocialLinks links={settings.social_links} />
              </span>
              <LanguageSwitcher />
            </div>
          </div>
        </div>
      </div>
    </div>
  );
}
