#!/usr/bin/env bash

set -euo pipefail

SCRIPT_DIR="$(cd -- "$(dirname -- "${BASH_SOURCE[0]}")" && pwd)"
COMPOSE_FILE="${SCRIPT_DIR}/../docker-compose.yml"

DC=(docker compose -f "$COMPOSE_FILE")

echo "[test] Verificando IP forwarding..."

FORWARDING="$("${DC[@]}" exec -T ips \
    cat /proc/sys/net/ipv4/ip_forward)"

if [[ "$FORWARDING" != "1" ]]; then
    echo "[FAIL] IP forwarding desabilitado."
    exit 1
fi

echo "[PASS] IP forwarding habilitado."

echo
echo "[test] Verificando rota de ida..."

CLIENT_ROUTE="$("${DC[@]}" exec -T client \
    ip route get 172.30.20.10)"

echo "$CLIENT_ROUTE"

if [[ "$CLIENT_ROUTE" != *"via 172.30.10.2"* ]]; then
    echo "[FAIL] Cliente nao utiliza o IPS como gateway."
    exit 1
fi

echo "[PASS] Rota de ida configurada."

echo
echo "[test] Verificando rota de retorno..."

SERVER_ROUTE="$("${DC[@]}" exec -T server \
    ip route get 172.30.10.10)"

echo "$SERVER_ROUTE"

if [[ "$SERVER_ROUTE" != *"via 172.30.20.2"* ]]; then
    echo "[FAIL] Servidor nao utiliza o IPS como gateway."
    exit 1
fi

echo "[PASS] Rota de retorno configurada."

echo
echo "[test] Verificando isolamento externo..."

DEFAULT_ROUTE="$("${DC[@]}" exec -T client \
    ip route show default)"

if [[ -n "$DEFAULT_ROUTE" ]]; then
    echo "[FAIL] Cliente possui rota padrao inesperada:"
    echo "$DEFAULT_ROUTE"
    exit 1
fi

echo "[PASS] Cliente nao possui rota padrao externa."

echo
echo "[test] Executando requisicao HTTP..."

RESPONSE="$("${DC[@]}" exec -T client \
    curl --silent \
         --show-error \
         --fail \
         --write-out '\nHTTP_STATUS=%{http_code}\n' \
         http://172.30.20.10/)"

echo "$RESPONSE"

if [[ "$RESPONSE" != *"Servidor do laboratorio IPS"* ]]; then
    echo "[FAIL] Conteudo inesperado recebido."
    exit 1
fi

if [[ "$RESPONSE" != *"HTTP_STATUS=200"* ]]; then
    echo "[FAIL] Resposta HTTP diferente de 200."
    exit 1
fi

echo
echo "[PASS] Comunicacao HTTP validada."
