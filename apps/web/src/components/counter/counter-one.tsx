import React from "react";
import CounterItem from "./counter-item";

export type CounterEntry = { id: number; count: number; title: string };

export default function CounterOne({ items }: { items: CounterEntry[] }) {
  return (
    <section className="counter-area tp-counter-wrap mb-90">
      <div className="container">
        <div
          className="tp-counter-bg wow fadeInUp"
          data-wow-delay=".3s"
          data-background="assets/img/bg/counter-bg.jpg"
          style={{ backgroundImage: `url(/assets/img/bg/counter-bg.jpg)` }}
        >
          <div className="row">
            {items.map((item) => (
            <div key={item.id} className="col-lg-3 col-md-6">
              <div className="tp-counter-item text-center">
                <h3 className="tp-counter-count mb-10">
                  <CounterItem min={0} max={item.count}/>
                </h3>
                <p>{item.title}</p>
              </div>
            </div>
            ))}
          </div>
        </div>
      </div>
    </section>
  );
}
