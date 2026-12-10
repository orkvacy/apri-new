import Image from 'next/image';
import { RightArrow, ShapeLine } from '../svg';

// images
import thumb_1 from '@/assets/img/about/about-thumb-1.jpg';
import thumb_2 from '@/assets/img/about/about-thumb-2.jpg';
import shape_1 from '@/assets/img/about/about-shape-1.jpg';
import shape_2 from '@/assets/img/about/about-shape-2.jpg';
import { CSSProperties } from 'react';
import CounterItem from '../counter/counter-item';
import { Link } from '@/i18n/navigation';

export type AboutOneProps = {
  subtitle: string;
  title: string;
  summary: string | null;
  ctaLabel: string;
  ctaHref: string;
  /** big counter on the photo badge */
  badgeCount: number;
  badgeLabel: string;
};

const imgStyle:CSSProperties = {
    height:'auto'
}

export default function AboutOne({ subtitle, title, summary, ctaLabel, ctaHref, badgeCount, badgeLabel }: AboutOneProps) {
  return (
    <section className="about-area tp-about-bg grey-bg pt-105">
        <div className="container">
            <div className="row">
                <div className="col-lg-6">
                    <div className="tp-about-wrap mb-60 wow fadeInLeft" data-wow-delay=".3s">
                    <div className="tp-about-thumb-wrapper">
                        <div className="tp-about-thumb-1">
                            <Image src={thumb_1} alt="about-thumb" style={imgStyle}/>
                        </div>
                        <div className="tp-about-thumb-2">
                            <Image src={thumb_2} alt="about-thumb" style={imgStyle}/>
                        </div>
                    </div>
                    <div className="tp-about-shape">
                        <div className="tp-about-shape-1">
                            <Image src={shape_1} alt="shape"/>
                        </div>
                        <div className="tp-about-shape-2">
                            <Image src={shape_2} alt="shape"/>
                        </div>
                    </div>
                    <div className="tp-about-exprience">
                        <div className="tp-about-exprience-text d-flex">
                            <h3 className="tp-about-exprience-count">
                                <CounterItem min={0} max={badgeCount}/>
                            </h3>
                            <p>{badgeLabel}</p>
                        </div>
                    </div>
                    </div>
                </div>
                <div className="col-lg-6">
                    <div className="tp-about-wrapper mb-60 wow fadeInRight" data-wow-delay=".3s">
                    <div className="tp-section mb-40">
                        <h5 className="tp-section-subtitle">{subtitle}</h5>
                        <h3 className="tp-section-title mb-30">{title}
                            <span> APRI <ShapeLine/> </span>
                        </h3>
                        {summary && <p>{summary}</p>}
                    </div>
                    <div className="tp-about-list">
                        <div className="tp-about-btn pt-10">
                            <Link className="tp-btn tp-btn-sm" href={ctaHref}>{ctaLabel} 
                                <span>
                                <RightArrow/>
                             </span>
                            </Link>
                        </div>
                    </div>
                    </div>
                </div>
            </div>
        </div>
    </section>
  )
}
