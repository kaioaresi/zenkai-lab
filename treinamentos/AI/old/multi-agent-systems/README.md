# Multi-Agent Systems: De Zero a Arquiteto de Sistemas Autônomos

> *"O que eu não consigo criar, eu não entendo."* - Richard Feynman

**Baseado nos livros:**
- *Agentic Architectural Patterns for Building Multi-Agent Systems* - Dr. Ali Arsanjani & Juan Pablo Bustos (Packt, 2026)
- *Building Applications with AI Agents* - O'Reilly (Early Release, 2025)

---

## A Filosofia deste Curso

Imagine que você está aprendendo a cozinhar. Eu poderia te dar um livro de receitas de 500 páginas.
Ou... eu poderia colocar você na cozinha, dar uma faca e um ovo, e dizer: **"quebra esse ovo"**.

Este curso segue o segundo caminho. **Feynman dizia que a melhor forma de aprender algo é
tentar explicar para uma criança de 12 anos.** Se você não consegue simplificar, você não entendeu.

Cada fase deste curso começa com uma **pergunta provocativa**, passa por uma **analogia do mundo
real**, e termina com você **construindo algo que funciona**. Os conceitos aparecem quando você
precisa deles - não antes.

---

## Mapa da Jornada

```
    FASE 0                FASE 1              FASE 2
 "O Despertar"         "O Cerebro"        "A Anatomia"
  O que e um          Escolhendo o         Construindo
   agente?              motor              um corpo
     |                    |                    |
     v                    v                    v
  [20 linhas]      [RAG + Tools]      [Agent completo]
     |                    |                    |
     +--------------------+--------------------+
                          |
                    VOCE ESTA AQUI:
                  Sabe criar 1 agente
                          |
     +--------------------+--------------------+
     |                    |                    |
     v                    v                    v
    FASE 3              FASE 4              FASE 5
 "A Sociedade"        "A Lei"          "A Resiliencia"
  Multi-agent       Compliance e       Quando tudo
  coordination      explicabilidade    da errado
     |                    |                    |
     +--------------------+--------------------+
                          |
                    VOCE ESTA AQUI:
                Sabe operar uma equipe
                          |
     +--------------------+--------------------+
     |                    |                    |
     v                    v                    v
    FASE 6              FASE 7              FASE 8
  "O Humano"        "A Evolucao"     "O Mundo Real"
  Human-in-loop    Agentes que       Producao com
  patterns         aprendem          frameworks
```

---

## Estrutura de Cada Fase

| Componente | Tempo | Descricao |
|---|---|---|
| Pergunta Gatilho | 2 min | Uma pergunta que voce NAO consegue responder ainda |
| Analogia Feynman | 5 min | O conceito explicado como se fosse para uma crianca |
| Conceito Core (30%) | 15 min | A teoria minima necessaria |
| Lab Guiado (40%) | 30 min | Construa algo funcional passo a passo |
| Desafio (20%) | 20 min | Modifique o lab para resolver um problema novo |
| Reflexao (10%) | 5 min | O que voce entendeu? Explique em 1 frase |

---

## Pre-requisitos

- Python 3.10+
- Conhecimento basico de APIs REST
- Uma API key de LLM (OpenAI, Google, ou Anthropic)
- Curiosidade > Medo de errar

---

## Stack Tecnologico

| Ferramenta | Para que |
|---|---|
| Python | Linguagem principal |
| LangChain/LangGraph | Orquestracao de agentes |
| CrewAI | Framework multi-agent |
| Google ADK | Agent Development Kit |
| ChromaDB/FAISS | Vector stores para RAG |
| FastAPI | APIs para agentes |
| Docker | Containerizacao em producao |

---

## Fases do Curso

### Ato 1: O Individuo (Fases 0-2)
*De "o que e um agente?" ate "eu construi um agente completo"*

- [Fase 0 - O Despertar](./fase-00-o-despertar/README.md) - O que diabos e um agente de IA?
- [Fase 1 - O Cerebro](./fase-01-o-cerebro/README.md) - Escolhendo e turbinando o motor
- [Fase 2 - A Anatomia](./fase-02-a-anatomia/README.md) - Dando corpo, sentidos e memoria ao agente

### Ato 2: A Sociedade (Fases 3-5)
*De "um agente sozinho" ate "uma equipe resiliente"*

- [Fase 3 - A Sociedade](./fase-03-a-sociedade/README.md) - Quando agentes precisam trabalhar juntos
- [Fase 4 - A Lei](./fase-04-a-lei/README.md) - Confianca, auditoria e compliance
- [Fase 5 - A Resiliencia](./fase-05-a-resiliencia/README.md) - Quando o mundo conspira contra seu sistema

### Ato 3: A Maestria (Fases 6-8)
*De "sistema funcional" ate "producao enterprise-grade"*

- [Fase 6 - O Humano](./fase-06-o-humano/README.md) - A danca entre humanos e agentes
- [Fase 7 - A Evolucao](./fase-07-a-evolucao/README.md) - Agentes que ficam mais inteligentes sozinhos
- [Fase 8 - O Mundo Real](./fase-08-o-mundo-real/README.md) - Do notebook ao deploy em producao

---

## Projeto Final: "A Orquestra"

Ao final do curso, voce tera construido um **Sistema Multi-Agent de Processamento de Emprestimos**
que inclui:

- Um orquestrador que delega tarefas
- Agentes especialistas (credito, compliance, documentos)
- RAG para consulta de politicas
- Human-in-the-loop para decisoes criticas
- Tolerancia a falhas e auto-recuperacao
- Observabilidade e metricas
- Deploy containerizado

**Isso nao e um exercicio academico.** E o mesmo tipo de sistema que bancos e fintechs
estao construindo AGORA.

---

> *"A natureza usa apenas os fios mais longos para tecer seus padroes, de modo que cada
> pequeno pedaco do tecido revela a organizacao de toda a tapecaria."* - Richard Feynman
