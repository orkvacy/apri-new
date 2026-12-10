import { getTranslations } from "next-intl/server";
import { Link } from "@/i18n/navigation";
import { NextArrowThree, PrevArrowThree } from "@/components/svg";

type IProps = {
  page: number;
  perPage: number;
  total: number;
  hrefFor: (page: number) => string;
};

/** Server-rendered pagination (links, no JS). Uses the Acadia pagination markup. */
export default async function Pager({ page, perPage, total, hrefFor }: IProps) {
  const pages = Math.max(1, Math.ceil(total / perPage));
  if (pages <= 1) return null;
  const t = await getTranslations("common");
  const nums: number[] = [];
  for (let p = Math.max(1, page - 2); p <= Math.min(pages, page + 2); p++) nums.push(p);
  return (
    <div className="tp-event-inner-pagination tp-postbox-item-pagination">
      <div className="tp-dashboard-pagination">
        <div className="tp-pagination">
          <nav>
            <ul className="justify-content-center">
              {page > 1 && (
                <li className="previous">
                  <Link href={hrefFor(page - 1)} rel="prev" aria-label={t("previous")}><PrevArrowThree /></Link>
                </li>
              )}
              {nums.map((p) => (
                <li key={p} className={p === page ? "current" : ""}>
                  <Link href={hrefFor(p)} aria-current={p === page ? "page" : undefined}>{p}</Link>
                </li>
              ))}
              {page < pages && (
                <li className="next">
                  <Link href={hrefFor(page + 1)} rel="next" aria-label={t("next")}><NextArrowThree /></Link>
                </li>
              )}
            </ul>
          </nav>
        </div>
      </div>
    </div>
  );
}
