
#!/usr/bin/env bash

set -euo pipefail

SCRIPT_DIR="$(cd -- "$(dirname -- "${BASH_SOURCE[0]}")" && pwd)"
COMPOSE_FILE="${SCRIPT_DIR}/../docker-compose.yml"

DC=(docker compose -f "$COMPOSE_FILE")

restore_lab() {
    echo "[lab] Restaurando o roteador e a captura..."

    "${DC[@]}" start ips >/dev/null || true

    sleep 2

    "${SCRIPT_DIR}/setup-routes.sh" || return 1
    "${SCRIPT_DIR}/start-ips.sh" || return 1
    "${SCRIPT_DIR}/enable-nfqueue.sh" || return 1
}

# Garante a recuperação caso ocorra algum erro.
trap restore_lab EXIT

echo "[test] Removendo temporariamente a regra NFQUEUE..."

"${SCRIPT_DIR}/disable-nfqueue.sh"

"${SCRIPT_DIR}/stop-ips.sh"

echo
echo "[test] Interrompendo o container roteador..."

"${DC[@]}" stop ips

echo
echo "[test] Tentando acessar o servidor sem o roteador..."

if "${DC[@]}" exec -T client \
    curl --silent \
         --show-error \
         --connect-timeout 2 \
         --max-time 4 \
         http://172.30.20.10/ >/dev/null 2>&1; then

    echo "[FAIL] Cliente conseguiu acessar o servidor sem o roteador."
    exit 1
else
    echo "[PASS] Comunicacao interrompida sem o roteador."
fi

echo
echo "[test] Restaurando o laboratorio..."

restore_lab

echo
echo "[test] Executando teste de regressao..."

"${SCRIPT_DIR}/verify-nfqueue.sh"

trap - EXIT

echo
echo "[PASS] Teste de interrupcao do roteador concluido."
