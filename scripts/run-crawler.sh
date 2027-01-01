#!/usr/bin/env bash
set -euo pipefail

cd "$(dirname "$0")/.."
umask 077

exec 9>.crawler.lock
if ! flock -n 9; then
    echo "Crawler is already running"
    exit 0
fi

# Respect Wikipedia's requested waiting period.
retry_file=".crawler-retry-after"

if [[ -f "$retry_file" ]]; then
    retry_until=$(cat "$retry_file")

    if [[ ! "$retry_until" =~ ^[0-9]+$ ]]; then
        echo "Invalid crawler retry timestamp"
        exit 1
    fi

    if (( $(date +%s) < retry_until )); then
        echo "Crawler skipped: Wikipedia cooldown is active"
        exit 0
    fi

    rm -f "$retry_file"
fi

# Run crawler and capture its output and exit status.
status=0

output=$(
    docker compose --env-file .env.grafana --env-file .env.production \
        logs --since 24h --tail 10000 --no-log-prefix --no-color maxi-knows |
    docker compose --env-file .env.grafana --env-file .env.production \
        run --rm --no-deps -T crawler 2>&1
) || status=$?

printf '%s\n' "$output"

# Persist the requested waiting period between executions.
retry_until=$(printf '%s\n' "$output" |
    sed -n 's/^RETRY_AFTER_UNTIL=\([0-9][0-9]*\)$/\1/p' |
    sort -n |
    tail -n 1)

if [[ -n "$retry_until" ]]; then
    printf '%s\n' "$retry_until" > "$retry_file"
fi

exit "$status"