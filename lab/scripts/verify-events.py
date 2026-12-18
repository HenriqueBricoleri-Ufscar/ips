"""Valida o JSON Lines do IPS e as decisões da execução atual."""
import json
import sys
from datetime import datetime

start = int(sys.argv[1])
expected = {
    "/?ips=alert": ("alerta", "ACCEPT", ["LAB-ALERT"]),
    "/?ips=%64rop": ("bloqueio", "DROP", ["LAB-ALERT", "LAB-DROP"]),
}
found = set()
packet_ids = set()

for number, line in enumerate(sys.stdin, 1):
    record = json.loads(line)
    datetime.fromisoformat(record["time"].replace("Z", "+00:00"))
    if number <= start or "pacote_id" not in record:
        continue

    packet_id = record["pacote_id"]
    if packet_id in packet_ids:
        sys.exit(f"Veredito duplicado para o pacote {packet_id}")
    packet_ids.add(packet_id)

    uri = record["uri"]
    if uri in expected:
        actual = record["evento"], record["veredito"], record["regras"]
        if actual != expected[uri]:
            sys.exit(f"Decisão inesperada na linha {number}: {actual}")
        found.add(uri)

if found != expected.keys():
    sys.exit(f"Eventos ausentes para {expected.keys() - found}")
print(f"[PASS] JSON válido e {len(packet_ids)} decisões sem duplicatas.")
