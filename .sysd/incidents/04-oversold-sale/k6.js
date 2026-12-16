// 04 load: three flash drops. At 5 s, 25 s and 45 s a sale item goes live (100 units) and 500 buyers
// hit "buy" within 4 seconds. All the time, other shoppers buy normal products at 40 a second.
import http from "k6/http";
import { Counter, Trend } from "k6/metrics";

const failed = new Counter("failed_requests");   // 5xx or no answer within 5 s
const other = new Trend("other_checkout_ms");    // checkout time for normal products (not the sale)
const B = __ENV.BASE_URL;
const H = { headers: { "content-type": "application/json" }, timeout: "5s" };

const drop = (product, start) => ({
  executor: "constant-arrival-rate", rate: 125, timeUnit: "1s", duration: "4s", startTime: start,
  preAllocatedVUs: 500, maxVUs: 1000, exec: "sale", env: { PRODUCT: String(product) },
});

export const options = {
  discardResponseBodies: true,
  summaryTrendStats: ["avg", "p(50)", "p(95)", "p(99)", "max"],
  scenarios: {
    drop1: drop(1, "5s"), drop2: drop(2, "25s"), drop3: drop(3, "45s"),
    shoppers: { executor: "constant-arrival-rate", rate: 40, timeUnit: "1s", duration: "60s",
                preAllocatedVUs: 50, maxVUs: 400, exec: "shopper" },
  },
};

function buy(product, tag) {
  const user = 1 + Math.floor(Math.random() * 5000);
  const r = http.post(`${B}/checkout`, JSON.stringify({ user_id: user, product_id: product }), { ...H, tags: { name: tag } });
  if (r.status === 0 || r.status >= 500) failed.add(1);
  return r;
}

export function sale() { buy(Number(__ENV.PRODUCT), "sale"); }

export function shopper() {
  const r = buy(4 + Math.floor(Math.random() * 997), "shopper");
  if (r.status === 201) other.add(r.timings.duration);
}

export function handleSummary(data) {
  return { "/out/summary.json": JSON.stringify(data) };
}
