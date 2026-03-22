# Análise: go-for-devops.pdf

> Livro: **Go for DevOps** — John Doak & David Justice (Packt, 2022)
> Curso analisado: **Go Mastery** (`treinamentos/golang/go-mastery/`)
> Data da análise: 2026-03-20

---

## 1. Tópicos Cobertos no PDF

O livro é organizado em três seções e 16 capítulos. Abaixo estão os principais tópicos por seção.

### Seção 1 — Getting Up and Running with Go (Caps. 1–8)

| Capítulo | Tópico principal |
|----------|-----------------|
| 1 | Go Language Basics: packages, tipos, loops, funções, pointers, structs, interfaces |
| 2 | Go Language Essentials: tratamento de erros, constants, defer/panic/recover, goroutines, channels, Context, testing, generics |
| 3 | Setting Up Your Environment: instalação, Go modules, go.mod |
| 4 | Filesystem Interactions: io.Reader/Writer, leitura/escrita de arquivos, streaming, os-agnostic paths, `embed`, `io/fs` |
| 5 | Using Common Data Formats: CSV, Excel (excelize), JSON (encoding/json, field tags), YAML |
| 6 | Interacting with Remote Data Sources: SQL (PostgreSQL), transações, storage abstractions, REST services e clients, **gRPC** (Protocol Buffers, client/server) |
| 7 | Writing Command-Line Tooling: `flag` package, flags customizadas, `Cobra` (estrutura avançada, generator), sinais de OS, Context para cancelamento |
| 8 | Automating Command-Line Tasks: `os/exec` para automação local, **SSH via Go** para automação remota, change automations, system agent (Install + SystemPerf) |

### Seção 2 — Instrumenting, Observing, and Responding (Caps. 9–11)

| Capítulo | Tópico principal |
|----------|-----------------|
| 9 | Observability with OpenTelemetry: structured logging com Zap, distributed tracing, instrumentação de métricas, Alertmanager |
| 10 | Automating Workflows with GitHub Actions: CI workflow, release workflow, **custom Go GitHub Action** (criação, publicação, semantic versioning, Marketplace) |
| 11 | Using ChatOps to Increase Efficiency: arquitetura de bot Ops, Slack app, event handlers, lexer/parser para comandos |

### Seção 3 — Cloud Ready Go (Caps. 12–16)

| Capítulo | Tópico principal |
|----------|-----------------|
| 12 | Creating Immutable Infrastructure Using Packer: AMI, provisioners, **plugin customizado para Packer** (escrita, release, uso e debug) |
| 13 | Infrastructure as Code with Terraform: IaC, providers básicos, **custom Terraform provider** (pet store example, publicação) |
| 14 | Deploying and Building Applications in Kubernetes: interação com K8s API, deploy de app HTTP, **CRDs e Operators** (Custom Resource Definitions, controllers) |
| 15 | Programming the Cloud: Azure APIs, RBAC, Resource Manager, Azure SDK para Go, VMs, Storage accounts |
| 16 | Designing for Chaos: circuit breakers, backoff, rate limiters (channel-based e token-bucket), workflows idempotentes e repetíveis, three-way handshakes, policy engine, **emergency stop pattern** |

---

## 2. Lacunas Identificadas no Curso

### Lacuna 1

- **Tópico ausente ou raso:** SSH para automação remota — conexão Go → servidor remoto, execução de comandos via SSH, automação de mudanças em lotes de servidores.
- **Localização no PDF:** Capítulo 8, seção "Using SSH in Go to automate remote changes" (pgs. 240–258). O PDF mostra como conectar a outro sistema, executar comandos, e escrever *change automations* com lógica de rollback.
- **Fase do curso afetada:** "nenhuma fase cobre". A fase 11 toca em automação de infra, mas não há labs ou exercícios sobre SSH nativo em Go.
- **Severidade:** Alta — o público-alvo (DevOps/SRE) usa automação SSH constantemente; é um gap direto no perfil prometido.

### Lacuna 2

- **Tópico ausente ou raso:** `os/exec` para automação de tarefas locais — execução de processos externos, determinação de disponibilidade de ferramentas essenciais, agente de sistema (Install + SystemPerf).
- **Localização no PDF:** Capítulo 8, seção "Using os/exec to automate local changes" (pgs. 230–240) e "Writing a system agent" (pgs. 259–267).
- **Fase do curso afetada:** Fase 08 (`fase-08-o-artesao/`) menciona CLIs com Cobra, mas não cobre `os/exec` para orquestrar processos externos nem a construção de um agente de sistema.
- **Severidade:** Alta — automação de ferramentas externas (git, kubectl, terraform, ansible) via `os/exec` é uso diário para SRE/DevOps.

### Lacuna 3

- **Tópico ausente ou raso:** GitHub Actions com Go — criação de uma *custom GitHub Action* em Go, publicação no Marketplace, versionamento semântico de actions.
- **Localização no PDF:** Capítulo 10 inteiro (pgs. 316–364). O PDF usa o projeto "tweeter" como fio condutor, cobrindo CI workflow, release workflow, criação de action customizada e publicação.
- **Fase do curso afetada:** Fase 10 (`fase-10-o-mestre/`) inclui um lab de CI/CD (`lab_04_cicd.go`) e cobre GitHub Actions para build/test/lint/docker, mas **não cobre** a criação de uma Action customizada em Go nem publicação no Marketplace.
- **Severidade:** Alta — o curso promete que o aluno poderá "contribuir para o ecossistema cloud-native"; criar e publicar uma GitHub Action é exatamente isso.

### Lacuna 4

- **Tópico ausente ou raso:** ChatOps com Go — construção de bot Slack, event handlers, arquitetura de Ops service, parsing de comandos (lexer/parser).
- **Localização no PDF:** Capítulo 11 inteiro (pgs. 368–395).
- **Fase do curso afetada:** Fase 11 menciona "Incident Bot (ChatOps)" no banco de desafios (desafio 08), mas não há nenhum módulo nem lab ensinando a construção de um bot Slack ou a integração com APIs de chat. O desafio pressupõe conhecimento que não é ensinado no curso.
- **Severidade:** Alta — o desafio `08-incident-bot/` está no banco de desafios como opção válida, mas o pré-requisito não é ensinado em nenhuma fase.

### Lacuna 5

- **Tópico ausente ou raso:** Packer — construção de AMIs (Amazon Machine Images), validação com Goss, criação de **plugin customizado para Packer** em Go.
- **Localização no PDF:** Capítulo 12 inteiro (pgs. 400–436).
- **Fase do curso afetada:** "nenhuma fase cobre". A fase 11 menciona Terraform e Kubernetes, mas Packer não aparece em nenhum módulo, lab ou exercício do curso.
- **Severidade:** Média — Packer é relevante para engenheiros de plataforma que trabalham com imagens de VM, mas é menos universal que SSH/exec no cotidiano DevOps/Kubernetes.

### Lacuna 6

- **Tópico ausente ou raso:** Azure SDK para Go — autenticação, RBAC, Azure Resource Manager, criação de VMs e Storage accounts via código Go.
- **Localização no PDF:** Capítulo 15 inteiro (pgs. 518–546).
- **Fase do curso afetada:** Fase 11 cobre AWS (via referência ao `infra-vision-analyzer`) e GCP superficialmente, mas **não cobre** Azure SDK para Go nem outros cloud SDKs de forma prática.
- **Severidade:** Média — o curso foca em AWS; a ausência de Azure é uma lacuna de cobertura multi-cloud, relevante para engenheiros que trabalham em ambientes híbridos.

### Lacuna 7

- **Tópico ausente ou raso:** Designing for Chaos — token-bucket rate limiter (implementação do zero), backoff com jitter, política de engine programável em Go, *emergency stop pattern* (kill switch distribuído).
- **Localização no PDF:** Capítulo 16 inteiro (pgs. 550–585). O PDF vai muito além do circuit breaker básico: mostra o padrão de three-way handshake para evitar perda de workflow, sistema de policy engine e o caso real do backbone de rede do Google.
- **Fase do curso afetada:** Fase 10 (`fase-10-o-mestre/`) cobre circuit breaker com `sony/gobreaker` e health checks avançados, e o exercício `ex_12_circuit_breaker.go` existe. Porém: token-bucket rate limiter (implementação própria, não apenas uso de library), backoff com jitter, policy engine e emergency stop não são abordados.
- **Severidade:** Média — o curso toca na superfície do tema; o PDF aprofunda com padrões de produção reais que são críticos para SRE.

### Lacuna 8

- **Tópico ausente ou raso:** CSV com `encoding/csv` e integração com Excel via `excelize` — o PDF dedica uma seção inteira a formatos de dados comuns usados em automação.
- **Localização no PDF:** Capítulo 5 (pgs. 134–162) — CSV com `strings`, `encoding/csv` e `excelize`; YAML encoding.
- **Fase do curso afetada:** Fase 03 (`fase-03-o-arsenal/`) inclui `ex_04_csv_parser.go`, mas não vai além do parsing básico. YAML e Excel (`excelize`) não aparecem em nenhuma fase.
- **Severidade:** Baixa — CSV básico está coberto; YAML e Excel são úteis mas não críticos para o perfil principal.

### Lacuna 9

- **Tópico ausente ou raso:** gRPC com streaming (server-side stream), protocol buffers avançados e geração de código com `protoc`.
- **Localização no PDF:** Capítulo 6, seção "Developing gRPC services and clients" (pgs. 186–200) — cobre protoc, client, server, binários e company-standard RPC.
- **Fase do curso afetada:** Fase 10 (`fase-10-o-mestre/`) tem `lab_05_grpc.go` e `ex_07_grpc.go` cobrindo gRPC básico. Porém, streaming bidirecional e os detalhes de protoc e geração de código não são explicitados nos exercícios.
- **Severidade:** Baixa — o básico está coberto; streaming é avançado e pode ser aprendido como extensão natural.

---

## 3. Qualidade Pedagógica

### Uso de Exemplos Práticos

**PDF (Go for DevOps):** O livro usa um fio condutor de casos reais ao longo de todo o texto — rede do Google, satélites, automação de BGP, AWS, Azure — os exemplos são de engenharia de produção. Cada capítulo entrega um artefato executável completo (uma CLI, um bot, um provider). O rigor técnico é alto, mas a progressão entre capítulos pode ser abrupta para iniciantes.

**Curso Go Mastery:** Os exemplos são bem construídos para quem está aprendendo Go do zero: usam analogias do mundo real (restaurante para goroutines, kit de construção para o Go), são progressivos e conectados ao projeto de referência (`infra-vision-analyzer`). No entanto, os exemplos são mais acadêmicos e menos focados em artefatos completos de produção como o PDF faz.

**Veredito:** O PDF é superior em realismo de produção. O curso é superior em acessibilidade e progressão pedagógica para iniciantes.

### Progressão de Dificuldade

**PDF:** A progressão é linear por seção, mas assume que o leitor já conhece Go básico desde o início. A Seção 1 (caps. 1–2) cobre fundamentos de forma compacta e segue direto para uso prático. Não há exercícios graduados — o leitor implementa o exemplo completo ou não.

**Curso Go Mastery:** A progressão é muito bem estruturada: Fácil → Médio → Difícil → Desafio dentro de cada fase, e a trilha de 11 fases cobre zero ao profissional de forma ordenada. A separação entre labs guiados, exercícios e projetos de fase é clara e eficaz. Este é o ponto forte do curso.

**Veredito:** O curso é claramente superior em progressão pedagógica. O PDF não tem essa estrutura.

### Exercícios e Projetos

**PDF:** Não há exercícios formais. Cada capítulo tem um ou dois projetos completos que o leitor implementa seguindo o texto. A avaliação é implícita — se o código funciona, o conceito foi assimilado.

**Curso Go Mastery:** 129+ exercícios, 12 projetos de fase, 10 desafios finais com critérios de avaliação explícitos e checklist de conclusão por fase. O banco de desafios finais é bem elaborado e conecta múltiplas fases em um projeto integrador real. Esta é a maior vantagem do curso.

**Veredito:** O curso é muito superior em exercícios estruturados e avaliação. O PDF é um livro de referência, não um curso.

---

## 4. Recomendações Específicas

### Recomendação 1 — Adicionar módulo de automação com `os/exec` e SSH

**Problema:** Lacunas 1 e 2 — `os/exec` e SSH são ausentes ou superficiais.

**Ação sugerida:** Adicionar um novo módulo na Fase 08 ou criar uma Fase 08b dedicada a automação de sistemas. Conteúdo mínimo:
- `os/exec`: executar comandos externos, capturar stdout/stderr, verificar disponibilidade de ferramentas
- SSH nativo com `golang.org/x/crypto/ssh`: conexão, execução remota, transferência de arquivos
- Exercício integrador: script Go que faz deploy via SSH em múltiplos hosts

**Arquivo a modificar:**
`treinamentos/golang/go-mastery/fase-08-o-artesao/README.md`
(ou criar `fase-08b-o-automatizador/README.md`)

---

### Recomendação 2 — Enriquecer a Fase 10 com criação de GitHub Action customizada

**Problema:** Lacuna 3 — o curso ensina a consumir GitHub Actions mas não a criar e publicar uma.

**Ação sugerida:** Adicionar um novo módulo na Fase 10 com:
- Estrutura de uma custom Action em Go (`action.yml`, metadata)
- Implementação do binário Go que executa a lógica da action
- Publicação no GitHub Marketplace (semantic versioning, `ghcr.io`)
- Exercício: criar uma action que valida `go vet` e publica um report

**Arquivo a modificar:**
`treinamentos/golang/go-mastery/fase-10-o-mestre/README.md`
— adicionar `lab_X_custom_action.go` e `ex_XX_github_action.go`

---

### Recomendação 3 — Adicionar módulo de ChatOps na Fase 11

**Problema:** Lacuna 4 — o desafio `08-incident-bot/` exige conhecimento de construção de bots Slack que não é ensinado em nenhuma fase.

**Ação sugerida:** Adicionar um Módulo 6 na Fase 11 cobrindo:
- Arquitetura de bot Ops: webhook vs. socket mode
- Slack SDK para Go: event handlers, slash commands, interactive components
- Parsing simples de comandos (lexer de expressões regulares vs. parser manual)
- Exercício: bot que responde a `/status <servico>` consultando uma API interna

**Arquivo a modificar:**
`treinamentos/golang/go-mastery/fase-11-o-engenheiro-de-plataforma/README.md`
— adicionar `lab_05_chatops.go` e `ex_16`, `ex_17`, `ex_18`

---

### Recomendação 4 — Aprofundar Designing for Chaos na Fase 10

**Problema:** Lacuna 7 — o curso toca em circuit breaker mas não cobre token-bucket rate limiter from scratch, backoff com jitter e emergency stop pattern.

**Ação sugerida:** Expandir a seção de Chaos Engineering na Fase 10 com:
- Implementação manual de token-bucket rate limiter (não apenas uso de library)
- Backoff exponencial com jitter (evitar thundering herd)
- Emergency stop pattern: kill switch distribuído com etcd ou Redis
- Caso de estudo real (referência ao caso Google do PDF, cap. 16)

**Arquivo a modificar:**
`treinamentos/golang/go-mastery/fase-10-o-mestre/README.md`
— expandir `lab_10_chaos.go` e adicionar `ex_13_backoff.go`, `ex_14_emergency_stop.go`

---

### Recomendação 5 — Adicionar YAML e `excelize` na Fase 03

**Problema:** Lacuna 8 — YAML e Excel são formatos comuns em automação DevOps (Helm values, pipelines, relatórios) mas não são abordados.

**Ação sugerida:** Adicionar dois novos labs e exercícios na Fase 03:
- `lab_07_yaml.go`: leitura e escrita de YAML com `gopkg.in/yaml.v3`; casos de uso com Kubernetes manifests
- `lab_08_excel.go`: criação e leitura de planilhas com `excelize`; relatório de métricas em Excel
- Exercício: converter manifesto Kubernetes de YAML para JSON e vice-versa

**Arquivo a modificar:**
`treinamentos/golang/go-mastery/fase-03-o-arsenal/README.md`

---

### Recomendação 6 — Documentar o gap de Packer como referência bibliográfica

**Problema:** Lacuna 5 — Packer não é coberto no curso; um aluno que quer aprender a criar plugins de Packer em Go não tem guia.

**Ação sugerida:** Sem necessidade de criar uma fase completa, mas recomenda-se adicionar uma seção "Além do Curso" na Fase 11 apontando o Capítulo 12 do "Go for DevOps" como leitura complementar oficial para quem trabalha com immutable infrastructure.

**Arquivo a modificar:**
`treinamentos/golang/go-mastery/fase-11-o-engenheiro-de-plataforma/README.md`
— adicionar seção `## Leituras Complementares` ao final

---

### Recomendação 7 — Adicionar Azure SDK como módulo opcional na Fase 11

**Problema:** Lacuna 6 — o curso é AWS-centric; engenheiros que trabalham com Azure não têm cobertura.

**Ação sugerida:** Adicionar um Módulo 7 opcional na Fase 11:
- Azure SDK para Go: autenticação com `azidentity`, listagem de recursos, criação de VMs
- Marcar como "opcional" para não bloquear quem não usa Azure
- Referência ao Capítulo 15 do "Go for DevOps" como material base

**Arquivo a modificar:**
`treinamentos/golang/go-mastery/fase-11-o-engenheiro-de-plataforma/README.md`

---

*Referência primária deste relatório: Go for DevOps, John Doak & David Justice, Packt Publishing, 2022 (ISBN 978-1-80181-889-6)*
