import BlogSidebarArea from "./sidebar/blog-sidebar-area";
import BlogStandardItem from "./single/blog-standard-item";
import Pager from "../site/pager";
import { getTranslations } from "next-intl/server";
import type { Category, PostListItem, Tag } from "@/types/api";

type IProps = {
  locale: string;
  posts: PostListItem[];
  page: number;
  perPage: number;
  total: number;
  hrefFor: (page: number) => string;
  categories: Category[];
  tags: Tag[];
  recent: PostListItem[];
  q?: string;
};

export default async function BlogStandardArea({ locale, posts, page, perPage, total, hrefFor, categories, tags, recent, q }: IProps) {
  const c = await getTranslations("common");
  return (
    <section className="tp-blog-standard-area p-relative pt-100 pb-120">
      <div className="container">
        <div className="row">
          <div className="col-lg-8">
            <div className="tp-postbox-wrapper">
              {posts.length === 0 && <p>{c("noResults")}</p>}
              {posts.map((post) => (
                <BlogStandardItem key={post.id} post={post} locale={locale} />
              ))}
            </div>
            <Pager page={page} perPage={perPage} total={total} hrefFor={hrefFor} />
          </div>
          <div className="col-lg-4">
            <BlogSidebarArea locale={locale} categories={categories} tags={tags} recent={recent} q={q} />
          </div>
        </div>
      </div>
    </section>
  );
}
