# Lesson 1.1 — Da necessidade de negócio à fronteira do sistema

**Trilha:** Obrigatório  
**Carga:** estudo 45m · prática 30m · exercício 30m · avaliação 35m · capstone 20m · **total 2h40**

## 1. Contexto do problema

“Precisamos de uma plataforma de agendamento” não define um sistema. Faltam dor, resultado, atores, regras, volume, responsabilidade e exclusões. Escolher tecnologia nesse ponto produz uma solução detalhada para um problema ainda desconhecido.

Alexandria Health usa telefone, mensagens e planilhas separadas. A confirmação demora e entradas conflitantes geram retrabalho. A primeira decisão arquitetural é delimitar o que o novo sistema deve possuir e o que continuará externo.

## 2. Objetivos observáveis

Ao final, você consegue:

- separar objetivo, requisito, restrição, hipótese, risco e decisão;
- conduzir uma entrevista de descoberta;
- definir escopo e fora de escopo;
- desenhar um C4 System Context compreensível sem explicação oral;
- recomendar uma fronteira comparando pelo menos duas alternativas.

## 3. Pré-requisitos

- Diagnóstico de entrada realizado.
- Capacidade de criar/editar Markdown e fazer commit Git.
- Nenhum conhecimento prévio de System Design.

Se Git ou terminal ainda exigem ajuda constante, conclua o [plano de revisão](../setup/prerequisite-review-plan.md).

## 4. Vocabulário essencial

| Termo | Significado |
|---|---|
| Parte interessada (*stakeholder*) | Pessoa/grupo afetado pela decisão. |
| Ator (*actor*) | Pessoa/sistema que participa de um fluxo. |
| Fronteira do sistema (*system boundary*) | Limite das responsabilidades controladas. |
| Restrição (*constraint*) | Condição que remove opções. |
| Hipótese (*assumption*) | Afirmação não validada usada para avançar. |
| Risco (*risk*) | Evento incerto que pode prejudicar um objetivo. |
| Decisão (*decision*) | Escolha entre alternativas após considerar contexto. |

## 5. Explicação progressiva dos conceitos

Comece pelo resultado: “reduzir o tempo entre pedido e confirmação e eliminar conflitos confirmados no piloto”. Depois identifique atores e intenções: paciente busca/reserva, recepcionista administra agenda, profissional consulta compromissos.

A fronteira responde: **qual comportamento o time aceita possuir?** No primeiro release, Alexandria Appointments apresenta disponibilidade, confirma/rejeita reserva, guarda o estado e controla acesso. Identity Provider e Notification Provider são dependências externas: afetam o sistema, mas possuem outro owner.

Separe:

- **fato:** três clínicas usam planilhas separadas;
- **restrição:** uma equipe pequena e oito semanas;
- **hipótese:** 60% dos pacientes conseguirão self-service;
- **risco:** disponibilidade desatualizada mantém conflitos;
- **pergunta aberta:** quem pode cancelar e até quando?;
- **decisão proposta:** web responsiva antes de app nativo.

Entrevista mínima: dor → resultado → três fluxos → regra inviolável → volume → sistemas/owners → restrições → exclusões. Responda “desconhecido” quando não houver evidência; não preencha lacunas com confiança falsa.

## 6. Modelo mental

Arquitetura é uma viagem: resultado é destino; atores são passageiros; restrições são regras da estrada; hipóteses são previsão do tempo; riscos são bloqueios possíveis; a fronteira marca as vias que você mantém. Tecnologia é veículo, escolhido depois.

## 7. Exemplo resolvido

**Problem statement:** pacientes aguardam horas pela confirmação porque recepcionistas conciliam canais e planilhas; conflitos reduzem confiança.

**Outcome proposto:** confirmar reservas self-service elegíveis em menos de cinco minutos e não produzir sobreposição confirmada no piloto.

**In scope:** disponibilidade, reserva, conflito, consulta/cancelamento autorizado.  
**Out:** pagamento, seguro, telemedicina, app nativo, prontuário.  
**Dependências:** identidade e notificação externas.  
**Decisão:** automatizar o núcleo de agenda, não o portal completo.

## 8. Diagrama explicado

```mermaid
flowchart LR
  P[Pessoa: Paciente] -->|Busca e reserva horários| A[Sistema: Alexandria Appointments]
  R[Pessoa: Recepcionista] -->|Administra agendas| A
  C[Pessoa: Profissional] -->|Consulta agenda| A
  A -->|Autentica usuários| I[Sistema externo: Identity Provider]
  A -->|Solicita confirmação| N[Sistema externo: Notification Provider]
```

**Descrição textual:** três papéis usam um único sistema de interesse. Alexandria Appointments depende de identidade e entrega de mensagens, mas não controla esses sistemas. Setas indicam direção e ação; cores não carregam significado.

## 9. Alternativas

1. **Núcleo de agenda customizado:** resolve disponibilidade/reserva.
2. **Portal completo:** inclui pagamento, seguro, telemedicina e mobile.
3. **Melhoria de processo/SaaS:** padroniza a agenda sem software próprio.

## 10. Trade-offs

| Critério | Núcleo | Portal completo | Processo/SaaS |
|---|---|---|---|
| Valor inicial | Direto na dor | Amplo, mais lento | Aprendizado rápido |
| Custo/complexidade | Médio/baixo | Alto | Baixo |
| Operação/segurança | Superfície menor | Muitos domínios sensíveis | Dependência do fornecedor |
| Evolução | Adiciona com evidência | Grande compromisso inicial | Customização limitada |

**Recomendação:** núcleo de agenda. Depende do objetivo atual e das oito semanas. Se pagamento for legalmente obrigatório antes da confirmação, a fronteira deve mudar.

## 11. Erros comuns

- “Use microservices” antes do problema.
- Tecnologia escrita como requisito.
- Sistema externo colocado dentro porque é importante.
- Hipótese registrada como fato.
- “Funcionalidades avançadas” como exclusão vaga.
- Context diagram com banco, pod, classe ou subnet.

## 12. Prática guiada passo a passo

1. Abra [Lab 1](./labs/lab-01.md).
2. Faça a entrevista usando as oito categorias.
3. Classifique cada resposta.
4. Preencha [brief-template.md](./templates/brief-template.md).
5. Desenhe contexto e escreva descrição textual.
6. Execute o validador estrutural.
7. Corrija até obter `STRUCTURE PASS`; registre que conteúdo e domínio ainda não foram avaliados.

## 13. Exercício independente

Variante: o diretor exige pagamentos no piloto. Atualize outcome, boundary, riscos e diagrama. Defenda se pagamento entra ou se a exigência precisa de negociação. Não copie o exemplo resolvido.

## 14. Comandos necessários

```bash
mkdir -p portfolio/module-01
cp treinamentos/system-design/01-level-i-foundations/module-01/templates/brief-template.md portfolio/module-01/brief.md
node treinamentos/system-design/01-level-i-foundations/module-01/labs/validate-artifacts.mjs portfolio/module-01 lesson-01
git add portfolio/module-01
git commit -m "docs(module-01): define system boundary"
```

No Windows, use WSL ou adapte o caminho; o caminho oficial testado é macOS/Linux.

## 15. Resultado esperado

Brief de no máximo duas páginas e contexto com um sistema, três atores, duas dependências, relações nomeadas, quatro exclusões, hipóteses com validação e perguntas abertas.

## 16. Critérios de sucesso

- Reviewer responde quem, por quê, o quê e o que não sem explicação oral.
- Nenhuma tecnologia é tratada como inevitável.
- Diagrama e texto descrevem a mesma fronteira.
- Validador conclui com `STRUCTURE PASS` e código de saída 0.
- O registro mantém `CONTENT REVIEW REQUIRED` e `ASSESSMENT PENDING` até revisão correspondente.

## 17. Autoavaliação

- [ ] Consigo explicar a dor sem mencionar tecnologia.
- [ ] Distingo actor de stakeholder.
- [ ] Cada hipótese importante tem validação.
- [ ] Comparei três alternativas.
- [ ] Consigo redesenhar o contexto em cinco minutos.

## 18. Solução comentada

Consulte [lab-01-solution.md](./solutions/lab-01-solution.md) somente depois da tentativa. Ela explica por que a fronteira pequena é recomendada e mostra exemplos insuficiente, adequado e excelente.

Avaliação: [Assessment 1.1](./assessments/assessment-01.md), apenas **Explain + Draw**.

O validador não avalia correção, coerência, argumentos ou domínio. A solução é consultada somente após tentativa/commit conforme [assessment-flow.md](./assessments/assessment-flow.md).

## 19. Próxima etapa

Você agora consegue dizer qual sistema será desenhado. A Lesson 1.2 transforma “rápido, seguro e disponível” em critérios verificáveis.

## 20. Referências complementares

- [C4 System Context](https://c4model.com/diagrams/system-context)
- [arc42 Introduction and Goals](https://docs.arc42.org/section-1/)
- Material expandido preservado: [expanded-lesson-01.md](./solutions/expanded-lesson-01.md)
