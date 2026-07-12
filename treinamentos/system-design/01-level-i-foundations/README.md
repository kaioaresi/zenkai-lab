# Level I

## Vision

**System Design Foundations** é uma formação profissional para engenheiros de software com conhecimentos básicos que precisam deixar de enxergar apenas código e passar a raciocinar sobre o sistema completo. A previsão oficial atual é **64 horas na trilha essencial**, sujeita à calibração dos módulos ainda não implementados.

O nível segue a progressão **problema → modelo → mecanismo → evidência → decisão**. O estudante começa definindo requisitos, acompanha uma requisição pela Internet, constrói um monólito em camadas, modela sua API e seus dados, mede gargalos, adiciona cache e escala horizontalmente. Segurança, disponibilidade e observabilidade são introduzidas apenas na profundidade necessária para projetar sistemas pequenos e médios.

Este documento é a especificação do currículo. Ele define o que cada aula deverá ensinar e produzir, mas não contém o conteúdo das aulas.

### Start here

1. Leia o [setup](./setup/README.md).
2. Execute o [diagnóstico de entrada](./assessments/entry-diagnostic.md).
3. Use o [plano de revisão](./setup/prerequisite-review-plan.md) quando necessário.
4. Valide o [starter executável](./starter/).
5. Mantenha o [índice de progresso](./progress.md).
6. Consulte o [glossário português–inglês](./glossary.md).
7. Inicie o [Module 1](./module-01/) somente após o ambiente estar pronto.

O currículo abaixo especifica os oito módulos. Apenas módulos com `Implementation status` e pacote executável devem ser considerados implementados.

### Resultado profissional esperado

Ao final, o estudante será capaz de:

- explicar como uma requisição percorre navegador, DNS, rede, servidor, aplicação e banco de dados;
- ler e produzir diagramas de contexto, containers, sequência e deployment;
- transformar necessidades de negócio em requisitos funcionais, atributos de qualidade e restrições;
- projetar e implementar uma API HTTP monolítica, persistente, conteinerizada e observável;
- diagnosticar gargalos simples com medições de latência, throughput, erros e saturação;
- comparar alternativas de arquitetura e recomendar uma delas com critérios explícitos;
- defender decisões por meio de ADRs, evidências experimentais e comunicação técnica.

### Carga horária

| Componente | Previsão |
|---|---:|
| Fundação, setup e diagnóstico | 2 h |
| Module 1 — estimativa tecnicamente revisada, ainda sem piloto | 9 h 15 min |
| Modules 2–8 ainda estimados | 48 h 45 min |
| Exame, aceitação e defesa final | 4 h |
| **Total essencial previsto** | **64 h** |

## Objectives

### Learning objectives

1. Separar problema, requisito, restrição, hipótese e solução.
2. Usar estimativas simples para orientar decisões sem criar falsa precisão.
3. Explicar as camadas fundamentais da Internet e do protocolo HTTP.
4. Reconhecer responsabilidades de cliente, proxy, aplicação, cache e banco.
5. Escolher uma arquitetura monolítica apropriada antes de distribuir o sistema.
6. Projetar contratos HTTP previsíveis, seguros e documentados.
7. Modelar dados relacionais e explicar índices e transações.
8. Medir desempenho antes de otimizar.
9. Aplicar cache e escalabilidade horizontal com consciência de estado e consistência.
10. Projetar disponibilidade, segurança e observabilidade básicas.
11. Registrar decisões e conduzir uma revisão arquitetural.

### Skills acquired

| Dimensão | Competência observável |
|---|---|
| Understanding | Descrever componentes, fluxos, falhas e dependências de um sistema web. |
| Explaining | Comunicar arquitetura para públicos técnicos e de produto. |
| Drawing | Criar diagramas C4 de contexto/containers, sequência e deployment. |
| Implementing | Construir uma aplicação HTTP com SQLite, Redis opcional, Nginx e Docker. |
| Defending | Justificar decisões com requisitos, métricas e trade-offs. |
| Criticizing | Identificar gargalos, acoplamentos, riscos e alternativas. |
| Documenting | Produzir requisitos, OpenAPI, runbook, ADRs e proposta arquitetural. |

### Portfolio produced

O portfólio final conterá 24 artefatos versionados, o repositório executável do capstone, diagramas, contrato OpenAPI, modelo de dados, benchmarks, dashboard mínimo, threat model, runbook, ADRs e gravação ou ata da defesa.

## Student Profile

### Expected student profile

- Desenvolvedor júnior ou pleno em início de evolução arquitetural.
- Profissional de QA, DevOps, SRE ou suporte com experiência básica em aplicações.
- Estudante capaz de programar uma pequena aplicação, mas ainda sem método de System Design.
- Não é necessário ter experiência com cloud, Kubernetes ou sistemas distribuídos.

### Prerequisites

- Programar funções, estruturas de dados básicas e testes em uma linguagem à escolha.
- Usar Git, terminal, editor e gerenciador de dependências.
- Ler JSON e SQL básico (`SELECT`, `INSERT`, `UPDATE`, `DELETE`).
- Compreender processo, arquivo, porta e variável de ambiente em nível introdutório.
- Dispor de Git, Docker, `curl` ou HTTPie, SQLite e uma ferramenta de diagramas.

### Diagnostic entry check

Antes da primeira aula, o estudante deve criar um repositório, executar um servidor HTTP de exemplo, chamar uma rota com `curl`, salvar um registro no SQLite e desenhar cliente → servidor → banco. Falhas são usadas para recomendar revisão de pré-requisitos, não para reprovação.

### Common mistakes students make

- começar pela tecnologia antes de entender o problema;
- chamar todo requisito de “alta disponibilidade” sem métrica;
- desenhar caixas sem responsabilidades, fluxos ou limites de confiança;
- confundir Internet, Web, HTTP, TCP, DNS e TLS;
- criar microserviços para parecer escalável;
- usar verbos e status HTTP sem semântica consistente;
- escolher banco por popularidade, não pelo padrão de acesso;
- adicionar índice ou cache sem medir e sem estratégia de invalidação;
- confundir mais instâncias com maior disponibilidade garantida;
- observar somente logs e ignorar métricas, correlação e experiência do usuário;
- defender uma escolha ocultando desvantagens;
- produzir documentação que não corresponde ao sistema executável.

## Modules

### Module 1 — Architecture Thinking and Visual Language

**Objective:** aprender a definir o problema antes da solução e representar arquitetura de forma legível.

**Why now:** todas as decisões posteriores dependem de requisitos verificáveis e de uma linguagem visual comum.

**Module artifact:** brief arquitetural inicial com requisitos, estimativas e três diagramas coerentes.

**Implementation status:** quality-reviewed package available in [module-01](./module-01/), with autonomous lessons, structural validators, assessments, separated solutions and instructor guide. Technical checks exist; pilot evidence and formal pedagogical approval do not yet exist.

#### Lessons

##### Lesson 1.1 — From Business Need to System Boundary

- **Lesson Name:** Da necessidade de negócio à fronteira do sistema.
- **Learning Goal:** distinguir objetivo, usuário, fluxo, escopo, restrição, hipótese e decisão.
- **Business Problem:** equipes constroem recursos corretos para o problema errado porque não alinham valor e escopo.
- **Technical Problem:** não existe uma fronteira clara para decidir o que pertence ao sistema e quais atores externos participam.
- **Expected Outcome:** brief de uma página para um serviço de agendamento, com atores, casos de uso, fora de escopo e perguntas abertas.
- **Prerequisites:** diagnóstico de entrada.
- **Concepts Covered:** system boundary, stakeholder, use case, functional requirement, constraint, assumption, risk.
- **Estimated Duration:** 1 h.
- **Hands-on Lab:** entrevistar um “product owner” a partir de um cenário fornecido e converter respostas em um problem statement versionado.
- **Architecture Diagram Required:** diagrama informal de contexto com pessoas, sistema e dependências externas.
- **Mental Model:** a arquitetura é o mapa de uma viagem; antes de escolher o veículo é preciso saber destino, passageiros e limites.
- **Real-world Example:** agendamento de consultas de uma clínica que hoje depende de telefone e planilha.
- **Alternative Solutions:** automatizar apenas a agenda; criar um portal completo com pagamentos e notificações.
- **Trade-offs:** escopo menor entrega aprendizado rápido e reduz risco, mas adia integrações; escopo maior promete mais valor, porém aumenta custo, prazo e superfície de falha.
- **Interview Questions:** “Como você começa um System Design?”; “O que você declararia fora de escopo?”
- **Aramenteio Challenge:** **Explain** o problema; **Draw** a fronteira; **Defend** o escopo; **Implement** o brief em Markdown; **Critique** três ambiguidades; **Write** a proposta de uma página.
- **Recommended Websites:** [C4 Model](https://c4model.com/), [Excalidraw](https://excalidraw.com/), [diagrams.net](https://www.diagrams.net/).
- **Recommended Reading:** C4 Model, “Diagrams” e “System context diagram”.
- **Success Criteria:** outra pessoa identifica usuários, valor, fronteira e exclusões sem explicação oral adicional.

##### Lesson 1.2 — Requirements, Quality Attributes and Constraints

- **Lesson Name:** Requisitos funcionais, atributos de qualidade e restrições.
- **Learning Goal:** transformar palavras vagas em critérios arquiteturais mensuráveis.
- **Business Problem:** “rápido”, “seguro” e “sempre disponível” criam expectativas incompatíveis.
- **Technical Problem:** sem cenários e métricas, não é possível avaliar se uma arquitetura atende ao objetivo.
- **Expected Outcome:** catálogo priorizado de requisitos e quality attribute scenarios para latência, disponibilidade, segurança e custo.
- **Prerequisites:** Lesson 1.1.
- **Concepts Covered:** functional/non-functional requirements, quality attributes, acceptance criteria, constraints, priorities, risk.
- **Estimated Duration:** 1 h.
- **Hands-on Lab:** reescrever dez requisitos vagos usando estímulo, ambiente, resposta e medida; classificar Must/Should/Could.
- **Architecture Diagram Required:** árvore de drivers mostrando negócio → atributos → decisões futuras.
- **Mental Model:** requisitos são a régua; sem marcações, qualquer construção parece correta.
- **Real-world Example:** checkout que precisa confirmar pedidos em até 500 ms no percentil 95 durante campanha.
- **Alternative Solutions:** metas absolutas; objetivos por percentil e janela; baseline seguido de melhoria incremental.
- **Trade-offs:** metas agressivas melhoram experiência, mas elevam custo e complexidade; metas frouxas reduzem custo, mas escondem degradação.
- **Interview Questions:** “Qual a diferença entre requisito e restrição?”; “Como tornar ‘alta disponibilidade’ verificável?”
- **Aramenteio Challenge:** **Explain** quatro atributos; **Draw** a árvore; **Defend** prioridades; **Implement** critérios testáveis; **Critique** metas conflitantes; **Write** o catálogo de requisitos.
- **Recommended Websites:** [arc42 Quality Requirements](https://docs.arc42.org/section-10/), [C4 Model](https://c4model.com/).
- **Recommended Reading:** ISO/IEC 25010 overview; arc42, seção “Quality Requirements”.
- **Success Criteria:** cada atributo prioritário possui cenário, métrica, limiar e justificativa de negócio.

##### Lesson 1.3 — Estimates and Architecture Diagrams

- **Lesson Name:** Estimativas de guardanapo e diagramas que comunicam.
- **Learning Goal:** estimar ordem de grandeza e selecionar o diagrama adequado para cada pergunta.
- **Business Problem:** decisões de investimento são tomadas sem noção de volume ou por diagramas incompreensíveis.
- **Technical Problem:** o time não sabe se projeta para dezenas ou milhões de operações nem consegue comunicar estrutura e fluxo.
- **Expected Outcome:** folha de estimativas e conjunto C4 contexto/containers mais um diagrama de sequência.
- **Prerequisites:** Lessons 1.1–1.2.
- **Concepts Covered:** requests per second, storage growth, bandwidth, peak factor, assumptions, C4, sequence, deployment, diagram legend.
- **Estimated Duration:** 1 h 15 min.
- **Hands-on Lab:** estimar tráfego e armazenamento do agendamento por um ano e desenhar os três diagramas no Excalidraw ou diagrams.net.
- **Architecture Diagram Required:** C4 contexto, C4 containers e sequência “criar agendamento”.
- **Mental Model:** estimativa é bússola, não GPS; indica direção e ordem de grandeza, não precisão ilusória.
- **Real-world Example:** decidir se uma clínica precisa de uma única instância e SQLite ou de infraestrutura maior.
- **Alternative Solutions:** cálculo manual; planilha parametrizada; benchmark precoce.
- **Trade-offs:** estimar é rápido e barato, porém depende de hipóteses; benchmark oferece evidência, mas exige implementação e ambiente representativo.
- **Interview Questions:** “Como estima QPS de pico?”; “Quando usar contexto, container, sequência ou deployment?”
- **Aramenteio Challenge:** **Explain** premissas; **Draw** três visões; **Defend** números; **Implement** planilha reproduzível; **Critique** falsa precisão; **Write** notas e legenda.
- **Recommended Websites:** [C4 diagrams](https://c4model.com/diagrams), [Google Sheets](https://www.google.com/sheets/about/), [diagrams.net](https://www.diagrams.net/).
- **Recommended Reading:** C4 Model, “Diagram review checklist”; capítulos introdutórios de estimativa em *Designing Data-Intensive Applications* apenas como visão geral.
- **Success Criteria:** cálculos são reproduzíveis, unidades estão corretas e cada diagrama responde a uma pergunta distinta sem misturar níveis.

### Module 2 — A Request Through the Internet

**Objective:** explicar, observar e diagnosticar o caminho de uma requisição web do cliente até a aplicação.

**Why now:** arquitetura web, APIs, desempenho e segurança exigem um modelo correto da rede antes de discutir servidores e dados.

**Module artifact:** relatório de investigação de uma requisição contendo resolução DNS, conexão, TLS, HTTP e waterfall de latência.

#### Lessons

##### Lesson 2.1 — Client, Server, URL and the Web

- **Lesson Name:** Cliente, servidor, URL, Internet e Web.
- **Learning Goal:** explicar os papéis e decompor uma URL sem confundir infraestrutura com aplicação.
- **Business Problem:** falhas percebidas como “site fora” podem estar no cliente, na rede ou no servidor.
- **Technical Problem:** ausência de um modelo ponta a ponta impede isolar a camada responsável.
- **Expected Outcome:** narrativa e diagrama do carregamento de uma página, com componentes da URL anotados.
- **Prerequisites:** Module 1.
- **Concepts Covered:** Internet versus Web, client/server roles, origin, URL scheme/host/port/path/query/fragment, request/response.
- **Estimated Duration:** 1 h 15 min.
- **Hands-on Lab:** usar DevTools e `curl -v` para observar recursos, URLs, headers e tempos de um site de teste.
- **Architecture Diagram Required:** fluxo browser → Internet → web server → application → database.
- **Mental Model:** a Internet é a malha rodoviária; a Web é um serviço de entrega que usa essa malha.
- **Real-world Example:** navegador carregando HTML e depois requisitando CSS, JavaScript e imagens.
- **Alternative Solutions:** aplicação web; aplicativo nativo consumindo a mesma API; página estática servida por CDN.
- **Trade-offs:** web reduz distribuição de cliente, mas depende do navegador e da rede; nativo controla mais a experiência, porém aumenta ciclo de release.
- **Interview Questions:** “O que acontece ao digitar uma URL?”; “Qual a diferença entre host, origin e path?”
- **Aramenteio Challenge:** **Explain** o carregamento; **Draw** o fluxo; **Defend** web versus nativo; **Implement** coleta com `curl`; **Critique** pontos de falha; **Write** relatório anotado.
- **Recommended Websites:** [MDN — How the web works](https://developer.mozilla.org/en-US/docs/Learn_web_development/Getting_started/Web_standards/How_the_web_works), [Chrome DevTools Network](https://developer.chrome.com/docs/devtools/network/).
- **Recommended Reading:** MDN, “How browsers load websites”.
- **Success Criteria:** o estudante identifica cada parte da URL e localiza ao menos cinco etapas do fluxo sem saltar diretamente para o backend.

##### Lesson 2.2 — DNS, IP, Ports and Routing

- **Lesson Name:** DNS, endereços IP, portas e roteamento.
- **Learning Goal:** explicar como um nome se torna um destino alcançável e diagnosticar falhas básicas.
- **Business Problem:** domínio correto pode não alcançar o serviço por configuração, propagação ou porta incorreta.
- **Technical Problem:** distinguir resolução de nome, endereçamento, rota e processo que escuta uma porta.
- **Expected Outcome:** mapa DNS e evidências de consultas e conectividade.
- **Prerequisites:** Lesson 2.1.
- **Concepts Covered:** DNS hierarchy, resolver, authoritative server, A/AAAA/CNAME, TTL, IP, port, localhost, NAT em alto nível, routing em alto nível.
- **Estimated Duration:** 1 h 15 min.
- **Hands-on Lab:** executar `dig`/`nslookup`, `traceroute` quando permitido, `ss`/`lsof` e comparar domínio, IP e porta local.
- **Architecture Diagram Required:** sequência stub resolver → recursive resolver → authoritative DNS → IP → server port.
- **Mental Model:** DNS é a lista de contatos; IP é o endereço do prédio; porta é a sala onde o serviço atende.
- **Real-world Example:** migração de domínio com TTL reduzido antes da troca de endereço.
- **Alternative Solutions:** acesso direto por IP; DNS público; entrada fixa em arquivo `hosts` para desenvolvimento.
- **Trade-offs:** DNS desacopla nome e endereço, mas introduz cache e propagação; IP direto simplifica teste, porém quebra mobilidade e TLS por nome.
- **Interview Questions:** “O que um CNAME resolve?”; “Por que uma mudança DNS não aparece imediatamente?”
- **Aramenteio Challenge:** **Explain** resolução; **Draw** a sequência; **Defend** TTL; **Implement** diagnóstico; **Critique** uso de IP direto; **Write** playbook de cinco passos.
- **Recommended Websites:** [Cloudflare Learning Center — DNS](https://www.cloudflare.com/learning/dns/what-is-dns/), [ICANN Lookup](https://lookup.icann.org/).
- **Recommended Reading:** RFC 1034, seções introdutórias; documentação do comando `dig`.
- **Success Criteria:** separar corretamente erro DNS, erro de rota, conexão recusada e aplicação respondendo erro.

##### Lesson 2.3 — TCP, Connections and TLS

- **Lesson Name:** Conexões TCP e proteção com TLS.
- **Learning Goal:** compreender conexão confiável, handshake, perda, timeout e proteção de dados em trânsito sem aprofundar criptografia.
- **Business Problem:** conexões lentas ou inseguras degradam conversão e expõem informações.
- **Technical Problem:** latência de estabelecimento e confiança no servidor são invisíveis no código da aplicação.
- **Expected Outcome:** diagrama de sequência com conexão TCP, negociação TLS e requisição HTTP.
- **Prerequisites:** Lesson 2.2.
- **Concepts Covered:** packets, TCP connection, three-way handshake, retransmission em alto nível, connection reuse, TLS certificate, encryption in transit, handshake cost.
- **Estimated Duration:** 1 h 15 min.
- **Hands-on Lab:** inspecionar `curl -v`, certificado com `openssl s_client` e comparar primeira conexão com conexão reutilizada.
- **Architecture Diagram Required:** sequência DNS → TCP handshake → TLS handshake → HTTP request/response.
- **Mental Model:** TCP é uma chamada confirmada; TLS verifica com quem se fala e cria um envelope protegido para a conversa.
- **Real-world Example:** certificado expirado bloqueando checkout mesmo com aplicação saudável.
- **Alternative Solutions:** HTTP sem TLS em laboratório isolado; HTTPS terminado no proxy; TLS direto na aplicação.
- **Trade-offs:** terminar TLS no proxy centraliza certificados e reduz carga da aplicação, mas cria uma fronteira de confiança interna; ponta a ponta aumenta proteção e operação.
- **Interview Questions:** “Por que HTTPS pode adicionar latência?”; “O que TLS protege e o que não protege?”
- **Aramenteio Challenge:** **Explain** handshakes; **Draw** a sequência; **Defend** terminação TLS; **Implement** inspeção do certificado; **Critique** HTTP interno; **Write** nota de fronteiras de confiança.
- **Recommended Websites:** [MDN — TLS](https://developer.mozilla.org/en-US/docs/Glossary/TLS), [OpenSSL documentation](https://docs.openssl.org/).
- **Recommended Reading:** Cloudflare Learning Center, “What happens in a TLS handshake?”.
- **Success Criteria:** explicar latência inicial, reutilização de conexão, identidade do servidor e confidencialidade sem afirmar que TLS torna a aplicação segura por completo.

##### Lesson 2.4 — HTTP Semantics and Debugging

- **Lesson Name:** Semântica HTTP e depuração de requisições.
- **Learning Goal:** construir e interpretar requisições e respostas corretas.
- **Business Problem:** integrações falham quando clientes e servidores discordam sobre intenção, formato ou erro.
- **Technical Problem:** métodos, headers, status, body, idempotência, cache e cookies são usados sem semântica consistente.
- **Expected Outcome:** coleção reproduzível de chamadas e tabela de decisões HTTP para o capstone.
- **Prerequisites:** Lessons 2.1–2.3.
- **Concepts Covered:** methods, safe/idempotent, status classes, headers, media types, content negotiation, cookies, stateless protocol, HTTP caching introduction.
- **Estimated Duration:** 1 h 15 min.
- **Hands-on Lab:** chamar uma API de teste com `curl`, HTTPie ou Postman; variar método, header e body; capturar respostas 2xx/4xx/5xx.
- **Architecture Diagram Required:** sequência com request line, headers/body, processamento e response status/headers/body.
- **Mental Model:** HTTP é um formulário de intenção padronizado; método e status devem dizer a verdade sobre a operação.
- **Real-world Example:** retry de um `POST` não idempotente criando pedido duplicado.
- **Alternative Solutions:** HTTP/JSON; formulário HTML; RPC — apenas comparação conceitual, sem aprofundar RPC.
- **Trade-offs:** HTTP/JSON é interoperável e observável, mas verboso; RPC pode ser eficiente, porém exige contrato e tooling específicos.
- **Interview Questions:** “PUT é sempre idempotente?”; “Quando usar 400, 404, 409 e 500?”
- **Aramenteio Challenge:** **Explain** semântica; **Draw** troca HTTP; **Defend** métodos/status; **Implement** coleção executável; **Critique** API inconsistente; **Write** guia de decisões.
- **Recommended Websites:** [MDN HTTP](https://developer.mozilla.org/en-US/docs/Web/HTTP), [HTTPie](https://httpie.io/docs/cli), [Postman Learning Center](https://learning.postman.com/).
- **Recommended Reading:** [RFC 9110 — HTTP Semantics](https://www.rfc-editor.org/rfc/rfc9110.html), seções 3, 9 e 15.
- **Success Criteria:** coleção executa do zero e o estudante justifica métodos, status e headers com semântica, não preferência pessoal.

### Module 3 — Application Architecture and Runtime

**Objective:** estruturar uma aplicação web simples, separar responsabilidades e empacotá-la de forma reproduzível.

**Why now:** depois de entender o protocolo, o estudante pode examinar como o servidor transforma uma requisição em comportamento e estado.

**Module artifact:** monólito em camadas executável em container, acompanhado de diagramas de containers, componentes e deployment.

#### Lessons

##### Lesson 3.1 — The Server Request Lifecycle

- **Lesson Name:** Ciclo de vida de uma requisição no servidor.
- **Learning Goal:** seguir uma requisição por listener, router, middleware, handler, domínio, repositório e resposta.
- **Business Problem:** uma mudança simples atravessa código sem dono e gera regressões.
- **Technical Problem:** responsabilidades de transporte, regra de negócio e persistência estão misturadas.
- **Expected Outcome:** trace manual e esqueleto de aplicação com uma rota de health e uma rota de negócio.
- **Prerequisites:** Module 2.
- **Concepts Covered:** process, port, web server, router, middleware, handler/controller, service/domain, repository, serialization, configuration.
- **Estimated Duration:** 1 h 15 min.
- **Hands-on Lab:** instrumentar logs temporários em cada etapa e acompanhar um correlation ID do recebimento à resposta.
- **Architecture Diagram Required:** sequência interna do request lifecycle e diagrama de componentes.
- **Mental Model:** a requisição percorre uma linha de montagem; cada estação tem uma responsabilidade e um contrato.
- **Real-world Example:** criação de agendamento passa por autenticação, validação, regra de conflito e persistência.
- **Alternative Solutions:** handler único; camadas explícitas; arquitetura orientada a features.
- **Trade-offs:** handler único é rápido para protótipo, mas mistura mudanças; camadas aumentam arquivos, porém isolam responsabilidades; feature-first melhora coesão, mas exige disciplina interna.
- **Interview Questions:** “O que acontece dentro do servidor após aceitar a conexão?”; “Onde colocar validação e regra de negócio?”
- **Aramenteio Challenge:** **Explain** o ciclo; **Draw** componentes; **Defend** fronteiras; **Implement** duas rotas; **Critique** acoplamentos; **Write** responsabilidades por camada.
- **Recommended Websites:** documentação oficial do framework escolhido; [12-Factor App — Config](https://12factor.net/config).
- **Recommended Reading:** *Patterns of Enterprise Application Architecture*, capítulos introdutórios sobre camadas, sem exigir padrões avançados.
- **Success Criteria:** transporte, regra e persistência podem ser identificados e testados separadamente.

##### Lesson 3.2 — Modular Monolith and Layered Architecture

- **Lesson Name:** Monólito modular e arquitetura em camadas.
- **Learning Goal:** escolher um monólito intencional e organizar limites internos sem microserviços prematuros.
- **Business Problem:** um produto pequeno precisa evoluir rapidamente com uma equipe pequena.
- **Technical Problem:** monólito sem modularidade vira acoplamento global; serviços separados introduzem rede e operação desnecessárias.
- **Expected Outcome:** estrutura modular do domínio de agendamentos e ADR “monólito modular versus serviços”.
- **Prerequisites:** Lesson 3.1.
- **Concepts Covered:** monolith, modular monolith, cohesion, coupling, layers, dependency direction, module boundary, shared database.
- **Estimated Duration:** 1 h 30 min.
- **Hands-on Lab:** refatorar o esqueleto em módulos `appointments`, `customers` e `health`, com testes de fronteira simples.
- **Architecture Diagram Required:** C4 container e componentes com dependências permitidas/proibidas.
- **Mental Model:** um prédio pode ter departamentos bem separados sem virar um conjunto de prédios conectados por estradas.
- **Real-world Example:** SaaS inicial mantido por cinco engenheiros com deploy único e módulos de negócio claros.
- **Alternative Solutions:** monólito em camadas; monólito modular; microserviços.
- **Trade-offs:** monólito simplifica deploy, transação e debugging, mas compartilha escala e falha; microserviços isolam evolução e escala, porém cobram rede, consistência e operação — temas do Level II.
- **Interview Questions:** “Quando um monólito é a melhor escolha?”; “Como evitar um distributed monolith?”
- **Aramenteio Challenge:** **Explain** as opções; **Draw** módulos; **Defend** monólito; **Implement** fronteiras; **Critique** risco de acoplamento; **Write** ADR-001.
- **Recommended Websites:** [C4 Model](https://c4model.com/), [Martin Fowler — Monolith First](https://martinfowler.com/bliki/MonolithFirst.html).
- **Recommended Reading:** *Fundamentals of Software Architecture*, seções sobre modularidade e atributos arquiteturais.
- **Success Criteria:** ADR conecta contexto, forças, decisão, consequências e sinais futuros de revisão.

##### Lesson 3.3 — State, Sessions and Containers

- **Lesson Name:** Estado da aplicação, sessões e execução em containers.
- **Learning Goal:** separar estado de processo, sessão e estado persistente para tornar execução e escala previsíveis.
- **Business Problem:** reiniciar ou duplicar a aplicação não pode apagar dados nem desconectar usuários de forma inexplicável.
- **Technical Problem:** arquivos locais, memória e sessões presas à instância impedem portabilidade e escala horizontal.
- **Expected Outcome:** imagem Docker reproduzível e mapa de estado indicando vida útil e proprietário de cada dado.
- **Prerequisites:** Lessons 3.1–3.2.
- **Concepts Covered:** process state, persistent state, stateless application, session cookie/token em nível básico, image/container, port mapping, volume, environment variables, health endpoint.
- **Estimated Duration:** 1 h 15 min.
- **Hands-on Lab:** criar Dockerfile, executar aplicação e SQLite com volume, reiniciar container e provar o que permanece ou desaparece.
- **Architecture Diagram Required:** deployment local mostrando host, container, processo, porta e volume.
- **Mental Model:** container é uma cozinha móvel; a receita e os utensílios viajam, mas o estoque durável precisa de despensa externa.
- **Real-world Example:** segunda instância recebe a próxima requisição de um usuário e não encontra sua sessão em memória.
- **Alternative Solutions:** sessão em memória com sticky session; sessão persistida; token assinado — apenas fundamentos.
- **Trade-offs:** memória é rápida e simples, mas local e volátil; persistência permite troca de instância, mas adiciona I/O; token reduz lookup, porém exige cuidado com expiração e revogação.
- **Interview Questions:** “O que significa uma aplicação stateless?”; “Por que volume não faz parte da imagem?”
- **Aramenteio Challenge:** **Explain** categorias de estado; **Draw** deployment; **Defend** local de sessão; **Implement** container; **Critique** dados no filesystem efêmero; **Write** guia de execução.
- **Recommended Websites:** [Docker Get Started](https://docs.docker.com/get-started/), [Play with Docker](https://labs.play-with-docker.com/).
- **Recommended Reading:** [Docker Workshop](https://docs.docker.com/get-started/workshop/); 12-Factor App, “Processes” e “Backing services”.
- **Success Criteria:** qualquer avaliador clona, constrói, executa e comprova persistência seguindo somente o README.

### Module 4 — HTTP API Design

**Objective:** projetar uma API compreensível, evolutiva, testável e segura em nível fundamental.

**Why now:** a aplicação já tem estrutura e runtime; agora precisa de um contrato estável antes de ampliar dados e desempenho.

**Module artifact:** contrato OpenAPI validado, coleção de testes e ADR de evolução do contrato.

#### Lessons

##### Lesson 4.1 — Resources, Contracts and Validation

- **Lesson Name:** Recursos, contratos e validação de entrada.
- **Learning Goal:** modelar operações de negócio como recursos HTTP e definir contratos explícitos.
- **Business Problem:** consumidores não conseguem prever como integrar ou quais dados são válidos.
- **Technical Problem:** endpoints orientados a ações, payloads implícitos e validações inconsistentes criam acoplamento.
- **Expected Outcome:** primeira versão OpenAPI para clientes e agendamentos.
- **Prerequisites:** Module 3 e Lesson 2.4.
- **Concepts Covered:** resource, representation, URI, method semantics, request/response schema, validation, required/optional, invariants, API contract.
- **Estimated Duration:** 1 h 15 min.
- **Hands-on Lab:** modelar CRUD mínimo, validar payloads e gerar exemplos positivos e negativos.
- **Architecture Diagram Required:** mapa recurso → endpoint → handler → caso de uso → entidade.
- **Mental Model:** API é o balcão de atendimento; o cliente conhece o formulário e o resultado, não a organização do estoque.
- **Real-world Example:** agenda expõe `/appointments`, não `/executeCreateAppointmentProcedure`.
- **Alternative Solutions:** REST-like resources; action endpoints; GraphQL apenas como contraste conceitual.
- **Trade-offs:** recursos HTTP usam convenções amplas, mas nem todo domínio encaixa perfeitamente; ações são explícitas, porém proliferam contratos; GraphQL dá flexibilidade ao cliente, mas aumenta governança e observabilidade.
- **Interview Questions:** “Como modelar uma ação que não é CRUD?”; “Contrato deve refletir a tabela do banco?”
- **Aramenteio Challenge:** **Explain** recursos; **Draw** mapeamento; **Defend** URIs; **Implement** schemas/validação; **Critique** endpoint action-heavy; **Write** OpenAPI inicial.
- **Recommended Websites:** [OpenAPI Specification](https://spec.openapis.org/oas/), [Swagger Editor](https://editor.swagger.io/).
- **Recommended Reading:** RFC 9110, métodos; OpenAPI, “Paths” e “Schema Object”.
- **Success Criteria:** contrato é validado por ferramenta, não vaza modelo interno desnecessariamente e cobre erros de entrada.

##### Lesson 4.2 — Errors, Pagination, Idempotency and Evolution

- **Lesson Name:** Erros, paginação, idempotência e evolução de API.
- **Learning Goal:** tornar o contrato previsível sob falhas, listas grandes, repetições e mudanças.
- **Business Problem:** clientes quebram, duplicam operações ou transferem dados demais quando o contrato não define bordas.
- **Technical Problem:** falta de modelo de erro, limites, ordenação estável, política de repetição e compatibilidade.
- **Expected Outcome:** convenção de erros, paginação e compatibilidade incorporada ao OpenAPI.
- **Prerequisites:** Lesson 4.1.
- **Concepts Covered:** error envelope, status mapping, offset/cursor concepts, stable ordering, idempotency, idempotency key em nível introdutório, backwards compatibility, additive change, versioning options.
- **Estimated Duration:** 1 h 30 min.
- **Hands-on Lab:** implementar lista paginada e proteção simples contra criação duplicada; executar testes de contrato.
- **Architecture Diagram Required:** sequência de criação repetida e fluxo de paginação.
- **Mental Model:** um contrato de API é uma promessa pública; mudar a promessa exige transição, não surpresa.
- **Real-world Example:** cliente móvel antigo continua funcionando após inclusão de campo opcional.
- **Alternative Solutions:** offset versus cursor; versão na URL versus header versus evolução compatível sem nova versão.
- **Trade-offs:** offset é simples, mas instável em dados mutáveis e caro em páginas profundas; cursor é estável/eficiente, porém opaco; versionar isola breaking changes, mas multiplica manutenção.
- **Interview Questions:** “Como evitar pedidos duplicados?”; “Cursor ou offset?”; “O que é uma mudança breaking?”
- **Aramenteio Challenge:** **Explain** bordas; **Draw** retries/lista; **Defend** paginação; **Implement** testes; **Critique** mudança breaking; **Write** política de evolução.
- **Recommended Websites:** [Stripe API — Idempotent requests](https://docs.stripe.com/api/idempotent_requests), [Postman](https://learning.postman.com/).
- **Recommended Reading:** RFC 9457, “Problem Details for HTTP APIs”; RFC 9110, idempotent methods.
- **Success Criteria:** chamadas repetidas não criam duplicatas no cenário definido, paginação tem ordenação determinística e erros são acionáveis.

##### Lesson 4.3 — Authentication, Authorization and API Threats

- **Lesson Name:** Autenticação, autorização e ameaças básicas de API.
- **Learning Goal:** aplicar deny-by-default, validar identidade e verificar permissão sobre cada recurso.
- **Business Problem:** um usuário não pode ler ou alterar agendamentos de outro usuário.
- **Technical Problem:** identidade, sessão, autorização por objeto, dados sensíveis e limites de confiança são confundidos.
- **Expected Outcome:** threat model simples e testes de autorização positivos e negativos.
- **Prerequisites:** Lessons 3.3 e 4.1–4.2.
- **Concepts Covered:** authentication versus authorization, session, role/ownership, least privilege, BOLA/IDOR, input validation, secrets, TLS reliance, rate limiting introduction, audit event.
- **Estimated Duration:** 1 h 15 min.
- **Hands-on Lab:** adicionar identidade simulada ou sessão simples, autorização por proprietário e testes tentando acessar outro recurso.
- **Architecture Diagram Required:** data-flow diagram com trust boundaries e ameaça → controle.
- **Mental Model:** autenticação é conferir o crachá; autorização é conferir se aquela pessoa pode abrir aquela sala específica.
- **Real-world Example:** trocar `/appointments/123` por `/appointments/124` não pode revelar dado de outro cliente.
- **Alternative Solutions:** sessão server-side; token assinado; API key para integração máquina-a-máquina.
- **Trade-offs:** sessão facilita revogação, mas requer store; token reduz consulta, mas complica revogação; API key é simples para serviços, porém não representa bem usuários e permissões granulares.
- **Interview Questions:** “Qual a diferença entre 401 e 403?”; “Como prevenir BOLA?”
- **Aramenteio Challenge:** **Explain** authn/authz; **Draw** trust boundaries; **Defend** mecanismo; **Implement** testes negativos; **Critique** ameaça residual; **Write** threat model.
- **Recommended Websites:** [OWASP API Security Top 10](https://owasp.org/API-Security/), [OWASP Cheat Sheet Series](https://cheatsheetseries.owasp.org/).
- **Recommended Reading:** OWASP API1:2023 Broken Object Level Authorization; OWASP REST Security Cheat Sheet.
- **Success Criteria:** controles estão no servidor, objetos verificam ownership, segredos não entram no repositório e ameaças residuais são declaradas.

### Module 5 — Data and Storage Foundations

**Objective:** modelar, persistir e consultar dados com correção e desempenho explicável.

**Why now:** contrato e regras estão definidos; o estudante pode derivar armazenamento a partir de invariantes e padrões de acesso.

**Module artifact:** schema SQLite versionado, dataset, consultas analisadas, índices justificados e relatório transacional.

#### Lessons

##### Lesson 5.1 — Relational Modeling from Access Patterns

- **Lesson Name:** Modelagem relacional orientada a invariantes e acessos.
- **Learning Goal:** transformar entidades, relações e consultas do negócio em schema relacional coerente.
- **Business Problem:** dados duplicados ou sem integridade produzem agendamentos conflitantes e relatórios incorretos.
- **Technical Problem:** tabelas são copiadas diretamente do JSON sem chaves, relações, constraints ou padrão de acesso.
- **Expected Outcome:** ER diagram, migrations e seed data para clientes, profissionais e agendamentos.
- **Prerequisites:** Module 4 e SQL básico.
- **Concepts Covered:** entity, relation, primary/foreign key, cardinality, normalization básica, constraints, nullability, migration, access pattern.
- **Estimated Duration:** 1 h 30 min.
- **Hands-on Lab:** criar schema SQLite, aplicar migration, inserir dados válidos e provar constraints com casos inválidos.
- **Architecture Diagram Required:** entidade-relacionamento com cardinalidade e invariantes anotadas.
- **Mental Model:** o schema é a constituição dos dados; regras importantes não devem depender somente da memória da aplicação.
- **Real-world Example:** impedir referência a profissional inexistente e horários inválidos.
- **Alternative Solutions:** schema normalizado; duplicação controlada; documento JSON — comparação introdutória.
- **Trade-offs:** normalização reduz inconsistência, mas exige joins; duplicação acelera algumas leituras, porém cria sincronização; documento combina dados, mas pode dificultar relações e constraints.
- **Interview Questions:** “Como deriva tabelas de requisitos?”; “Quando denormalizar?”
- **Aramenteio Challenge:** **Explain** entidades; **Draw** ERD; **Defend** constraints; **Implement** migrations; **Critique** duplicação; **Write** dicionário de dados.
- **Recommended Websites:** [SQLite Documentation](https://sqlite.org/docs.html), [SQLBolt](https://sqlbolt.com/), [dbdiagram.io](https://dbdiagram.io/).
- **Recommended Reading:** SQLite, “CREATE TABLE” e “Foreign Key Support”.
- **Success Criteria:** schema suporta todos os acessos declarados e o banco rejeita invariantes que pode garantir localmente.

##### Lesson 5.2 — Indexes, Query Plans and Evidence

- **Lesson Name:** Índices, planos de consulta e evidência de desempenho.
- **Learning Goal:** explicar por que uma consulta é lenta e escolher índice a partir do plano, não por tentativa aleatória.
- **Business Problem:** busca de agenda degrada conforme os dados crescem.
- **Technical Problem:** full scan, seletividade, ordenação e custo de escrita não são visíveis no código.
- **Expected Outcome:** benchmark antes/depois e ADR de um índice composto.
- **Prerequisites:** Lesson 5.1 e Lesson 1.3.
- **Concepts Covered:** B-tree mental model, full scan, index lookup, composite index, leftmost prefix em alto nível, selectivity, covering concept, `EXPLAIN QUERY PLAN`, write/storage cost.
- **Estimated Duration:** 1 h 30 min.
- **Hands-on Lab:** gerar dataset, medir consulta por profissional/data, inspecionar plano, criar índice e repetir em condições equivalentes.
- **Architecture Diagram Required:** árvore simplificada comparando scan sequencial e busca indexada.
- **Mental Model:** índice é o índice remissivo de um livro: acelera a procura, mas ocupa páginas e precisa ser atualizado.
- **Real-world Example:** listar próximos horários de um profissional ordenados por início.
- **Alternative Solutions:** full scan; índice simples; índice composto; pré-computação — apenas identificação.
- **Trade-offs:** índices reduzem leitura, mas consomem disco/memória e tornam escrita mais cara; índices demais confundem planejamento e operação.
- **Interview Questions:** “Por que não indexar todas as colunas?”; “Qual ordem usar em um índice composto?”
- **Aramenteio Challenge:** **Explain** o plano; **Draw** acesso; **Defend** índice; **Implement** benchmark; **Critique** validade da medição; **Write** ADR-002 com evidência.
- **Recommended Websites:** [SQLite Query Planner](https://sqlite.org/queryplanner.html), [SQLite EXPLAIN QUERY PLAN](https://sqlite.org/eqp.html).
- **Recommended Reading:** SQLite, “Query Planning”; *Use The Index, Luke!* como prática complementar.
- **Success Criteria:** decisão apresenta dataset, comando, plano, latência repetida e custo de escrita, sem prometer ganho universal.

##### Lesson 5.3 — Transactions and Concurrent Correctness

- **Lesson Name:** Transações e correção sob concorrência.
- **Learning Goal:** proteger invariantes quando duas requisições alteram dados ao mesmo tempo.
- **Business Problem:** dois clientes não podem reservar o mesmo horário.
- **Technical Problem:** sequência “ler disponibilidade → inserir” sofre race condition.
- **Expected Outcome:** teste concorrente reproduzindo conflito e solução transacional com constraint.
- **Prerequisites:** Lessons 5.1–5.2 e request lifecycle.
- **Concepts Covered:** transaction boundary, atomicity, consistency, isolation/durability em nível fundamental, commit/rollback, race condition, uniqueness, optimistic check concept.
- **Estimated Duration:** 1 h 30 min.
- **Hands-on Lab:** disparar duas reservas concorrentes, observar resultado incorreto, aplicar constraint/transação e repetir.
- **Architecture Diagram Required:** sequência concorrente antes/depois com ponto de serialização destacado.
- **Mental Model:** transação é uma catraca: um conjunto crítico atravessa por inteiro ou não atravessa.
- **Real-world Example:** última vaga vendida simultaneamente em dois navegadores.
- **Alternative Solutions:** lock na aplicação de uma instância; constraint/transação no banco; fila serial — fila fica apenas como alternativa futura.
- **Trade-offs:** lock local é simples, mas falha com múltiplas instâncias; banco centraliza correção, porém aumenta contenção; serialização por fila muda latência e arquitetura.
- **Interview Questions:** “Como evitar double booking?”; “Por que validar antes do INSERT não basta?”
- **Aramenteio Challenge:** **Explain** race; **Draw** interleaving; **Defend** invariant no banco; **Implement** teste concorrente; **Critique** limites da solução; **Write** relatório de correção.
- **Recommended Websites:** [SQLite Transactions](https://sqlite.org/lang_transaction.html), documentação de transações do framework escolhido.
- **Recommended Reading:** SQLite, “Isolation In SQLite”; material introdutório sobre ACID.
- **Success Criteria:** teste falha antes, passa depois e a justificativa reconhece limites de concorrência e escala do SQLite.

### Module 6 — Performance, Caching and Simple Scalability

**Objective:** medir gargalos, aplicar cache quando justificável e escalar um monólito horizontalmente.

**Why now:** otimização só é segura depois que existe um sistema correto, um padrão de acesso e um baseline reproduzível.

**Module artifact:** relatório de carga comparando baseline, índice, cache e múltiplas instâncias atrás do Nginx.

#### Lessons

##### Lesson 6.1 — Latency, Throughput and Bottlenecks

- **Lesson Name:** Latência, throughput, percentis e gargalos.
- **Learning Goal:** medir comportamento sob carga e localizar o recurso limitante.
- **Business Problem:** usuários percebem lentidão em horários de pico, mas a equipe otimiza por intuição.
- **Technical Problem:** médias escondem cauda, workload é irreal e não há correlação entre demanda, latência, erros e saturação.
- **Expected Outcome:** baseline com workload, p50/p95/p99, throughput, error rate e utilização observada.
- **Prerequisites:** Modules 3–5 e estimativas da Lesson 1.3.
- **Concepts Covered:** latency, throughput, concurrency, percentile, tail latency, saturation, bottleneck, utilization, warm-up, representative workload, coordinated omission awareness em alto nível.
- **Estimated Duration:** 1 h 15 min.
- **Hands-on Lab:** executar `k6`, `wrk` ou `hey` contra leitura e escrita; variar concorrência; registrar resultados e recursos.
- **Architecture Diagram Required:** fluxo de carga com pontos de medição e fila conceitual diante do gargalo.
- **Mental Model:** sistema é uma estrada com pedágios; a capacidade total é limitada pelo trecho que acumula fila primeiro.
- **Real-world Example:** banco atinge limite enquanto CPU da aplicação permanece baixa.
- **Alternative Solutions:** teste manual; microbenchmark; load test ponta a ponta.
- **Trade-offs:** microbenchmark isola mecanismo, mas não representa jornada; ponta a ponta revela experiência, porém dificulta atribuir causa; produção é realista, mas exige controles.
- **Interview Questions:** “Média ou percentil?”; “Como identifica um bottleneck?”; “Latência e throughput podem melhorar juntos?”
- **Aramenteio Challenge:** **Explain** métricas; **Draw** medição; **Defend** workload; **Implement** teste; **Critique** vieses; **Write** baseline reproduzível.
- **Recommended Websites:** [k6 Documentation](https://grafana.com/docs/k6/latest/), [WebPageTest](https://www.webpagetest.org/), [Chrome DevTools Performance](https://developer.chrome.com/docs/devtools/performance/).
- **Recommended Reading:** documentação k6, “Test lifecycle” e “Metrics”; Google SRE Book, capítulo “Monitoring Distributed Systems”, apenas golden signals.
- **Success Criteria:** outra pessoa reproduz o teste e entende carga, ambiente, distribuição, erros e limitação sem aceitar uma média isolada.

##### Lesson 6.2 — Cache with a Correctness Budget

- **Lesson Name:** Cache, TTL, invalidação e orçamento de desatualização.
- **Learning Goal:** decidir o que cachear e controlar staleness, miss, eviction e falha.
- **Business Problem:** leituras repetitivas sobrecarregam banco, mas dados antigos também causam dano.
- **Technical Problem:** cache cria cópia, política de validade e novos modos de falha.
- **Expected Outcome:** cache-aside para consulta de disponibilidade, medição de hit ratio e ADR com limite de staleness.
- **Prerequisites:** Lessons 5.2–5.3 e 6.1.
- **Concepts Covered:** browser/HTTP/application cache, cache-aside, hit/miss, hit ratio, TTL, invalidation, eviction, stale data, cache stampede awareness, Redis basics.
- **Estimated Duration:** 1 h 15 min.
- **Hands-on Lab:** adicionar Redis via Docker Compose, implementar cache-aside, medir hit/miss e provar invalidação após alteração.
- **Architecture Diagram Required:** sequência cache hit, cache miss e invalidation/write path.
- **Mental Model:** cache é uma fotocópia perto de quem lê; é rápida, mas precisa de data de validade e regra de substituição.
- **Real-world Example:** catálogo muda pouco e é lido com frequência; saldo financeiro não aceita o mesmo orçamento de desatualização.
- **Alternative Solutions:** sem cache com índice; cache em processo; Redis compartilhado; HTTP cache no cliente/proxy.
- **Trade-offs:** cache local tem menor latência, mas cópias divergem entre instâncias; Redis compartilha estado, porém adiciona rede/operação; HTTP cache reduz carga ampla, mas exige semântica correta de privacidade e validade.
- **Interview Questions:** “O que cachear?”; “Como invalidar?”; “O que ocorre se Redis cair?”
- **Aramenteio Challenge:** **Explain** ciclo; **Draw** três fluxos; **Defend** TTL; **Implement** cache/metrics; **Critique** stale e stampede; **Write** ADR-003.
- **Recommended Websites:** [Redis Cache-aside](https://redis.io/docs/latest/develop/use-cases/), [Redis Key Eviction](https://redis.io/docs/latest/develop/reference/eviction/), [MDN HTTP Caching](https://developer.mozilla.org/en-US/docs/Web/HTTP/Caching).
- **Recommended Reading:** RFC 9111, conceitos de cache HTTP; Redis client-side caching introduction apenas para contraste.
- **Success Criteria:** cache melhora uma métrica observada, falha de Redis tem comportamento definido e teste detecta dado obsoleto além do limite aceito.

##### Lesson 6.3 — Vertical and Horizontal Scaling with Nginx

- **Lesson Name:** Escala vertical, horizontal e balanceamento de carga.
- **Learning Goal:** escolher entre aumentar recursos e replicar instâncias stateless atrás de um load balancer.
- **Business Problem:** uma instância não atende ao pico ou sua manutenção interrompe o serviço.
- **Technical Problem:** distribuição de tráfego, estado local, health checks e limite do banco precisam ser considerados juntos.
- **Expected Outcome:** duas instâncias em Docker Compose atrás do Nginx e comparação de capacidade/falha.
- **Prerequisites:** Lessons 3.3, 6.1 e 6.2.
- **Concepts Covered:** scale up/out, load balancer, reverse proxy, round robin, least connections concept, statelessness, health check, single bottleneck, shared database, Amdahl intuition.
- **Estimated Duration:** 1 h 30 min.
- **Hands-on Lab:** configurar Nginx, identificar instância por header, distribuir chamadas, interromper uma instância e repetir carga.
- **Architecture Diagram Required:** deployment de uma e duas instâncias com Nginx, Redis e SQLite/banco compartilhado conceitual.
- **Mental Model:** abrir mais caixas no supermercado reduz a fila somente se estoque e pagamento não forem o novo gargalo.
- **Real-world Example:** API stateless replica para absorver pico, mas banco permanece limitante.
- **Alternative Solutions:** máquina maior; múltiplas instâncias; otimização do gargalo sem escalar.
- **Trade-offs:** vertical é operacionalmente simples, mas tem teto e domínio de falha; horizontal aumenta capacidade/disponibilidade potencial, mas requer statelessness e balanceamento; otimizar pode ser barato, porém tem retorno finito.
- **Interview Questions:** “Quando escalar verticalmente?”; “Por que duas instâncias não dobram sempre o throughput?”
- **Aramenteio Challenge:** **Explain** opções; **Draw** deployment; **Defend** escolha; **Implement** Nginx/replicas; **Critique** banco único; **Write** relatório de capacidade.
- **Recommended Websites:** [NGINX Load Balancing](https://nginx.org/en/docs/http/load_balancing.html), [Docker Compose](https://docs.docker.com/compose/), [Play with Docker](https://labs.play-with-docker.com/).
- **Recommended Reading:** Nginx Beginner’s Guide; Docker Compose “Quickstart”.
- **Success Criteria:** distribuição e falha são demonstradas, estado não fica preso à instância e o relatório identifica o próximo gargalo.

### Module 7 — Reliability, Security and Observability Basics

**Objective:** tornar o sistema operável e explicar comportamento normal, degradação e falha sem entrar em protocolos distribuídos avançados.

**Why now:** somente após existir uma arquitetura escalada é possível analisar seus pontos de falha, limites de confiança e sinais operacionais concretos.

**Module artifact:** threat model atualizado, catálogo de falhas, instrumentação mínima, dashboard e runbook.

#### Lessons

##### Lesson 7.1 — Failure Thinking and Availability Basics

- **Lesson Name:** Pensamento de falhas e disponibilidade fundamental.
- **Learning Goal:** modelar falhas de componente e reduzir impacto com health checks, timeout e degradação simples.
- **Business Problem:** sistema aparentemente saudável falha no momento de agendar ou demora indefinidamente.
- **Technical Problem:** dependências falham de modos diferentes e ausência de limites transforma lentidão em saturação.
- **Expected Outcome:** failure mode table e experimento de interrupção com comportamento esperado.
- **Prerequisites:** Module 6.
- **Concepts Covered:** fault versus failure, dependency, timeout, retry hazard em nível introdutório, fail fast, health/readiness, redundancy, graceful degradation, availability measurement básica, single point of failure.
- **Estimated Duration:** 1 h.
- **Hands-on Lab:** interromper aplicação, Redis e banco separadamente; registrar sintomas, timeout, resposta e recuperação; não implementar circuit breaker.
- **Architecture Diagram Required:** fault tree simples e deployment com single points of failure destacados.
- **Mental Model:** confiabilidade é projetar saídas de emergência antes do incêndio, sabendo que nem toda sala precisa da mesma proteção.
- **Real-world Example:** cache indisponível deve poder cair para banco; banco indisponível impede escrita correta.
- **Alternative Solutions:** falhar fechado; degradar funcionalidade; retry limitado quando operação for segura.
- **Trade-offs:** retry pode superar falha transitória, mas amplifica sobrecarga e duplica operações; degradar preserva parte do valor, mas muda experiência; fail closed protege correção, porém reduz disponibilidade.
- **Interview Questions:** “Qual é o single point of failure?”; “Quando retry piora o incidente?”; “Liveness ou readiness?”
- **Aramenteio Challenge:** **Explain** modos; **Draw** fault tree; **Defend** degradação; **Implement** fault injection; **Critique** retry; **Write** failure mode table.
- **Recommended Websites:** [Google SRE Books](https://sre.google/books/), [Docker healthcheck reference](https://docs.docker.com/reference/dockerfile/#healthcheck).
- **Recommended Reading:** Google SRE Book, “Addressing Cascading Failures”, apenas timeouts/retries; AWS Builders’ Library, “Timeouts, retries, and backoff with jitter” como extensão.
- **Success Criteria:** cada dependência possui modo de falha, impacto, detecção, resposta e limite; o estudante não promete disponibilidade apenas por duplicar caixas.

##### Lesson 7.2 — Security as Architecture

- **Lesson Name:** Segurança como decisão arquitetural.
- **Learning Goal:** revisar ativos, fronteiras, ameaças e controles essenciais do sistema completo.
- **Business Problem:** dados pessoais e operações são expostos por desenho, configuração ou privilégio excessivo.
- **Technical Problem:** controles isolados não cobrem fluxos, secrets, logs, backups e componentes internos.
- **Expected Outcome:** threat model revisado, checklist de hardening local e ADR de proteção de dados.
- **Prerequisites:** Lessons 2.3, 4.3, 6.3 e 7.1.
- **Concepts Covered:** assets, actors, trust boundary, attack surface, defense in depth, least privilege, encryption in transit/at rest concept, secret management, dependency risk, secure defaults, data minimization, backup sensitivity.
- **Estimated Duration:** 1 h.
- **Hands-on Lab:** revisar Compose e aplicação; remover secrets do código; limitar exposição de portas; sanitizar logs; testar acesso indevido.
- **Architecture Diagram Required:** data-flow diagram com ativos, trust boundaries, threats e controls.
- **Mental Model:** segurança é um sistema de portas, cofres e registros; uma fechadura forte não compensa uma janela aberta.
- **Real-world Example:** token de acesso aparece em log e transforma observabilidade em vazamento.
- **Alternative Solutions:** controles apenas na borda; controles em camadas; serviço gerenciado — último apenas como comparação.
- **Trade-offs:** defesa em profundidade reduz dependência de um controle, mas aumenta configuração e testes; mínimo privilégio limita impacto, porém exige gestão de identidades e permissões.
- **Interview Questions:** “Onde estão as trust boundaries?”; “O que nunca deve aparecer em logs?”; “Como prioriza ameaças?”
- **Aramenteio Challenge:** **Explain** ativos/ameaças; **Draw** DFD; **Defend** controles; **Implement** hardening; **Critique** risco residual; **Write** ADR-004.
- **Recommended Websites:** [OWASP Threat Modeling](https://owasp.org/www-community/Threat_Modeling), [OWASP ASVS](https://owasp.org/www-project-application-security-verification-standard/).
- **Recommended Reading:** OWASP Cheat Sheets de secrets, logging e authentication; NIST Secure Software Development Framework como referência futura.
- **Success Criteria:** risco é priorizado por impacto/probabilidade, controles são verificáveis e dados sensíveis não aparecem em código, imagem ou logs.

##### Lesson 7.3 — Logs, Metrics, Traces and Runbooks

- **Lesson Name:** Logs, métricas, traces e runbooks.
- **Learning Goal:** responder “o que aconteceu, com que frequência, onde e o que fazer agora?”.
- **Business Problem:** equipe recebe reclamação, mas não consegue confirmar impacto nem localizar causa.
- **Technical Problem:** sinais sem estrutura, correlação, contexto ou ação geram ruído.
- **Expected Outcome:** logs estruturados correlacionados, métricas RED básicas, trace simples ou timeline e runbook de diagnóstico.
- **Prerequisites:** Lessons 3.1, 6.1 e 7.1–7.2.
- **Concepts Covered:** observability versus monitoring, logs, metrics, traces, correlation/request ID, RED, golden signals, dashboard, alert concept, runbook, PII redaction.
- **Estimated Duration:** 1 h.
- **Hands-on Lab:** emitir JSON logs, contar requests/errors, medir duração, propagar request ID e montar painel mínimo com Prometheus/Grafana ou relatório equivalente.
- **Architecture Diagram Required:** fluxo de telemetria aplicação → collector/scraper → dashboard e sequência correlacionada.
- **Mental Model:** logs contam histórias, métricas mostram tendências e traces seguem uma viagem; o runbook transforma sinais em ação.
- **Real-world Example:** aumento de p95 correlacionado a cache misses e consultas ao banco.
- **Alternative Solutions:** logs somente; métricas + logs; logs/métricas/traces com OpenTelemetry.
- **Trade-offs:** mais sinais melhoram diagnóstico, mas elevam custo, volume e risco de dados sensíveis; amostragem reduz custo, mas pode omitir eventos raros.
- **Interview Questions:** “Monitoring ou observability?”; “Quais métricas para uma API?”; “Como correlacionar uma requisição?”
- **Aramenteio Challenge:** **Explain** sinais; **Draw** pipeline; **Defend** métricas; **Implement** instrumentação; **Critique** custo/PII; **Write** runbook.
- **Recommended Websites:** [OpenTelemetry Observability Primer](https://opentelemetry.io/docs/concepts/observability-primer/), [Prometheus Getting Started](https://prometheus.io/docs/prometheus/latest/getting_started/), [Grafana Tutorials](https://grafana.com/tutorials/).
- **Recommended Reading:** OpenTelemetry, “Signals”; Google SRE Book, “Monitoring Distributed Systems”.
- **Success Criteria:** uma falha injetada pode ser detectada, correlacionada e diagnosticada seguindo o dashboard e o runbook sem acessar o código primeiro.

### Module 8 — Architecture Decisions and Design Review

**Objective:** sintetizar requisitos, diagramas, evidências e trade-offs em uma recomendação defensável.

**Why now:** decisão arquitetural é a integração de tudo o que veio antes, não uma lista de tecnologias.

**Module artifact:** pacote de revisão do capstone e apresentação técnica curta.

#### Lessons

##### Lesson 8.1 — Trade-off Analysis and ADRs

- **Lesson Name:** Análise de trade-offs e Architecture Decision Records.
- **Learning Goal:** comparar alternativas com critérios ponderados e registrar consequências.
- **Business Problem:** decisões se repetem ou viram disputa de opinião porque contexto e consequências foram perdidos.
- **Technical Problem:** comparações misturam critérios, escondem custos e concluem apenas “depende”.
- **Expected Outcome:** matriz de decisão e ADR consolidando uma escolha real do capstone.
- **Prerequisites:** Modules 1–7.
- **Concepts Covered:** decision driver, option, criterion, weight, evidence, reversible/irreversible, consequence, risk, trigger to revisit, ADR lifecycle.
- **Estimated Duration:** 1 h.
- **Hands-on Lab:** comparar SQLite versus banco servidor para o contexto atual ou cache local versus Redis; recomendar uma opção.
- **Architecture Diagram Required:** decision tree ligando drivers a opções e consequências.
- **Mental Model:** trade-off é trocar moedas diferentes; a decisão só faz sentido quando se declara qual moeda importa mais agora.
- **Real-world Example:** escolher monólito modular para equipe pequena e registrar os sinais que justificariam decomposição futura.
- **Alternative Solutions:** decisão por consenso informal; matriz ponderada; experimento/benchmark antes de decidir.
- **Trade-offs:** matriz aumenta transparência, mas pesos podem criar falsa objetividade; experimento reduz incerteza técnica, porém custa tempo; decisão reversível permite velocidade, desde que gatilhos existam.
- **Interview Questions:** “Como responde ‘qual banco usar’?”; “Quando revisitar uma decisão?”
- **Aramenteio Challenge:** **Explain** drivers; **Draw** árvore; **Defend** recomendação; **Implement** matriz; **Critique** seus pesos; **Write** ADR-005.
- **Recommended Websites:** [ADR GitHub organization](https://adr.github.io/), [MADR](https://adr.github.io/madr/).
- **Recommended Reading:** Michael Nygard, “Documenting Architecture Decisions”; Thoughtworks Technology Radar, ADRs.
- **Success Criteria:** recomendação escolhe uma opção, diz exatamente “depende de quê”, reconhece desvantagens e define gatilhos de revisão.

##### Lesson 8.2 — The System Design Method and Review Defense

- **Lesson Name:** Método de System Design e defesa arquitetural.
- **Learning Goal:** conduzir uma discussão de design do problema à operação dentro de tempo limitado.
- **Business Problem:** uma solução tecnicamente boa perde confiança quando é apresentada sem estrutura, prioridades ou resposta a objeções.
- **Technical Problem:** diagramas, números, contratos, dados, falhas e custos não formam uma narrativa coerente.
- **Expected Outcome:** design packet e apresentação de 12 minutos com revisão crítica por pares.
- **Prerequisites:** Lesson 8.1 e todos os artefatos anteriores.
- **Concepts Covered:** clarify, scope, estimate, high-level design, data/API, bottleneck, failure, security, observability, trade-off, evolution, communication under review.
- **Estimated Duration:** 1 h 15 min.
- **Hands-on Lab:** executar mock review: 12 minutos de apresentação, 10 de perguntas e 8 de revisão do feedback.
- **Architecture Diagram Required:** conjunto final coerente de contexto, containers, sequência e deployment.
- **Mental Model:** defesa é uma visita guiada: o arquiteto escolhe a ordem, mostra evidências e não esconde as áreas ainda em construção.
- **Real-world Example:** review de lançamento de um serviço interno antes do primeiro tráfego real.
- **Alternative Solutions:** apresentação technology-first; walkthrough orientado a requisitos; documento assíncrono com review.
- **Trade-offs:** apresentação permite diálogo, mas depende de tempo e comunicação; documento preserva raciocínio, mas feedback é mais lento; ambos juntos criam melhor evidência com maior esforço.
- **Interview Questions:** “Desenhe um sistema de agendamento”; “Qual gargalo aparece primeiro?”; “Como evoluiria com 10× de carga?”
- **Aramenteio Challenge:** **Explain** o sistema; **Draw** ao vivo; **Defend** três decisões; **Implement** design packet executável; **Critique** dois limites; **Write** proposta final.
- **Recommended Websites:** [Excalidraw](https://excalidraw.com/), [C4 Model review checklist](https://c4model.com/diagrams/checklist), [Pramp](https://www.pramp.com/) para prática entre pares.
- **Recommended Reading:** *Fundamentals of Software Architecture*, capítulos de architectural thinking e presentation; revisar todos os ADRs produzidos.
- **Success Criteria:** narrativa começa em requisitos, conecta decisões a evidências, responde objeções honestamente e propõe evolução sem introduzir conceitos não aprendidos.

### Recommended learning sequence

```text
M1 Problem framing and diagrams
 └─▶ M2 Internet request
      └─▶ M3 Application and runtime
           └─▶ M4 API contract and security
                └─▶ M5 Data correctness
                     └─▶ M6 Measure, cache and scale
                          └─▶ M7 Fail, secure and observe
                               └─▶ M8 Decide and defend
                                    └─▶ Capstone defense
```

Os módulos são sequenciais. Dentro deles, as aulas também devem ser cursadas em ordem. A única prática paralela é o capstone incremental, atualizado ao final de cada módulo.

### Duration and artifact map

| Module | Lessons | Duration | Cumulative artifact |
|---|---:|---:|---|
| 1. Architecture Thinking | 3 | 9 h 15 min estimados; a calibrar no piloto | Brief, estimates and diagrams |
| 2. Request Through Internet | 4 | A recalibrar na implementação | Network investigation report |
| 3. Application Architecture | 3 | A recalibrar na implementação | Containerized modular monolith |
| 4. HTTP API Design | 3 | A recalibrar na implementação | OpenAPI, tests and threat model |
| 5. Data Foundations | 3 | A recalibrar na implementação | Schema, query evidence and transaction test |
| 6. Performance and Scalability | 3 | A recalibrar na implementação | Load report, cache and Nginx replicas |
| 7. Reliability and Operations | 3 | A recalibrar na implementação | Failure catalog, telemetry and runbook |
| 8. Decisions and Review | 2 | A recalibrar na implementação | ADR set and design packet |
| **Curriculum** | **24** | **64 h essential forecast** | **24 portfolio artifacts** |

### Dependencies between lessons

| Lesson | Direct dependency | Reason |
|---|---|---|
| 1.1 | Entry diagnostic | Establishes system boundary. |
| 1.2 | 1.1 | Quality attributes need a defined problem. |
| 1.3 | 1.1–1.2 | Estimates and diagrams express scope and drivers. |
| 2.1 | Module 1 | Request path needs shared visual language. |
| 2.2 | 2.1 | DNS resolves the host already identified in the URL. |
| 2.3 | 2.2 | TCP/TLS begin after destination resolution. |
| 2.4 | 2.1–2.3 | HTTP rides on the established protected connection. |
| 3.1 | Module 2 | Server lifecycle begins after the request arrives. |
| 3.2 | 3.1 | Boundaries derive from known responsibilities. |
| 3.3 | 3.1–3.2 | State and containerization apply to the structured application. |
| 4.1 | 2.4, Module 3 | API design needs HTTP semantics and application boundaries. |
| 4.2 | 4.1 | Edge behavior evolves an existing contract. |
| 4.3 | 3.3, 4.1–4.2 | Identity and ownership protect concrete resources/state. |
| 5.1 | Module 4 | Data model derives from contract, invariants and access patterns. |
| 5.2 | 5.1, 1.3 | Index decisions need schema and measurable scale. |
| 5.3 | 5.1–5.2, 3.1 | Concurrent correctness spans request and transaction boundaries. |
| 6.1 | Modules 3–5 | A correct executable system is required before measuring. |
| 6.2 | 5.2–5.3, 6.1 | Cache must preserve known correctness and improve a baseline. |
| 6.3 | 3.3, 6.1–6.2 | Horizontal scaling requires statelessness and measured demand. |
| 7.1 | Module 6 | Failure analysis needs the final runtime topology. |
| 7.2 | 2.3, 4.3, 6.3, 7.1 | Security review crosses every established boundary. |
| 7.3 | 3.1, 6.1, 7.1–7.2 | Signals instrument known flows and failure modes safely. |
| 8.1 | Modules 1–7 | Trade-offs need complete drivers and evidence. |
| 8.2 | 8.1 and all artifacts | Defense synthesizes the level. |

## Capstone Project

### Alexandria Appointments

Projetar, implementar e defender uma plataforma de agendamento para uma rede pequena de clínicas. Clientes consultam profissionais e horários, criam/cancelam agendamentos e visualizam somente seus próprios dados. Operadores consultam agenda diária. O sistema deve suportar crescimento de uma para duas instâncias sem decomposição em microserviços.

### Constraints

- monólito modular em linguagem e framework escolhidos pelo estudante;
- API HTTP/JSON documentada em OpenAPI;
- SQLite como fonte de verdade do ambiente local, com limitações declaradas;
- Redis permitido somente como cache, não como fonte primária;
- Nginx como reverse proxy/load balancer;
- execução reproduzível com Docker Compose;
- sem filas, streaming, microserviços, Kubernetes, sharding, consenso ou multi-região;
- dados e credenciais exclusivamente fictícios.

### Required capabilities

1. Cadastrar/listar clientes e profissionais.
2. Consultar disponibilidade paginada.
3. Criar agendamento sem double booking.
4. Consultar/cancelar apenas recursos autorizados.
5. Expor health/readiness e request ID.
6. Produzir logs estruturados e métricas básicas.
7. Cachear uma leitura justificada e invalidá-la corretamente.
8. Executar uma ou duas instâncias atrás do Nginx.
9. Demonstrar comportamento sob carga e falha controlada.

### Delivery increments and timebox

| Increment | Built after | Deliverable | Capstone time |
|---|---|---|---:|
| 1 | Module 1 | Brief, requirements, estimates and diagrams | 1 h |
| 2 | Modules 2–3 | Request trace, monolith skeleton and Docker | 1 h 30 min |
| 3 | Modules 4–5 | OpenAPI, authz, schema, indexes and transaction | 2 h |
| 4 | Module 6 | Baseline, cache, Nginx and two instances | 1 h 30 min |
| 5 | Module 7 | Failure tests, security review, telemetry and runbook | 1 h |
| 6 | Module 8 | ADR set, final packet and rehearsal | 1 h |
| **Total** |  |  | **8 h** |

### Final deliverables

- public or private Git repository accessible to evaluators;
- setup/run/test instructions requiring no instructor knowledge;
- requirements and explicit out-of-scope list;
- C4 context/containers, sequence and deployment diagrams;
- OpenAPI contract and executable request collection;
- migrations, seed and concurrency test;
- load test scripts plus before/after report;
- threat model, failure mode table, dashboard evidence and runbook;
- at least five ADRs;
- 12-minute defense plus responses to review questions;
- “Evolution to Level II” proposal identifying, not implementing, future distributed boundaries.

### Capstone acceptance

The system must build from a clean checkout, pass automated tests, reject double booking and unauthorized access, survive application-instance loss through the load balancer, define behavior when cache is unavailable, and make an injected failure diagnosable from telemetry. Claims about performance must be supported by reproducible evidence.

## Certification

### Certified System Design Foundations

Certification requires all of the following:

- completion of 24 lesson artifacts;
- approval in lesson assessments (2–3 dimensions each) and every six-dimensional module review;
- at least 80% in a 30-question conceptual exam, with minimum 70% per domain;
- capstone functional score of at least 80/100;
- architecture defense score of at least 80/100;
- no critical failure in correctness, authorization, reproducibility or documentation;
- remediation and reassessment of every failed mandatory criterion.

### Scoring rubric

| Area | Weight |
|---|---:|
| Problem framing and requirements | 10 |
| Diagrams and communication | 10 |
| HTTP/API correctness | 15 |
| Application/data correctness | 20 |
| Performance and scalability evidence | 15 |
| Reliability, security and observability | 15 |
| Trade-offs, ADRs and defense | 15 |
| **Total** | **100** |

## Aramenteio requirements

Every lesson ends with one non-optional Aramenteio. Each dimension is scored from 0 to 4:

| Score | Meaning |
|---:|---|
| 0 | Missing or technically harmful. |
| 1 | Repeats terms but cannot apply them. |
| 2 | Applies with gaps or instructor help. |
| 3 | Correct, independent and justified. |
| 4 | Precise, evidence-based and able to teach/extend. |

To pass an Aramenteio, the student must score at least **3 in each of Explain, Draw, Defend, Implement, Critique and Write**. A strong average cannot compensate for a failed dimension. Evidence must be committed to the portfolio and linked from a progress index.

- **Explain:** oral or written explanation without reading a definition.
- **Draw:** architecture/flow created from a blank canvas with legend and boundaries.
- **Defend:** recommendation tied to drivers, alternatives and consequences.
- **Implement:** executable or inspectable artifact with reproduction steps.
- **Critique:** weaknesses, failure modes, assumptions and better-fit alternatives.
- **Write:** ADR, technical proposal, report, runbook or contract appropriate to the decision.

### Knowledge validation cadence

- lesson: Aramenteio and artifact review;
- module: 15-minute architecture review and one cumulative fault/question;
- midpoint after Module 4: portfolio audit and corrective plan;
- end: conceptual exam, capstone acceptance and live defense.

## Interview Readiness

### Ready after completion

The graduate should be ready for junior/pleno foundation questions and 30–40 minute small-system design discussions involving URL shortener fundamentals, appointment system, small catalog, note service or simple task manager, provided the scope remains monolithic and single-region.

Expected interview behaviors:

- clarify users, operations, scale and quality goals before drawing;
- calculate basic QPS/storage estimates aloud;
- draw client, load balancer, application, cache and relational database;
- model a small HTTP API and relational schema;
- discuss index, cache, vertical/horizontal scaling and statelessness;
- identify bottleneck, single point of failure and observability signals;
- choose one solution while stating exact dependencies and trade-offs;
- describe a safe next evolution without pretending Level II concepts are mastered.

### Not yet ready

The graduate is not certified by this level alone to design globally distributed databases, exactly-once workflows, consensus, high-volume event streaming, multi-region active-active systems or production Kubernetes platforms.

## Review Board

The complete simulated review and moderator consolidation are recorded in [Dialogo entre agents.md](../Dialogo%20entre%20agents.md#level-i--system-design-foundations-curriculum-review). The board evaluates missing topics, sequence, complexity, industry relevance, interview readiness and real-world applicability.

## Pending Improvements

The following improvements are intentionally deferred until lesson authoring begins:

1. choose one reference implementation language while preserving language-neutral specifications;
2. create starter repositories, fixtures and deterministic load-test datasets;
3. author instructor guides, answer keys and anti-copy variants for every Aramenteio;
4. define accessibility standards for diagrams and videos;
5. calibrate the 30-question exam with pilot students;
6. validate the 64-hour forecast through one complete cohort and recalibrate remaining module estimates;
7. define portfolio privacy options for students unable to publish code;
8. add module-level review-board transcripts only after their lesson content exists.

## Roadmap to Level II

### Skills intentionally left for Level II

- service decomposition and microservice boundaries in practice;
- synchronous versus asynchronous inter-service communication;
- queues, pub/sub, event-driven architecture and streaming;
- delivery semantics, idempotent consumers and dead-letter queues;
- distributed transactions, saga and outbox;
- replication, partitioning/sharding and consistency models;
- CAP/PACELC as distributed trade-off models;
- clocks, ordering, leader election and consensus;
- service discovery, circuit breakers and distributed tracing depth;
- Kubernetes orchestration and autoscaling;
- chaos engineering for distributed dependencies;
- distributed caching, distributed locks and multi-region design.

### Natural evolution of the capstone

Level II begins by observing where Alexandria Appointments now strains: notifications compete with request latency, scheduling and reporting have different change rhythms, SQLite limits concurrent/multi-instance writes, and failures cross boundaries. The student will then extract only justified responsibilities, introduce messaging and a production database, and confront partial failure and consistency with evidence from the Level I baseline.

The Level I graduate can now understand, diagram, implement, measure, explain, criticize, document and defend a small or medium web system. The next step is learning what changes when components stop sharing one process and every interaction can fail independently.
