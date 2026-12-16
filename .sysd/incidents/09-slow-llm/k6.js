// 09 load: 10 shoppers a second open "describe this product" for 70 s, while others browse the
// catalogue at 20 a second. From 25 s to 55 s, half of the LLM API's calls hang.
import http from "k6/http";
import { Counter, Trend } from "k6/metrics";

const failed = new Counter("describe_failed");   // describe: 5xx, or nothing at all within 45 s
const firstByte = new Trend("first_byte_ms");    // describe: time until the first byte of the answer
const shopFailed = new Counter("shop_failed");   // the rest of the shop: 5xx or no answer in 3 s
const B = __ENV.BASE_URL;

export const options = {
  discardResponseBodies: true,
  summaryTrendStats: ["avg", "p(50)", "p(95)", "p(99)", "max"],
  scenarios: {
    describe: { executor: "constant-arrival-rate", rate: 10, timeUnit: "1s", duration: "70s",
                preAllocatedVUs: 400, maxVUs: 1500, exec: "describe", gracefulStop: "45s" },
    browse:   { executor: "constant-arrival-rate", rate: 20, timeUnit: "1s", duration: "70s",
                preAllocatedVUs: 20, maxVUs: 300, exec: "browse" },
  },
};

export function describe() {
  const r = http.get(`${B}/products/${1 + Math.floor(Math.random() * 1000)}/describe`, { timeout: "45s", tags: { name: "describe" } });
  if (r.status === 0 || r.status >= 500) { failed.add(1); return; }
  firstByte.add(r.timings.waiting);
}

export function browse() {
  const r = http.get(`${B}/products?limit=20`, { timeout: "3s", tags: { name: "browse" } });
  if (r.status === 0 || r.status >= 500) shopFailed.add(1);
}

export function handleSummary(data) {
  return { "/out/summary.json": JSON.stringify(data) };
}
