# IPS Go — Sistema de Prevenção de Intrusões

## Conceito do projeto

O IPS Go é um sistema de prevenção de intrusões (*Intrusion Prevention System*) desenvolvido em Go para estudar como uma requisição HTTP pode ser identificada como suspeita e bloqueada antes de chegar ao servidor.

O laboratório em Docker permite acompanhar o trajeto dos pacotes, investigar alertas em requisições legítimas e medir o impacto da inspeção no tempo de resposta.

### Topologia do laboratório

O cliente está na rede A e o servidor na rede B. Como o roteador é o único contêiner conectado às duas redes, tanto a requisição quanto a resposta passam por ele. É nesse ponto que o IPS inspeciona os pacotes enviados pelo cliente à porta TCP 80 do servidor.

![Duas redes Docker interligadas pelo IPS Go, com as rotas de ida e volta entre cliente e servidor](docs/imagens/topologia-ips-go.png)

> **Configuração do laboratório.** A figura representa o planejamento inicial. Na implementação, o cliente envia requisições com `curl`, o servidor usa Nginx e o IPS é escrito em Go.

### Fluxo de processamento dos pacotes

O `nftables` encaminha os pacotes selecionados para a NFQUEUE. A figura indica a fila 0, mas o laboratório usa a **fila 10**. Quando o IPS identifica uma requisição HTTP, ele normaliza o caminho e os parâmetros da URL e os compara com as assinaturas definidas em YAML.

<p align="center">
  <img src="docs/imagens/fluxo-pacotes-ips.png" width="600" alt="Fluxo de inspeção desde a captura pelo nftables até a decisão de aceitar ou descartar o pacote e o registro em JSON">
</p>

Por padrão, o IPS libera o pacote (`ACCEPT`). Uma regra de alerta permite que a requisição siga até o servidor. Se alguma regra de bloqueio também corresponder, o IPS descarta o pacote (`DROP`). Em ambos os casos, o registro em JSON mostra a decisão e quais regras foram acionadas.

## Pré-requisitos e recursos utilizados

A execução do laboratório requer Linux com suporte a [nftables](https://www.netfilter.org/projects/nftables/) e NFQUEUE no kernel, [Bash](https://www.gnu.org/software/bash/) e acesso ao [Docker](https://docs.docker.com/engine/) com o [Docker Compose](https://docs.docker.com/compose/). O [GNU Make](https://www.gnu.org/software/make/) é opcional e permite usar os atalhos do projeto.

O Docker compila o IPS e instala as dependências nos contêineres. Na máquina local, o [Go](https://go.dev/) 1.27.4 ou superior só é necessário para compilar o projeto fora do Docker, rodar os testes Go ou executar a avaliação experimental. Os scripts que verificam os eventos e as assinaturas usam [Python 3](https://www.python.org/).

### Bibliotecas e recursos externos

O IPS utiliza três bibliotecas externas diretamente. As versões estão registradas no [go.mod](go.mod).

| Biblioteca | Versão | Uso no projeto |
| --- | --- | --- |
| [go-nfqueue](https://github.com/florianl/go-nfqueue) | v2.1.0 | Receber pacotes da NFQUEUE e devolver ao kernel a decisão de aceitar ou descartar cada pacote. |
| [gopacket](https://github.com/gopacket/gopacket) | v1.7.4 | Decodificar os cabeçalhos IPv4 e TCP e extrair os dados do segmento. |
| [go-yaml](https://github.com/yaml/go-yaml) | v4.0.0 | Ler os arquivos YAML que contêm as regras de inspeção. |

Os scripts do laboratório usam o [iproute2](https://github.com/iproute2/iproute2) para configurar as rotas entre as redes e o nftables para encaminhar os pacotes à fila de inspeção. O cliente envia requisições com o [curl](https://curl.se/) e o servidor responde com o [Nginx](https://nginx.org/en/).

Os testes de detecção utilizam 12 assinaturas adaptadas do [conjunto de regras do NAXSI](https://github.com/wargio/naxsi/blob/82c8e732527818fc8a3d9e460a6d75e931782671/naxsi_rules/naxsi_core.rules). Elas geram alertas para padrões associados a injeção de SQL, travessia de diretórios (*path traversal*) e *cross-site scripting* (XSS).

## Passo a passo

O estudo inicial abordou a diferença entre detectar uma possível intrusão e impedir que o tráfego suspeito chegue ao destino. O [guia do NIST sobre detecção e prevenção de intrusões (SP 800-94)](https://nvlpubs.nist.gov/nistpubs/legacy/sp/nistspecialpublication800-94.pdf) descreve a inspeção *inline*. Nessa configuração, os pacotes passam pelo IPS antes de chegar ao servidor, o que permite interromper o encaminhamento.

O artigo [*Large Language Models for Network Intrusion Detection Systems*](https://arxiv.org/html/2507.04752v1) apresenta as etapas da análise de tráfego, da coleta de dados à resposta a incidentes. No laboratório, a detecção por assinaturas permite identificar a regra responsável por cada alerta e investigar falsos positivos.

1. **Estrutura do projeto.** A definição das redes e do trajeto dos pacotes orientou a montagem do laboratório. No módulo Go, [cmd/ips](cmd/ips) contém o ponto de entrada do programa e [internal/app](internal/app) controla a inicialização e o encerramento do IPS.

2. **Laboratório Docker.** O [Docker Compose](lab/docker-compose.yml) define três contêineres e duas redes internas. Após a configuração das [rotas de ida e volta](lab/scripts/setup-routes.sh), o teste de interrupção confirmou que a comunicação dependia do roteador. A conexão expirou com o roteador desligado e voltou a receber HTTP 200 após a restauração das rotas.

3. **Interceptação de pacotes.** A [regra do nftables](lab/nftables/ips.nft) envia à fila 10 os pacotes IPv4 da rede A destinados à porta TCP 80 da rede B. A primeira versão do [componente de captura](internal/capture/nfqueue_linux.go) aceitava todos os pacotes da fila para verificar se a interceptação preservava a comunicação HTTP.

4. **Decodificação.** O [decodificador](internal/decoder) extrai os endereços IP e as portas de origem e destino. Quando o segmento TCP contém os cabeçalhos completos de uma requisição HTTP, também identifica o método e a URI.

5. **Leitura das regras.** O [carregador](internal/rules) valida o arquivo YAML na inicialização e rejeita campos desconhecidos, identificadores repetidos e expressões regulares inválidas. A alteração das regras exige reiniciar o processo, sem recompilar o IPS.

6. **Motor de assinaturas.** O [motor](internal/engine) decodifica a URI uma vez e compara o resultado com as regras aplicáveis. No [teste de demonstração](lab/scripts/verify-engine.sh), a URI `/?ips=alert` gerou um alerta. A URI `/?ips=%64rop`, equivalente a `/?ips=drop` após a decodificação, acionou as duas [regras](lab/rules.yaml). O bloqueio teve prioridade.

7. **Registro das decisões.** O [módulo de logs](internal/logger) grava um objeto JSON por linha. Cada veredito aplicado gera um registro com horário, identificador do pacote, dados disponíveis da requisição, regras acionadas e decisão.

8. **Adaptação das assinaturas públicas.** A seleção incluiu 12 padrões do NAXSI aplicáveis à URI. Para cada assinatura, o [conjunto de testes](tests/testdata/signatures.csv) contém duas entradas semelhantes. Apenas uma de cada par deve gerar um alerta.

9. **Avaliação experimental.** O [avaliador](cmd/evaluate) repetiu 32 casos dez vezes por cenário, com e sem inspeção, na mesma topologia. Os 32 casos incluem os 24 exemplos da etapa anterior e oito consultas legítimas adicionais. A comparação considera a taxa de detecção, os falsos positivos e a latência das requisições legítimas concluídas.

## Instalação

1. **Obtenção do projeto.** O código está disponível no GitHub em **Code → Download ZIP**. Outra opção é a clonagem com [Git](https://git-scm.com/). Nesse caso, `URL_DO_REPOSITORIO` representa o endereço disponível em **Code → HTTPS**.

   ```bash
   git clone URL_DO_REPOSITORIO
   ```

2. **Construção das imagens.** Com o Docker em execução, os comandos abaixo devem ser executados na raiz do projeto, onde está o `Makefile`. A primeira construção requer acesso à internet para baixar as imagens e as dependências.

   ```bash
   chmod +x lab/scripts/*.sh
   docker compose -f lab/docker-compose.yml build
   ```

## Execução

Os comandos abaixo partem da raiz do projeto, com o laboratório parado.

### 1. Comunicação sem inspeção

```bash
docker compose -f lab/docker-compose.yml up -d
./lab/scripts/setup-routes.sh
./lab/scripts/baseline.sh
```

O teste verifica as rotas e o encaminhamento IPv4. O resultado esperado é a página do servidor com `HTTP_STATUS=200`.

### 2. Ativação do IPS

```bash
./lab/scripts/start-ips.sh
./lab/scripts/enable-nfqueue.sh
./lab/scripts/verify-nfqueue.sh
```

Por padrão, o IPS carrega as regras de demonstração de `lab/rules.yaml`. O último comando repete a requisição HTTP e verifica se há registros de pacotes aceitos.

### 3. Teste de alerta e bloqueio

```bash
bash lab/scripts/verify-engine.sh
```

O teste requer Python 3. A requisição que gera apenas um alerta recebe HTTP 200. O bloqueio provoca um erro de tempo esgotado no `curl` após quatro segundos. O teste confere os eventos em JSON e confirma que o servidor continua acessível. A mensagem final esperada é `[PASS] Alerta permitido, bloqueio aplicado e servidor acessível.`

### 4. Assinaturas públicas e avaliação experimental (opcional)

A troca das regras de demonstração pelas assinaturas públicas requer a reinicialização do IPS. O primeiro comando desativa a fila antes da parada do processo para evitar a interrupção do tráfego.

```bash
./lab/scripts/disable-nfqueue.sh
./lab/scripts/stop-ips.sh
IPS_RULES=rules/signatures.yaml ./lab/scripts/start-ips.sh
./lab/scripts/enable-nfqueue.sh
python3 lab/scripts/verify-signatures.py
```

O script verifica os 24 casos das assinaturas públicas. Com Go instalado na máquina local, os comandos seguintes executam os testes unitários e a avaliação de 640 requisições.

```bash
go test ./...
go run ./cmd/evaluate
```

A avaliação grava as amostras e o resumo em uma nova pasta dentro de `results/` e termina com a inspeção desativada.

### 5. Encerramento

```bash
./lab/scripts/cleanup.sh
```

O comando remove os contêineres e as redes do projeto. Os dados salvos em `results/` permanecem na máquina local.

## Bugs/problemas conhecidos

### Limitações atuais

- **Alcance da inspeção.** No laboratório, o IPS inspeciona requisições HTTP sobre IPv4 na porta TCP 80. As regras analisam apenas o caminho e os parâmetros da URL. O conteúdo de conexões HTTPS, os cookies e o corpo das requisições ficam fora da análise.
- **Requisições divididas entre pacotes.** O IPS analisa cada segmento TCP separadamente. Se os cabeçalhos HTTP chegarem divididos entre vários segmentos, a requisição pode passar sem que o IPS aplique as regras.
- **Falsos positivos.** Nos testes com as assinaturas públicas, 4 das 20 consultas legítimas distintas geraram alertas. Por exemplo, a expressão `2<3` acionou uma regra de XSS por conter o caractere `<`. Com dez repetições por consulta, foram 40 falsos positivos em 200 requisições legítimas (20%). Essa taxa vale apenas para o conjunto testado.
- **Interrupção do IPS.** Se o processo Go parar com a regra da NFQUEUE ativa, até as requisições legítimas destinadas à fila ficam bloqueadas. Esse é o comportamento esperado do modo *fail-closed*.

## Desenvolvimento Futuro e Discussões

As próximas etapas de desenvolvimento têm como objetivo ampliar a cobertura da inspeção, reduzir os falsos positivos e diminuir o tempo de indisponibilidade do IPS.

- **Cobertura da inspeção.** Estender a análise aos cabeçalhos, incluindo os cookies, e ao corpo das requisições HTTP. Para o HTTPS, a proposta é integrar o IPS a um ponto do laboratório onde o tráfego já esteja descriptografado, como um proxy reverso que encerre a conexão TLS.
- **Remontagem de fluxos TCP.** Reunir os dados de uma mesma conexão na ordem correta para que o IPS consiga analisar requisições divididas entre vários segmentos.
- **Redução de falsos positivos.** Avaliar o contexto em que cada padrão aparece e testar uma pontuação que combine diferentes indícios. Um dos critérios será verificar se expressões legítimas como `2<3` deixam de gerar alertas sem comprometer a detecção dos casos positivos.
- **Disponibilidade do IPS.** Monitorar o processo de inspeção e reiniciá-lo automaticamente em caso de falha. O objetivo é reduzir o período de interrupção do tráfego sem abrir mão da política *fail-closed*.

### Detecção de indícios de exploração de vulnerabilidades *zero-day*

A detecção por assinaturas depende dos padrões definidos nas regras. Quando uma tentativa de exploração não corresponde a nenhum deles, o IPS pode liberar a requisição sem gerar um alerta. Essa limitação é especialmente relevante no caso de vulnerabilidades *zero-day*, para as quais pode ainda não existir uma assinatura específica.

Com base nas abordagens discutidas no artigo [*Large Language Models for Network Intrusion Detection Systems*](https://arxiv.org/html/2507.04752v1), propõe-se desenvolver um agente que utilize um modelo de linguagem de grande porte (LLM) para complementar o motor de assinaturas. O agente analisaria sequências de requisições e registros do servidor em busca de comportamentos incomuns, inclusive quando nenhuma regra fosse acionada.

Uma anomalia, por si só, não confirma a exploração de uma vulnerabilidade desconhecida. Por isso, a proposta inicial prevê apenas a emissão de alertas para investigação. A avaliação compararia o IPS com e sem o agente, considerando a detecção de casos ausentes das regras, a taxa de falsos positivos e o tempo necessário para emitir os alertas.

## Autores

- **Henrique de Camargo Bricoleri**

## Demais anotações e referências

### Créditos e licenças das regras do NAXSI

As 12 assinaturas de [rules/signatures.yaml](rules/signatures.yaml) foram adaptadas em 18/12/2026 a partir do arquivo [naxsi_core.rules do NAXSI](https://github.com/wargio/naxsi/blob/82c8e732527818fc8a3d9e460a6d75e931782671/naxsi_rules/naxsi_core.rules). A adaptação incluiu a conversão dos padrões para expressões regulares compatíveis com Go e a tradução das descrições para o português. Cada entrada preserva o identificador original e o link para a regra de origem.

O NAXSI combina as correspondências por meio de uma pontuação. No IPS Go, as assinaturas públicas geram apenas alertas, pois um padrão isolado também pode aparecer em uma requisição legítima.

O [REUSE.toml do NAXSI](https://github.com/wargio/naxsi/blob/82c8e732527818fc8a3d9e460a6d75e931782671/REUSE.toml) registra os seguintes créditos e licenças para as regras utilizadas.

- © 2019 nbs-system — [GPL-3.0-or-later](rules/GPL-3.0-or-later.txt), declarada para o arquivo `naxsi_core.rules`.
- © 2022 Giovanni Dante Grazioli — [LGPL-3.0-only](rules/LGPL-3.0-only.txt), declarada para o diretório `naxsi_rules/`.

## Imagens/screenshots

### 1. Topologia do laboratório

As tabelas de roteamento mostram os dois sentidos da comunicação. O cliente acessa a rede B por `172.30.10.2` e o servidor responde à rede A por `172.30.20.2`.

![Contêineres do laboratório e tabelas de roteamento do cliente e do servidor](docs/imagens/01-laboratorio-docker.png)

### 2. Interceptação pela NFQUEUE

Com a inspeção ativa, o servidor respondeu com HTTP 200. Até esse ponto do teste, o IPS havia registrado 14 pacotes aceitos.

![Resposta HTTP 200 e confirmação de 14 pacotes aceitos pelo programa em Go](docs/imagens/02-interceptacao-nfqueue.png)

### 3. Detecção e bloqueio

A requisição que gerou apenas um alerta chegou ao servidor. Na tentativa bloqueada, o `curl` aguardou quatro segundos sem receber resposta. A requisição seguinte confirmou que o servidor continuava acessível.

![Teste de bloqueio com tempo de espera esgotado e 15 decisões registradas sem duplicatas](docs/imagens/03-deteccao-bloqueio.png)

### 4. Registros em JSON

O pacote 24 acionou a regra `LAB-ALERT` e recebeu o veredito `ACCEPT`. O pacote 31 também acionou a regra `LAB-DROP`, que teve prioridade e resultou em `DROP`.

![Eventos JSON dos pacotes 24 e 31 com as regras acionadas e os respectivos vereditos](docs/imagens/04-logs-json.png)

### 5. Recuperação após a interrupção do IPS

A interrupção do processo Go com a fila ativa bloqueou a comunicação. A captura mostra a recuperação após o reinício do IPS, com HTTP 200 e sete pacotes aceitos.

![Retorno da comunicação HTTP e conclusão do teste fail-closed](docs/imagens/05-fail-closed.png)

### 6. Avaliação experimental

Na [execução apresentada na captura](results/20261218T044018Z/resumo.json), a latência média das requisições legítimas passou de 0,441 ms para 0,964 ms, um acréscimo de 0,523 ms. As assinaturas públicas geraram 120 alertas nos 120 casos positivos e 40 alertas nas 200 requisições legítimas. Nenhuma requisição foi bloqueada. Os resultados descrevem apenas os 32 casos distintos do laboratório.

![Resumo da avaliação com 120 verdadeiros positivos, 40 falsos positivos e medidas de latência nos dois cenários](docs/imagens/06-avaliacao-experimental.png)
