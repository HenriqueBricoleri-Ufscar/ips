#!/usr/bin/env bash

set -euo pipefail

SCRIPT_DIR="$(cd -- "$(dirname -- "${BASH_SOURCE[0]}")" && pwd)"
COMPOSE_FILE="${SCRIPT_DIR}/../docker-compose.yml"

docker compose -f "$COMPOSE_FILE" exec -T ips sh -c \
    'nft delete table ip ips 2>/dev/null || true'

echo "[PASS] Regras NFQUEUE removidas."
