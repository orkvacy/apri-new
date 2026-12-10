import { getTranslations } from "next-intl/server";
import { EmailThree, LocationFour, TelSvgTwo } from "../svg";
import type { Settings } from "@/types/api";

type IProps = { settings: Settings };

export default async function ContactInfoArea({ settings }: IProps) {
    const t = await getTranslations("contact");
    const tel = settings.contact_phone?.replace(/[^\d+]/g, "");
    const items = [
        settings.contact_email && { icon: <EmailThree />, title: t("email"), linkText: settings.contact_email, href: `mailto:${settings.contact_email}` },
        settings.contact_phone && { icon: <TelSvgTwo />, title: t("call"), linkText: settings.contact_phone, href: tel ? `tel:${tel}` : undefined },
        settings.address && { icon: <LocationFour />, title: t("visit"), linkText: settings.address, href: undefined },
    ].filter(Boolean) as { icon: React.ReactNode; title: string; linkText: string; href?: string }[];
    if (items.length === 0) return null;
    return (
        <section className="tp-contact-info-area tp-contact-p pb-90">
            <div className="container">
                <div className="row justify-content-center">
                    <div className="col-lg-10">
                        <div className="tp-contact-info-wrapper text-center">
                            <h3 className="tp-contact-main-title">{t("infoTitle")}</h3>
                        </div>
                        <div className="row">
                            {items.map((item, index) => (
                                <div key={index} className="col-lg-4 col-md-6">
                                    <div className="tp-contact-info-item mb-30">
                                        <div className="tp-contact-info-icon">
                                            <span>{item.icon}</span>
                                        </div>
                                        <h4 className="tp-contact-info-title">{item.title}</h4>
                                        {item.href ? <a href={item.href}>{item.linkText}</a> : <p>{item.linkText}</p>}
                                    </div>
                                </div>
                            ))}
                        </div>
                    </div>
                </div>
            </div>
        </section>
    )
}
