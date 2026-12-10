import { Link } from "@/i18n/navigation";
import { CloseThreeSvg } from "@/components/svg";
import OffcanvasMenu from "./offcanvas-menu";
import OffcanvasMenuTwo from "./offcanvas-menu-2";
import SiteLogo from "@/components/site/site-logo";
import SocialLinks from "@/components/site/social-links";
import type { MenuItem, Settings } from "@/types/api";

type IProps = {
   openOffCanvas: boolean;
   onHandleOffCanvas: () => void;
   offcanvas_cls?: string;
   menu: MenuItem[];
   settings: Settings;
   offcanvas_menu_2?: boolean;
}
export default function OffcanvasArea({ openOffCanvas, onHandleOffCanvas, offcanvas_cls = '', menu, settings, offcanvas_menu_2 = false }: IProps) {
   const logo = settings.logo_alt_path ?? settings.logo_path;
   return (
      <>
         <div className={`offcanvas__area ${offcanvas_cls} ${openOffCanvas ? 'offcanvas-opened' : ''}`}>
            <div className="offcanvas__wrapper">
               <div className="offcanvas__close">
                  <button onClick={onHandleOffCanvas} className="offcanvas__close-btn offcanvas-close-btn">
                     <CloseThreeSvg />
                  </button>
               </div>
               <div className="offcanvas__content">
                  <div className="offcanvas__top mb-90 d-flex justify-content-between align-items-center">
                     <div className="offcanvas__logo tp-header-logo">
                        <Link href="/">
                           <SiteLogo src={logo} alt={settings.site_name} />
                        </Link>
                     </div>
                  </div>
                  <div className="offcanvas-main">
                     <div className="offcanvas-content">
                        <h3 className="offcanvas-title">{settings.site_name}</h3>
                        {settings.tagline && <p>{settings.tagline}</p>}
                     </div>

                     {/* mobile menu */}
                     {offcanvas_menu_2 ? <OffcanvasMenuTwo /> : <OffcanvasMenu menu={menu} />}
                     {/* mobile menu */}

                     {(settings.contact_phone || settings.contact_email || settings.address) && (
                        <div className="offcanvas-contact">
                           <ul>
                              {settings.contact_phone && <li><a href={`tel:${settings.contact_phone.replace(/[^\d+]/g, '')}`}>{settings.contact_phone}</a></li>}
                              {settings.contact_email && <li><a href={`mailto:${settings.contact_email}`}>{settings.contact_email}</a></li>}
                              {settings.address && <li><span>{settings.address}</span></li>}
                           </ul>
                        </div>
                     )}
                     <div className="offcanvas-social">
                        <ul>
                           <SocialLinks links={settings.social_links} wrap="li" />
                        </ul>
                     </div>
                  </div>
               </div>
            </div>
         </div>

         {/* Body Overlay */}
         <div onClick={onHandleOffCanvas} className={`body-overlay ${openOffCanvas ? 'opened' : ''}`}/>
         {/* Body Overlay */}
      </>
   )
}
