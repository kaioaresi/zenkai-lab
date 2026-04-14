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

- `intermediario/generative-ai-with-langchain-2e-leonid-kuligin.pdf`
- `intermediario/Generative-Al-with-LangChain.pdf`
- `intermediario/hands-on-rag-for-production.pdf`
