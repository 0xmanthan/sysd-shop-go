#!/usr/bin/env bash
# The grader's failover, like a managed database would do it: the primary dies, a few seconds pass
# while the failure is detected, the replica is promoted, and the database address now points at it.
T=http://127.0.0.1:8474
# Close the address first: toxiproxy would otherwise keep dialling the dead container's IP,
# and each of those dials hangs for a minute.
curl -s -X POST $T/proxies/postgres -d '{"enabled":false}' >/dev/null
docker compose kill postgres >/dev/null 2>&1
sleep 6
docker compose exec -T replica pg_ctl promote -w -D /tmp/replica >/dev/null
curl -s -X POST $T/proxies/postgres -d '{"upstream":"replica:5432","enabled":true}' >/dev/null
