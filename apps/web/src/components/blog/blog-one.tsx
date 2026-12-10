import { ShapeLineTwo } from "../svg";
import BlogItem from "./single/blog-item";
import type { PostListItem } from "@/types/api";

type IProps = { posts: PostListItem[]; subtitle: string; title: string; locale: string };

export default function BlogOne({ posts, subtitle, title, locale }: IProps) {
  return (
    <section className="blog-area grey-bg pt-110 pb-95">
      <div className="container">
        <div className="row justify-content-center">
          <div className="col-lg-8">
            <div className="tp-event-section text-center mb-60 wow fadeInUp" data-wow-delay=".2s">
              <div className="tp-section">
                <h5 className="tp-section-subtitle">{subtitle}</h5>
                <h3 className="tp-section-2-title">
                  <span>
                    {title}
                    <ShapeLineTwo />
                  </span>
                </h3>
              </div>
            </div>
          </div>
        </div>
        <div className="row">
          {posts.map((post) => (
            <div key={post.id} className="col-lg-6">
              <BlogItem post={post} locale={locale} />
            </div>
          ))}
        </div>
      </div>
    </section>
  );
}
