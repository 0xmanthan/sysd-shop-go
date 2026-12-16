// 03 load: a product is on TV. 800 product-page views a second, 40% of them on product 1,
// the rest on products 2 to 100. Meanwhile a manager edits product 1's price every ~2 s,
// and the supplier's import changes product 7's price once, behind the app's back.
import http from "k6/http";
import { sleep } from "k6";
import { Counter, Trend } from "k6/metrics";

const failed = new Counter("failed_requests");        // 5xx or no answer within 3 s
const stale = new Counter("stale_reads");             // manager saved a price, then saw the old one
const importStale = new Trend("import_stale_seconds"); // how long product 7 showed the old price after the import
const RATE = Number(__ENV.RATE || 800);
const B = __ENV.BASE_URL;

export const options = {
  discardResponseBodies: true,
  summaryTrendStats: ["avg", "p(50)", "p(95)", "p(99)", "max"],
  scenarios: {
    shoppers: { executor: "constant-arrival-rate", rate: RATE, timeUnit: "1s", duration: "80s",
                preAllocatedVUs: 200, maxVUs: 2000, exec: "shopper" },
    manager:  { executor: "constant-vus", vus: 1, duration: "75s", startTime: "3s", exec: "manager" },
    supplier: { executor: "per-vu-iterations", vus: 1, iterations: 1, startTime: "2s", maxDuration: "70s", exec: "supplier" },
  },
};

function get(id, text) {
  const r = http.get(`${B}/products/${id}`, { timeout: "3s", tags: { name: "/products/:id" }, responseType: text ? "text" : "none" });
  if (r.status === 0 || r.status >= 500) { failed.add(1); return null; }
  return text ? JSON.parse(r.body).price_cents : r.status;
}

export function shopper() {
  get(Math.random() < 0.4 ? 1 : 2 + Math.floor(Math.random() * 99), false);
}

// Save a new price, then read the page right away and again half a second later. Both must show it.
export function manager() {
  const price = 1000 + Math.floor(Math.random() * 100000);
  const w = http.put(`${B}/products/1/price`, JSON.stringify({ price_cents: price }),
    { headers: { "content-type": "application/json" }, timeout: "3s", tags: { name: "PUT /products/:id/price" } });
  if (w.status !== 200) { failed.add(1); sleep(2); return; }
  for (const wait of [0, 0.5]) {
    sleep(wait);
    const seen = get(1, true);
    if (seen !== null && seen !== price) stale.add(1);
  }
  sleep(1.5);
}

// The supplier changes product 7's price in the database directly. How long until the page shows it?
export function supplier() {
  const price = 2000 + Math.floor(Math.random() * 100000);
  http.post(`${B}/internal/import-price`, JSON.stringify({ id: 7, price_cents: price }),
    { headers: { "content-type": "application/json" }, timeout: "3s" });
  const t0 = Date.now();
  while ((Date.now() - t0) / 1000 < 60) {
    if (get(7, true) === price) { importStale.add((Date.now() - t0) / 1000); return; }
    sleep(0.5);
  }
  importStale.add(60);
}

export function handleSummary(data) {
  return { "/out/summary.json": JSON.stringify(data) };
}
