import Image from "next/image";
import mission_main_img from '@/assets/img/our-mission/thumb-1.png';

type IProps = {
  top_cls?: string;
  title: string;
  description?: string | null;
  /** rich content under the heading (e.g. sanitized page body) */
  children?: React.ReactNode;
}
export default function MissionArea({ top_cls = 'grey-bg pt-30', title, description, children }: IProps) {
  return (
    <section className={`tp-our-mission-area ${top_cls}`}>
      <div className="container">
        <div className="row">
          <div className="col-lg-4">
            <div
              className="tp-our-mission-thumb wow fadeInUp"
              data-wow-delay=".3s"
            >
              <Image src={mission_main_img} alt="mission-img" style={{height:'auto'}} />
            </div>
          </div>
          <div className="col-lg-8">
            <div
              className="tp-our-mission-wrapper wow fadeInUp"
              data-wow-delay=".5s"
            >
              <div className="tp-our-mission-heading">
                <h3 className="tp-our-mission-title">{title}</h3>
                {description && <p>{description}</p>}
              </div>
              {children}

            </div>
          </div>
        </div>
      </div>
    </section>
  );
}
