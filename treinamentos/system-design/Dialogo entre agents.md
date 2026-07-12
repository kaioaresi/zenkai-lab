# Diálogo entre agents — Architecture Review Board

Este documento registra as revisões simuladas da Alexandria Academy. Cada participante assume uma perspectiva arquitetural inspirada nos problemas pelos quais sua organização é conhecida; as falas não representam posicionamentos oficiais das empresas.

## Level I — System Design Foundations Curriculum Review

**Objeto da revisão:** especificação curricular original do Level I, então estimada em 40 horas, com 8 módulos, 24 aulas, capstone e certificação. A auditoria executável posterior revisou a previsão essencial para 64 horas.

**Perguntas da banca:** existem tópicos ausentes? A sequência está correta? Há complexidade desnecessária? O currículo é relevante para a indústria, entrevistas e sistemas reais?

### Google

**Google:** A sequência problema → rede → aplicação → API → dados → desempenho → operação → decisão é tecnicamente sólida. Ela reduz um erro comum: ensinar cache e load balancing antes de o estudante entender o caminho da requisição e a fonte de verdade.

**Google:** Eu verificaria duas lacunas. Primeiro, estimativas precisam tratar unidades e ordens de grandeza explicitamente; isso já aparece na Lesson 1.3. Segundo, o estudante deve aprender que uma média não descreve a cauda. A Lesson 6.1 cobre p50, p95 e p99 na profundidade adequada.

**Google:** Não adicionaria CAP, consenso, relógios lógicos ou sharding. Esses conceitos seriam vocabulário sem experiência de partial failure. A decisão de deixá-los no Level II está correta.

**Google:** Para entrevistas, o método da Lesson 8.2 precisa impedir diagramas technology-first. O critério de sucesso deve exigir a ligação requisito → estimativa → desenho → gargalo → evolução. Isso está explícito.

**Veredito Google:** aprovado, condicionado a exercícios que façam o estudante recalcular hipóteses quando a carga mudar.

### Amazon

**Amazon:** O currículo é forte em mecanismos concretos: DNS, TLS, HTTP, container, banco, cache e proxy. Essa base permite discutir “como funciona” em vez de memorizar nomes de serviços cloud.

**Amazon:** O capstone deve ser executável a partir de um checkout limpo e possuir comportamento definido quando Redis ou uma instância falhar. Os critérios de aceitação cobrem isso. Eu manteria SQLite porque ele força o estudante a reconhecer limites; substituir imediatamente por um serviço gerenciado esconderia fundamentos.

**Amazon:** Falta um reforço sobre custo operacional. Não é necessário criar um módulo FinOps, mas toda alternativa deve considerar custo e complexidade. A Lesson 8.1 agrega esses critérios e os ADRs podem registrar custo local, número de componentes e esforço operacional.

**Amazon:** Timeouts e retries são relevantes, porém implementar backoff, jitter e retry budget agora expandiria demais o nível. A introdução conceitual na Lesson 7.1 e o adiamento da prática distribuída são apropriados.

**Veredito Amazon:** aprovado; durante a autoria, incluir custo e mecanismo operacional em todas as rubricas de decisão.

### Netflix

**Netflix:** A maior virtude é não tratar disponibilidade como um diagrama com caixas duplicadas. O estudante interrompe componentes, observa sintomas e documenta o comportamento. Isso cria pensamento de falhas antes de técnicas avançadas de resiliência.

**Netflix:** Observabilidade aparece após existir topologia, workload e failure modes. Essa ordem é melhor do que ensinar ferramentas isoladamente. Logs, métricas e traces devem ser apresentados como respostas a perguntas, não como stack obrigatória.

**Netflix:** Há risco de sobrecarga na Lesson 7.3 se Prometheus, Grafana e OpenTelemetry forem todos exigidos. A especificação permite dashboard ou relatório equivalente e trace simples. Na aula, deve haver um caminho mínimo e uma extensão opcional.

**Netflix:** Chaos engineering completo não pertence ao Level I. Fault injection manual e determinístico é suficiente.

**Veredito Netflix:** aprovado com recomendação de separar observabilidade mínima obrigatória de tooling avançado opcional.

### Uber

**Uber:** O projeto de agendamento oferece concorrência real por um recurso escasso. A Lesson 5.3 ensina double booking com interleaving e constraint sem antecipar distributed locking ou saga. É um bom limite pedagógico.

**Uber:** Para aplicabilidade real, o workload de leitura e escrita precisa ser derivado de jornadas: consulta de disponibilidade, criação e cancelamento. Um único teste de GET produziria uma conclusão falsa. A Lesson 6.1 deve fornecer pelo menos dois perfis de carga.

**Uber:** Não adicionaria geolocalização, real-time dispatch ou streaming. Esses recursos mudariam o domínio e exigiriam Level II/III. O capstone deve continuar pequeno o bastante para ser entendido integralmente.

**Uber:** A proposta “Evolution to Level II” é valiosa se identificar sinais de extração sem implementar serviços. Isso testa julgamento contra microserviços prematuros.

**Veredito Uber:** aprovado; exigir workloads distintos de leitura e escrita no material do laboratório.

### Stripe

**Stripe:** Correção, contrato e autorização estão bem posicionados antes de performance. O estudante primeiro impede double booking e acesso indevido; só depois cacheia e escala. Essa é a sequência correta.

**Stripe:** Idempotência é indispensável mesmo no Level I, porque clientes repetem chamadas. A Lesson 4.2 precisa evitar a ideia de que todo `POST` deve ser automaticamente repetível. O desafio deve declarar a chave, o escopo, o resultado armazenado e a janela de retenção, ainda que a implementação seja simples.

**Stripe:** RFC 9457, OpenAPI e testes negativos dão boa prontidão para API design. O currículo também distingue autenticação de autorização e exige object-level authorization.

**Stripe:** Eu rejeitaria qualquer certificação cujo capstone passe com falha crítica de autorização ou double booking, mesmo com nota total alta. A regra de “no critical failure” resolve isso.

**Veredito Stripe:** aprovado; a futura rubrica de idempotência deve testar repetição concorrente e payload divergente sob a mesma chave como extensão de excelência.

### Cloudflare

**Cloudflare:** O módulo de rede é suficiente para fundações e preserva a ordem URL → DNS → TCP/TLS → HTTP. Isso permite explicar onde termina cada responsabilidade.

**Cloudflare:** É importante não ensinar DNS como um banco simples que sempre devolve um único IP. A aula deve mostrar cache, TTL, resolver e autoridade, mas não precisa entrar em DNSSEC, anycast ou políticas de edge.

**Cloudflare:** HTTP caching aparece como introdução no protocolo e como decisão prática junto ao Redis. Essa repetição cumulativa é correta. O estudante deve distinguir cache privado, compartilhado e dados que não podem ser cacheados publicamente.

**Cloudflare:** Nginx é uma boa ferramenta pedagógica porque torna proxy e balanceamento visíveis. CDN, WAF, rate limiting distribuído e edge compute devem permanecer fora do Level I.

**Veredito Cloudflare:** aprovado; adicionar privacidade e `Cache-Control` aos exemplos quando a Lesson 6.2 for escrita.

### Alexandria Academy Moderator

**Moderator:** Existe consenso de que a progressão está correta e que o limite de Level I é defensável. Nenhum revisor solicitou microserviços, mensageria, Kubernetes, consenso, sharding ou multi-região. A ausência desses temas é uma decisão pedagógica, não uma lacuna.

**Moderator:** As seguintes melhorias foram aceitas para a fase de autoria das aulas:

1. Lesson 1.3: exercícios devem recalcular a arquitetura após mudança de hipótese e verificar unidades.
2. Todas as decisões: rubricas devem considerar custo, complexidade e impacto operacional.
3. Lesson 6.1: laboratório deve conter workloads distintos de leitura e escrita.
4. Lesson 6.2: exemplos devem cobrir privacidade, `Cache-Control` e orçamento de staleness.
5. Lesson 7.3: definir caminho mínimo obrigatório e tooling avançado opcional.
6. Lesson 4.2: rubricar escopo, retenção e conflitos de idempotency key.
7. Capstone: falhas críticas de correção, autorização ou reproducibilidade continuam não compensáveis por média.

**Moderator:** As seguintes propostas foram rejeitadas ou adiadas por ultrapassarem os pré-requisitos:

- consenso, CAP/PACELC e relógios distribuídos;
- implementação de filas, saga, outbox e streaming;
- Kubernetes, service mesh e autoscaling de produção;
- multi-região, anycast, DNSSEC e CDN avançada;
- chaos engineering não determinístico;
- decomposição do capstone em microserviços.

**Moderator:** Sobre complexidade desnecessária, o único risco relevante é transformar ferramentas em objetivos. Docker, SQLite, Redis, Nginx, OpenAPI e observabilidade existem para tornar mecanismos verificáveis. As aulas devem sempre aceitar implementação equivalente quando ela preserva o resultado e a rubrica.

**Moderator:** Sobre interview readiness, o Level I prepara o estudante para perguntas fundamentais e designs pequenos/médios. Não deve prometer prontidão para entrevistas Staff sobre sistemas globais. Essa distinção consta na certificação.

**Moderator:** Sobre aplicabilidade real, o portfólio cria evidência de requisitos, contrato, código, dados, concorrência, performance, falhas, segurança, operação e decisões. Outro instrutor poderá ensinar o nível a partir das especificações, mas ainda precisará dos lesson packs e answer keys listados como pending improvements antes da primeira turma.

### Board Decision

**Decisão:** currículo do Level I aprovado para avançar à fase de autoria incremental das aulas.

**Condições:** incorporar as sete melhorias aceitas nos respectivos lesson packs e executar uma turma piloto antes de congelar duração, rubricas e exame.

**Próxima revisão:** após a criação completa do Module 1, incluindo aulas, labs, Aramenteios, guia do instrutor e respostas-modelo.

## Level I — Module 1: Architecture Thinking and Visual Language

**Review object:** three autonomous 20-section lessons, executable artifact validators, lesson assessments limited to 2–3 dimensions, six-dimensional module review, instructor guide, solutions and portfolio contract.

### Google

**Google:** The package teaches decomposition before scale mechanisms. Lesson 1.3 correctly preserves units, separates average from peak and forces 10×/100× sensitivity. The conclusion—do not infer a distributed architecture from tiny business-operation counts—is technically and pedagogically sound.

**Google:** The diagrams answer distinct questions and include a conflict path. The package should not add component or deployment depth yet; those views would lack the application/runtime foundations taught later.

**Google:** Interview readiness improves because students must calculate live and redraw from blank sources. Reference numbers are examples rather than memorized answers.

**Verdict:** approved. During delivery, vary the numbers so calculation skill cannot be replaced by recall.

### Amazon

**Amazon:** The material connects every option to cost, complexity and operational impact. It also compares custom software with process/SaaS improvement, avoiding the assumption that engineering output is always the business answer.

**Amazon:** The eight-week constraint and small-team context meaningfully shape scope. The provisional single-application recommendation is proportionate and contains revisit triggers.

**Amazon:** No cloud service catalog is necessary. Mechanisms and decision drivers are more durable at this stage.

**Verdict:** approved. Instructor should require an owner and validation path for every high-impact assumption.

### Netflix

**Netflix:** Failure thinking is not yet a formal topic, but Lesson 1.1 captures risks and external ownership while Lesson 1.3 includes a conflict path. This is sufficient preparation without violating sequence.

**Netflix:** The material treats diagrams as communication for an audience rather than documentation decoration. The five-minute no-oral-explanation peer review is particularly useful.

**Netflix:** Adding observability now would be excessive because no executable behavior exists.

**Verdict:** approved. Preserve unanswered failure questions for later modules rather than solving them prematurely.

### Uber

**Uber:** The workload model derives requests from user journeys, not user count alone, and explicitly calls out hidden fan-out and bursts. This is industry-relevant foundation work.

**Uber:** The booking conflict is introduced as an invariant and sequence alternative but not “solved” with distributed locks. That is the correct level.

**Uber:** The campaign scenario provides a useful pressure test. It should be rotated per cohort to prevent formula copying.

**Verdict:** approved with dataset variants recommended.

### Stripe

**Stripe:** Correctness and authorization appear as Must drivers before implementation. This protects the later course from trading correctness for speed.

**Stripe:** The quality scenario format distinguishes a claim from its acceptance procedure, and proposed numeric targets are not presented as validated facts.

**Stripe:** The context remains scheduling rather than payments. Adding payment would enlarge security and correctness requirements without serving the first learning objective.

**Verdict:** approved. Do not allow “encryption” to pass as a complete security requirement.

### Cloudflare

**Cloudflare:** Network internals are deliberately abstract. The context diagram may show an external relationship, but DNS, TLS and HTTP remain Module 2 topics. This sequencing is correct.

**Cloudflare:** The diagrams contain directional, verb-labeled relationships and do not confuse a C4 container with Docker. This prevents a frequent vocabulary error.

**Cloudflare:** No CDN, edge, WAF or global-routing discussion belongs in this package.

**Verdict:** approved. Module 2 should reuse the same arrows and progressively open them.

### Alexandria Academy Moderator

**Moderator:** The board found no missing prerequisite that blocks Module 2. All promises for Lessons 1.1–1.3 are implemented: WHY precedes HOW, each lesson follows the 20-section autonomous template, each produces a validated portfolio artifact, and each offers alternatives plus a recommendation. Lesson assessments distribute 2–3 dimensions; the module review validates all six together.

**Moderator:** Accepted delivery improvements:

1. prepare multiple scenario-number variants per cohort;
2. keep reference answers evaluator-only;
3. require validation owner/path for high-impact assumptions;
4. preserve open network, failure and implementation questions for their prerequisite modules;
5. reject security requirements that name a control without asset, threat and verification.

**Moderator:** Rejected as unnecessary complexity in Module 1:

- implementation of HTTP, database, cache or containers;
- formal capacity benchmarking before an executable system exists;
- C4 component/code views;
- cloud-service selection;
- microservices, messaging or distributed locking;
- observability tooling.

### Module Board Decision

**Decision:** Module 1 approved as teachable and ready for a pilot cohort.

**Exit gate:** the student may start Module 2 only after each lesson assessment scores at least 3 in its selected dimensions, the module review scores at least 3 in all six dimensions, automated validators pass and the brief, requirements, estimates and diagrams are internally consistent.

**Next review:** after pilot evidence or after Module 2 lesson authoring, whichever occurs first.

## Template for future module reviews

### Level N — Module N: Name

**Google:** technical correctness, scale and abstractions.

**Amazon:** mechanisms, operations, availability and cost.

**Netflix:** resilience, observability and production behavior.

**Uber:** workload, data, concurrency and operational growth.

**Stripe:** API correctness, consistency and security.

**Cloudflare:** network, edge, security and global performance.

**Alexandria Academy Moderator:** consolidation of gaps, excess, sequence, readiness, trade-offs and accepted improvements.

**Board Decision:** pending.
