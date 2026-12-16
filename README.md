# sysd shop (Go)

Learn system design by fixing real outages in a small shop backend, on your own laptop.
Each fix is about 30 lines; a k6 load test grades it. Lessons, hints and your progress live at [sysd.live](https://www.sysd.live).

**You only edit `src/`** (and `db/migrations/` in incidents 02, 07 and 08). Everything that runs your shop is in `.sysd/`; you don't need to open it.

## Start

You need Docker (Docker Desktop on Mac, Docker Engine on Linux, Windows via WSL 2) and about 4 GB of free RAM.

```
curl -fsSL https://www.sysd.live/install.sh | sh     # the sysd CLI
git clone https://github.com/0xmanthan/sysd-shop-go sysd-shop
cd sysd-shop
sysd doctor
```

Want your fixes on GitHub? Click **Use this template** above and clone your copy instead.
Then sign in at [sysd.live](https://www.sysd.live), open incident 01, and follow "Run & submit".

```
sysd start 01        start the shop, seed data, break it
sysd test 01         load test + grade (first run = your baseline)
sysd reset 01        break it again
sysd skip 01         put the reference fix in src/ (after skipping 01 on sysd.live)
sysd logs            follow the app's logs (also: sysd logs worker, sysd logs postgres)
sysd stop            stop everything
```

While an incident runs: shop on http://localhost:8080, live graphs on http://localhost:8080/dash
(Grafana on http://localhost:3000 with `sysd start NN --grafana`).

Your editor's Go tools work as usual: `go.mod` is at the top, the code is in `src/`.

## Incidents

| #  | Incident | You edit | Extra services |
|----|----------|----------|----------------|
| 01 | Launch day | `src/db.go` |  |
| 02 | The slow orders page | `src/orders.go`, `db/migrations/` |  |
| 03 | Read storm | `src/products.go` | Redis |
| 04 | The oversold sale | `src/checkout.go` |  |
| 05 | Signup spike | `src/signup.go`, `src/worker.go` | RabbitMQ, mock mailer, worker |
| 06 | One client floods you | `src/ratelimit.go` | Redis |
| 07 | The database dies | `src/db.go`, `src/checkout.go`, `db/migrations/` | streaming replica |
| 08 | One table too big | `src/admin.go`, `db/migrations/` |  |
| 09 | The 30 second LLM call | `src/describe.go` | mock LLM |

Prefer another language? Pick it at [sysd.live/app/setup](https://www.sysd.live/app/setup) and clone that shop. Files here end in `.go`.
