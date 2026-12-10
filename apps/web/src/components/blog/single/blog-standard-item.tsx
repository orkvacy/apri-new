import { getTranslations } from "next-intl/server";
import { Link } from "@/i18n/navigation";
import { RightArrowSeven } from "@/components/svg";
import MediaImage from "@/components/site/media-image";
import type { PostListItem } from "@/types/api";
import { formatDate } from "@/lib/format";

type IProps = { post: PostListItem; locale: string };

export default async function BlogStandardItem({ post, locale }: IProps) {
  const t = await getTranslations("news");
  const href = `/berita/${post.slug}`;
  return (
    <div className="tp-postbox-item p-relative mb-40">
      {post.featured_image && (
        <div className="tp-postbox-thumb">
          <Link href={href}>
            <MediaImage src={post.featured_image} alt={post.title} width={793} height={420} />
          </Link>
        </div>
      )}
      <div className="tp-postbox-content">
        <div className="tp-blog-stories-tag-wrap d-flex">
          {post.category && <Link href={`/berita?kategori=${post.category.slug}`}>{post.category.name}</Link>}
          <span>{formatDate(post.published_at, locale)}</span>
        </div>
        <h3 className="tp-postbox-title">
          <Link href={href}>{post.title}</Link>
        </h3>
        {post.excerpt && <p>{post.excerpt}</p>}
        <div className="tp-postbox-btn-box d-flex align-items-center justify-content-between">
          <div className="tp-postbox-btn">
            <Link href={href}>
              {t("readMore")}{" "}
              <span>
                <RightArrowSeven />
              </span>
            </Link>
          </div>
          {post.author && (
            <Link href={`/berita?penulis=${post.author.slug}`}>
              {t("by")} {post.author.name}
            </Link>
          )}
        </div>
      </div>
    </div>
  );
}
