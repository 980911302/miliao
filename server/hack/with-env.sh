#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/.."
if [[ -f ../deploy/.env ]]; then
  set -a
  source ../deploy/.env
  set +a
fi
export GF_DATABASE_DEFAULT_LINK="pgsql:${POSTGRES_USER:?}:${POSTGRES_PASSWORD:?}@tcp(${POSTGRES_HOST:-127.0.0.1}:${POSTGRES_PORT:-5432})/${POSTGRES_DB:?}"
export GF_REDIS_DEFAULT_ADDRESS="${REDIS_HOST:-127.0.0.1}:${REDIS_PORT:-6379}"
export GF_REDIS_DEFAULT_PASS="${REDIS_PASSWORD:?}"
exec "$@"
