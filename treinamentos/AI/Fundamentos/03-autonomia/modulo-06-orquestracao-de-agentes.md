# Modulo 06 - Orquestracao de Agentes

## Contexto

Quando ha mais de um agente, a pergunta deixa de ser "o que cada agente faz" e vira "como eles se coordenam sem caos".

Este modulo existe para ensinar orquestracao com clareza de papeis, handoff e governanca.

## Conceitos

### O que e orquestracao

Orquestracao e o desenho da coordenacao entre agentes para que a execucao tenha:

- sequencia
- responsabilidade
- visibilidade
- recuperacao de erro
- previsibilidade suficiente

### Elementos centrais

- roteamento
- especializacao
- handoff
- supervisao
- consolidacao
- escalonamento humano

### Padroes mais uteis

- supervisor central
- router inicial
- pipelines com especialistas
- coordenacao por estado compartilhado
- combinacao de agentes com fallback

### Critica pratica

Se a orquestracao nao melhora qualidade, controle ou confiabilidade, ela so adiciona custo.

## Mapa mental do fluxo

```text
entrada
  -> router
  -> especialista
  -> handoff
  -> supervisor
  -> consolidacao
  -> resposta ou escalonamento
```

## Explicacao expandida

### Zenkai Level Zero

Orquestrar agentes e controlar dependencias, nao apenas encadear prompts. O orquestrador decide ordem, paralelismo, estado compartilhado, tratamento de falhas e consolidacao.

Sem orquestracao clara, o sistema fica dificil de debugar porque cada agente pode alterar o rumo da tarefa.

### Modelo operacional

```text
entrada -> roteamento -> execucao de agentes -> validacao parcial -> agregacao -> resposta final
```

Decisoes importantes:

- agentes rodam em paralelo ou sequencia?
- quem tem autoridade final?
- que estado e compartilhado?
- como conflitos sao resolvidos?
- como o custo e limitado?

### Padroes uteis

- supervisor com workers especializados
- pipeline deterministico com avaliador no fim
- roteador que escolhe apenas um especialista
- quorum para tarefas de alto risco
- humano no loop para acoes irreversiveis

### The Lab

Desenhe a orquestracao de um fluxo de incident response com agentes de triagem, busca de logs, hipotese e comunicacao. Defina contratos, limites, rollback e evidencias minimas para encerrar o incidente.

## Pratica

### Pratica principal

Para um caso concreto, responda:

1. quem decide o primeiro passo
2. quem executa a especialidade
3. quem consolida a saida
4. quando um humano deve entrar

### Pratica com AI

Use a AI para:

- comparar orquestracao centralizada e descentralizada
- identificar riscos de loop, conflito e duplicacao
- discutir quando menos agentes e melhor
- revisar a arquitetura proposta, mas concluir com criterios observaveis de roteamento, handoff e consolidacao

### Entrega do modulo

Crie um desenho de orquestracao com rotas, papeis e criterios de escalonamento, incluindo pelo menos um criterio objetivo de verificacao do fluxo.

## Falhas comuns

- criar orquestracao sem ownership
- duplicar trabalho entre agentes
- nao definir limite de autonomia
- deixar o sistema sem ponto claro de consolidacao

## Checklist de dominio

- consigo desenhar a orquestracao de ponta a ponta
- consigo justificar handoffs
- consigo dizer quando humano entra no fluxo
- consigo reconhecer excesso de coordenacao

## Referencia do acervo

- `avancado/ai-engineering.pdf`
- `intermediario/intelligent-workflows-with-llms-mcp-a2a-and-more.pdf`
- `avancado/agentic-architectural-patterns-for-building-multi-agent-systems.pdf`
- `avancado/mastering-multi-agent-systems.pdf`
- `avancado/buildingapplicationswithaiagents-designingandimplementingmultiagentsystems.pdf`
