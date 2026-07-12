# Lesson 1.3 — Estimativas e diagramas de arquitetura

**Trilha:** Obrigatório  
**Carga:** estudo 60m · prática 40m · exercício 45m · avaliação 50m · capstone 25m · **total 3h40**

## 1. Contexto do problema

Sem estimativa, o time pratica scale theater. Sem vistas distintas, mistura pessoas, aplicações, classes e servidores num desenho ilegível. Estimativa limita o espaço de solução; diagrama responde uma pergunta para uma audiência.

## 2. Objetivos observáveis

- Calcular average/peak QPS, storage, bandwidth e concurrency com unidades.
- Executar sensibilidade 10×/100×.
- Distinguir estimate, benchmark e load test.
- Produzir contexto, containers e sequência coerentes.
- Recomendar arquitetura inicial proporcional.

## 3. Pré-requisitos

Brief, quality catalog e driver tree aprovados. Calculadora/planilha; ferramenta de diagrama ou Mermaid.

## 4. Vocabulário essencial

| Termo | Explicação |
|---|---|
| QPS (*queries/requests per second*) | Requisições por segundo neste módulo. |
| Fator de pico (*peak factor*) | Multiplicador explícito para concentração. |
| Ordem de grandeza (*order of magnitude*) | Escala aproximada, não falsa precisão. |
| Sensibilidade (*sensitivity*) | Efeito de variar uma hipótese. |
| Container C4 (*C4 container*) | Aplicação/data store lógico, não Docker por definição. |
| Sequência (*sequence*) | Interações ordenadas de um cenário. |

## 5. Explicação progressiva dos conceitos

Comece por pergunta decisória: “a contagem de lançamento justifica arquitetura distribuída?”. Preserve unidades:

```text
reads/day = 600 searches/day × 3 requests/search = 1,800 requests/day
total/day = 1,800 + 120 = 1,920 requests/day
average QPS = 1,920 ÷ 86,400 ≈ 0.022 requests/s
peak QPS = 0.022 × 5 ≈ 0.11 requests/s
concurrency ≈ 0.111111 requests/s × 0.5 s ≈ 0.055555 → 0.056 requests in flight
```

Armazenamento: `120 records/day × 2 KiB/record × 365 = 87,600 KiB/year = 85.546875 MiB/year`, arredondado para `85.5 MiB/year`; com margem 3×, `256.64 MiB/year`, arredondado para `257 MiB/year`. KiB/MiB são unidades binárias (1 KiB=1024 bytes); valores decimais KB/MB seriam diferentes. Bandwidth de response: `0.11 responses/s × 10 KiB/response ≈1.1 KiB/s`.

A concorrência `0.056 requests` é o número médio esperado de requisições em voo pela aproximação `arrival rate × mean time`; não significa “5,6% de uma request literal” nem prova capacidade.

Conclusão: volume de operação não justifica microservices/cache/queue. Não prova capacidade; fan-out, bursts e custo por request exigem medição futura. Em 100× com peak 20×, `≈44.44 QPS`: load test passa a ser necessário.

C4 Context responde quem/dependências; Container responde grandes aplicações/data stores; Sequence responde colaboração temporal; Deployment, posterior, responde onde instâncias rodam.

## 6. Modelo mental

Estimate é bússola, não GPS. Diagramas são camadas de mapa: contexto=país, containers=distritos, sequência=rota de uma viagem, deployment=infraestrutura. Empilhar camadas não cria clareza.

## 7. Exemplo resolvido

Baseline sugere comparar uma aplicação server-rendered + store relacional com web client separado + HTTP application + store relacional. Em 10× (`≈1.11 peak QPS`) a decisão pode permanecer. Em campanha (`≈44.44 QPS`), não se escolhe microservices automaticamente; define-se benchmark/load test e identifica-se bottleneck.

## 8. Diagrama explicado

```mermaid
sequenceDiagram
  actor Patient
  participant Web as Web Client
  participant App as Appointment Application
  participant DB as Relational Store
  Patient->>Web: Seleciona slot
  Web->>App: Solicita reserva
  App->>DB: Tenta confirmar
  alt disponível
    DB-->>App: Commit
    App-->>Web: Confirmado
  else ocupado
    DB-->>App: Conflict
    App-->>Web: Escolha outro slot
  end
```

**Descrição:** a sequência torna visível o race/conflito sem ensinar ainda o mecanismo transacional. O contexto e containers ficam em arquivos separados para não misturar zooms.

## 9. Alternativas

1. Cálculo manual em Markdown.
2. Planilha parametrizada.
3. Prototype/benchmark imediato.

Para topologia, compare ao menos server-rendered application e web client separado + HTTP application. São referências, não respostas obrigatórias; SaaS existente também pode ser coerente se a fronteira mudar.

Diagramas podem usar canvas visual ou diagram-as-code.

## 10. Trade-offs

| Opção | Benefício | Custo/limite |
|---|---|---|
| Markdown | Transparente no Git | Recalcular dá trabalho |
| Planilha | Sensibilidade rápida | Fórmulas podem ficar ocultas |
| Benchmark | Evidência do ambiente | Mede facilmente a pergunta errada |

**Recomendação:** planilha + resumo Markdown; fontes editáveis de diagramas e exports. Benchmark somente após sistema/workload existirem.

## 11. Erros comuns

- Usuários tratados como requests.
- Dividir somente por 86.400 e chamar de peak.
- Remover unidades.
- Casas decimais excessivas.
- Benchmark sem ambiente/dataset.
- C4 container confundido com Docker.
- Arrow sem verbo.
- Sequence apenas happy path.

## 12. Prática guiada passo a passo

1. Abra [Lab 3](./labs/lab-03.md).
2. Copie [estimates-template.csv](./templates/estimates-template.csv), [estimation-memo-template.md](./templates/estimation-memo-template.md) e [diagram-template.md](./templates/diagram-template.md).
3. Calcule baseline com unidades no memo.
4. Varie 10× e campanha.
5. Desenhe contexto, containers e sequência.
6. Escreva a pergunta respondida por cada vista.
7. Execute validator e peer review.

## 13. Exercício independente

Marketing altera somente peak concentration para 50× durante 15 minutos. Recalcule usando uma janela explícita, diga qual decisão muda e qual evidência falta.

## 14. Comandos necessários

```bash
mkdir -p portfolio/module-01
cp treinamentos/system-design/01-level-i-foundations/module-01/templates/estimates-template.csv portfolio/module-01/estimates.csv
node treinamentos/system-design/01-level-i-foundations/module-01/labs/validate-artifacts.mjs portfolio/module-01 lesson-03
npm --prefix starter run test:module-01
```

## 15. Resultado esperado

Inputs/fórmulas separados, unidades corretas, três cenários, recomendação, revisit triggers e três diagramas com título, legenda e descrição textual.

## 16. Critérios de sucesso

- Resultados reproduzíveis e arredondados adequadamente.
- Average e peak separados.
- Sequence tem success/conflict.
- Views não misturam abstraction levels.
- Recomendação não adiciona mecanismo sem driver.
- Rastreabilidade liga requirement → alternatives → decision.
- `STRUCTURE PASS` não é tratado como avaliação de domínio; `ASSESSMENT PENDING` permanece até revisão.

## 17. Autoavaliação

- [ ] Consigo recalcular ao vivo.
- [ ] Sei o que a estimativa não prova.
- [ ] Cada diagrama responde pergunta distinta.
- [ ] Sei qual deployment view ainda falta.

## 18. Solução comentada

Consulte [lab-03-solution.md](./solutions/lab-03-solution.md) após tentar. Avaliação: [Assessment 1.3](./assessments/assessment-03.md), **Draw + Defend + Implement**.

O validador checa estrutura/números preenchidos; não avalia aritmética correta nem julgamento. Siga [assessment-flow.md](./assessments/assessment-flow.md).

## 19. Próxima etapa

Você sabe delimitar, medir e comunicar. Faça [Module Review](./assessments/module-review.md); aprovado, Module 2 abrirá a seta abstrata da Internet.

## 20. Referências complementares

- [C4 Diagrams](https://c4model.com/diagrams)
- [C4 Checklist](https://c4model.com/diagrams/checklist)
- [PlantUML Sequence](https://plantuml.com/sequence-diagram)
- [expanded-lesson-03.md](./solutions/expanded-lesson-03.md)
