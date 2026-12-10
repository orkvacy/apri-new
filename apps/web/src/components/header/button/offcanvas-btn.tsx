'use client'
import React, { useEffect, useState } from "react";
import { createPortal } from "react-dom";
import { useTranslations } from "next-intl";
import OffcanvasArea from "@/components/sidebar/offcanvas/offcanvas-area";
import { fallbackSettings } from "@/lib/settings-fallback";
import type { MenuItem, Settings } from "@/types/api";

type Props = {
   menu?: MenuItem[];
   settings?: Settings;
   offcanvas_cls?: string;
   /** legacy Acadia headers only: renders the dummy template menu */
   offcanvas_menu_2?: boolean;
   children?: React.ReactNode;
};

export default function OffcanvasButton({ menu = [], settings = fallbackSettings, offcanvas_cls = '', offcanvas_menu_2 = false, children }: Props) {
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
            {children ? children : <i className="fa-solid fa-bars"></i>}
         </button>

         {target && createPortal(
            <OffcanvasArea
               openOffCanvas={isOpenOffcanvas}
               onHandleOffCanvas={handleOffcanvasToggle}
               offcanvas_cls={offcanvas_cls}
               menu={menu}
               settings={settings}
               offcanvas_menu_2={offcanvas_menu_2}
            />,
            target
         )}
      </>
   );
}
