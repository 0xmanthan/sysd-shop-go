// 06 load: nine partners call the API at 20 requests a second each (180/s). From 5 s on, a tenth partner
// ("flood") sends 400 a second. The app can serve about 400 a second in total.
import http from "k6/http";
import { Counter, Trend } from "k6/metrics";

const othersFailed = new Counter("others_failed");      // other partners: 5xx or no answer in 3 s
const failed = new Counter("failed_requests");          // anyone: 5xx or no answer in 3 s
const others429 = new Counter("others_429");            // other partners told to slow down
const othersMs = new Trend("others_ms");                // other partners' latency
const floodOk = new Counter("flood_ok");                // flooder requests served
const flood429 = new Counter("flood_429");
const noRetryAfter = new Counter("no_retry_after");     // 429s without a Retry-After header
const B = __ENV.BASE_URL;

export const options = {
  discardResponseBodies: true,
  summaryTrendStats: ["avg", "p(50)", "p(95)", "p(99)", "max"],
  scenarios: {
    partners: { executor: "constant-arrival-rate", rate: 180, timeUnit: "1s", duration: "50s",
                preAllocatedVUs: 100, maxVUs: 1000, exec: "partner" },
    flood:    { executor: "constant-arrival-rate", rate: 400, timeUnit: "1s", duration: "45s", startTime: "5s",
                preAllocatedVUs: 200, maxVUs: 2000, exec: "flooder" },
  },
};

const get = (key) => http.get(`${B}/api/products/${1 + Math.floor(Math.random() * 1000)}`,
  { headers: { "x-api-key": key }, timeout: "3s", tags: { name: key === "flood" ? "flood" : "partner" } });

export function partner() {
  const r = get(`partner-${1 + Math.floor(Math.random() * 9)}`);
  if (r.status === 0 || r.status >= 500) { othersFailed.add(1); failed.add(1); }
  else if (r.status === 429) { others429.add(1); if (!r.headers["Retry-After"]) noRetryAfter.add(1); }
  else othersMs.add(r.timings.duration);
}

export function flooder() {
  const r = get("flood");
  if (r.status === 0 || r.status >= 500) failed.add(1);
  if (r.status === 429) { flood429.add(1); if (!r.headers["Retry-After"]) noRetryAfter.add(1); }
  else if (r.status === 200) floodOk.add(1);
}

export function handleSummary(data) {
  // the flooder's served requests per second (it sends for 45 s)
  const ok = data.metrics.flood_ok ? data.metrics.flood_ok.values.count : 0;
  data.metrics.flood_served_per_s = { type: "counter", values: { count: ok / 45 } };
  return { "/out/summary.json": JSON.stringify(data) };
}
