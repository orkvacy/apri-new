import { safeExternalUrl } from "@/lib/menu";
import { mediaUrl } from "@/lib/media";

type IProps = { href: string | null | undefined; label: string; kind?: "url" | "file"; className?: string };

/** Link to an admin-provided URL or uploaded file. Only http(s) (or /media paths) render; opens in a new tab safely. */
export default function ExternalButton({ href, label, kind = "url", className = "tp-btn-inner w-100 text-center mb-15" }: IProps) {
  const url = kind === "file" ? mediaUrl(href) : safeExternalUrl(href);
  if (!url) return null;
  return (
    <a className={`${className} d-block`} href={url} target="_blank" rel="noopener noreferrer">
      {label}
    </a>
  );
}
