#!/usr/bin/env bash

set -euo pipefail

SCRIPT_DIR="$(cd -- "$(dirname -- "${BASH_SOURCE[0]}")" && pwd)"
COMPOSE_FILE="${SCRIPT_DIR}/../docker-compose.yml"

DC=(docker compose -f "$COMPOSE_FILE")

echo "[ips] Solicitando encerramento do processo Go..."

"${DC[@]}" exec -T ips sh -c '
    if ! pgrep -x ips >/dev/null 2>&1; then
        echo "Processo IPS nao esta em execucao."
        exit 0
    fi

    pkill -TERM -x ips

    for attempt in $(seq 1 10); do

        if ! pgrep -x ips >/dev/null 2>&1; then
            echo "Processo IPS encerrado."
            exit 0
        fi

        sleep 0.5
    done

    echo "Falha ao encerrar o processo IPS." >&2
    exit 1
'

echo "[PASS] Processo Go encerrado."
