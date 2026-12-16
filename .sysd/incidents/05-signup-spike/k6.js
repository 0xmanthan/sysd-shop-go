// 05 load: a signup spike. 20 new accounts a second for 30 s (600 people), one with an address that doesn't exist.
import http from "k6/http";
import { Counter } from "k6/metrics";

const failed = new Counter("failed_requests"); // 5xx or no answer within 5 s
const B = __ENV.BASE_URL;
const RUN = Date.now().toString(36);

export const options = {
  discardResponseBodies: true,
  summaryTrendStats: ["avg", "p(50)", "p(95)", "p(99)", "max"],
  scenarios: {
    spike: { executor: "constant-arrival-rate", rate: 20, timeUnit: "1s", duration: "30s",
             preAllocatedVUs: 50, maxVUs: 400, exec: "signup" },
    typo:  { executor: "per-vu-iterations", vus: 1, iterations: 1, startTime: "10s", exec: "typo" },
  },
};

function post(email) {
  const r = http.post(`${B}/signup`, JSON.stringify({ email }),
    { headers: { "content-type": "application/json" }, timeout: "5s", tags: { name: "/signup" } });
  if (r.status === 0 || r.status >= 500) failed.add(1);
}

export function signup() { post(`new-${RUN}-${__VU}-${__ITER}@example.com`); }
export function typo() { post(`someone-${RUN}@invalid.example`); }

export function handleSummary(data) {
  return { "/out/summary.json": JSON.stringify(data) };
}
