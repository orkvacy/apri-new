import { Link } from "@/i18n/navigation";
import MediaImage from "@/components/site/media-image";
import Image from "next/image";
import shape_underline from "@/assets/img/unlerline/brand-2-svg-1.svg";
export type Brand = { id: number; src: string; alt: string };

type IProps = { logos: Brand[]; title: string; text: string; ctaLabel: string; ctaHref: string };

export default function BrandArea({ logos, title, text, ctaLabel, ctaHref }: IProps) {
  return (
    <section className="brand-area mb-65">
      <div className="container">
        <div className="row">
          <div className="col-lg-4">
            <div className="tp-brand-2-content mb-40">
              <h4 className="tp-brand-2-title">
                <span>
                  {title}
                  <Image
                    className="tp-underline-shape-10 wow bounceIn"
                    data-wow-duration="1.5s"
                    data-wow-delay=".4s"
                    src={shape_underline}
                    alt="shape-underline"
                  />
                </span>
              </h4>
              <p>{text}</p>
              <div className="tp-brand-2-btn">
                <Link className="tp-btn-round" href={ctaHref}>
                  {ctaLabel}
                </Link>
              </div>
            </div>
          </div>
          <div className="col-lg-8">
            <div className="tp-brand-2-wrapper">
              {logos.map((brand) => (
                <div className="tp-brand-2-item" key={brand.id}>
                  <MediaImage src={brand.src} alt={brand.alt} width={150} height={80} />
                </div>
              ))}
            </div>
          </div>
        </div>
      </div>
    </section>
  );
}
