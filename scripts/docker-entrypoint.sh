#!/bin/sh
set -e

if [ -z "$DATABASE_URL" ]; then
  PGDATA="/tmp/pgdata"
  mkdir -p "$PGDATA" /tmp/pgsocket
  chmod 700 "$PGDATA"

  if [ ! -f "$PGDATA/PG_VERSION" ]; then
    initdb -D "$PGDATA" -U postgres --auth=trust >/dev/null
  fi

  pg_ctl -D "$PGDATA" -o "-k /tmp/pgsocket -h 127.0.0.1 -p 5432" -l /tmp/postgres.log start >/dev/null
  export DATABASE_URL="postgres://postgres@127.0.0.1:5432/postgres?sslmode=disable"
fi

exec /app/app "$@"
