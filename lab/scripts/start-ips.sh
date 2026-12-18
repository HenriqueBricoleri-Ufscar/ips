#!/usr/bin/env bash

set -euo pipefail

SCRIPT_DIR="$(cd -- "$(dirname -- "${BASH_SOURCE[0]}")" && pwd)"
COMPOSE_FILE="${SCRIPT_DIR}/../docker-compose.yml"

DC=(docker compose -f "$COMPOSE_FILE")

echo "[ips] Iniciando processo Go..."

"${DC[@]}" exec -T -e "IPS_RULES=${IPS_RULES:-lab/rules.yaml}" ips sh -c '
    if pgrep -x ips >/dev/null 2>&1; then
        echo "Processo IPS ja esta em execucao."
        exit 0
    fi

    : > /tmp/ips.log

    nohup /usr/local/bin/ips -rules "$IPS_RULES" \
        > /tmp/ips.log 2>&1 < /dev/null &
'

echo "[ips] Aguardando inicializacao da NFQUEUE..."

for attempt in $(seq 1 10); do

    if "${DC[@]}" exec -T ips \
        grep -Fq '"evento":"fila_pronta"' /tmp/ips.log 2>/dev/null; then

        echo "[PASS] Processo IPS iniciado."
        exit 0
    fi

    if ! "${DC[@]}" exec -T ips \
        pgrep -x ips >/dev/null 2>&1; then

        echo "[FAIL] Processo IPS encerrou durante a inicializacao."

        "${DC[@]}" exec -T ips cat /tmp/ips.log || true

        exit 1
    fi

    sleep 1

done

echo "[FAIL] Timeout aguardando inicializacao da NFQUEUE."

"${DC[@]}" exec -T ips cat /tmp/ips.log || true

exit 1
