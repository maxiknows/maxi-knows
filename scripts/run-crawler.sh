#!/usr/bin/env bash
set -euo pipefail

cd "$(dirname "$0")/.."
umask 077

exec 9>.crawler.lock
if ! flock -n 9; then
    echo "Crawler is already running"
    exit 0
fi

docker compose --env-file .env.grafana --env-file .env.production \
    logs --since 24h --tail 10000 --no-log-prefix --no-color maxi-knows |
docker compose --env-file .env.grafana --env-file .env.production \
    run --rm --no-deps -T crawler