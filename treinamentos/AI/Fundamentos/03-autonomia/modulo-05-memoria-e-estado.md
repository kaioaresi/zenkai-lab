# Modulo 05 - Memoria e Estado

## Contexto

Agentes utilmente autonomos precisam lembrar do que ja aconteceu. Sem memoria e sem estado, cada interacao recomeca do zero.

Este modulo existe para separar memoria como dado arquitetural de memoria como simples historico de chat.

## Conceitos

### Stateless vs stateful: a primeira decisao de design

Antes de definir como o agente vai armazenar estado, e preciso decidir se ele vai armazenar estado.

**Agente stateless:**
- nao mantem estado entre chamadas
- cada invocacao e independente
- escala horizontalmente sem sincronizacao
- mais simples de testar e de depurar
- adequado para tarefas que comecam e terminam em uma unica interacao

**Agente stateful:**
- mantem contexto entre chamadas
- pode retomar trabalho interrompido
- pode acumular observacoes ao longo do tempo
- exige decisao sobre onde e como persistir o estado
- adequado para tarefas longas, multi-turno ou com memoria de usuario

**Criterio de decisao:**

| Pergunta | Stateless | Stateful |
|---------|-----------|---------|
| A tarefa termina em uma chamada? | sim | nao |
| O agente precisa de historico de interacoes? | nao | sim |
| O sistema escala com multiplas instancias? | sim (mais facil) | sim (mais complexo) |
| O erro parcial pode ser retomado? | nao | sim |

A escolha errada aqui gera complexidade desnecessaria (stateful quando stateless bastava) ou perda de contexto em tarefas longas (stateless quando o agente precisava de memoria).

### Tipos de memoria

- memoria curta
- memoria longa
- estado de execucao
- memoria de trabalho
- contexto persistido

### Estado nao e historico bruto

Estado e a representacao util do que importa para a proxima decisao.

Nem tudo precisa ser lembrado.

### Funcoes da memoria

- preservar continuidade
- evitar repeticao
- apoiar recuperacao de contexto
- permitir retomada
- registrar decisoes relevantes

### Riscos

- memoria demais aumenta ruido
- memoria de menos quebra continuidade
- estado mal modelado gera conclusao errada
- persistencia sem governanca cria risco operacional

## Mapa mental do fluxo

```text
evento
  -> leitura do estado
  -> decisao
  -> atualizacao da memoria
  -> nova acao
  -> persistencia
```

## Explicacao expandida

### Zenkai Level Zero

Memoria em agentes nao e uma coisa unica. Misturar tudo como "contexto" torna o sistema fragil.

Separe:

- estado da tarefa atual
- historico conversacional
- preferencias do usuario
- memoria de longo prazo
- registros auditaveis
- conhecimento externo recuperavel

Cada tipo tem regra diferente de escrita, leitura, expiracao e privacidade.

### Modelo operacional

```text
evento -> decidir o que salvar -> escolher armazenamento -> recuperar quando relevante -> validar antes de usar
```

O ponto dificil nao e salvar informacao. E salvar somente o que deve persistir, recuperar no momento certo e evitar que memoria antiga contamine decisoes novas.

### Diagnostico aplicado

| Problema | Hipotese | Mitigacao |
|---|---|---|
| agente esquece contexto recente | estado nao propagado | estado estruturado por tarefa |
| usa preferencia antiga errada | memoria sem validade | TTL e confirmacao |
| vaza dado entre usuarios | isolamento fraco | tenant/user scoping |
| contexto fica enorme | memoria sem resumo | compressao e selecao |

### The Lab

Projete memoria para um agente assistente de projetos. Defina quais dados entram em memoria curta, longa, auditavel e nunca persistida. Inclua regra de expiracao e exemplo de recuperacao segura.

## Pratica

### Pratica principal

Explique como voce modelaria memoria e estado para um agente que:

1. atende um usuario por varios passos
2. usa ferramentas externas
3. precisa retomar depois de uma interrupcao

### Pratica com AI

Use a AI para:

- discutir o que deve virar estado e o que deve virar log
- comparar memoria curta e memoria persistida
- analisar o risco de guardar contexto demais
- validar o modelo de memoria com um caso concreto, mas fechar a decisao com uma regra de retencao ou descarte

### Entrega do modulo

Desenhe um modelo simples de memoria e estado para um agente e justifique o que sera salvo e o que sera descartado, com pelo menos uma regra objetiva de persistencia.

## Falhas comuns

- achar que historico inteiro resolve tudo
- guardar informacao irrelevante
- nao diferenciar estado operacional de memoria narrativa
- esquecer recuperacao apos falha

## Checklist de dominio

- consigo diferenciar memoria de estado
- consigo decidir o que persistir
- consigo explicar trade-offs de continuidade
- consigo reconhecer o custo de contexto excessivo

## Referencia do acervo

- `avancado/ai-engineering.pdf`
- `fundamentos-basicos/ai-agents.pdf`
- `intermediario/intelligent-workflows-with-llms-mcp-a2a-and-more.pdf`
- `avancado/building-ai-agent-platforms.pdf`
- `avancado/agentic-mesh.pdf`
