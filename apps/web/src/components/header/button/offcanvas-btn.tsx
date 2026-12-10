'use client'
import React, { useEffect, useState } from "react";
import { createPortal } from "react-dom";
import { useTranslations } from "next-intl";
import OffcanvasArea from "@/components/sidebar/offcanvas/offcanvas-area";
import type { MenuItem, Settings } from "@/types/api";

type Props = { menu: MenuItem[]; settings: Settings; offcanvas_cls?: string };

export default function OffcanvasButton({ menu, settings, offcanvas_cls = '' }: Props) {
   const t = useTranslations("nav");
   const [isOpenOffcanvas, setIsOpenOffcanvas] = useState(false);
   const [target, setTarget] = useState<HTMLElement | null>(null);

   useEffect(() => {
      // eslint-disable-next-line react-hooks/set-state-in-effect -- DOM node only exists after mount
      setTarget(document.getElementById("offcanvas-sidebar"));
   }, []);

   const handleOffcanvasToggle = () => {
      setIsOpenOffcanvas(!isOpenOffcanvas);
   };

   return (
      <>
         <button onClick={handleOffcanvasToggle} className="offcanvas-open-btn" aria-label={t("openMenu")}>
            <i className="fa-solid fa-bars"></i>
         </button>

         {target && createPortal(
            <OffcanvasArea
               openOffCanvas={isOpenOffcanvas}
               onHandleOffCanvas={handleOffcanvasToggle}
               offcanvas_cls={offcanvas_cls}
               menu={menu}
               settings={settings}
            />,
            target
         )}
      </>
   );
}
