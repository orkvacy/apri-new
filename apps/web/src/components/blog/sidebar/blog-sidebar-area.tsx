import { getTranslations } from "next-intl/server";
import { Link } from "@/i18n/navigation";
import { SearchSvgTwo } from "@/components/svg";
import type { Category, PostListItem, Tag } from "@/types/api";
import { formatDate } from "@/lib/format";

type IProps = {
  locale?: string;
  categories?: Category[];
  tags?: Tag[];
  recent?: PostListItem[];
  q?: string;
};

/** News sidebar: search, categories, recent posts and tags (all driven by the API). */
export default async function BlogSidebarArea({ locale = "id", categories = [], tags = [], recent = [], q }: IProps) {
  const t = await getTranslations("news");
  return (
    <div className="tp-sidebar-wrapper pl-55">
      <div className="tp-sidebar-widgets mb-50">
        <div className="tp-sidebar-content">
          <div className="tp-sidebar-search p-relative">
            <form action={`/${locale}/berita`} method="get" role="search">
              <input type="text" name="q" defaultValue={q ?? ""} placeholder={t("searchPlaceholder")} aria-label={t("searchPlaceholder")} />
              <button className="tp-sidebar-search-btn" type="submit" aria-label={t("searchPlaceholder")}>
                <span>
                  <SearchSvgTwo />
                </span>
              </button>
            </form>
          </div>
        </div>
      </div>
      {categories.length > 0 && (
        <div className="tp-sidebar-widget mb-50">
          <div className="tp-sidebar-content">
            <h5 className="tp-sidebar-widget-title">{t("categories")}</h5>
            <ul>
              {categories.map((c) => (
                <li key={c.id}>
                  <Link href={`/berita?kategori=${c.slug}`}>{c.name}</Link>
                </li>
              ))}
            </ul>
          </div>
        </div>
      )}
      {recent.length > 0 && (
        <div className="tp-sidebar-widget mb-50">
          <h5 className="tp-sidebar-widget-title">{t("recent")}</h5>
          {recent.map((post, i) => (
            <div key={post.id} className="tp-recent-post-content">
              {post.category && (
                <span className={`tp-recent-post-span ${i === 1 ? "gray" : i === 2 ? "yellow" : ""}`}>{post.category.name}</span>
              )}
              <h5 className="tp-recent-post-title">
                <Link href={`/berita/${post.slug}`}>{post.title}</Link>
              </h5>
              <div className="tp-recent-post-tag">
                <span>{formatDate(post.published_at, locale)}</span>
              </div>
            </div>
          ))}
        </div>
      )}
      {tags.length > 0 && (
        <div className="tp-sidebar-widget mb-50">
          <div className="tp-sidebar-content">
            <h5 className="tp-sidebar-widget-title">{t("tags")}</h5>
            <div className="tagcloud">
              {tags.map((tag) => (
                <Link key={tag.id} href={`/berita?tag=${tag.slug}`}>{tag.name}</Link>
              ))}
            </div>
          </div>
        </div>
      )}
    </div>
  );
}
