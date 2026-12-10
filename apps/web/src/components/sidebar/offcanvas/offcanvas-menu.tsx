"use client";
import { useState } from "react";
import MenuLink from "@/components/site/menu-link";
import type { MenuItem } from "@/types/api";

type IProps = { menu: MenuItem[] };

/** Mobile menu: same API menu as the desktop navigation. */
export default function OffcanvasMenu({ menu }: IProps) {
  const [open, setOpen] = useState<string>("");
  const toggle = (key: string) => setOpen(open === key ? "" : key);
  return (
    <div className="tp-main-menu-mobile d-xl-none">
      <nav className="tp-main-menu-content">
        <ul className="dropdown-opened">
          {menu.map((it, i) => {
            const key = `${it.url}-${i}`;
            const hasChildren = it.children.length > 0;
            const isOpen = open === key;
            return (
              <li
                key={key}
                className={`${hasChildren ? "has-dropdown" : ""} ${isOpen ? "dropdown-opened expanded" : ""}`}
              >
                <MenuLink item={it}>
                  {it.label}
                </MenuLink>
                {hasChildren && (
                  <>
                    <button
                      type="button"
                      aria-label={it.label}
                      aria-expanded={isOpen}
                      onClick={() => toggle(key)}
                      className={`dropdown-toggle-btn ${isOpen ? "dropdown-opened" : ""}`}
                    ></button>
                    <ul className="tp-submenu" style={{ display: isOpen ? "block" : "none" }}>
                      {it.children.map((c, j) => (
                        <li key={`${c.url}-${j}`}>
                          <MenuLink item={c} />
                        </li>
                      ))}
                    </ul>
                  </>
                )}
              </li>
            );
          })}
        </ul>
      </nav>
    </div>
  );
}
