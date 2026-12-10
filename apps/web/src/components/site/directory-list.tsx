import { getTranslations } from "next-intl/server";
import BreadcrumbOne from "@/components/breadcrumb/breadcrumb-one";
import DirectoryCard from "./directory-card";
import Pager from "./pager";
import { hrefWith, PER_PAGE, type DirectoryConfig, type DirectoryList as Data } from "@/lib/directory";

type IProps = { cfg: DirectoryConfig; data: Data; locale: string; page: number };

/** Shared list page for journals, researches, activities, collaborations and members: breadcrumb, search/filter form, grid, pager. */
export default async function DirectoryList({ cfg, data, locale, page }: IProps) {
  const t = await getTranslations(cfg.ns);
  const f = await getTranslations("fields");
  const c = await getTranslations("common");
  const path = `/${cfg.base}`;
  const hasFilter = !!data.q || data.filters.some((x) => x.value);
  return (
    <main>
      <BreadcrumbOne title={t("title")} subtitle={t("title")} />
      <section className="tp-event-inner-area tp-event-inner-p pt-100 pb-50">
        <div className="container">
          <form action={`/${locale}${path}`} method="get" className="row g-3 align-items-end mb-50" role="search">
            <div className="col-lg-4 col-md-6">
              <div className="tp-sidebar-search p-relative">
                <input type="text" name="q" defaultValue={data.q ?? ""} placeholder={c("search")} aria-label={c("search")} />
              </div>
            </div>
            {data.filters.map((flt) => (
              <div key={flt.param} className="col-lg-2 col-md-3 col-6">
                <select name={flt.param} defaultValue={flt.value ?? ""} aria-label={f(flt.field)} className="form-select">
                  <option value="">{f(flt.field)}: {c("all")}</option>
                  {flt.options.map((o) => (
                    <option key={o} value={o}>{o}</option>
                  ))}
                </select>
              </div>
            ))}
            <div className="col-auto">
              <button type="submit" className="tp-btn-inner">{c("filter")}</button>
              {hasFilter && (
                <a className="ms-3" href={`/${locale}${path}`}>{c("reset")}</a>
              )}
            </div>
          </form>
          {data.items.length === 0 ? (
            <p className="text-center pb-100">{c("noResults")}</p>
          ) : (
            <div className="row">
              {data.items.map((item) => (
                <div key={item.id} className={cfg.key === "members" ? "col-xl-3 col-lg-4 col-sm-6" : "col-xl-6"}>
                  <DirectoryCard cfg={cfg} item={item} locale={locale} />
                </div>
              ))}
            </div>
          )}
          <Pager page={page} perPage={PER_PAGE} total={data.meta.total} hrefFor={(p) => hrefWith(path, { ...data.active, page: p })} />
        </div>
      </section>
    </main>
  );
}
