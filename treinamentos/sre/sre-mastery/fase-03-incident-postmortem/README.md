# Fase 03 — Incident Management & Postmortem Culture

## Pergunta Gatilho

**Você já resolveu um incidente mas não sabe por que ele aconteceu — nem como prevenir o próximo?**

Se a resposta for "sim", você está preso em um ciclo reativo. Você resolve, o incidente volta. Resolve de novo. O time vai ficando exausto, a confiança dos usuários vai caindo, e ninguém sabe ao certo o que está acontecendo de sistêmico no serviço.

Essa fase quebra esse ciclo.

---

## Analogia Feynman

Imagine um prédio que já pegou fogo três vezes no mesmo andar. Cada vez, os bombeiros chegam, apagam o fogo, e vão embora. Ninguém investiga por que o fogo começa. Ninguém verifica a fiação elétrica atrás da parede.

**Responder a incidentes sem postmortem é exatamente isso: apagar incêndio sem investigar a causa elétrica.**

Você vai apagar o próximo incêndio também. E o seguinte. Até que um deles seja grande demais para apagar a tempo.

O postmortem é a investigação da fiação. É o que transforma um time reativo em um time que aprende e evolui sistematicamente. Não é sobre culpar quem "deixou a tomada ligada" — é sobre entender por que o sistema permitiu que aquilo acontecesse.

---

## Conceitos Fundamentais

### 1. Incident Lifecycle

Todo incidente passa por fases bem definidas. Pular uma delas aumenta o tempo de resolução e reduz o aprendizado organizacional.

```
Detection → Triage → Mitigation → Resolution → Postmortem
    ↓           ↓           ↓            ↓            ↓
  Alertas    Escopo     Parar       Causa        Aprender
  disparam   do dano    sangrar    raiz         e prevenir
```

**Detection (Detecção)**
- O sistema notifica que algo está errado, seja por alerta automático, cliente reclamando, ou engineer percebendo anomalia
- Tempo até detecção = MTTD (Mean Time to Detect)
- Objetivo: MTTD < 5 minutos para SEV1

**Triage (Triagem)**
- Determinar: qual é o impacto? Quantos usuários? Qual serviço? Qual severidade?
- Quem precisa ser acionado?
- Não confunda triage com investigação de root cause — triage é rápida

**Mitigation (Mitigação)**
- Parar o sangramento: o objetivo é reduzir o impacto imediatamente, mesmo que a causa raiz ainda seja desconhecida
- Técnicas comuns: rollback de deploy, desabilitar feature flag, aumentar réplicas, redirecionar tráfego
- Tempo até mitigação = MTTM

**Resolution (Resolução)**
- A causa raiz foi identificada e corrigida permanentemente (ou temporariamente de forma conhecida)
- O serviço está operando dentro dos SLOs
- Tempo até resolução = MTTR (Mean Time to Resolve)

**Postmortem**
- Acontece após o incidente, nunca durante
- Objetivo: aprender, não culpar
- Janela ideal: 24-72 horas após resolução, enquanto a memória ainda está fresca

---

### 2. Roles em Incidentes

Incidentes sem papéis claros viram caos. Múltiplas pessoas tentando fazer a mesma coisa, ninguém documentando o que está acontecendo, comunicação fragmentada. Defina papéis antes dos incidentes, não durante.

#### Incident Commander (IC)
- **Responsabilidade**: coordenar a resposta, não resolver tecnicamente
- **Ações**: delega tasks, gerencia comunicação, decide escalações, controla o ritmo
- **Anti-pattern**: IC que vai "meter a mão" e perde o controle da coordenação
- **Sinal de saúde**: IC sabe o status de cada frente de investigação a qualquer momento

#### Communications Lead (Comms Lead)
- **Responsabilidade**: comunicação interna (stakeholders, management) e externa (status page, clientes)
- **Ações**: atualiza status page a cada N minutos, envia updates para stakeholders, mantém log cronológico
- **Anti-pattern**: silêncio durante o incidente — pior do que dizer "ainda investigando"
- **Frequência de update mínima**: SEV1 = a cada 10 min; SEV2 = a cada 30 min

#### Operations Lead (Ops Lead)
- **Responsabilidade**: investigação técnica e execução das ações de mitigação/resolução
- **Ações**: roda comandos, analisa logs, executa rollbacks, valida métricas
- **Anti-pattern**: Ops Lead que toma ações sem comunicar ao IC
- **Regra**: toda ação executada deve ser comunicada ao IC antes de ser feita

**Nota sobre times pequenos**: Em times pequenos, uma pessoa pode acumular papéis, mas o IC nunca deve acumular o papel de Ops Lead. Quem coordena não pode estar com as mãos na massa.

---

### 3. Severity Levels (SEV1-SEV4)

A severidade determina o nível de resposta, a urgência, e os SLAs de comunicação.

| Nível | Definição | Exemplos | Response Time | Update Frequency |
|-------|-----------|----------|---------------|-----------------|
| **SEV1** | Serviço completamente indisponível ou perda de dados em produção. Impacto em >25% dos usuários. | Checkout down, autenticação inoperante, perda de dados, violação de segurança | Imediato, 24/7 | A cada 10 minutos |
| **SEV2** | Degradação significativa em funcionalidade core. Impacto em >10% dos usuários ou path crítico de negócio. | Latência 10x acima do normal, feature principal falhando, erros 5xx > 5% | < 30 minutos, horário comercial estendido | A cada 30 minutos |
| **SEV3** | Degradação leve, workaround disponível, ou impacto em funcionalidade não-crítica. | Latência elevada em endpoint secundário, job batch atrasado, erro em funcionalidade pouco usada | Próximo dia útil | A cada 2 horas se ativo |
| **SEV4** | Problema cosmético, documentação, ou melhoria de observabilidade. Sem impacto em usuário. | Bug visual em dashboard interno, alerta muito ruidoso, log verbose demais | Próxima sprint | N/A |

**Como determinar severidade no calor do momento:**
```
1. O serviço está completamente down? → SEV1
2. Funcionalidade core está degradada? → SEV2
3. Funcionalidade secundária está afetada? → SEV3
4. Ninguém percebeu ainda? → SEV4

Em caso de dúvida, suba a severidade. É mais fácil reduzir do que aumentar.
```

---

### 4. Blameless Postmortem Principles

O conceito de blameless postmortem foi popularizado pelo Google SRE e é o alicerce de uma cultura de aprendizado organizacional. Sem blameless culture, as pessoas escondem erros, deflectem responsabilidade, e os problemas sistêmicos nunca são corrigidos.

**Premissa fundamental**: pessoas bem-intencionadas e competentes tomam decisões racionais com as informações que tinham naquele momento. Se um engineer fez uma ação que causou um incidente, a pergunta não é "por que ele fez isso?" mas sim "por que o sistema permitiu que isso causasse um incidente?"

**Os 5 princípios:**

1. **Foco em sistemas, não em pessoas**: o objetivo é identificar falhas sistêmicas, não encontrar o culpado
2. **Transparência sobre erros**: erros devem ser compartilhados abertamente para que todos aprendam
3. **Ações sistêmicas**: action items devem melhorar o sistema, não "fulano deve prestar mais atenção"
4. **Investigação curiosa**: pergunte "como isso aconteceu?" não "quem deixou isso acontecer?"
5. **Compartilhar amplamente**: postmortems devem ser acessíveis a todo o time de engenharia

**O que blameless NÃO significa:**
- Não significa ausência de responsabilidade — ações de melhoria têm donos e prazos
- Não significa ignorar comportamentos sistematicamente irresponsáveis
- Não significa que todo erro é aceitável — significa que o foco é na prevenção sistêmica

---

### 5. 5 Whys — Root Cause Analysis

O 5 Whys é uma técnica de análise de causa raiz desenvolvida pela Toyota. O princípio: perguntar "por que?" repetidamente até chegar à causa raiz sistêmica, não ao sintoma.

**Exemplo prático:**

```
Incidente: usuários não conseguem fazer login

Por que #1: O serviço de autenticação está retornando 503
  → Por que #2: O connection pool do banco de dados está esgotado
    → Por que #3: O número de conexões ativas excedeu o limite configurado de 100
      → Por que #4: O deploy da última versão introduziu uma query que não fecha a conexão após uso
        → Por que #5: O code review não verificou o padrão de gerenciamento de conexões, e não existe lint rule para isso

Causa raiz sistêmica: ausência de lint rule e checklist de code review para gerenciamento de conexões de banco
```

Note que a causa raiz não é "o developer esqueceu de fechar a conexão" — isso seria um action item individual (anti-pattern). A causa raiz sistêmica leva a action items como:
- Adicionar lint rule que detecta connection leak
- Adicionar item no checklist de code review para patterns de DB
- Adicionar métrica de `db_connections_active` ao dashboard de produção

**Dicas para aplicar o 5 Whys:**
- Não pare no sintoma técnico imediato
- Questione também processos, tooling, e práticas de engenharia
- Use evidências (logs, métricas) para confirmar cada "por que"
- Pode ser menos ou mais do que 5 níveis — o número 5 é uma heurística, não uma regra

---

### 6. Action Items: Sistêmicos vs Individuais

Este é o ponto onde a maioria dos postmortems falha. Ações individuais não previnem o próximo incidente.

**Anti-pattern: Action Item Individual**
```
❌ "Carlos precisa ser mais cuidadoso ao fazer deploys"
❌ "Maria deve rever os processos de verificação antes de mudar configurações"
❌ "O time deve prestar mais atenção nos alertas"
```

Esses action items não melhoram o sistema. Outro engineer vai cometer o mesmo erro amanhã.

**Padrão correto: Action Item Sistêmico**
```
✅ Implementar deploy checklist automatizado que bloqueia merge sem validação de smoke tests
✅ Adicionar policy de peer review obrigatório para mudanças de configuração de produção
✅ Criar runbook para o alerta X e reduzir threshold de disparo para aumentar signal-to-noise ratio
```

**Framework para classificar action items:**
- Se remover a pessoa da equação resolve o problema → é sistêmico, escreva o action item correto
- Se a ação depende de alguém "lembrar de fazer algo" → adicione automação ou checklist
- Se o action item é sobre treinamento → combine com mudança de processo que torna o erro difícil de cometer

**Atributos de um bom action item:**
- **Owner**: papel/role responsável, não nome
- **Deadline**: data específica, não "em breve"
- **Tracking**: linked a issue no sistema de tickets
- **Impact**: como isso previne recorrência do incidente

---

## Labs

| # | Título | Objetivo | Tempo Estimado |
|---|--------|----------|----------------|
| [Lab 01](./labs/lab_01_incident_simulation.md) | Incident Simulation com Toxiproxy | Conduzir resposta estruturada a incidente simulado, preenchendo timeline e identificando root cause | 90 min |
| [Lab 02](./labs/lab_02_postmortem_template.md) | Postmortem Writing | Escrever postmortem blameless completo usando template baseado no Google SRE Book | 60 min |

---

## Exercícios

| # | Título | Objetivo | Entregável |
|---|--------|----------|------------|
| [Ex 01](./exercicios/ex_01_runbook.md) | Runbook para HighErrorBudgetBurnRate | Escrever runbook completo para um alerta crítico com queries PromQL e árvore de decisão | Arquivo Markdown com runbook |
| [Ex 02](./exercicios/ex_02_postmortem_review.md) | Postmortem Review | Identificar 5 anti-patterns em postmortem ruim e reescrever seções problemáticas | Postmortem corrigido |
| [Ex 03](./exercicios/ex_03_projeto_fase.md) | Projeto da Fase: Cascade Failure | Simular cascade failure, conduzir resposta completa e escrever postmortem | Timeline + Postmortem completo |

---

## Critérios de Conclusão

- [ ] Completou Lab 01: timeline preenchida com >= 5 entradas e root cause identificado
- [ ] Completou Lab 02: postmortem com todas as seções preenchidas, zero action items individuais
- [ ] Completou Ex 01: runbook com >= 3 cenários de mitigação e queries PromQL funcionais
- [ ] Completou Ex 02: identificou todos os 5 anti-patterns e reescreveu cada seção corretamente
- [ ] Completou Ex 03: postmortem com timeline >= 7 entradas, 5 Whys com >= 4 níveis, 100% action items sistêmicos
- [ ] Consegue explicar a diferença entre mitigação e resolução sem consultar material
- [ ] Consegue identificar action item individual vs sistêmico em qualquer postmortem

---

## Referências

- [Google SRE Book — Managing Incidents](https://sre.google/sre-book/managing-incidents/)
- [Google SRE Book — Postmortem Culture: Learning from Failure](https://sre.google/sre-book/postmortem-culture/)
- [Google SRE Book — Example Postmortem](https://sre.google/sre-book/example-postmortem/)
- [Atlassian — Incident Management](https://www.atlassian.com/incident-management)
- [PagerDuty — Incident Response Docs](https://response.pagerduty.com/)
- [Toyota Production System — 5 Whys](https://en.wikipedia.org/wiki/Five_whys)
