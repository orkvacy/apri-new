import React from "react";
import MenuLink from "@/components/site/menu-link";
import type { MenuItem } from "@/types/api";

type IProps = { menu: MenuItem[] };

function SubMenu({ items }: { items: MenuItem[] }) {
  return (
    <ul className="tp-submenu">
      {items.map((it, i) => (
        <li key={`${it.url}-${i}`} className={it.children.length ? "has-dropdown" : ""}>
          <MenuLink item={it} />
          {it.children.length > 0 && <SubMenu items={it.children} />}
        </li>
      ))}
    </ul>
  );
}

/** Desktop main menu rendered from the API menu (Acadia markup/classes). */
export default function NavMenus({ menu }: IProps) {
  return (
    <nav className="tp-main-menu-content">
      <ul>
        {menu.map((it, i) => (
          <li
            key={`${it.url}-${i}`}
            className={it.children.length ? "has-dropdown" : ""}
          >
            <MenuLink item={it} />
            {it.children.length > 0 && <SubMenu items={it.children} />}
          </li>
        ))}
      </ul>
    </nav>
  );
}
