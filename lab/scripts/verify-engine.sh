#!/usr/bin/env bash
set -euo pipefail

SCRIPT_DIR="$(cd -- "$(dirname -- "${BASH_SOURCE[0]}")" && pwd)"
DC=(docker compose -f "$SCRIPT_DIR/../docker-compose.yml")
URL=http://172.30.20.10
CLIENT=("${DC[@]}" exec -T client curl -sS --max-time 4 -o /dev/null)

# Considera somente os vereditos produzidos durante este teste.
start=$("${DC[@]}" exec -T ips sh -c 'wc -l < /tmp/ips.log')
status=$("${CLIENT[@]}" -w '%{http_code}' "$URL/?ips=alert")
[[ "$status" == 200 ]] || { echo "Alerta retornou HTTP $status"; exit 1; }

# O descarte do segmento deve causar timeout, sem resposta do servidor.
result=0
"${CLIENT[@]}" "$URL/?ips=%64rop" || result=$?
[[ "$result" == 28 ]] || { echo "Esperado timeout, curl retornou $result"; exit 1; }

"${DC[@]}" exec -T ips cat /tmp/ips.log | python3 "${SCRIPT_DIR}/verify-events.py" "$start"
"${CLIENT[@]}" --fail "$URL/"
echo "[PASS] Alerta permitido, bloqueio aplicado e servidor acessível."
