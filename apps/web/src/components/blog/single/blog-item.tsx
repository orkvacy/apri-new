import { AuthorSvg, ClockSvg, NextArrow } from "@/components/svg";
import { Link } from "@/i18n/navigation";
import MediaImage from "@/components/site/media-image";
import type { PostListItem } from "@/types/api";
import { formatDate } from "@/lib/format";

type IProps = { post: PostListItem; locale: string };

export default function BlogItem({ post, locale }: IProps) {
  const href = `/berita/${post.slug}`;
  return (
    <div className="tp-blog-item text-center mb-40 wow fadeInLeft" data-wow-delay=".4s">
      {post.featured_image && (
        <div className="tp-blog-thumb fix">
          <Link href={href}>
            <MediaImage src={post.featured_image} alt={post.title} width={559} height={350} />
          </Link>
        </div>
      )}
      <div className="tp-blog-content">
        {post.category && <span className="tp-blog-tag">{post.category.name}</span>}
        <h4 className="tp-blog-title">
          <Link href={href}>{post.title}</Link>
        </h4>
        <div className="tp-blog-meta">
          {post.author && (
            <span>
              <span>
                <AuthorSvg />
                {post.author.name}
              </span>
            </span>
          )}
          <span>
            <span>
              <ClockSvg />
              {formatDate(post.published_at, locale)}
            </span>
          </span>
        </div>
        <div className="tp-blog-btn">
          <Link href={href} aria-label={post.title}>
            <span className="tp-blog-btn-bg blog-btn-bg"></span>
            <span className="tp-blog-btn-border blog-btn-border"></span>
            <span className="icon">
              <NextArrow />
            </span>
          </Link>
        </div>
      </div>
    </div>
  );
}
