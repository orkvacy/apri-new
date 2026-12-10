import type { ReactNode } from "react";
import { Link } from "@/i18n/navigation";
import { classifyUrl } from "@/lib/menu";
import type { MenuItem } from "@/types/api";

type IProps = {
  item: Pick<MenuItem, "label" | "url" | "open_new_tab">;
  className?: string;
  children?: ReactNode;
};

/**
 * Renders one admin-managed menu entry: locale-aware Link for "/path", plain
 * <a> for http(s), and plain text for anything else (e.g. javascript:).
 */
export default function MenuLink({ item, className, children }: IProps) {
  const content = children ?? item.label;
  const kind = classifyUrl(item.url);
  const blank = item.open_new_tab
    ? { target: "_blank", rel: "noopener noreferrer" }
    : {};
  if (kind === "internal") {
    return (
      <Link href={item.url.trim()} className={className} {...blank}>
        {content}
      </Link>
    );
  }
  if (kind === "external") {
    return (
      <a href={item.url.trim()} className={className} {...blank}>
        {content}
      </a>
    );
  }
  return <span className={className}>{content}</span>;
}
