// 02 load: people opening "My orders", ramping to 50 requests/second.
import http from "k6/http";
import { Counter } from "k6/metrics";

const failed = new Counter("failed_requests"); // 5xx or no answer within 3 s
const RATE = Number(__ENV.RATE || 50);

export const options = {
  discardResponseBodies: true,
  summaryTrendStats: ["avg", "p(50)", "p(95)", "p(99)", "max"],
  scenarios: {
    orders: {
      executor: "ramping-arrival-rate", startRate: 5, timeUnit: "1s",
      preAllocatedVUs: 100, maxVUs: 1000,
      stages: [{ target: RATE, duration: "15s" }, { target: RATE, duration: "45s" }],
    },
  },
};

export default function () {
  const user = 1 + Math.floor(Math.random() * 50000);
  const r = http.get(`${__ENV.BASE_URL}/users/${user}/orders`, { timeout: "3s", tags: { name: "/users/:id/orders" } });
  if (r.status === 0 || r.status >= 500) failed.add(1);
}

export function handleSummary(data) {
  return { "/out/summary.json": JSON.stringify(data) };
}
