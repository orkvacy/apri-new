import { Link } from "@/i18n/navigation";
import Image, { type StaticImageData } from "next/image";
import { RightArrowTwo } from "../svg";

import ser_shape from '@/assets/img/shape/service/services-shape-1.png';

export type ServiceItem = {
  id: number;
  icon: StaticImageData;
  title: string;
  text: string;
  /** internal path; omitted for units that are not live yet */
  href?: string;
};

type IProps = { items: ServiceItem[]; comingSoonLabel: string };

export default function ServiceOne({ items, comingSoonLabel }: IProps) {
  return (
    <section
      className="service-area tp-service-bg"
      style={{ backgroundImage: `url(/assets/img/bg/services-bg.jpg)` }}
    >
      <div className="container">
        <div className="row">
          {items.map((item) => (
            <div key={item.id} className="col-lg-3 col-md-6">
              <div
                className="tp-service-item text-center mb-40 wow fadeInUp"
                data-wow-delay={`.${item.id}s`}
              >
                <div className="tp-service-wrap">
                  <div className="tp-service-icon">
                    <span>
                      <Image src={item.icon} alt="service-icon" />
                    </span>
                  </div>
                  <h4 className="tp-service-title">
                    {item.href ? <Link href={item.href}>{item.title}</Link> : <span>{item.title}</span>}
                  </h4>
                  {item.href ? (
                    <div className="tp-service-btn">
                      <Link href={item.href} aria-label={item.title}>
                        <span>
                          <RightArrowTwo />
                        </span>
                      </Link>
                    </div>
                  ) : (
                    <span className="badge text-bg-secondary mt-10">{comingSoonLabel}</span>
                  )}
                </div>
                <div className="tp-service-content">
                  <p>{item.text}</p>
                </div>
              </div>
            </div>
          ))}
        </div>
      </div>
      <div className="tp-service-shape">
        <div
          className="tp-service-shape-1 wow bounceIn"
          data-wow-duration="1.5s"
          data-wow-delay=".4s"
        >
          <Image
            src={ser_shape}
            alt="service-shape"
          />
        </div>
      </div>
    </section>
  );
}
