// A pretend LLM API for incident 09 (OpenAI-style). Not part of your app: your shop calls it through src/llm.*.
//   POST /v1/chat/completions {messages, stream}
//     - thinks for 0.5 s (the first token), then writes 20 tokens a second, 600 tokens: ~30.5 s in all
//     - stream: true  -> server-sent events, one "data: {...}" line per token, then "data: [DONE]"
//     - stream: false -> one JSON answer at the end
//   POST /admin/fail {rate}  -> from now on, this share of calls hang: accepted, then nothing, ever
//   GET  /stats              -> calls, in_flight, max_in_flight;  POST /admin/reset clears them
import http from "node:http";

const TOKENS = 600, FIRST_MS = 500, PER_TOKEN_MS = 50;
const WORDS = "this product is well made and arrives quickly it is a good choice for daily use and the price is fair".split(" ");
let failRate = 0, calls = 0, inFlight = 0, maxInFlight = 0;

http.createServer((req, res) => {
  let body = "";
  req.on("data", (c) => (body += c));
  req.on("end", () => {
    const json = (code: number, o: object) => { res.writeHead(code, { "content-type": "application/json" }); res.end(JSON.stringify(o)); };
    if (req.url === "/stats") return json(200, { calls, in_flight: inFlight, max_in_flight: maxInFlight, fail_rate: failRate });
    if (req.url === "/admin/reset") { calls = 0; maxInFlight = inFlight; failRate = 0; return json(200, { ok: true }); }
    if (req.url === "/admin/fail") { failRate = Number(JSON.parse(body || "{}").rate ?? 0); return json(200, { fail_rate: failRate }); }
    if (req.url !== "/v1/chat/completions" || req.method !== "POST") return json(404, { error: "not found" });

    const stream = !!JSON.parse(body || "{}").stream;
    calls++; inFlight++; maxInFlight = Math.max(maxInFlight, inFlight);
    let done = false;
    const finish = () => { if (!done) { done = true; inFlight--; } };
    res.on("close", finish);
    if (Math.random() < failRate) return; // hang: the connection stays open until the caller gives up

    const words: string[] = [];
    let i = 0;
    const tick = () => {
      if (res.destroyed) return;
      const w = WORDS[i % WORDS.length] + " ";
      words.push(w);
      if (stream) res.write(`data: ${JSON.stringify({ choices: [{ delta: { content: w } }] })}\n\n`);
      if (++i < TOKENS) return void setTimeout(tick, PER_TOKEN_MS);
      if (stream) res.end("data: [DONE]\n\n");
      else json(200, { choices: [{ message: { content: words.join("") } }] });
      finish();
    };
    if (stream) res.writeHead(200, { "content-type": "text/event-stream" });
    setTimeout(tick, FIRST_MS);
  });
}).listen(8090, () => console.log("llm on :8090"));
