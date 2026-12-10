import FaqItem from "./faq-item";
import type { Faq } from "@/types/api";

type IProps = { faqs: Faq[]; emptyLabel: string };

/** Acadia FAQ accordion fed by the API (single list, no student/instructor tabs). */
export default function FaqArea({ faqs, emptyLabel }: IProps) {
  return (
    <section className="tp-faq-area tp-faq-p pt-50 pb-120">
      <div className="container">
        <div className="row justify-content-center">
          <div className="col-lg-9">
            <div className="tp-faq-box">
              {faqs.length === 0 ? (
                <p className="text-center">{emptyLabel}</p>
              ) : (
                <div className="tpd-accordion">
                  <div className="accordion accordion-flush" id="faq-list">
                    {faqs.map((faq, i) => (
                      <FaqItem key={faq.id} faq={{ id: faq.id, question: faq.question, answer: faq.answer, active: i === 0 }} parentId="faq-list" />
                    ))}
                  </div>
                </div>
              )}
            </div>
          </div>
        </div>
      </div>
    </section>
  );
}
