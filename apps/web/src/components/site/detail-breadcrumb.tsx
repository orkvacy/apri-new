import { Link } from "@/i18n/navigation";
import { HomeSvg } from "@/components/svg";

type IProps = { parentLabel: string; parentHref: string; title: string };

/** Compact breadcrumb for detail pages (Acadia blog-details breadcrumb). */
export default function DetailBreadcrumb({ parentLabel, parentHref, title }: IProps) {
  return (
    <div className="tp-breadcrumb__area pt-15 pb-15 p-relative z-index-1 fix">
      <div className="tp-breadcrumb__bg" style={{ backgroundImage: "url(/assets/img/breadcrumb/breadcrumb-bg.jpg)" }}></div>
      <div className="container">
        <div className="row align-items-center">
          <div className="col-sm-12">
            <div className="tp-breadcrumb__content">
              <div className="tp-breadcrumb__list">
                <span>
                  <Link href="/" aria-label="Home"><HomeSvg /></Link>
                </span>
                <span><Link href={parentHref}>{parentLabel}</Link></span>
                <span>{title}</span>
              </div>
            </div>
          </div>
        </div>
      </div>
    </div>
  );
}
