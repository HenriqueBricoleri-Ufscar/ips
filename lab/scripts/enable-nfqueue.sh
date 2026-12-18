#!/usr/bin/env bash

set -euo pipefail

SCRIPT_DIR="$(cd -- "$(dirname -- "${BASH_SOURCE[0]}")" && pwd)"
COMPOSE_FILE="${SCRIPT_DIR}/../docker-compose.yml"

DC=(docker compose -f "$COMPOSE_FILE")

echo "[nftables] Verificando processo IPS..."

if ! "${DC[@]}" exec -T ips \
    pgrep -x ips >/dev/null 2>&1; then

    echo "[FAIL] Processo Go precisa estar ativo antes da regra."
    exit 1
fi

echo "[nftables] Validando regras..."

"${DC[@]}" exec -T ips \
    nft -c -f /etc/nftables/ips.nft

echo "[nftables] Removendo tabela anterior, se existir..."

"${DC[@]}" exec -T ips sh -c \
    'nft delete table ip ips 2>/dev/null || true'

echo "[nftables] Instalando regras..."

"${DC[@]}" exec -T ips \
    nft -f /etc/nftables/ips.nft

echo
echo "[nftables] Regras instaladas:"

"${DC[@]}" exec -T ips \
    nft list table ip ips

echo
echo "[PASS] NFQUEUE habilitada."
