import { Link } from "@/i18n/navigation";
import MediaImage from "@/components/site/media-image";
import type { PostListItem } from "@/types/api";
import { formatDate } from "@/lib/format";

import Image from "next/image";
import type { IBlogDT } from "@/types/blog-d-t";

/** API-driven (`post`) or legacy template data (`blog`, kept for unused Acadia components). */
type IProps = { post?: PostListItem; locale?: string; blog?: IBlogDT };

export default function BlogStoriesItem({ post, locale = "id", blog }: IProps) {
  if (!post && blog) {
    return (
      <div className="tp-blog-stories-item p-relative mb-50">
        <div className="tp-blog-stories-thumb">
          <Link href={`/berita/${blog.id}`}>
            <Image src={blog.img} width={384} height={220} alt={blog.title} />
          </Link>
        </div>
        <div className="tp-blog-stories-content">
          <div className="tp-blog-stories-tag-wrap d-flex">
            <span>{blog.tag}</span>
            <span>{blog.date}</span>
          </div>
          <h4 className="tp-blog-stories-title">
            <Link href={`/berita/${blog.id}`}>{blog.title}</Link>
          </h4>
          <div className="tp-blog-stories-user-box d-flex align-items-center">
            <span>{blog.author}</span>
          </div>
        </div>
      </div>
    );
  }
  if (!post) return null;
  const href = `/berita/${post.slug}`;
  return (
    <div className="tp-blog-stories-item p-relative mb-50">
      {post.featured_image && (
        <div className="tp-blog-stories-thumb">
          <Link href={href}>
            <MediaImage src={post.featured_image} width={384} height={220} alt={post.title} />
          </Link>
        </div>
      )}
      <div className="tp-blog-stories-content">
        <div className="tp-blog-stories-tag-wrap d-flex">
          {post.category && <Link href={`/berita?kategori=${post.category.slug}`}>{post.category.name}</Link>}
          <span>{formatDate(post.published_at, locale)}</span>
        </div>
        <h4 className="tp-blog-stories-title">
          <Link href={href}>{post.title}</Link>
        </h4>
        {post.author && (
          <div className="tp-blog-stories-user-box d-flex align-items-center">
            <span>{post.author.name}</span>
          </div>
        )}
      </div>
    </div>
  );
}
