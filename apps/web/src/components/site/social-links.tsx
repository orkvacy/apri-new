import { safeExternalUrl } from "@/lib/menu";

const ICONS: Record<string, string> = {
  facebook: "fa-brands fa-facebook-f",
  instagram: "fa-brands fa-instagram",
  twitter: "fa-brands fa-twitter",
  x: "fa-brands fa-x-twitter",
  linkedin: "fa-brands fa-linkedin-in",
  youtube: "fa-brands fa-youtube",
  tiktok: "fa-brands fa-tiktok",
  telegram: "fa-brands fa-telegram",
  whatsapp: "fa-brands fa-whatsapp",
  github: "fa-brands fa-github",
};

type IProps = {
  links: Record<string, string> | null | undefined;
  /** wrap each anchor in this element (e.g. "li") */
  wrap?: "li";
  className?: string;
};

/** Social icons from settings.social_links; non-http(s) URLs are dropped. */
export default function SocialLinks({ links, wrap, className }: IProps) {
  return (
    <>
      {Object.entries(links ?? {}).map(([name, raw]) => {
        const href = safeExternalUrl(raw);
        if (!href) return null;
        const a = (
          <a
            key={name}
            className={className}
            href={href}
            target="_blank"
            rel="noopener noreferrer"
            aria-label={name}
          >
            <i className={ICONS[name.toLowerCase()] ?? "fa-solid fa-link"}></i>
          </a>
        );
        return wrap === "li" ? <li key={name}>{a}</li> : a;
      })}
    </>
  );
}
