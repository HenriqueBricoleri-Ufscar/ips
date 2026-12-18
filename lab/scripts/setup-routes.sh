#!/usr/bin/env bash

set -euo pipefail

SCRIPT_DIR="$(cd -- "$(dirname -- "${BASH_SOURCE[0]}")" && pwd)"
COMPOSE_FILE="${SCRIPT_DIR}/../docker-compose.yml"

DC=(docker compose -f "$COMPOSE_FILE")

echo "[lab] Configurando rota no cliente..."

"${DC[@]}" exec -T client \
    ip route replace 172.30.20.0/24 via 172.30.10.2

echo "[lab] Configurando rota de retorno no servidor..."

"${DC[@]}" exec -T server \
    ip route replace 172.30.10.0/24 via 172.30.20.2

echo
echo "[lab] Rota do cliente:"
"${DC[@]}" exec -T client ip route get 172.30.20.10

echo
echo "[lab] Rota do servidor:"
"${DC[@]}" exec -T server ip route get 172.30.10.10

echo
echo "[lab] Configuracao das rotas concluida."
