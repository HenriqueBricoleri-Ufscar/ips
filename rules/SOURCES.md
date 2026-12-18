# Origem das assinaturas

Em 18/12/2026, adaptamos 12 predicados de [naxsi_core.rules](https://github.com/wargio/naxsi/blob/82c8e732527818fc8a3d9e460a6d75e931782671/naxsi_rules/naxsi_core.rules) do NAXSI, commit `82c8e732527818fc8a3d9e460a6d75e931782671`. O SHA-256 do arquivo original é `dc2afe04a9861ac8011bbabb23635b5e80617aa1c444d461a0ba6868bd00d433`.

Cada entrada de [signatures.yaml](signatures.yaml) liga o ID local ao ID numérico original e à linha exata. A adaptação converte os literais em expressões Go, traduz as descrições e aplica a política local de alerta.

| Família | IDs originais | Sinais |
|---|---|---|
| SQL injection | 1000, 1003, 1004, 1007, 1017, 1018 | Vocabulário SQL, comentários, variáveis e funções JSON |
| Path traversal | 1200, 1202, 1204 | Dois pontos consecutivos e caminhos conhecidos |
| XSS | 1302, 1303, 1314 | Delimitadores HTML e acento grave |

## Créditos e licenças

O [REUSE.toml](https://github.com/wargio/naxsi/blob/82c8e732527818fc8a3d9e460a6d75e931782671/REUSE.toml) declara duas anotações agregadas aplicáveis ao arquivo. Preservamos ambas no YAML e incluímos os textos integrais do mesmo commit.

- 2019 nbs-system <security@nbs-system.com> — [GPL-3.0-or-later](GPL-3.0-or-later.txt) para o arquivo específico.
- 2022 Giovanni Dante Grazioli <deroad@kumo.xn--q9jyb4c> — [LGPL-3.0-only](LGPL-3.0-only.txt) para o diretório de regras.

## Seleção e descartes

A escolha do NAXSI como fonte adicional permitiu rastrear predicados simples com zonas URL e ARGS. Para a comparação sem distinção de caixa, consultamos [strfaststr](https://github.com/wargio/naxsi/blob/82c8e732527818fc8a3d9e460a6d75e931782671/naxsi_src/naxsi_utils.c#L41) e as [opções de regex](https://github.com/wargio/naxsi/blob/82c8e732527818fc8a3d9e460a6d75e931782671/naxsi_src/naxsi_const.h#L43).

- Excluímos a 1009 porque o sinal de igualdade da própria consulta produziria alertas indevidos. A 1100 não inclui a zona URL. A 1206 está desativada na fonte.
- No [OWASP CRS](https://github.com/coreruleset/coreruleset/tree/main/rules), descartamos detectores dependentes de libinjection, como o 941100, e cadeias de transformações sem equivalente no IPS.
- Consultamos os catálogos [ET Open](https://rules.emergingthreats.net/open/) e [Snort Community](https://www.snort.org/downloads). Nenhum SID desses bancos foi importado. A seleção se encerrou com os 12 predicados acima, sem tentar traduzir estado TCP ou condições sobre múltiplos campos.
