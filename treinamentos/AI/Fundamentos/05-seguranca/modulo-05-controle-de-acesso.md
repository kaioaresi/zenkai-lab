# Modulo 05 - Controle de Acesso

## Contexto

Nem todo usuario pode fazer as mesmas coisas, nem toda ferramenta deve estar disponivel para todo fluxo, e nem toda saida deve ser tratada como autorizada.

Este modulo existe para ensinar como projetar permissao, autenticacao e autorizacao para sistemas com AI.

## Conceitos

### O que controlar

- quem pode usar o sistema
- que dados cada papel pode ver
- que ferramentas cada agente pode acionar
- que operacoes exigem confirmacao humana
- que ambientes podem ser acessados

### Principios

- autenticacao forte
- autorizacao por escopo
- minimo privilegio
- segregacao por papel
- reducao de alcance de tools
- confirmacao em operacoes de alto impacto

### Problemas comuns

- agente com acesso amplo demais
- usuario sem segregacao entre contexto e permissao
- ferramenta exposta sem verificacao adicional
- permissao de leitura virando permissao indireta de escrita

### Camadas de decisao

- camada do usuario
- camada da aplicacao
- camada das ferramentas
- camada do ambiente
- camada de revisao humana

## Mapa mental do fluxo

```text
usuario autenticado
  -> autorizacao por papel
  -> escopo de contexto
  -> permissao de ferramenta
  -> decisao do sistema
  -> confirmacao ou resposta
```

## Pratica

### Pratica principal

Modele uma aplicacao com tres perfis:

1. leitura
2. operacao
3. administracao

Defina:

- o que cada perfil pode ver
- o que cada perfil pode acionar
- o que exige confirmacao extra

### Pratica com AI

Use a AI para:

- revisar uma matriz simples de permissao
- identificar excesso de privilégio
- propor limites mais seguros para tools sensiveis

### Entrega do modulo

Escreva uma matriz curta de acesso por papel para um sistema com LLM e ferramentas.

## Falhas comuns

- dar acesso de tool sem verificar o contexto
- misturar identidade de usuario com identidade do agente
- permitir acao destrutiva sem confirmacao
- ignorar segregacao de ambiente e de dados

## Checklist de dominio

- consigo separar autenticacao de autorizacao
- consigo desenhar minimo privilegio para tools
- consigo identificar operacoes que exigem confirmacao humana
- consigo revisar uma permissao e ver se ela e excessiva

## Referencia do acervo

- `avancado/ai-engineering.pdf`
- `avancado/llm-security-developers-playbook.pdf`
- `avancado/ai-engineering-system-design-patterns-for-applied-ai.pdf`
