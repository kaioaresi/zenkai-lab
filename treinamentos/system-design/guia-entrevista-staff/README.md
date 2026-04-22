# Guia de Entrevista Staff

> **Objetivo:** transformar conhecimento de System Design em resposta de entrevista clara, defensavel e orientada a decisoes.

Este guia existe para uma coisa: fazer voce parecer um Staff Engineer em entrevista.

Staff nao e "saber mais termos". E saber:
- estruturar a conversa
- descobrir requisitos ocultos
- escolher um desenho consistente
- defender trade-offs sob pressao
- reconhecer falhas antes do entrevistador apontar

---

## O Que O Entrevistador Espera

Um candidato forte normalmente faz quatro coisas bem:

1. Entende o problema antes de desenhar
2. Faz estimativas suficientes para nao inventar arquitetura no escuro
3. Apresenta um design simples, coerente e evolutivo
4. Explica limites, riscos e trade-offs sem defensividade

Um candidato Staff faz isso com mais disciplina:
- controla o tempo
- explicita premissas
- conecta requisitos a escolhas arquiteturais
- nao se apega ao primeiro desenho
- sabe dizer "nao sei ainda" e continuar bem

---

## Estrutura Da Resposta

Use esta ordem quase sempre.

```
1. Clarificar o problema
2. Definir escopo e nao-objetivos
3. Estimar escala
4. Definir API e contratos
5. Definir modelo de dados
6. Desenhar arquitetura macro
7. Identificar gargalos e failure modes
8. Defender trade-offs
9. Fechar com evolucao futura
```

Se voce pular para o diagrama no minuto 1, normalmente esta improvisando.

---

## Roteiro De 10 Minutos

Quando o tempo e curto, o objetivo nao e profundidade maxima. E clareza.

### 0-2 min: Clarificacao

Perguntas:
- Quem usa o sistema?
- O que e mais importante: latencia, consistencia, custo ou disponibilidade?
- Qual e o volume esperado?
- O sistema e global ou regional?
- Quais sao os casos de uso criticos?

### 2-4 min: Escala

Faca contas simples:
- usuarios por dia
- requests por segundo no pico
- tamanho medio de payload
- taxa de leitura vs escrita
- crescimento esperado

Nao precisa exatidao. Precisa ordem de grandeza.

### 4-7 min: Design

Desenhe:
- clientes
- load balancer / API gateway
- servicos principais
- dados
- cache
- fila, se precisar

### 7-9 min: Riscos

Liste 2 ou 3:
- ponto unico de falha
- consistencia
- hot partition
- overload
- backpressure

### 9-10 min: Trade-off final

Feche com uma frase do tipo:

```
Eu escolheria X porque otimiza Y, aceitando Z como custo.
Se o problema mudar para W, eu migraria para ...
```

---

## Roteiro De 25 Minutos

Quando ha mais tempo, use o mesmo esqueleto e expanda.

### 0-5 min: Clarificacao profunda

Perguntas adicionais:
- O sistema precisa de ordering?
- Ha multi-tenancy?
- Qual e o SLA?
- Existe consistencia forte em alguma parte?
- O que pode ser eventual?
- Qual e o custo aceitavel por usuario?
- Existem fluxos admin?
- Existe requisito de auditoria?

### 5-8 min: Estimativas

Faca aproximacoes suficientes para orientar decisoes.

Exemplo de raciocinio:
- 1 milhao de usuarios
- 10% ativos por dia
- 1% no pico simultaneo
- 10 requests por usuario ativo
- logo o pico pode ficar em dezenas de milhares de RPS

### 8-13 min: API e contrato

Defina:
- endpoints
- request/response
- autenticacao
- idempotency key, se houver escrita critica
- paginacao e filtros

### 13-18 min: Dados e arquitetura

Defina:
- entidades principais
- chave primaria
- indices
- cache
- fila
- replica
- isolamento por tenant, se aplicavel

### 18-22 min: Failure modes

Explique o que acontece se:
- o cache cair
- o banco ficar lento
- a fila acumular
- um servico morrer
- uma regiao inteira falhar

### 22-25 min: Trade-offs e evolucao

Feche com:
- por que esse desenho e simples o suficiente
- o que voce mudaria quando a escala dobrar
- o que voce monitoraria primeiro em producao

---

## Perguntas De Clarificacao

Use perguntas que mudam a arquitetura.

### Escopo
- O sistema precisa ser global?
- O sistema e de leitura pesada ou escrita pesada?
- O dado precisa ser forte ou eventual?
- Existe requisito de ordenacao?

### Risco
- O que e pior: indisponibilidade ou dados inconsistentes?
- Existe dado sensivel?
- Existe multi-tenant?
- Existe painel admin?

### Operacao
- Quem vai operar isso?
- Ha equipe pequena ou grande?
- O custo importa mais que simplicidade?

### Crescimento
- O trafego e previsivel?
- Ha pico agudo?
- O volume cresce linearmente ou em saltos?

---

## Capacity Estimation

Nao tente ser preciso demais. Use blocos simples.

### Template

```
Usuarios totais:
Usuarios ativos por dia:
Usuarios simultaneos no pico:
Requests por usuario ativo:
Leitura vs escrita:
Payload medio:
Throughput estimado:
Armazenamento diario:
```

### Exemplo

```
Usuarios totais: 1.000.000
Usuarios ativos/dia: 100.000
Pico simultaneo: 1.000
Requests por usuario ativo: 20
RPS no pico: ~20.000
Payload medio: 5 KB
Traffic no pico: ~100 MB/s
```

O valor exato importa menos que o efeito arquitetural.

---

## API Sketch

Se voce nao consegue desenhar a API, voce ainda nao entendeu o sistema.

### O Que Mostrar

- recursos
- verbos
- identificadores
- paginacao
- filtros
- erros
- idempotencia

### Exemplo de estrutura

```
GET    /items
GET    /items/{id}
POST   /items
PUT    /items/{id}
POST   /checkout
GET    /orders/{id}
PATCH  /admin/items/{id}
```

### Boas perguntas

- a escrita precisa ser idempotente?
- o cliente pode repetir o request?
- o endpoint devolve o estado final ou um job id?

---

## Data Model

Staff level exige falar de dados com precisao.

### Perguntas basicas

- Quais sao as entidades?
- Qual e a chave natural ou artificial?
- O que e lido com mais frequencia?
- O que muda com mais frequencia?
- Quais consultas precisam ser rapidas?

### Sinais de maturidade

Voce esta bem quando consegue dizer:
- esta entidade deve ser denormalizada porque a consulta principal exige isso
- este campo vai para o indice porque e usado no filtro
- este objeto vai para outra tabela porque o acesso e diferente
- esta chave evita hot partition

---

## Bottlenecks

Fale dos gargalos antes de o entrevistador perguntar.

### Tipos comuns

- CPU
- memoria
- disco
- rede
- banco
- cache stampede
- lock contention
- hot key
- fila crescendo

### Frase util

```
O primeiro gargalo nao costuma ser o mais bonito do diagrama;
normalmente e o componente que concentra estado, coordenacao ou latencia.
```

---

## Failure Modes

Staff nao desenha so o caminho feliz.

### Sempre pense em:

- timeout
- retry storm
- cascata de falhas
- cache inconsistente
- replica lag
- duplicacao de mensagem
- reorder de eventos
- partial outage
- failover lento

### Pergunta que ajuda

```
O que acontece se esse componente ficar lento, nao apenas se ele cair?
```

---

## Trade-Off Defense

O entrevistador quer ver que voce sabe escolher, nao decorar.

### Estrutura de defesa

```
Escolhi X porque otimiza A e B.
Aceito C como custo.
Mitigo C com D.
Se o requisito mudar para E, eu troco para F.
```

### Exemplos de trade-offs

- latencia vs consistencia
- simplicidade vs flexibilidade
- custo vs disponibilidade
- acoplamento vs velocidade de entrega
- push vs pull
- monolito vs microservicos

### Erro comum

Falar "depende" sem dizer de que depende.

---

## Como Lidar Com Ambiguidade

Quando o problema e vago:

1. Declare a ambiguidade
2. Escolha uma premissa
3. Explique o impacto da premissa
4. Mostre como o design mudaria se a premissa mudar

### Exemplo

```
Vou assumir que este e um sistema de leitura pesada com picos curtos.
Se a escrita crescer muito, eu mudaria a estrategia de particionamento e fila.
```

Isso mostra rigor, nao inseguranca.

### Ambiguidade que realmente muda o desenho

Perguntas mais fortes que um Staff engineer costuma fazer:
- o sistema precisa sobreviver a perda de uma regiao inteira?
- quem pode escrever em mais de uma regiao?
- qual operacao pode ficar stale por segundos e qual nao pode?
- qual feature pode ser desligada primeiro em degradacao?
- o budget e mais apertado em dinheiro, prazo ou capacidade do time?

Se suas perguntas nao mudam arquitetura, voce esta so aquecendo a conversa.

---

## Como Mostrar Senioridade

Staff level nao e so acertar tecnicamente. E mostrar julgamento.

### Sinais bons

- define o que nao vai resolver
- separa requisito funcional de nao funcional
- usa premissas explicitas
- identifica risco operacional
- pensa em evolucao por fases
- fala de observabilidade e operacao
- trata custo como restricao real
- explica o que degrada antes do caminho critico
- sabe quando NAO escolher a solucao mais sofisticada

### Sinais ruins

- desenhar muito cedo
- usar microservicos por reflexo
- ignorar custos
- nao mencionar falhas
- nao perguntar nada
- nao fechar trade-offs
- falar "multi-region" sem explicar ownership e failover
- assumir que fila e retry resolvem tudo

---

## Erros Comuns

- Comecar pelo banco sem entender o acesso
- Escolher tecnologia antes do problema
- Ignorar picos de carga
- Ignorar consistencia
- Ignorar operacao e monitoramento
- Esquecer de perguntar quem usa o sistema
- Propor complexidade sem beneficio claro
- Nao explicar custos da solucao
- Nao explicar o comportamento durante failover regional
- Nao definir o que entra em modo degradado
- Nao dizer quando a arquitetura deveria evoluir de v1 para v2

---

## Rubric De Avaliacao

Use esta rubrica para se autoavaliar.

| Area | 0 | 1 | 2 |
|---|---|---|---|
| Clarificacao | Nao fez perguntas | Fez perguntas fracas | Perguntas que mudam o design |
| Escala | Sem numeros | Estimativa parcial | Estimativa suficiente para guiar decisoes |
| API | Vaga | Parcial | Clara e coerente |
| Dados | Inexistente | Superficial | Ligada aos access patterns |
| Arquitetura | Caotica | Funcional | Simples, escalavel e defensavel |
| Failure modes | Ignorados | 1 ou 2 citados | Preve os principais riscos |
| Trade-offs | Fracos | Genericos | Concretos e justificaveis |
| Negocio/Custo | Ignorados | Citados sem impacto | Guiam a decisao de arquitetura |
| Senioridade | Nao aparece | Parcial | Mostra julgamento e limites |

### Interpretacao

- `0-6`: abaixo do esperado
- `7-10`: competente
- `11-16`: forte
- `17-18`: nivel Staff consistente

---

## Checklist Rapido: 10 Minutos

Antes de terminar uma resposta curta, confira:

- defini o problema em uma frase
- fiz 3 ou 4 perguntas que realmente mudam o design
- estimei escala grossa
- mostrei a API principal
- mostrei o caminho dos dados
- citei um gargalo
- citei um failure mode
- fechei com um trade-off claro

---

## Checklist Rapido: 25 Minutos

Antes de terminar uma resposta completa, confira:

- requisitos e nao-objetivos estao claros
- premissas foram explicitadas
- estimativa orientou o design
- API e modelo de dados estao coerentes
- arquitetura evita ponto unico de falha desnecessario
- cache e fila foram usados com intencao
- consistencia e disponibilidade foram tratadas
- observabilidade e operacao foram citadas
- seguranca e isolamento foram lembrados
- multi-region so entrou se houve justificativa clara
- degradacao e failover foram explicados
- custo, time e prazo influenciaram o desenho
- trade-offs finais foram defendidos

---

## Frases Uteis

Use frases curtas que mostram controle da discussao:

- "Vou assumir X para nao inventar requisitos."
- "Esse desenho otimiza Y, aceitando Z."
- "O gargalo aqui nao e computacao, e coordenacao."
- "Isso funciona, mas nao escala sem ajustar A."
- "Eu separaria caminho feliz de caminhos de falha."
- "A maior decisao aqui e consistencia versus latencia."
- "Eu nao pagaria o imposto de active-active nesta fase."
- "Durante failover eu preservo leitura e degrado escrita critica."
- "A solucao ideal existe, mas nao cabe no prazo e na maturidade do time."

---

## Treino Pratico

Para cada exercicio de system design, responda em voz alta:

1. O que estou otimizando?
2. O que estou sacrificando?
3. O que acontece quando falha?
4. Qual parte do sistema cresce primeiro?
5. O que eu monitoraria na primeira semana em producao?
6. O que eu desligo primeiro para proteger o caminho critico?
7. O custo dessa complexidade paga retorno agora?

Se voce nao consegue responder isso, o design ainda nao esta pronto.

---

## Trilha Staff+: Review Arquitetural

Staff+ nao e apenas desenhar um sistema novo. Em entrevistas fortes e trabalho real, voce tambem
precisa revisar sistemas existentes, identificar risco, propor migracao incremental e defender
decisoes sob restricoes.

Use esta trilha depois de cada desafio do curso.

### 1. Architecture Review

Leia a arquitetura como se ela ja estivesse em producao.

Responda:

- Qual e o gargalo mais provavel?
- Qual e o ponto unico de falha?
- Qual acoplamento aumenta blast radius?
- Qual decisao parece correta no papel, mas cara de operar?
- Qual metrica provaria que o problema existe?

### 2. Design Critique

Critique a proposta sem cair em gosto pessoal.

Formato:

```text
O problema real e:
A solucao proposta otimiza:
O custo escondido e:
Eu manteria:
Eu removeria:
Eu adiaria:
```

### 3. Incident Review

Transforme o desafio em incidente.

Formato:

```text
Sintoma do usuario:
Primeiro sinal tecnico:
Hipotese principal:
Evidencia que confirma:
Mitigacao imediata:
Correcao estrutural:
Metrica para evitar recorrencia:
```

### 4. Migration Plan

Proponha evolucao incremental. Evite big bang rewrite.

Formato:

```text
Estado atual:
Estado alvo:
Primeiro passo reversivel:
Como medir sucesso:
Como fazer rollback:
Risco que continua:
```

### 5. Cost/Latency Review

Decida onde vale pagar complexidade.

Formato obrigatorio:

```text
Eu pagaria custo em:
Porque isso protege:
Eu simplificaria:
Porque o retorno nao paga:
Trade-off: Estou aceitando [custo] em troca de [beneficio].
```

### 6. Scaling Bottleneck Review

Mostre onde o sistema quebra primeiro.

Formato:

```text
Com escala atual:
Com 10x escala:
Primeiro componente a saturar:
Metrica que denuncia:
Mitigacao de curto prazo:
Mudanca estrutural:
```

### Rubrica Staff+

| Nivel | Sinal |
|---|---|
| Superficial | Lista problemas genericos sem evidencia |
| Senior | Identifica gargalo e propoe correcao plausivel |
| Staff | Explica trade-off, sequencia migracao e risco residual |
| Staff+ | Conecta arquitetura, operacao, custo, negocio e plano incremental |

Regra: se a revisao nao disser o que **nao** fazer agora, ela ainda esta fraca.
