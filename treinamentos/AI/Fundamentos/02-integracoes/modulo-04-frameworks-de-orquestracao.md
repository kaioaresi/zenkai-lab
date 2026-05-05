# Modulo 04 - Frameworks de Orquestracao

## Contexto

LangChain, LlamaIndex e frameworks similares ajudam a compor fluxos mais rapidamente, mas tambem introduzem abstracoes que precisam ser entendidas.

Este modulo existe para evitar dependencia cega de framework.

## Conceitos

### O papel do framework

Framework de orquestracao ajuda a:

- encadear etapas
- conectar ferramentas
- organizar prompt e contexto
- encapsular retrievers e chains
- acelerar prototipacao

### Risco comum

Quando o framework vira camada opaca:

- o debug fica mais dificil
- o contrato some
- o time depende de magica
- a manutencao piora

### O que o aluno precisa comparar

- integracao direta
- abstracao de framework
- custo de manutencao
- velocidade de entrega

## Mapa mental do fluxo

```mermaid
flowchart LR
    A["Entrada"] --> B["Chain ou workflow"]
    B --> C["Retriever ou ferramenta"]
    C --> D["Prompt final"]
    D --> E["LLM"]
    E --> F["Saida validada"]
```

## Explicacao expandida

### Zenkai Level Zero

Framework de orquestracao nao torna um sistema inteligente por si so. Ele organiza fluxo, estado, ferramentas, memoria, retries e observabilidade. O valor esta em controlar complexidade, nao em esconder o que acontece.

Antes de escolher framework, saiba qual problema voce tem:

- cadeia simples de prompts
- workflow com etapas deterministicas
- agente com ferramentas
- grafo com estados e ramificacoes
- pipeline RAG
- avaliacao e experimentacao

### Modelo operacional

Uma boa orquestracao separa:

```text
estado -> decisao -> acao -> observacao -> validacao -> proximo passo
```

Se essa sequencia nao esta clara, o framework vira uma caixa preta maior que o proprio LLM.

### Trade-offs

- framework acelera prototipo, mas pode dificultar debugging
- abstracao reduz codigo repetido, mas pode esconder custo
- agentes flexiveis resolvem tarefas abertas, mas aumentam risco
- workflows explicitos sao menos glamorosos, mas mais auditaveis

### The Lab

Escolha uma tarefa com 4 etapas, como "responder pergunta com RAG e abrir ticket se faltar informacao". Desenhe:

- grafo ou sequencia de etapas
- estado compartilhado
- ferramentas chamadas
- pontos de validacao
- falhas recuperaveis
- logs por etapa

## Pratica

Implemente o mesmo caso em duas formas:

1. integracao direta
2. usando framework de orquestracao

Depois compare:

- legibilidade
- controle
- custo de manutencao
- facilidade de debug

## Falhas comuns

- adotar framework antes de entender o fluxo
- deixar a abstracao esconder a arquitetura
- usar chain complexa para problema simples
- ignorar o custo de dependencia

## Checklist de dominio

- consigo explicar quando framework ajuda
- consigo explicar quando framework atrapalha
- consigo comparar trade-offs de manutencao
- consigo ler um workflow sem depender de magia

## Referencia do acervo

- `avancado/ai-engineering.pdf`
- `intermediario/generative-ai-with-langchain.pdf`
- `intermediario/hands-on-rag-for-production.pdf`
