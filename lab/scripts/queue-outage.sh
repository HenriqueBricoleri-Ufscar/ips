#!/usr/bin/env bash

set -euo pipefail

SCRIPT_DIR="$(cd -- "$(dirname -- "${BASH_SOURCE[0]}")" && pwd)"
COMPOSE_FILE="${SCRIPT_DIR}/../docker-compose.yml"

DC=(docker compose -f "$COMPOSE_FILE")

echo "[test] Verificando se a regra NFQUEUE esta ativa..."

RULES="$("${DC[@]}" exec -T ips nft list chain ip ips forward)"

if ! grep -Eq 'queue (num|to) 10([[:space:]]|$)' <<< "$RULES"; then
    echo "[FAIL] Regra NFQUEUE nao encontrada."
    exit 1
fi

echo
echo "[test] Encerrando somente o processo Go..."

"${SCRIPT_DIR}/stop-ips.sh"

echo
echo "[test] Testando comunicacao sem consumidor NFQUEUE..."

if "${DC[@]}" exec -T client \
    curl --silent \
         --show-error \
         --connect-timeout 2 \
         --max-time 4 \
         --no-keepalive \
         http://172.30.20.10/ >/dev/null 2>&1; then

    echo "[FAIL] Trafego passou sem consumidor NFQUEUE."
    "${SCRIPT_DIR}/start-ips.sh"
    exit 1
fi

echo "[PASS] Pacotes bloqueados sem consumidor NFQUEUE."

echo
echo "[test] Reiniciando processo Go..."

"${SCRIPT_DIR}/start-ips.sh"

echo
echo "[test] Validando a comunicacao apos reinicializacao..."

"${SCRIPT_DIR}/verify-nfqueue.sh"

echo
echo "[PASS] Teste fail-closed concluido."
