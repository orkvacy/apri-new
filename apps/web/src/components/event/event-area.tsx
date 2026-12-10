import { Link } from "@/i18n/navigation";
import Image from "next/image";
import { RightArrow, RightArrowThree } from "../svg";
import shape_line from "@/assets/img/unlerline/event-1-svg-1.svg";
import HoverImgItem from "./hover-img-item";

export type EventEntry = {
  id: number;
  slug: string;
  title: string;
  image: string | null;
  day: string;
  monthYear: string;
  /** schedule label (free text) */
  time: string;
  location: string;
};

type IProps = { events: EventEntry[]; title: string; ctaLabel: string; ctaHref: string; detailBase: string };

export default function EventArea({ events, title, ctaLabel, ctaHref, detailBase }: IProps) {
  return (
    <section className="event-area grey-bg pt-85 pb-110">
      <div className="container">
        <div className="row align-items-end">
          <div className="col-xl-5 col-md-8">
            <div
              className="tp-event-section mb-60 wow fadeInUp"
              data-wow-delay=".2s"
            >
              <div className="tp-section">
                <h3 className="tp-section-2-title">
                  {title}{" "}
                  <span>
                    {" "}
                    <Image
                      className="tp-underline-shape-3 wow bounceIn"
                      data-wow-duration="1.5s"
                      data-wow-delay=".4s"
                      src={shape_line}
                      alt="shape-line"
                    />
                  </span>
                </h3>
              </div>
            </div>
          </div>
          <div className="col-xl-7 col-md-4">
            <div className="tp-event-btn text-md-end mb-70">
              <Link className="tp-btn" href={ctaHref}>
                {ctaLabel}
                <span>
                  <RightArrow />
                </span>
              </Link>
            </div>
          </div>
        </div>
        <div className="tp-event-wrap wow fadeInUp" data-wow-delay=".3s">
          {events.map((item) => (
            <div key={item.id} className="tp-event-item">
              <div className="row align-items-center">
                <div className="col-md-2">
                  <div className="tp-event-list">
                    <h4 className="tp-event-list-count">{item.day}</h4>
                    <span>{item.monthYear}</span>
                  </div>
                </div>
                <div className="col-md-9">
                  <div className="tp-event-content">
                    <h3 className="tp-event-title">
                      <HoverImgItem img={item.image} title={item.title} href={`${detailBase}/${item.slug}`} />
                    </h3>
                    <div className="tp-event-info">
                      {item.time && (
                        <span>
                          <i className="fa-sharp fa-light fa-clock"></i>
                          {item.time}
                        </span>
                      )}
                      {item.location && (
                        <span>
                          <i className="fa-sharp fa-light fa-location-dot"></i>
                          {item.location}
                        </span>
                      )}
                    </div>
                  </div>
                </div>
                <div className="col-md-1">
                  <div className="tp-event-arrow text-lg-end">
                    <Link href={`${detailBase}/${item.slug}`} aria-label={item.title}>
                      <span>
                        <RightArrowThree />
                      </span>
                    </Link>
                  </div>
                </div>
              </div>
            </div>
          ))}
        </div>
      </div>
    </section>
  );
}
