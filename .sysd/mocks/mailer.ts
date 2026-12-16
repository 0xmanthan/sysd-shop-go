// A pretend email provider for incident 05. Not part of your app: your shop calls it through src/mail.*.
//   POST /send {to, subject}  (optional header Idempotency-Key)
//   - takes 800 ms, and handles at most 10 sends at a time (the rest wait their turn)
//   - about 1 in 20 sends fails with 503 (try again later); addresses at invalid.example fail with 422 (never works)
//   - a key it has already accepted returns 200 at once, without sending again (like most real providers' APIs)
// Every accepted email is written to sent_emails, which the grader reads.
import http from "node:http";
import pg from "pg";

const db = new pg.Pool({ connectionString: process.env.DATABASE_URL, max: 12 });
const SLOTS = 10, SEND_MS = 800;
let busy = 0; const waiting: (() => void)[] = [];
const slot = () => busy < SLOTS ? (busy++, Promise.resolve()) : new Promise<void>((r) => waiting.push(() => { busy++; r(); }));
const free = () => { busy--; waiting.shift()?.(); };
const sleep = (ms: number) => new Promise((r) => setTimeout(r, ms));

async function send(to: string, subject: string, key: string | null) {
  if (key) {
    const seen = await db.query("SELECT 1 FROM sent_emails WHERE idem_key = $1", [key]);
    if (seen.rowCount) return [200, { duplicate: true }] as const;
  }
  await slot();
  try {
    if (/@invalid\.example$/.test(to)) { await sleep(100); return [422, { error: "address does not exist" }] as const; }
    if (Math.random() < 0.05) { await sleep(200); return [503, { error: "try again later" }] as const; }
    const r = await db.query(
      "INSERT INTO sent_emails (to_email, subject, idem_key) VALUES ($1, $2, $3) ON CONFLICT (idem_key) DO NOTHING RETURNING id",
      [to, subject, key]);
    if (r.rowCount === 0) return [200, { duplicate: true }] as const; // the same key, sent at the same moment
    await sleep(SEND_MS);                                              // accepted: it goes out even if you hang up now
    return [200, { id: r.rows[0].id }] as const;
  } finally { free(); }
}

http.createServer((req, res) => {
  let body = "";
  req.on("data", (c) => (body += c));
  req.on("end", async () => {
    const reply = (code: number, o: object) => { res.writeHead(code, { "content-type": "application/json" }); res.end(JSON.stringify(o)); };
    if (req.method === "GET" && req.url === "/health") return reply(200, { ok: true, busy, waiting: waiting.length });
    if (req.method !== "POST" || req.url !== "/send") return reply(404, { error: "not found" });
    try {
      const { to, subject } = JSON.parse(body || "{}");
      if (!to) return reply(400, { error: "to is required" });
      const [code, o] = await send(to, subject ?? "", (req.headers["idempotency-key"] as string) ?? null);
      reply(code, o);
    } catch (e: any) { reply(500, { error: e.message }); }
  });
}).listen(8025, () => console.log("mailer on :8025"));
