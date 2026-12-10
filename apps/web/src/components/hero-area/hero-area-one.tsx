'use client';
import { Link } from "@/i18n/navigation";
import React from "react";
import { EffectFade } from "swiper/modules";
import { Swiper, SwiperSlide } from "swiper/react";
import { SwiperOptions } from "swiper/types";
import { RightArrow } from "../svg";

export type HeroSlide = { id: number; subtitle: string; title: string; bgImg: string };

type IProps = { slides: HeroSlide[]; ctaLabel: string; ctaHref: string };

const slider_options: SwiperOptions = {
  slidesPerView: 1,
  effect: "fade",
  autoplay: {
    delay: 3500,
  },
  pagination: {
    el: ".tp-program-dot",
    clickable: true,
  },
};

export default function HeroAreaOne({ slides, ctaLabel, ctaHref }: IProps) {
  return (
    <section className="tp-hero-area">
      <Swiper {...slider_options} modules={[EffectFade]} className="swiper tp-slider-active">
        {slides.map((item) => (
          <SwiperSlide key={item.id}>
            <div className="tp-hero-item">
              <div className="container">
                <div className="row">
                  <div className="col-xxl-9 col-lg-11">
                    <div className="tp-hero-wrapper">
                      <span className="tp-hero-subtitle">
                        {item.subtitle}
                      </span>
                      <h2 className="tp-hero-title">
                        {item.title}
                      </h2>
                      <div className="tp-hero-btn">
                        <Link className="tp-btn" href={ctaHref}>
                          {ctaLabel}
                          <span>
                            <RightArrow/>
                          </span>
                        </Link>
                      </div>
                    </div>
                  </div>
                </div>
              </div>
              <div
                className="tp-hero-bg"
                style={{ backgroundImage: `url(${item.bgImg})` }}
              ></div>
            </div>
          </SwiperSlide>
        ))}
      </Swiper>
    </section>
  );
}
