// 08 load: the back office. People look at the newest orders (and click "older" a few times), and
// people jump to a day last spring (and click "older" twice). 6 of each per second, for 60 s.
import http from "k6/http";
import { Counter, Trend } from "k6/metrics";

const failed = new Counter("failed_requests");  // 5xx or no answer within 10 s
const first = new Trend("first_pages_ms");      // the newest pages
const deep = new Trend("deep_pages_ms");        // pages from a year and a half ago
const B = __ENV.BASE_URL;

export const options = {
  summaryTrendStats: ["avg", "p(50)", "p(95)", "p(99)", "max"],
  scenarios: {
    recent: { executor: "constant-arrival-rate", rate: 6, timeUnit: "1s", duration: "60s",
              preAllocatedVUs: 20, maxVUs: 300, exec: "recent" },
    spring: { executor: "constant-arrival-rate", rate: 6, timeUnit: "1s", duration: "60s",
              preAllocatedVUs: 20, maxVUs: 300, exec: "spring" },
  },
};

function walk(url, clicks, trend) {
  for (let i = 0; i <= clicks; i++) {
    const r = http.get(url, { timeout: "10s", tags: { name: "/admin/orders" } });
    trend.add(r.timings.duration);  // a timed-out page counts too, as the time it was waited for
    if (r.status === 0 || r.status >= 500) { failed.add(1); return; }
    const next = r.json("next");
    if (!next) return;
    url = `${B}/admin/orders?after=${encodeURIComponent(next)}`;
  }
}

export function recent() { walk(`${B}/admin/orders`, 4, first); }

export function spring() {
  const day = new Date(Date.UTC(2025, 2, 1) + Math.floor(Math.random() * 90) * 86400000).toISOString().slice(0, 10);
  walk(`${B}/admin/orders?from=${day}`, 2, deep);
}

export function handleSummary(data) {
  return { "/out/summary.json": JSON.stringify(data) };
}
