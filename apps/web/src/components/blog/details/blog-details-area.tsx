import { getTranslations } from "next-intl/server";
import { Link } from "@/i18n/navigation";
import BlogSidebarArea from "@/components/blog/sidebar/blog-sidebar-area";
import MediaImage from "@/components/site/media-image";
import SafeHtml from "@/components/site/safe-html";
import type { Category, Post, PostListItem, Tag } from "@/types/api";
import { formatDate } from "@/lib/format";

type IProps = {
  post: Post;
  locale: string;
  categories: Category[];
  tags: Tag[];
  recent: PostListItem[];
};

export default async function BlogDetailsArea({ post, locale, categories, tags, recent }: IProps) {
  const t = await getTranslations("news");
  return (
    <section className="tp-blog-details-p p-relative pt-80 pb-120">
      <div className="container">
        <div className="row">
          <div className="col-lg-12">
            <div className="tp-blog-details-wrap">
              {post.category && (
                <div className="tp-blog-stories-tag-wrap">
                  <Link href={`/berita?kategori=${post.category.slug}`}>{post.category.name}</Link>
                </div>
              )}
              <h1 className="tp-blog-details-title">{post.title}</h1>
              <div className="tp-blog-details-user d-flex justify-content-between">
                <div className="tp-blog-details-user-box">
                  {post.author && (
                    <span>
                      {t("by")} <Link href={`/berita?penulis=${post.author.slug}`}>{post.author.name}</Link>
                    </span>
                  )}
                  <span>{formatDate(post.published_at, locale)}</span>
                  {post.reading_time > 0 && <span>{t("minutesRead", { count: post.reading_time })}</span>}
                </div>
              </div>
            </div>
            {post.featured_image && (
              <div className="tp-blog-details-thumb mb-80">
                <MediaImage src={post.featured_image} alt={post.title} width={1200} height={600} style={{ width: "100%" }} />
              </div>
            )}
          </div>
          <div className="col-lg-8">
            <div className="tp-postbox-wrapper">
              <SafeHtml className="tp-postbox-details-text" html={post.content_html} />
              {post.tags.length > 0 && (
                <div className="tp-postbox-details-share mb-50">
                  <div className="tagcloud tp-postbox-details-tag">
                    {post.tags.map((tag) => (
                      <Link key={tag.id} href={`/berita?tag=${tag.slug}`}>{tag.name}</Link>
                    ))}
                  </div>
                </div>
              )}
            </div>
          </div>
          <div className="col-lg-4">
            <BlogSidebarArea locale={locale} categories={categories} tags={tags} recent={recent} />
          </div>
        </div>
      </div>
    </section>
  );
}
