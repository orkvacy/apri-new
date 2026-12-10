"use client";
import { Link } from "@/i18n/navigation";
import type { Member } from "@/types/api";
import { mediaUrl } from "@/lib/media";
import { safeExternalUrl } from "@/lib/menu";
import Image from "next/image";
import { Swiper, SwiperSlide } from "swiper/react";
import { Navigation } from "swiper/modules";
import { PlusSvg } from "../../svg";

const slider_options = {
  slidesPerView: 4,
  spaceBetween: 30,
  loop: true,
  autoplay: {
    delay: 5000,
  },
  navigation: {
    nextEl: ".tp-team-2-next",
    prevEl: ".tp-team-2-prev",
  },
  breakpoints: {
    "1200": {
      slidesPerView: 4,
    },
    "992": {
      slidesPerView: 3,
    },
    "768": {
      slidesPerView: 2,
    },
    "576": {
      slidesPerView: 2,
    },
    "0": {
      slidesPerView: 1,
    },
  },
};

export default function TeamSlider({ members }: { members: Member[] }) {
  const slider = { ...slider_options, loop: members.length > 4 };
  return (
    <Swiper
      {...slider}
      modules={[Navigation]}
      className="swiper tp-team-2-active wow fadeInUp"
      data-wow-delay=".5s"
    >
      {members.map((item) => {
        const profile = safeExternalUrl(item.profile_url);
        return (
          <SwiperSlide key={item.id}>
            <div className="tp-team-2-item">
              <div className="tp-team-2-bg"></div>
              {profile && (
                <div className="tp-team-2-social">
                  <span className="tp-team-2-social-wrap">
                    <PlusSvg />
                  </span>
                  <div className="tp-team-2-social-icon">
                    <a href={profile} target="_blank" rel="noopener noreferrer"><i className="fa-solid fa-link"></i></a>
                  </div>
                </div>
              )}
              <div className="tp-team-2-thumb">
                <Image
                  src={mediaUrl(item.avatar_image) ?? "/assets/img/team/team-2-thumb-1.png"}
                  alt={item.name}
                  width={250}
                  height={372}
                  style={{ height: "auto" }}
                  unoptimized
                />
              </div>
              <div className="tp-team-2-content">
                <h4 className="tp-team-2-title">
                  <Link href={`/anggota/${item.slug}`}>{item.name}</Link>
                </h4>
                {item.role_title && <span>{item.role_title}</span>}
              </div>
            </div>
          </SwiperSlide>
        );
      })}
    </Swiper>
  );
}
