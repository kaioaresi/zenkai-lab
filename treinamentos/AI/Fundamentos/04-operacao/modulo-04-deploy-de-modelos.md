# Modulo 04 - Deploy de Modelos

## Contexto

Nem toda aplicacao com AI deve rodar do mesmo jeito. Em alguns casos faz sentido consumir uma API externa. Em outros, um modelo self-hosted e necessario por custo, controle ou privacidade.

Este modulo existe para comparar as estrategias de deploy de forma pragmatica.

## Conceitos

### Opcoes de deploy

- API externa
- modelo self-hosted
- modelo em ambiente gerenciado
- arquitetura hibrida

### Criterios de escolha

- custo
- latencia
- privacidade
- controle sobre versao
- dependencia de fornecedor
- facilidade de operacao

### Erros de decisao comuns

- escolher self-hosted apenas por aparencia tecnica
- escolher API sem medir custo em escala
- ignorar restricoes de compliance e dados
- subestimar custo de operacao do self-hosted

### Quantizacao: viabilizando self-hosted

Modelos com bilhoes de parametros em float32 ou float16 nao cabem em hardware comum. Quantizacao reduz a precisao numerica para diminuir uso de VRAM e aumentar velocidade de inferencia.

**Formatos e tecnicas principais:**

**GGUF (usado com llama.cpp):**
- formato de arquivo portavel para inferencia em CPU e GPU mista
- suporta varios niveis de quantizacao (Q4_K_M, Q5_K_M, Q8_0, etc)
- padrao de fato para self-hosted local com Ollama, LM Studio
- repositorio: https://github.com/ggml-org/llama.cpp

**AWQ (Activation-aware Weight Quantization):**
- quantizacao em 4-bit que preserva os pesos mais importantes por ativacao
- melhor qualidade que quantizacao ingenua em 4-bit
- Paper: https://arxiv.org/abs/2306.00978

**GPTQ:**
- quantizacao por camada usando segunda ordem de informacao do gradiente
- muito usado para modelos carregados em GPU com bibliotecas como AutoGPTQ
- Paper: https://arxiv.org/abs/2210.17323

**Regra pratica de escolha:**

| Cenario | Recomendacao |
|---------|-------------|
| Laptop/desktop sem GPU potente | GGUF com llama.cpp ou Ollama |
| GPU consumer (RTX 3090/4090) | GGUF GPU ou GPTQ |
| GPU datacenter (A100, H100) | float16 ou AWQ |
| Maxima qualidade, hardware disponivel | float16 sem quantizacao |

Troca de qualidade: quantizacao reduz VRAM e aumenta velocidade, mas introduz pequena degradacao de qualidade. Q4 tende a ser o ponto de equilibrio para maioria dos casos.

## Mapa mental do fluxo

```text
caso de uso
  -> requisitos de negocio
  -> requisitos operacionais
  -> escolha de deploy
  -> validacao de desempenho
  -> revisao de custo e risco
```

## Explicacao expandida

### Zenkai Level Zero

Deploy de modelo e deploy de comportamento. Trocar modelo pode mudar qualidade, custo, latencia, recusas, formato e seguranca mesmo se a API continuar igual.

Por isso, deploy de LLM deve tratar como artefatos:

- modelo
- prompt
- retriever
- ferramentas
- parametros de decoding
- validadores
- policy

### Modelo operacional

```text
avaliacao offline -> canary -> monitoramento online -> comparacao -> rollback ou promocao
```

Nunca promova um modelo apenas porque ele parece melhor em exemplos manuais. Use golden sets e metricas de producao.

### Padroes de deploy

- shadow traffic para comparar sem afetar usuario
- canary por percentual pequeno
- feature flag por caso de uso
- rollback rapido
- compatibilidade de schema
- avaliacao antes e depois do deploy

### The Lab

Desenhe um plano de deploy para trocar o modelo de um assistente RAG. Inclua criterios de entrada, canary, metricas, plano de rollback e comunicacao de incidente.

## Pratica

### Pratica principal

Compare dois cenarios reais:

1. deploy via API
2. deploy self-hosted

Para cada um, registre:

- custo estimado
- tempo de resposta
- risco operacional
- ganho de controle

### Pratica com AI

Use a AI para:

- revisar sua justificativa de escolha
- levantar riscos esquecidos
- simular perguntas de arquitetura sobre a decisao

### Entrega do modulo

Escreva uma recomendacao de deploy para um caso de uso especifico com justificativa tecnica.

## Falhas comuns

- tratar deploy como decisao puramente tecnica
- esquecer custo de operacao continuo
- ignorar restricoes de dados
- escolher arquitetura antes de definir o problema

## Checklist de dominio

- consigo comparar API externa e self-hosted
- consigo justificar escolha com criterios claros
- consigo explicar o impacto de privacidade e custo
- consigo reconhecer quando a decisao e hibrida

## Referencia do acervo

- `avancado/ai-engineering.pdf`
- `avancado/llm-engineers-handbook.pdf`
- `avancado/generative-ai-on-aws.pdf`
- `avancado/ai-engineering-system-design-patterns-for-applied-ai.pdf`
