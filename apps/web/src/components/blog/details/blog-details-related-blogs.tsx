import { getTranslations } from "next-intl/server";
import BlogStoriesItem from "../single/blog-stories-item";
import type { PostListItem } from "@/types/api";

type IProps = { posts: PostListItem[]; locale: string };

export default async function BlogDetailsRelatedBlogs({ posts, locale }: IProps) {
  if (posts.length === 0) return null;
  const t = await getTranslations("news");
  return (
    <section className="tp-postbox-details-bottom p-relative pt-90 pb-60">
      <div className="container">
        <div className="row">
          <div className="col-lg-12">
            <h3 className="tp-postbox-details-bottom-title">{t("relatedPosts")}</h3>
          </div>
          {posts.map((post) => (
            <div key={post.id} className="col-lg-4 col-md-6">
              <BlogStoriesItem post={post} locale={locale} />
            </div>
          ))}
        </div>
      </div>
    </section>
  );
}
