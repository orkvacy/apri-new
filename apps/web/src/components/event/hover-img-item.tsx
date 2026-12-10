"use client";

import useHoverReveal from "@/hooks/use-hover-reveal";
import { Link } from "@/i18n/navigation";

type IProps = {
  title: string;
  img?: string | null;
  href: string;
};

export default function HoverImgItem({ img, title, href }: IProps) {
    const { handleMouseMove } = useHoverReveal();
  
    return (
      <>
        <Link
          className="tp-img-reveal tp-img-reveal-item"
          href={href}
          data-fx="1"
          onMouseMove={handleMouseMove}
        >
          {title}
  
          {img && (
            <div
              className="tp-hover-reveal-bg"
              style={{ backgroundImage: `url(${img})` }}
            ></div>
          )}
        </Link>
      </>
    );
  }
