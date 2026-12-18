"""Compara as respostas HTTP e os eventos do IPS com os pares do CSV."""
import csv
import json
import subprocess
from pathlib import Path

root = Path(__file__).resolve().parents[2]
compose = ["docker", "compose", "-f", root / "lab/docker-compose.yml", "exec", "-T"]


def run(*args):
    return subprocess.check_output([*compose, *args], text=True).strip()


start = int(run("ips", "sh", "-c", "wc -l < /tmp/ips.log"))
expected = {}
with (root / "tests/testdata/signatures.csv").open() as cases:
    for row in csv.DictReader(cases):
        expected[row["positivo"]] = ("alerta", [row["id"]])
        expected[row["negativo"]] = ("pacote", [])

for uri in expected:
    status = run("client", "curl", "-sS", "--max-time", "4", "-o", "/dev/null",
                 "-w", "%{http_code}", "http://172.30.20.10" + uri)
    if status != "200":
        raise SystemExit(f"{uri} retornou HTTP {status}")

found = set()
for line in run("ips", "tail", "-n", f"+{start + 1}", "/tmp/ips.log").splitlines():
    event = json.loads(line)
    uri = event.get("uri")
    if uri not in expected:
        continue
    if event["veredito"] != "ACCEPT" or (event["evento"], event["regras"]) != expected[uri]:
        raise SystemExit(f"Decisão inesperada para {uri}: {event}")
    found.add(uri)

if not found or found != expected.keys():
    raise SystemExit(f"Eventos ausentes: {expected.keys() - found}")
print(f"[PASS] {len(found)} requisições HTTP 200 com as decisões esperadas.")
