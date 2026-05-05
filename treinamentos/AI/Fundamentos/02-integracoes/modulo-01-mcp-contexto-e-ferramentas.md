# Modulo 01 - MCP: Contexto e Ferramentas

## Contexto

Antes de orquestrar varios componentes, o aluno precisa entender como um sistema expande o contexto do LLM de forma padronizada. MCP e uma opcao para isso: organizar acesso a contexto, ferramentas e capacidades externas com contrato claro, sem virar a unica forma valida de integracao.

## Conceitos

### O que e MCP

MCP e um protocolo para conectar modelos a recursos externos de forma mais estruturada do que integracoes ad hoc.

Na pratica, ele ajuda a expor:

- ferramentas
- contexto adicional
- recursos de dominio
- capacidades reutilizaveis

### O problema que MCP resolve

Sem padrao, cada integracao vira excecao:

- contratos inconsistentes
- tool calls espalhadas
- dificuldade de reuso
- dependencia forte de framework

### O que MCP nao resolve sozinho

- nao substitui arquitetura do produto
- nao elimina seguranca
- nao elimina necessidade de validacao de entrada e saida
- nao garante qualidade do dado exposto

### Quando MCP faz sentido

- ha varios clientes ou agentes consumindo o mesmo conjunto de capacidades
- existe necessidade de contrato padronizado
- o catalogo de ferramentas e contexto deve ser reutilizavel
- a equipe quer reduzir acoplamento entre aplicacao e integracao

### Quando outra integracao e melhor

- o caso e simples e pontual
- uma chamada HTTP direta resolve com menos superficie
- function calling nativo ja entrega o contrato necessario
- a integracao depende mais de job, fila ou webhook do que de contexto padronizado
- o custo de abstrair em MCP e maior que o ganho

## Mapa mental do fluxo

```mermaid
flowchart TD
    A[aplicacao] --> B[servidor MCP]
    B --> C[recurso ou ferramenta]
    C --> D[contexto estruturado]
    D --> E[LLM]
    E --> F[resposta ou tool call]
```

## Explicacao expandida

### Zenkai Level Zero

MCP nao e "mais um plugin". Ele e uma forma de padronizar como modelos e agentes acessam contexto externo e ferramentas. A ideia central e separar tres responsabilidades:

- o modelo decide ou solicita uma acao
- o cliente/orquestrador controla permissao, estado e execucao
- o servidor MCP expoe recursos, ferramentas e dados de forma estruturada

Essa separacao reduz acoplamento. Em vez de cada app inventar uma integracao proprietaria com o agente, o protocolo cria uma fronteira comum.

### Modelo operacional

Pense no MCP como uma camada de I/O para sistemas de AI:

```text
LLM/agent -> cliente MCP -> servidor MCP -> sistema externo
```

O servidor pode expor:

- `resources`: dados consultaveis
- `tools`: acoes executaveis
- `prompts`: templates ou fluxos guiados

O ponto critico e permissao. Dar ferramenta a um modelo nao significa entregar controle irrestrito. O sistema precisa validar parametros, registrar chamadas, limitar escopo e proteger dados.

### Diagnostico aplicado

| Sintoma | Hipotese | Verificacao |
|---|---|---|
| agente chama ferramenta errada | descricao ruim ou tool overlap | revisar schemas e nomes |
| vazamento de dado sensivel | recurso exposto alem do necessario | aplicar escopo e mascaramento |
| resultado nao reproduzivel | falta de logs de tool calls | registrar parametros, usuario e resposta |
| integracao fragil | contrato pouco tipado | fortalecer schema e erros |

### The Lab

Desenhe um servidor MCP para um sistema de tickets. Defina:

- tres recursos que podem ser lidos
- duas ferramentas que podem alterar estado
- permissoes por papel de usuario
- erros esperados
- logs obrigatorios
- caso em que a ferramenta deve recusar execucao

## Pratica

Implemente um fluxo minimo com:

1. um recurso simples exposto por MCP
2. uma chamada do cliente ao recurso
3. uma resposta que use esse contexto de forma verificavel
4. uma comparacao curta com uma alternativa direta, como HTTP ou function calling, justificando por que MCP foi escolhido

Depois provoque duas falhas:

- recurso indisponivel
- contexto desatualizado

## Falhas comuns

- tratar MCP como sinônimo de agente
- expor ferramenta demais sem criterio
- confiar no protocolo e esquecer validacao
- misturar transporte com regra de negocio

## Checklist de dominio

- consigo explicar por que MCP existe
- consigo diferenciar recurso, ferramenta e contexto
- consigo montar um fluxo minimo sem confundir protocolo com aplicacao
- consigo justificar quando MCP e melhor que uma integracao direta
- consigo apontar limites de uso seguro

## Referencia do acervo

- `avancado/ai-engineering.pdf`
- `intermediario/mcp-guide-book.pdf`
- `intermediario/intelligent-workflows-with-llms-mcp-a2a-and-more.pdf`
