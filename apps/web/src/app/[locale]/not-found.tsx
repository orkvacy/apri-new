import { Metadata } from "next";
import Image from "next/image";
import { getTranslations } from "next-intl/server";
import error_img from '@/assets/img/error/error.png';
import { Link } from "@/i18n/navigation";
import HeaderTwo from "@/components/header/header-two";
import FooterSeven from "@/components/footer/footer-seven";

export async function generateMetadata(): Promise<Metadata> {
    const t = await getTranslations("notFound");
    return { title: t("title") };
}

export default async function NotFound() {
    const t = await getTranslations("notFound");
    return (
        <>
            <HeaderTwo inner={true} />
            <main>
                <div className="tp-error-area pt-120 pb-120">
                    <div className="container">
                        <div className="row justify-content-center">
                            <div className="col-xl-10">
                                <div className="tp-error-wrapper text-center">
                                    <h4 className="tp-error-title">404</h4>
                                    <div className="tp-error-thumb mb-50">
                                        <Image src={error_img} alt="error-img" style={{ height: "auto" }} />
                                    </div>
                                    <div className="tp-error-content">
                                        <h4 className="tp-error-title-sm">{t("title")}</h4>
                                        <p>{t("body")}</p>
                                        <Link className="tp-btn-inner" href="/">{t("backHome")}</Link>
                                    </div>
                                </div>
                            </div>
                        </div>
                    </div>
                </div>
            </main>
            <FooterSeven />
        </>
    );
}
