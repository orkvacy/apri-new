import { getTranslations } from "next-intl/server";
import DetailBreadcrumb from "./detail-breadcrumb";
import SafeHtml from "./safe-html";
import MediaImage from "./media-image";
import ExternalButton from "./external-button";
import type { DirectoryConfig, Rec } from "@/lib/directory";
import { formatDate } from "@/lib/format";

type IProps = { cfg: DirectoryConfig; item: Rec; locale: string };

function text(item: Rec, field: string, locale: string): string {
  const v = item[field];
  if (typeof v !== "string" || !v) return "";
  return field === "event_date" ? formatDate(v, locale) : v;
}

/** Shared detail page (Acadia event-details layout) for journals, researches, activities, collaborations and members. */
export default async function DirectoryDetail({ cfg, item, locale }: IProps) {
  const t = await getTranslations(cfg.ns);
  const f = await getTranslations("fields");
  const c = await getTranslations("common");
  const title = String(item[cfg.titleField] ?? "");
  const image = item[cfg.imageField] as string | null;
  const rows = cfg.rows.map((field) => ({ field, value: text(item, field, locale) })).filter((r) => r.value);
  const lists = cfg.lists
    .map((field) => ({ field, values: (Array.isArray(item[field]) ? (item[field] as unknown[]) : []).filter((x): x is string => typeof x === "string" && !!x) }))
    .filter((l) => l.values.length > 0);
  const contacts = cfg.contacts.map((field) => ({ field, value: text(item, field, locale) })).filter((r) => r.value);
  const hasAction = cfg.links.some((k) => item[k]) || cfg.docs.some((k) => item[k]);
  return (
    <main>
      <DetailBreadcrumb parentLabel={t("title")} parentHref={`/${cfg.base}`} title={title} />
      <section className="tp-event-details-area pt-80 pb-70">
        <div className="container">
          <div className="row">
            <div className="col-lg-8">
              <div className="tp-event-details-wrapper">
                <div className="tp-event-details-about">
                  <h1 className="tp-event-details-title">{title}</h1>
                  {image && (
                    <div className="mb-30">
                      <MediaImage src={image} alt={title} width={760} height={420} style={{ maxWidth: "100%" }} />
                    </div>
                  )}
                  <SafeHtml html={item[cfg.descField] as string | null} />
                </div>
                {lists.map((l) => (
                  <div key={l.field} className="tp-event-details-cover">
                    <h3 className="tp-event-details-title">{f(l.field)}</h3>
                    <div className="tagcloud">
                      {l.values.map((v) => (
                        <span key={v} className="me-2">{v}</span>
                      ))}
                    </div>
                  </div>
                ))}
              </div>
            </div>
            <div className="col-lg-4">
              <div className="tp-event-details-box">
                <div className="tp-event-details-details">
                  <h4 className="tp-event-details-box-title">{c("detail")}</h4>
                  {rows.map((r) => (
                    <div key={r.field} className="tp-event-details-list d-flex align-items-center justify-content-between">
                      <h5>{f(r.field)}</h5>
                      <span>{r.value}</span>
                    </div>
                  ))}
                  {contacts.map((r) => (
                    <div key={r.field} className="tp-event-details-list d-flex align-items-center justify-content-between">
                      <h5>{f(r.field)}</h5>
                      <span>
                        {r.field === "contact_email" ? <a href={`mailto:${r.value}`}>{r.value}</a> : r.value}
                      </span>
                    </div>
                  ))}
                </div>
                {hasAction && (
                  <div className="tp-event-details-ticket">
                    {cfg.links.map((k) => (
                      <ExternalButton key={k} href={item[k] as string | null} label={f(k)} />
                    ))}
                    {cfg.docs.map((k) => (
                      <ExternalButton key={k} href={item[k] as string | null} kind="file" label={f(k)} />
                    ))}
                  </div>
                )}
              </div>
            </div>
          </div>
        </div>
      </section>
    </main>
  );
}
