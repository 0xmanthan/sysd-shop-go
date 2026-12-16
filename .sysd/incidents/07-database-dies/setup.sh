#!/usr/bin/env bash
# Before each test: a healthy primary, a fresh replica streaming from it, and synchronous replication
# (a commit waits until the replica has it, so nothing acknowledged is lost when the primary dies).
set -e
q() { docker compose exec -T postgres psql -U shop -d shop -qAt "$@"; }
T=http://127.0.0.1:8474
curl -s -X POST $T/proxies/postgres -d '{"upstream":"postgres:5432","enabled":true}' >/dev/null
curl -s -X DELETE $T/proxies/postgres/toxics/blip >/dev/null   # in case a stopped test left the blip on
docker compose up -d --wait postgres >/dev/null 2>&1
q -c "ALTER SYSTEM RESET synchronous_standby_names" -c "SELECT pg_reload_conf()" >/dev/null
# Empty orders before migrations run: duplicates from a broken run would stop the unique index being built.
q -c "TRUNCATE orders" >/dev/null
docker compose exec -T postgres sh -c 'grep -q "^host replication" "$PGDATA/pg_hba.conf" || echo "host replication all all scram-sha-256" >> "$PGDATA/pg_hba.conf"'
q -c "SELECT pg_reload_conf()" >/dev/null
docker compose rm -sf replica >/dev/null 2>&1
docker compose --profile replica up -d --wait replica >/dev/null 2>&1
for i in $(seq 60); do
  [ "$(q -c "SELECT count(*) FROM pg_stat_replication WHERE state = 'streaming'")" = 1 ] && break
  sleep 1
done
q -c "ALTER SYSTEM SET synchronous_standby_names = '*'" -c "SELECT pg_reload_conf()" >/dev/null
echo "Primary and replica are up (synchronous replication)."
