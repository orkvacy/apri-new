import { RightArrowTwo } from "@/components/svg";
import { Link } from "@/i18n/navigation";


type IProps = { subtitle: string; title: string; text: string | null; ctaLabel: string; ctaHref: string; badgeCount: number; badgeLabel: string };

export default function AboutBanner({ subtitle, title, text, ctaLabel, ctaHref, badgeCount, badgeLabel }: IProps) {
    return (
        <section className="tp-about-pt fix p-relative pt-200">
            <div className="tp-about-bg-main" data-background="assets/img/about/about/about-bg.png" style={{ backgroundImage: "url(/assets/img/about/about/about-bg.png)" }}></div>
            <div className="container">
                <div className="row align-items-center">
                    <div className="col-lg-12">
                        <div className="tp-about-banner mb-80">
                            <span>{subtitle}</span>
                            <h3 className="tp-about-banner-title">{title}</h3>
                        </div>
                    </div>
                </div>
            </div>
            <div className="container-fluid p-0">
                <div className="tp-about-banner-bg" data-background="assets/img/about/about/about-thumb-1.jpg" style={{ backgroundImage: "url(/assets/img/about/about/about-thumb-1.jpg)" }}>
                    <div className="row g-0">
                        <div className="col-xl-6 col-lg-12"></div>
                        <div className="col-xl-6 col-lg-12">
                            <div className="tp-about-banner-content p-relative">
                                {text && <p>{text}</p>}
                                <Link href={ctaHref}>{ctaLabel} <span><RightArrowTwo clr="currentColor"/></span></Link>
                                <div className="tp-about-banner-content-year">
                                    <span>{badgeCount}</span>
                                    <p>{badgeLabel}</p>
                                </div>
                            </div>
                        </div>
                    </div>
                </div>
            </div>
        </section>
    )
}
