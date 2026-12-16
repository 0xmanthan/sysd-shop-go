#!/usr/bin/env bash
# A network blip before the failover: for 4 s every database reply takes 0.55 to 0.95 s longer. A checkout needs
# four round trips (BEGIN, UPDATE, INSERT, COMMIT), so its COMMIT reaches the database before the phone's
# 3 s timeout but the "done" comes back after it. The phone sends the same order again.
T=http://127.0.0.1:8474/proxies/postgres/toxics
curl -s -X POST $T -d '{"name":"blip","type":"latency","stream":"downstream","attributes":{"latency":750,"jitter":200}}' >/dev/null
sleep 4
curl -s -X DELETE $T/blip >/dev/null
