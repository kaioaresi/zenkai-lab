# Fase 3: A Sociedade

> **Pergunta Gatilho:** Imagine uma cozinha de restaurante. Um unico chef genial consegue
> fazer entrada, prato principal e sobremesa ao mesmo tempo? Ate consegue... mas o resultado
> e lento, bagunçado e com risco de queimar tudo. Agora imagine uma brigada de cozinha:
> um chef executivo coordenando, um saucier nos molhos, um patissier nas sobremesas,
> um garde manger nas saladas. Cada um e especialista, e o chef so orquestra.
> Por que com agentes de IA seria diferente?

---

## A Analogia Feynman: Padroes de Equipe no Mundo Real

Agentes multiplos funcionam como equipes humanas. E existem VARIOS jeitos de organizar
uma equipe. Cada padrao tem seu equivalente no mundo real:

```
PADRAO                  ANALOGIA REAL                    COMO FUNCIONA
------                  -------------                    --------------
Supervisor              Chef executivo na cozinha        Um lider central delega e
                                                         supervisiona cada tarefa

Swarm                   Musicos de jazz improvisando     Agentes autonomos se coordenam
                                                         sem lider formal, emergindo ordem

Agent Router            Triagem de hospital              Um "recepcionista" analisa o
                                                         problema e encaminha pro
                                                         especialista certo

Blackboard              Quadro de pesquisa cientifica     Todos os agentes leem/escrevem
                                                         num "quadro" compartilhado de
                                                         conhecimento

Contract-Net            Licitacao / marketplace          O coordenador anuncia uma tarefa,
                                                         agentes "dao lances" e o melhor
                                                         qualificado vence
```

**A grande sacada:** Nao existe padrao "melhor". Existe o padrao certo para o problema certo.
Assim como nao faz sentido usar hierarquia militar para organizar uma jam session de jazz.

---

## Conceito Core: Padroes de Coordenacao Multi-Agent

### Modelo de Maturidade: De Agente Solo a Sociedade

```
NIVEL DE MATURIDADE DE SISTEMAS MULTI-AGENT
============================================

Nivel 1: Agente Solo          [Fases 1-2]     "Um cara faz tudo"
  |
  v
Nivel 2: Chain Sequencial     [Fase 2]        "Linha de producao"
  |
  v
Nivel 3: Router               [ESTA FASE]     "Triagem inteligente"
  |
  v
Nivel 4: Supervisor           [ESTA FASE]     "Chef com brigada"
  |
  v
Nivel 5: Swarm Autonomo       [ESTA FASE]     "Jazz improvisado"
  |
  v
Nivel 6: Sociedade Completa   [ESTA FASE]     "Cidade com governo,
                                                mercado, e leis"
```

Nesta fase, voce sobe do Nivel 3 ao Nivel 6. Vamos ver cada padrao.

---

### Padrao 1: Agent Router (Roteamento por Intencao)

O Agent Router e o "recepcionista" do sistema. Ele NAO resolve o problema.
Ele analisa a intencao do usuario e encaminha para o especialista certo.

```
                         +------------------+
                         |   USUARIO        |
                         |  "Preciso de um  |
                         |   emprestimo"    |
                         +--------+---------+
                                  |
                         +--------v---------+
                         |   AGENT ROUTER   |
                         |  Analisa intencao |
                         |  e complexidade   |
                         +--+-----+------+--+
                            |     |      |
              +-------------+     |      +--------------+
              |                   |                     |
    +---------v-------+ +---------v-------+ +-----------v-----+
    | AGENTE CREDITO  | | AGENTE COMPLIANCE| | AGENTE DOCS     |
    | Analisa risco,  | | Verifica regras, | | Valida docs,    |
    | score, renda    | | PEP, sancoes     | | detecta fraude  |
    +-----------------+ +------------------+ +-----------------+
```

**Quando usar:** Quando voce tem especialistas distintos e a tarefa pode ser
classificada em categorias claras.

**Equivalente real:** Ligar para um call center e ouvir "Para credito, tecle 1.
Para cobranca, tecle 2." -- so que com IA entendendo linguagem natural.

---

### Padrao 2: Supervisor Architecture (Orquestracao Centralizada)

O Supervisor e como o chef executivo. Ele recebe o pedido, quebra em subtarefas,
delega para especialistas, coleta resultados e monta a resposta final.

```
                    +----------------------+
                    |     SUPERVISOR       |
                    |  (Orquestrador)      |
                    |                      |
                    |  1. Recebe tarefa    |
                    |  2. Planeja etapas   |
                    |  3. Delega           |
                    |  4. Consolida        |
                    +--+------+-------+---+
                       |      |       |
           +-----------+      |       +------------+
           |                  |                    |
   +-------v------+  +-------v------+  +----------v---+
   | Especialista | | Especialista  | | Especialista  |
   | de Credito   | | de Compliance | | de Documentos |
   +-------+------+  +-------+------+  +----------+---+
           |                  |                    |
           +----------+-------+--------------------+
                      |
              +-------v-------+
              |  SUPERVISOR   |
              |  Consolida    |
              |  resultado    |
              |  final        |
              +---------------+
```

**Vantagens:**
- Controle total do fluxo
- Facil de debugar (voce sabe quem fez o que)
- Previsivel

**Desvantagens:**
- Ponto unico de falha (se o supervisor falha, tudo falha)
- Gargalo de performance (tudo passa por ele)

---

### Padrao 3: Swarm Architecture (Coordenacao Descentralizada)

No Swarm, NAO existe chefe. Os agentes se auto-organizam como formigas,
passando o controle uns para os outros conforme necessario.

```
         +----------+        handoff        +----------+
         | Agente A |--------------------->| Agente B |
         | (Triagem)|                      | (Credito)|
         +----+-----+                      +-----+----+
              ^                                   |
              |           handoff                 | handoff
              |                                   v
         +----+-----+                      +-----+----+
         | Agente D |<--------------------| Agente C |
         | (Final)  |       handoff        |(Complian)|
         +----------+                      +----------+

    * Cada agente decide autonomamente para quem passar o bastao
    * Nao ha supervisor central
    * A "inteligencia" emerge da interacao
```

**Vantagens:**
- Resiliente (se um agente cai, outros continuam)
- Escalavel (adicione agentes sem mudar arquitetura)
- Flexivel (ordem das acoes emerge naturalmente)

**Desvantagens:**
- Mais dificil de debugar
- Pode entrar em loop se mal configurado
- Menos previsivel

---

### Padrao 4: Blackboard Knowledge Hub (Quadro de Conhecimento)

Todos os agentes compartilham um "quadro negro" central onde escrevem
suas descobertas. Cada agente le o quadro, contribui com sua especialidade,
e escreve de volta.

```
    +----------+     +----------+     +----------+
    | Agente   |     | Agente   |     | Agente   |
    | Credito  |     | Compliance|    | Docs     |
    +----+-----+     +-----+----+     +-----+----+
         |   le/escreve |  le/escreve   |
         |              |               |
    +----v--------------v---------------v----+
    |                                        |
    |          BLACKBOARD (Quadro)           |
    |                                        |
    |  - Score do cliente: 720               |
    |  - Renda verificada: R$8.000           |
    |  - PEP check: LIMPO                   |
    |  - Docs validados: 4/5                 |
    |  - Risco calculado: BAIXO              |
    |  - Decisao parcial: PRE-APROVADO       |
    |                                        |
    +----------------------------------------+
```

**Quando usar:** Quando os agentes precisam construir conhecimento
incrementalmente, e a ordem de contribuicao nao importa.

---

### Padrao 5: Contract-Net (Marketplace de Agentes)

Inspirado em licitacoes. O coordenador anuncia uma tarefa, agentes
avaliam se sao capazes e "dao lances", e o coordenador escolhe o melhor.

```
    COORDENADOR: "Preciso analisar risco de credito para PJ"
         |
         |  broadcast
         v
    +---------+   +---------+   +---------+   +---------+
    | Agente  |   | Agente  |   | Agente  |   | Agente  |
    | Credito |   | Credito |   | Compliance|  | Docs   |
    | PF      |   | PJ      |   |          |   |        |
    +---------+   +---------+   +---------+   +---------+
    "Nao sou      "Posso!       "Nao e      "Nao e
     especialista  Custo: 2s     minha area"  minha area"
     em PJ"        Confianca:
                   95%"
                      |
                      v  VENCEDOR!
              +-------+--------+
              | Agente Credito |
              | PJ executa a   |
              | tarefa         |
              +----------------+
```

**Quando usar:** Quando voce tem MUITOS agentes e precisa dinamicamente
descobrir qual e o melhor para cada tarefa.

---

### Topicos Avancados de Coordenacao

#### Multi-Agent Planning
Antes de executar, os agentes criam um plano colaborativo:
```
Supervisor: "Temos um emprestimo de R$200k para analisar"
  -> Plano:
     Passo 1: Agente Docs verifica documentacao (paralelo)
     Passo 2: Agente Credito analisa risco    (paralelo)
     Passo 3: Agente Compliance checa regras  (apos 1 e 2)
     Passo 4: Supervisor consolida decisao     (apos 3)
```

#### Knowledge Sharing (Compartilhamento de Conhecimento)
Agentes compartilham descobertas entre si:
- **Direto:** Agente A envia mensagem para Agente B
- **Via Blackboard:** Agente A escreve no quadro, Agente B le
- **Via Contexto:** Resultado de um agente vira input do proximo

#### Tool Routing (Roteamento de Ferramentas)
Nem todo agente tem acesso a todas as ferramentas:
```
Agente Credito   -> [consultar_score, calcular_risco, simular_parcela]
Agente Compliance -> [verificar_pep, checar_sancoes, validar_regras]
Agente Docs      -> [ocr_documento, validar_cpf, detectar_fraude]
```
Isso segue o principio do **menor privilegio** -- cada agente so tem as tools que precisa.

#### Consenso e Negociacao entre Agentes
Quando agentes discordam:
```
Agente Credito:    "APROVAR - score alto, renda boa"
Agente Compliance: "REJEITAR - cliente e PEP, precisa analise manual"

-> Protocolo de Consenso:
   1. Compliance tem VETO em questoes regulatorias
   2. Se houver veto, escalar para humano
   3. Registrar divergencia para auditoria
```

#### Resource Allocation (Alocacao de Recursos)
Distribuir tarefas equilibradamente:
- Agente sobrecarregado? Redistribua.
- Tarefa urgente? Priorize.
- Agente lento? Use timeout e fallback.

#### Conflict Resolution (Resolucao de Conflitos)
Hierarquia de resolucao:
1. **Regra explicita** (compliance sempre vence em questoes legais)
2. **Votacao** (maioria vence em decisoes de risco)
3. **Escalacao** (humano decide em caso de empate)

#### Formation Control (Controle de Formacao)
Organizar agentes dinamicamente conforme a demanda:
```
Demanda BAIXA:  [Supervisor] -> [1 Agente Generalista]
Demanda MEDIA:  [Supervisor] -> [Credito] [Compliance]
Demanda ALTA:   [Supervisor] -> [Credito x3] [Compliance x2] [Docs x2]
```
Auto-scaling de agentes -- igual auto-scaling de servidores na nuvem.

---

## Decision Framework: Qual Padrao Escolher?

Antes de construir, voce precisa decidir QUAL padrao usar. Essa decisao impacta
custo, complexidade, latencia e confiabilidade. Use esta matrix:

### Matrix de Decisao por Cenario

```
+------------------+----------+-----------+-----------+-----------+----------+
|  CRITERIO        | ROUTER   | SUPERVISOR| SWARM     | BLACKBOARD| CONTRACT |
|                  |          |           |           |           | NET      |
+------------------+----------+-----------+-----------+-----------+----------+
| Tarefa clara     |          |           |           |           |          |
| e categorizada?  |  IDEAL   |  Bom      |  Nao usar |  Nao usar |  Overkill|
+------------------+----------+-----------+-----------+-----------+----------+
| Fluxo precisa    |          |           |           |           |          |
| ser auditavel?   |  Bom     |  IDEAL    |  Dificil  |  Bom      |  Bom     |
+------------------+----------+-----------+-----------+-----------+----------+
| Precisa escalar  |          |           |           |           |          |
| dinamicamente?   |  Limitado|  Limitado |  IDEAL    |  Bom      |  IDEAL   |
+------------------+----------+-----------+-----------+-----------+----------+
| Agentes precisam |          |           |           |           |          |
| construir sobre  |  Nao     |  Parcial  |  Parcial  |  IDEAL    |  Nao     |
| trabalho mutuo?  |          |           |           |           |          |
+------------------+----------+-----------+-----------+-----------+----------+
| Pool de agentes  |          |           |           |           |          |
| dinamico/variavel|  Nao     |  Nao      |  Bom      |  Nao      |  IDEAL   |
+------------------+----------+-----------+-----------+-----------+----------+
```

### Analise de Tradeoffs

```
PADRAO          CUSTO API    LATENCIA     COMPLEXIDADE    DEBUGABILIDADE
------          ---------    --------     ------------    --------------
Router          Baixo (1x)   Baixa        Baixa           Alta
                1 call rota
                + 1 call agent

Supervisor      Medio (N+1)  Media        Media           Alta
                1 supervisor
                + N agents

Swarm           Alto (N*M)   Variavel     Alta            Baixa
                Handoffs
                imprevisiveis

Blackboard      Medio (N*R)  Media-Alta   Media           Media
                N agents *
                R rodadas

Contract-Net    Medio-Alto   Media        Alta            Media
                Broadcast +
                N bids + 1
                execucao
```

### Regra do Polegar (Quick Decision)

```
"Preciso de um agente que..."

  ...encaminhe para o especialista certo    -> ROUTER
  ...coordene uma equipe com fluxo definido -> SUPERVISOR
  ...se adapte sem controle central          -> SWARM
  ...construa conhecimento colaborativo      -> BLACKBOARD
  ...encontre o melhor agente disponivel     -> CONTRACT-NET

Se nenhum se encaixa perfeitamente:
  COMECE COM SUPERVISOR. E o mais seguro e debugavel.
  Evolua para outros padroes conforme a necessidade real aparecer.
```

### Custo Real: O que Ninguem Te Conta

```
CENARIO: Analisar 1 emprestimo

Agente Solo (Fase 2):
  4 tool calls x ~500 tokens = 2.000 tokens
  Custo: ~$0.002

Supervisor + 3 Agentes (Fase 3):
  1 supervisor (planning) = 1.000 tokens
  3 agentes x 500 tokens  = 1.500 tokens
  1 supervisor (consolidar) = 800 tokens
  Custo: ~$0.006 (3x mais caro)

Swarm com Voting (Fase 5):
  3 agentes votando x 800 tokens = 2.400 tokens
  Consolidacao = 500 tokens
  Custo: ~$0.005 (2.5x mais caro)

  PERGUNTA: A qualidade da decisao melhora o suficiente
  para justificar 3x o custo? NEM SEMPRE.
```

**Feynman diria:** *"A elegancia nao esta na complexidade. Esta em usar a solucao
mais simples que funciona. Um Supervisor resolve 80% dos casos multi-agent.
Use Swarm quando REALMENTE precisar de adaptabilidade. Use Contract-Net quando
REALMENTE tiver um pool dinamico de agentes."*

---

## Lab 3: Sistema Multi-Agent de Emprestimos

**Objetivo:** Construir um sistema multi-agent REAL usando CrewAI onde
especialistas colaboram para analisar um emprestimo. Este e o Lab 2 evoluido --
agora com uma EQUIPE de agentes em vez de um agente solo.

### Arquivo: `labs/lab_03_multi_agent_emprestimo.py`

```python
"""
LAB 3: Sistema Multi-Agent de Emprestimos com CrewAI
=====================================================
Evolucao do Lab 2: agora temos uma EQUIPE de agentes especializados
trabalhando juntos sob um orquestrador.

Analogia Feynman: "Se um cirurgiao precisa de uma equipe na sala de
operacao, por que um agente de credito faria tudo sozinho?"

Arquitetura:
  Orquestrador (Supervisor)
      |
      +-- Analista de Credito (especialista em risco)
      +-- Compliance Officer (especialista em regras)
      +-- Verificador de Documentos (especialista em docs)

Requisitos:
  pip install crewai crewai-tools langchain-openai
"""

import json
from datetime import datetime
from crewai import Agent, Task, Crew, Process
from crewai.tools import tool

# ========================================
# DADOS SIMULADOS
# ========================================

# Base de dados de clientes (mesma do Lab 2, para continuidade)
CLIENTES_DB = {
    "123.456.789-00": {
        "nome": "Maria Silva",
        "cpf": "123.456.789-00",
        "renda_mensal": 8000,
        "valor_solicitado": 50000,
        "prazo_meses": 36,
        "idade": 35,
        "score_credito": 720,
        "dividas_atuais": 1500,
        "emprego_meses": 48,
        "pep": False,
        "sancoes": False,
        "documentos": ["rg", "cpf", "comprovante_residencia", "holerite", "extrato"],
    },
    "987.654.321-00": {
        "nome": "Joao Santos",
        "cpf": "987.654.321-00",
        "renda_mensal": 3500,
        "valor_solicitado": 80000,
        "prazo_meses": 48,
        "idade": 19,
        "score_credito": 580,
        "dividas_atuais": 500,
        "emprego_meses": 4,
        "pep": False,
        "sancoes": False,
        "documentos": ["rg", "cpf", "comprovante_residencia"],
    },
    "456.789.123-00": {
        "nome": "Ana Oliveira",
        "cpf": "456.789.123-00",
        "renda_mensal": 15000,
        "valor_solicitado": 120000,
        "prazo_meses": 60,
        "idade": 42,
        "score_credito": 810,
        "dividas_atuais": 3000,
        "emprego_meses": 120,
        "pep": True,  # <-- PEP! Compliance vai pegar isso
        "sancoes": False,
        "documentos": ["rg", "cpf", "comprovante_residencia", "holerite",
                       "extrato", "declaracao_bens", "certidao_negativa"],
    },
}

# ========================================
# FERRAMENTAS ESPECIALIZADAS
# ========================================
# Cada agente recebe APENAS as tools que precisa (principio do menor privilegio)

# --- Tools do Analista de Credito ---

@tool
def consultar_dados_cliente(cpf: str) -> str:
    """Consulta dados cadastrais e financeiros de um cliente pelo CPF."""
    cliente = CLIENTES_DB.get(cpf)
    if not cliente:
        return f"ERRO: Cliente com CPF {cpf} nao encontrado."
    # Retorna apenas dados relevantes para credito
    return json.dumps({
        "nome": cliente["nome"],
        "renda_mensal": cliente["renda_mensal"],
        "valor_solicitado": cliente["valor_solicitado"],
        "prazo_meses": cliente["prazo_meses"],
        "idade": cliente["idade"],
        "score_credito": cliente["score_credito"],
        "dividas_atuais": cliente["dividas_atuais"],
        "emprego_meses": cliente["emprego_meses"],
    }, indent=2, ensure_ascii=False)


@tool
def calcular_risco_credito(cpf: str) -> str:
    """Calcula o risco de credito do cliente e a parcela maxima permitida."""
    cliente = CLIENTES_DB.get(cpf)
    if not cliente:
        return "ERRO: Cliente nao encontrado."

    renda = cliente["renda_mensal"]
    valor = cliente["valor_solicitado"]
    prazo = cliente["prazo_meses"]
    score = cliente["score_credito"]
    dividas = cliente["dividas_atuais"]

    # Determinar taxa e limite por faixa de renda
    if renda <= 5000:
        taxa_mensal, limite = 0.021, 25000
    elif renda <= 10000:
        taxa_mensal, limite = 0.018, 75000
    elif renda <= 20000:
        taxa_mensal, limite = 0.015, 150000
    else:
        taxa_mensal, limite = 0.012, 300000

    # Calcular parcela (tabela Price)
    parcela = valor * (taxa_mensal * (1 + taxa_mensal)**prazo) / \
              ((1 + taxa_mensal)**prazo - 1)
    parcela_maxima = (renda - dividas) * 0.30

    # Classificacao de risco
    if score >= 750 and parcela <= parcela_maxima * 0.7:
        risco = "BAIXO"
    elif score >= 650 and parcela <= parcela_maxima:
        risco = "MEDIO"
    else:
        risco = "ALTO"

    return json.dumps({
        "score_credito": score,
        "risco": risco,
        "taxa_mensal": f"{taxa_mensal*100:.1f}%",
        "parcela_calculada": round(parcela, 2),
        "parcela_maxima_permitida": round(parcela_maxima, 2),
        "parcela_cabe_orcamento": parcela <= parcela_maxima,
        "valor_dentro_limite": valor <= limite,
        "limite_faixa": limite,
        "total_juros": round(parcela * prazo - valor, 2),
    }, indent=2, ensure_ascii=False)


# --- Tools do Agente de Compliance ---

@tool
def verificar_compliance(cpf: str) -> str:
    """Executa verificacoes de compliance: PEP, sancoes, compatibilidade renda."""
    cliente = CLIENTES_DB.get(cpf)
    if not cliente:
        return "ERRO: Cliente nao encontrado."

    alertas = []
    # Check PEP (Pessoa Exposta Politicamente)
    if cliente["pep"]:
        alertas.append("ALERTA: Cliente e PEP - requer aprovacao do comite")

    # Check sancoes internacionais
    if cliente["sancoes"]:
        alertas.append("BLOQUEIO: Cliente em lista de sancoes internacionais")

    # Check compatibilidade renda x valor
    ratio = cliente["valor_solicitado"] / cliente["renda_mensal"]
    if ratio > 15:
        alertas.append(
            f"ALERTA: Valor solicitado e {ratio:.1f}x a renda mensal "
            f"(limite: 15x) - possivel incompatibilidade"
        )

    # Check idade minima
    if cliente["idade"] < 21:
        alertas.append(
            f"BLOQUEIO: Idade ({cliente['idade']}) abaixo do minimo (21 anos)"
        )

    # Check tempo de emprego
    if cliente["emprego_meses"] < 6:
        alertas.append(
            f"ALERTA: Tempo de emprego ({cliente['emprego_meses']} meses) "
            f"abaixo do minimo (6 meses)"
        )

    status = "APROVADO" if not alertas else "PENDENTE" if "ALERTA" in str(alertas) else "BLOQUEADO"
    if any("BLOQUEIO" in a for a in alertas):
        status = "BLOQUEADO"

    return json.dumps({
        "status_compliance": status,
        "alertas": alertas if alertas else ["Nenhum alerta - cliente limpo"],
        "pep": cliente["pep"],
        "sancoes": cliente["sancoes"],
        "requer_comite": cliente["pep"] or cliente["sancoes"],
    }, indent=2, ensure_ascii=False)


# --- Tools do Verificador de Documentos ---

@tool
def verificar_documentos(cpf: str) -> str:
    """Verifica se todos os documentos necessarios foram apresentados."""
    cliente = CLIENTES_DB.get(cpf)
    if not cliente:
        return "ERRO: Cliente nao encontrado."

    docs_obrigatorios = ["rg", "cpf", "comprovante_residencia", "holerite", "extrato"]
    # Valor alto exige docs extras
    if cliente["valor_solicitado"] > 100000:
        docs_obrigatorios.extend(["declaracao_bens", "certidao_negativa"])

    docs_apresentados = cliente["documentos"]
    docs_faltando = [d for d in docs_obrigatorios if d not in docs_apresentados]

    return json.dumps({
        "documentos_necessarios": docs_obrigatorios,
        "documentos_apresentados": docs_apresentados,
        "documentos_faltando": docs_faltando,
        "documentacao_completa": len(docs_faltando) == 0,
        "valor_requer_docs_extras": cliente["valor_solicitado"] > 100000,
    }, indent=2, ensure_ascii=False)


# ========================================
# DEFINICAO DOS AGENTES
# ========================================

# Agente 1: Orquestrador (o "chef executivo")
orquestrador = Agent(
    role="Gerente de Analise de Credito",
    goal="Coordenar a analise completa de solicitacoes de emprestimo, "
         "garantindo que todos os especialistas contribuam antes da decisao final.",
    backstory="""Voce e um gerente experiente de uma instituicao financeira.
    Seu trabalho e coordenar a equipe de analise, coletar os pareceres de cada
    especialista e tomar a decisao final. Voce NUNCA decide sozinho -- sempre
    consulta seus especialistas primeiro. Voce e meticuloso e exige que TODAS
    as verificacoes sejam feitas antes de emitir um parecer.""",
    verbose=True,
    allow_delegation=True,  # Pode delegar para outros agentes
)

# Agente 2: Analista de Credito
analista_credito = Agent(
    role="Analista de Credito Senior",
    goal="Analisar o risco de credito do cliente com base em score, "
         "renda, dividas e historico.",
    backstory="""Voce e um analista de credito com 15 anos de experiencia.
    Seu foco e exclusivamente na analise FINANCEIRA: score de credito,
    capacidade de pagamento, relacao divida/renda. Voce nao se preocupa
    com compliance ou documentacao -- isso e trabalho de outros colegas.
    Seja preciso com numeros e sempre justifique sua recomendacao.""",
    verbose=True,
    tools=[consultar_dados_cliente, calcular_risco_credito],
)

# Agente 3: Compliance Officer
compliance_officer = Agent(
    role="Oficial de Compliance",
    goal="Verificar se a operacao atende todas as regras regulatorias, "
         "incluindo checagem de PEP, sancoes e compatibilidade.",
    backstory="""Voce e o guardiao das regras. Seu trabalho e garantir que
    NENHUMA operacao irregular passe. Voce verifica PEP (Pessoa Exposta
    Politicamente), listas de sancoes, e compatibilidade renda x valor.
    Se algo estiver errado, voce tem poder de VETO. Compliance nao e
    negociavel -- a lei e a lei.""",
    verbose=True,
    tools=[verificar_compliance],
)

# Agente 4: Verificador de Documentos
verificador_docs = Agent(
    role="Especialista em Verificacao Documental",
    goal="Garantir que toda a documentacao necessaria foi apresentada "
         "e esta em conformidade.",
    backstory="""Voce e especialista em analise documental. Seu trabalho e
    verificar se todos os documentos obrigatorios foram apresentados,
    se estao validos e se valores altos possuem documentacao adicional.
    Voce e detalhista e nao deixa passar nada.""",
    verbose=True,
    tools=[verificar_documentos],
)

# ========================================
# DEFINICAO DAS TAREFAS
# ========================================

def criar_tarefas(cpf: str):
    """Cria as tarefas para analisar um CPF especifico."""

    # Tarefa 1: Analise de credito
    tarefa_credito = Task(
        description=f"""Analise o risco de credito do cliente com CPF {cpf}.
        1. Consulte os dados do cliente
        2. Calcule o risco de credito
        3. Emita um parecer sobre aprovacao financeira""",
        expected_output="Parecer de credito com score, risco, parcela e recomendacao.",
        agent=analista_credito,
    )

    # Tarefa 2: Verificacao de compliance
    tarefa_compliance = Task(
        description=f"""Verifique o compliance do cliente com CPF {cpf}.
        1. Execute todas as verificacoes regulatorias
        2. Identifique alertas ou bloqueios
        3. Emita parecer de compliance""",
        expected_output="Parecer de compliance com status e alertas identificados.",
        agent=compliance_officer,
    )

    # Tarefa 3: Verificacao de documentos
    tarefa_docs = Task(
        description=f"""Verifique a documentacao do cliente com CPF {cpf}.
        1. Verifique todos os documentos necessarios
        2. Identifique documentos faltantes
        3. Emita parecer documental""",
        expected_output="Parecer documental com lista de docs e status de completude.",
        agent=verificador_docs,
    )

    # Tarefa 4: Decisao final (orquestrador consolida)
    tarefa_decisao = Task(
        description=f"""Com base nos pareceres dos especialistas, emita a DECISAO FINAL
        para o emprestimo do CPF {cpf}.

        Voce DEVE considerar:
        - O parecer do Analista de Credito
        - O parecer do Compliance Officer
        - O parecer do Verificador de Documentos

        Regras de decisao:
        - Se compliance BLOQUEOU -> REJEITAR (nao importa o resto)
        - Se compliance tem ALERTAS -> APROVAR COM CONDICOES
        - Se documentacao incompleta -> PENDENTE (solicitar docs)
        - Se risco ALTO -> REJEITAR
        - Se tudo OK -> APROVAR

        Emita um parecer formal completo com a decisao e justificativa.""",
        expected_output="""Parecer final completo no formato:
        DECISAO: [APROVADO/REJEITADO/PENDENTE/APROVADO COM CONDICOES]
        JUSTIFICATIVA: [motivos]
        CONDICOES: [se aplicavel]""",
        agent=orquestrador,
        context=[tarefa_credito, tarefa_compliance, tarefa_docs],
    )

    return [tarefa_credito, tarefa_compliance, tarefa_docs, tarefa_decisao]


# ========================================
# MONTAGEM DA CREW (A Equipe)
# ========================================

def analisar_emprestimo(cpf: str):
    """Executa a analise completa de um emprestimo com a equipe multi-agent."""
    print(f"\n{'='*70}")
    print(f"  SISTEMA MULTI-AGENT DE ANALISE DE EMPRESTIMOS")
    print(f"  Data: {datetime.now().strftime('%d/%m/%Y %H:%M')}")
    print(f"  CPF em analise: {cpf}")
    print(f"{'='*70}\n")

    tarefas = criar_tarefas(cpf)

    # Cria a Crew com processo hierarquico (Supervisor Pattern)
    crew = Crew(
        agents=[orquestrador, analista_credito, compliance_officer, verificador_docs],
        tasks=tarefas,
        process=Process.sequential,  # Executa na ordem definida
        verbose=True,
    )

    # Kickoff! A crew executa todas as tarefas
    resultado = crew.kickoff()

    print(f"\n{'='*70}")
    print(f"  RESULTADO FINAL")
    print(f"{'='*70}")
    print(resultado)
    return resultado


# ========================================
# EXECUCAO
# ========================================

if __name__ == "__main__":
    print("=" * 70)
    print("  MULTI-AGENT LOAN PROCESSING SYSTEM v2.0")
    print("  Powered by CrewAI + Supervisor Pattern")
    print("  Observe como os agentes COLABORAM!")
    print("=" * 70)

    # Caso 1: Maria - Boa candidata (deve APROVAR)
    print("\n" + "#" * 70)
    print("# CASO 1: Maria Silva - Candidata solida")
    print("#" * 70)
    analisar_emprestimo("123.456.789-00")

    # Caso 2: Joao - Candidato com problemas (deve REJEITAR)
    print("\n" + "#" * 70)
    print("# CASO 2: Joao Santos - Multiplos problemas")
    print("#" * 70)
    analisar_emprestimo("987.654.321-00")

    # Caso 3: Ana - PEP (deve APROVAR COM CONDICOES)
    print("\n" + "#" * 70)
    print("# CASO 3: Ana Oliveira - PEP (Pessoa Exposta Politicamente)")
    print("#" * 70)
    analisar_emprestimo("456.789.123-00")
```

---

## Lab 3B: Swarm vs Supervisor - Comparacao Lado a Lado

**Objetivo:** Implementar a MESMA tarefa (criacao de conteudo) usando
dois padroes diferentes -- Supervisor e Swarm -- para entender quando
usar cada um.

### Arquivo: `labs/lab_03b_swarm_vs_supervisor.py`

```python
"""
LAB 3B: Swarm vs Supervisor - Comparacao Lado a Lado
=====================================================
A mesma tarefa (criar conteudo de marketing) resolvida com dois
padroes diferentes. Observe as diferencas!

Analogia Feynman:
  Supervisor = Diretor de cinema (controla cada cena)
  Swarm = Grupo de jazz (cada musico improvisa, mas a musica funciona)

Requisitos:
  pip install crewai crewai-tools
"""

from crewai import Agent, Task, Crew, Process

# ========================================
# AGENTES (usados por ambos os padroes)
# ========================================

pesquisador = Agent(
    role="Pesquisador de Mercado",
    goal="Pesquisar tendencias e dados relevantes sobre o tema.",
    backstory="Voce e um pesquisador de mercado que encontra dados e insights.",
    verbose=True,
)

redator = Agent(
    role="Redator Criativo",
    goal="Escrever conteudo envolvente baseado na pesquisa.",
    backstory="Voce e um copywriter criativo que transforma dados em narrativas.",
    verbose=True,
)

revisor = Agent(
    role="Revisor e Editor",
    goal="Revisar o conteudo e garantir qualidade e consistencia.",
    backstory="Voce e um editor exigente que garante a qualidade final.",
    verbose=True,
)

# ========================================
# PADRAO 1: SUPERVISOR (Sequencial controlado)
# ========================================

def executar_supervisor(tema: str):
    """Executa com padrao Supervisor: ordem fixa, controle total."""
    print("\n" + "=" * 60)
    print("  PADRAO SUPERVISOR (Sequencial)")
    print("=" * 60)

    t1 = Task(
        description=f"Pesquise tendencias sobre: {tema}. Liste 3 insights.",
        expected_output="Lista com 3 insights de mercado com dados.",
        agent=pesquisador,
    )
    t2 = Task(
        description=f"Escreva um post de blog sobre: {tema}, usando a pesquisa.",
        expected_output="Post de blog com titulo, introducao, 3 secoes e conclusao.",
        agent=redator,
        context=[t1],  # Depende da pesquisa
    )
    t3 = Task(
        description="Revise o post. Corrija erros e melhore a clareza.",
        expected_output="Post revisado e aprovado para publicacao.",
        agent=revisor,
        context=[t2],  # Depende da redacao
    )

    crew = Crew(
        agents=[pesquisador, redator, revisor],
        tasks=[t1, t2, t3],
        process=Process.sequential,  # <-- SUPERVISOR: ordem fixa
        verbose=True,
    )
    return crew.kickoff()


# ========================================
# PADRAO 2: SWARM (Hierarquico / autonomo)
# ========================================

def executar_swarm(tema: str):
    """Executa com padrao Swarm: agentes decidem entre si."""
    print("\n" + "=" * 60)
    print("  PADRAO SWARM (Hierarquico)")
    print("=" * 60)

    gerente = Agent(
        role="Gerente de Conteudo",
        goal="Coordenar a criacao de conteudo delegando tarefas.",
        backstory="Voce coordena equipes criativas e delega inteligentemente.",
        verbose=True,
        allow_delegation=True,
    )

    tarefa_unica = Task(
        description=f"""Crie um post de blog completo sobre: {tema}.
        Voce pode delegar subtarefas para sua equipe:
        - Pesquisador para dados e tendencias
        - Redator para escrita criativa
        - Revisor para controle de qualidade""",
        expected_output="Post de blog completo, pesquisado, escrito e revisado.",
        agent=gerente,
    )

    crew = Crew(
        agents=[gerente, pesquisador, redator, revisor],
        tasks=[tarefa_unica],
        process=Process.hierarchical,  # <-- SWARM: manager decide o fluxo
        verbose=True,
        manager_agent=gerente,
    )
    return crew.kickoff()


# ========================================
# COMPARACAO
# ========================================

if __name__ == "__main__":
    tema = "Inteligencia Artificial no mercado financeiro em 2025"

    print("=" * 60)
    print("  SWARM vs SUPERVISOR: COMPARACAO")
    print("  Mesmo tema, dois padroes diferentes")
    print("=" * 60)

    # Executa ambos
    resultado_supervisor = executar_supervisor(tema)
    resultado_swarm = executar_swarm(tema)

    # Compara
    print("\n" + "=" * 60)
    print("  COMPARACAO FINAL")
    print("=" * 60)
    print(f"""
    SUPERVISOR:
    - Fluxo: Pesquisa -> Redacao -> Revisao (fixo)
    - Controle: Total (voce define cada passo)
    - Previsibilidade: Alta
    - Quando usar: Processos regulados, auditoria, compliance

    SWARM:
    - Fluxo: Gerente decide dinamicamente
    - Controle: Parcial (agentes se auto-organizam)
    - Previsibilidade: Media
    - Quando usar: Tarefas criativas, exploratorias, flexiveis
    """)
```

---

## Desafio 3: Marketplace de Agentes (Contract-Net)

> "Implemente um sistema onde agentes 'competem' por tarefas.
> O coordenador anuncia a tarefa, agentes avaliam se sao capazes,
> e o melhor qualificado executa."

### Arquivo: `exercicios/desafio_03_marketplace.py`

```python
"""
DESAFIO 3: Marketplace de Agentes (Contract-Net Pattern)
=========================================================
Implemente um marketplace onde agentes "dao lances" para tarefas.

Analogia Feynman: Imagine um marketplace de freelancers.
Um cliente posta um job, freelancers avaliam e dao lances,
o cliente escolhe o melhor. Igual, mas com agentes de IA.

Fluxo:
  1. Coordenador anuncia tarefa com requisitos
  2. Agentes avaliam se sao capazes (match de skills)
  3. Agentes qualificados enviam "lances" (confianca + custo estimado)
  4. Coordenador seleciona o melhor lance
  5. Agente vencedor executa a tarefa
"""

from dataclasses import dataclass

# ========================================
# MODELOS
# ========================================

@dataclass
class Tarefa:
    """Representa uma tarefa a ser executada."""
    id: str
    descricao: str
    skills_necessarias: list[str]
    prioridade: str  # "baixa", "media", "alta", "critica"
    complexidade: int  # 1-10

@dataclass
class Lance:
    """Representa o lance de um agente para uma tarefa."""
    agente_id: str
    confianca: float  # 0.0 a 1.0 (quao confiante o agente esta)
    custo_estimado: float  # em "tokens" (custo computacional)
    tempo_estimado: float  # em segundos

@dataclass
class AgentInfo:
    """Representa um agente no marketplace."""
    id: str
    nome: str
    skills: list[str]
    carga_atual: int  # numero de tarefas em execucao
    max_carga: int  # capacidade maxima
    taxa_sucesso: float  # historico de sucesso (0.0 a 1.0)

# ========================================
# MARKETPLACE (Coordenador)
# ========================================

class Marketplace:
    """Coordenador do Contract-Net: anuncia tarefas e seleciona agentes."""

    def __init__(self):
        self.agentes: dict[str, AgentInfo] = {}
        self.historico: list[dict] = []

    def registrar_agente(self, agente: AgentInfo):
        """Registra um agente no marketplace."""
        self.agentes[agente.id] = agente
        print(f"[Marketplace] Agente registrado: {agente.nome} ({agente.skills})")

    def anunciar_tarefa(self, tarefa: Tarefa) -> dict:
        """
        Anuncia uma tarefa e coleta lances dos agentes.

        TODO 1: Implemente a logica de broadcast
        - Para cada agente registrado:
          - Verificar se o agente tem as skills necessarias
          - Verificar se o agente tem capacidade (carga_atual < max_carga)
          - Se qualificado, solicitar um lance (use o metodo _solicitar_lance)
        - Retornar a lista de lances recebidos
        """
        print(f"\n[Marketplace] Anunciando tarefa: {tarefa.descricao}")
        print(f"[Marketplace] Skills necessarias: {tarefa.skills_necessarias}")

        lances = []

        # TODO 1: Implemente aqui
        # Dica: itere sobre self.agentes.values()
        # Para cada agente, verifique:
        #   1. set(tarefa.skills_necessarias).issubset(set(agente.skills))
        #   2. agente.carga_atual < agente.max_carga
        # Se ambas condicoes, chame self._solicitar_lance(agente, tarefa)

        if not lances:
            print("[Marketplace] Nenhum agente qualificado encontrado!")
            return {"tarefa": tarefa.id, "status": "sem_lances", "vencedor": None}

        # TODO 2: Selecione o melhor lance
        vencedor = self._selecionar_vencedor(lances, tarefa)
        return {"tarefa": tarefa.id, "status": "atribuida", "vencedor": vencedor}

    def _solicitar_lance(self, agente: AgentInfo, tarefa: Tarefa) -> Lance:
        """
        Solicita um lance de um agente para uma tarefa.

        TODO 3: Implemente a logica de lance
        - Calcule a confianca: baseada na taxa_sucesso do agente
          e na complexidade da tarefa
          Formula sugerida: confianca = agente.taxa_sucesso * (1 - tarefa.complexidade/20)
        - Calcule o custo: baseado na complexidade e carga atual
          Formula sugerida: custo = tarefa.complexidade * 100 * (1 + agente.carga_atual * 0.2)
        - Calcule o tempo: baseado na complexidade
          Formula sugerida: tempo = tarefa.complexidade * 2.0
        """
        # TODO 3: Implemente aqui e retorne um Lance
        # Placeholder:
        lance = Lance(
            agente_id=agente.id,
            confianca=0.0,  # TODO: calcule
            custo_estimado=0.0,  # TODO: calcule
            tempo_estimado=0.0,  # TODO: calcule
        )
        print(f"  [Lance] {agente.nome}: confianca={lance.confianca:.2f}, "
              f"custo={lance.custo_estimado:.0f}, tempo={lance.tempo_estimado:.1f}s")
        return lance

    def _selecionar_vencedor(self, lances: list[Lance], tarefa: Tarefa) -> Lance:
        """
        Seleciona o melhor lance usando uma funcao de score.

        TODO 4: Implemente a logica de selecao
        - Calcule um score para cada lance:
          score = (confianca * 0.5) + ((1 - custo_normalizado) * 0.3) + ((1 - tempo_normalizado) * 0.2)
        - Para tarefas criticas, peso da confianca sobe para 0.8
        - Retorne o lance com maior score
        """
        # TODO 4: Implemente aqui
        # Placeholder: retorna o primeiro lance
        print(f"[Marketplace] Vencedor: {lances[0].agente_id}")
        return lances[0]


# ========================================
# TESTE
# ========================================

if __name__ == "__main__":
    print("=" * 60)
    print("  MARKETPLACE DE AGENTES (Contract-Net)")
    print("=" * 60)

    marketplace = Marketplace()

    # Registrar agentes
    marketplace.registrar_agente(AgentInfo(
        id="credito_pf", nome="Analista Credito PF",
        skills=["credito", "pessoa_fisica", "score"],
        carga_atual=1, max_carga=5, taxa_sucesso=0.92
    ))
    marketplace.registrar_agente(AgentInfo(
        id="credito_pj", nome="Analista Credito PJ",
        skills=["credito", "pessoa_juridica", "balanco"],
        carga_atual=0, max_carga=3, taxa_sucesso=0.88
    ))
    marketplace.registrar_agente(AgentInfo(
        id="compliance", nome="Oficial de Compliance",
        skills=["compliance", "pep", "sancoes", "aml"],
        carga_atual=2, max_carga=4, taxa_sucesso=0.95
    ))
    marketplace.registrar_agente(AgentInfo(
        id="docs", nome="Verificador de Documentos",
        skills=["documentos", "ocr", "fraude"],
        carga_atual=0, max_carga=6, taxa_sucesso=0.90
    ))

    # Anunciar tarefas
    tarefas = [
        Tarefa("t1", "Analisar credito PF - score e risco",
               ["credito", "pessoa_fisica"], "alta", 5),
        Tarefa("t2", "Verificar compliance - check PEP",
               ["compliance", "pep"], "critica", 7),
        Tarefa("t3", "Validar documentos do cliente",
               ["documentos", "ocr"], "media", 3),
        Tarefa("t4", "Analisar credito PJ - balanco patrimonial",
               ["credito", "pessoa_juridica", "balanco"], "alta", 8),
    ]

    print("\n--- Iniciando leilao de tarefas ---")
    for tarefa in tarefas:
        resultado = marketplace.anunciar_tarefa(tarefa)
        print(f"  Resultado: {resultado}\n")

    # TODO 5 (BONUS): Implemente um metodo marketplace.relatorio()
    # que mostra estatisticas: tarefas por agente, carga media, etc.
```

---

## Reflexao da Fase 3

> "Se voce tivesse que escolher entre um agente genio que faz tudo sozinho
> e uma equipe de agentes medianos que colaboram bem... qual voce escolheria?"

Resposta Feynman: *"Na natureza, nenhuma especie sobrevive sozinha.
As formigas individualmente sao burras. Mas uma colonia de formigas
resolve problemas que nenhuma formiga individual conseguiria.
A inteligencia nao esta no individuo -- esta na CONEXAO entre eles.
Um agente genio tem um teto. Uma equipe bem coordenada escala infinitamente."*

A excepcao: se a coordenacao custar mais do que o beneficio, use um agente so.
Nao crie complexidade onde nao precisa. **A melhor arquitetura e a mais simples
que resolve o problema.**

---

## Conexao com o Livro

| Topico desta fase | Capitulo do livro |
|---|---|
| Agent Router Pattern | Cap. 5 - Agent Router: intent-based routing |
| Supervisor Architecture | Cap. 5 - Task delegation: Supervisor architecture |
| Swarm Architecture | Cap. 5 - Task delegation: Swarm architecture |
| Blackboard Knowledge Hub | Cap. 5 - Agent composition: Blackboard pattern |
| Contract-Net Protocol | Cap. 5 - Agent composition: Contract-Net protocol |
| Multi-Agent Planning | Cap. 5 - Multi-agent planning and coordination |
| Knowledge Sharing | Cap. 5 - Knowledge sharing between agents |
| Tool Routing | Cap. 5 - Tool routing and access control |
| Consensus & Negotiation | Cap. 5 - Consensus, negotiation, conflict resolution |
| Resource Allocation | Cap. 5 - Resource allocation in multi-agent systems |
| Formation Control | Cap. 5 - Formation control and dynamic scaling |

---

**Proximo:** [Fase 4 - A Lei](../fase-04-a-lei/README.md) - Como garantir que seus agentes sigam regras, limites e guardrails?
