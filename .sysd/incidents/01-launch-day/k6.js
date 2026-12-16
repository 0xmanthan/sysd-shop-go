// 01 load: launch-day traffic on product pages, ramping to 300 requests/second.
import http from "k6/http";
import { Counter } from "k6/metrics";

const failed = new Counter("failed_requests"); // 5xx or no answer within 3 s
const RATE = Number(__ENV.RATE || 300);

export const options = {
  discardResponseBodies: true,
  summaryTrendStats: ["avg", "p(50)", "p(95)", "p(99)", "max"],
  scenarios: {
    launch: {
      executor: "ramping-arrival-rate", startRate: 20, timeUnit: "1s",
      preAllocatedVUs: 200, maxVUs: 2000,
      stages: [{ target: RATE, duration: "20s" }, { target: RATE, duration: "40s" }],
    },
  },
};

export default function () {
  const id = 1 + Math.floor(Math.random() * 10000);
  const r = http.get(`${__ENV.BASE_URL}/products/${id}`, { timeout: "3s", tags: { name: "/products/:id" } });
  if (r.status === 0 || r.status >= 500) failed.add(1);
}

export function handleSummary(data) {
  return { "/out/summary.json": JSON.stringify(data) };
}
