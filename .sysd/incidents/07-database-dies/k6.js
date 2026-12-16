// 07 load: phones place orders at 50 a second for 60 s. At 20 s the primary database is killed;
// at about 26 s the replica takes over. A phone waits 3 s for an answer, then sends the same order
// again (same client_ref), up to 4 tries, waiting 1, 2, then 4 s between them. One more phone places an order every 100 ms
// to measure how long writes stop.
import http from "k6/http";
import { sleep } from "k6";
import { Counter, Trend } from "k6/metrics";

const gaveUp = new Counter("failed_orders");    // a phone tried 4 times and never got an answer
const acked = new Counter("acked_orders");      // a phone was told "order placed"
const gap = new Trend("write_gap_s");           // longest time with no successful order
const B = __ENV.BASE_URL;
const RUN = Date.now().toString(36);
const H = { headers: { "content-type": "application/json" }, timeout: "3s", tags: { name: "/checkout" } };

export const options = {
  discardResponseBodies: true,
  summaryTrendStats: ["avg", "p(50)", "p(95)", "p(99)", "max"],
  scenarios: {
    phones: { executor: "constant-arrival-rate", rate: 50, timeUnit: "1s", duration: "60s",
              preAllocatedVUs: 100, maxVUs: 1000, exec: "phone" },
    pulse:  { executor: "per-vu-iterations", vus: 1, iterations: 1, maxDuration: "70s", exec: "pulse" },
  },
};

const order = (ref) => http.post(`${B}/checkout`, JSON.stringify({
  user_id: 1 + Math.floor(Math.random() * 1000), product_id: 1 + Math.floor(Math.random() * 1000), client_ref: ref }), H);

export function phone() {
  const ref = `${RUN}-${__VU}-${__ITER}`;
  for (let attempt = 1; attempt <= 4; attempt++) {
    const r = order(ref);
    if (r.status === 200 || r.status === 201) { acked.add(1); return; }
    if (attempt < 4) sleep(2 ** (attempt - 1));
  }
  gaveUp.add(1);
}

export function pulse() {
  const t0 = Date.now(); let last = t0, i = 0, worst = 0;
  while (Date.now() - t0 < 60000) {
    const r = order(`${RUN}-pulse-${i++}`);
    if (r.status === 200 || r.status === 201) { acked.add(1); worst = Math.max(worst, (Date.now() - last) / 1000); last = Date.now(); }
    sleep(0.1);
  }
  gap.add(Math.max(worst, (Date.now() - last) / 1000));
}

export function handleSummary(data) {
  return { "/out/summary.json": JSON.stringify(data) };
}
