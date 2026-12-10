import { getTranslations } from "next-intl/server";
import { Link } from "@/i18n/navigation";
import Image from "next/image";
import { UpArrowTwo } from "@/components/svg";
import { mediaUrl } from "@/lib/media";
import MediaImage from "./media-image";
import type { DirectoryConfig, Rec } from "@/lib/directory";
import { formatDate } from "@/lib/format";

type IProps = { cfg: DirectoryConfig; item: Rec; locale: string };

function show(item: Rec, field: string, locale: string): string {
  const v = item[field];
  if (typeof v !== "string" || !v) return "";
  return field === "event_date" ? formatDate(v, locale) : v;
}

/** Member card (Acadia leadership/instructor item markup). */
async function MemberCard({ item }: { item: Rec }) {
  const c = await getTranslations("common");
  const href = `/anggota/${item.slug}`;
  const name = String(item.name ?? "");
  const image = mediaUrl(item.avatar_image as string | null) ?? "/assets/img/leadership/leadership-thumb-1.jpg";
  return (
    <div className="tp-leadership-item mb-55">
      <div className="tp-leadership-thumb instructor p-relative">
        <Image src={image} alt={name} width={282} height={340} style={{ height: "auto" }} unoptimized />
        <div className="tp-leadership-hover-box d-flex justify-content-between align-items-center">
          <div className="tp-leadership-social"></div>
          <div className="tp-leadership-btn">
            <Link href={href} aria-label={name}>
              {c("detail")}
              <span>
                <UpArrowTwo />
              </span>
            </Link>
          </div>
        </div>
      </div>
      <div className="tp-leadership-content">
        {typeof item.role_title === "string" && item.role_title && <span>{item.role_title}</span>}
        <h4 className="tp-leadership-title">
          <Link href={href}>{name}</Link>
        </h4>
      </div>
    </div>
  );
}

/** Grid card for any directory resource (Acadia course-grid-item markup; members use the instructor card). */
export default async function DirectoryCard({ cfg, item, locale }: IProps) {
  if (cfg.key === "members") return <MemberCard item={item} />;
  const t = await getTranslations("fields");
  const href = `/${cfg.base}/${item.slug}`;
  const title = String(item[cfg.titleField] ?? "");
  const tag = show(item, cfg.tagField, locale);
  const image = item[cfg.imageField] as string | null;
  return (
    <div className="tp-course-grid-item d-flex mb-30">
      {image && (
        <div className="tp-course-grid-thumb">
          <Link href={href}>
            <MediaImage src={image} alt={title} width={230} height={320} />
          </Link>
        </div>
      )}
      <div className="tp-course-grid-content">
        {tag && (
          <div className="tp-course-filter-tag mb-10">
            <span className="tag-span">{tag}</span>
          </div>
        )}
        <h4 className="tp-course-grid-title">
          <Link href={href}>{title}</Link>
        </h4>
        <div className="tp-course-meta d-block">
          {cfg.cardFields.map((f) => {
            const v = show(item, f, locale);
            return v ? (
              <span key={f} className="d-block mb-5" title={t(f)}>{v}</span>
            ) : null;
          })}
        </div>
      </div>
    </div>
  );
}
