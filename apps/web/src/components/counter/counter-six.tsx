import CounterItem from "./counter-item";

export type CounterSixEntry = { endValue: number; label: string };

export default function CounterSix({ items }: { items: CounterSixEntry[] }) {
  return (
    <section
      className="tp-instructor-counter-area p-relative tp-instructor-bg fix"
      data-background="assets/img/instructor/instructor-bg.jpg"
      style={{
        backgroundImage: "url(/assets/img/instructor/instructor-bg.jpg)",
      }}
    >
      <div className="container">
        <div className="row">
          {items.map((item, index) => (
            <div key={index} className="col-lg-3 col-sm-6">
              <div className="tp-instructor-counter-item text-center">
                <h3 className="tp-counter-count mb-10">
                  <CounterItem min={0} max={item.endValue} />
                </h3>
                <p>{item.label}</p>
              </div>
            </div>
          ))}
        </div>
      </div>
    </section>
  );
}
