#!/usr/bin/env bash

set -euo pipefail

SCRIPT_DIR="$(cd -- "$(dirname -- "${BASH_SOURCE[0]}")" && pwd)"
COMPOSE_FILE="${SCRIPT_DIR}/../docker-compose.yml"

DC=(docker compose -f "$COMPOSE_FILE")

echo "[test] Verificando regra NFQUEUE..."

RULES="$("${DC[@]}" exec -T ips nft list chain ip ips forward)"

echo "$RULES"

if ! grep -Eq 'queue (num|to) 10([[:space:]]|$)' <<< "$RULES"; then
    echo "[FAIL] Regra NFQUEUE não encontrada."
    exit 1
fi

echo "[PASS] Regra direciona pacotes para a fila 10."

echo
echo "[test] Executando requisição HTTP..."

"${SCRIPT_DIR}/baseline.sh"

echo
echo "[test] Verificando recebimento no processo Go..."

ACCEPTED="$("${DC[@]}" exec -T ips \
    grep -Fc '"veredito":"ACCEPT"' /tmp/ips.log || true)"

if [[ "$ACCEPTED" -le 0 ]]; then
    echo "[FAIL] Nenhum pacote aceito foi registrado."
    exit 1
fi

echo "[PASS] Pacotes aceitos pelo programa Go: $ACCEPTED"

echo
echo "[PASS] Interceptação NFQUEUE validada."
