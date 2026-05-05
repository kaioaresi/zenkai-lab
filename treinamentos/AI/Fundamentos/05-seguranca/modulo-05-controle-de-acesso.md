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

## Explicacao expandida

### Zenkai Level Zero

Controle de acesso em sistemas com LLM precisa proteger dados e acoes. Nao basta perguntar "o usuario pode ver este documento?". Tambem e preciso perguntar "o agente pode executar esta ferramenta em nome deste usuario?".

O LLM nao deve decidir permissao sozinho. Permissao e regra deterministica do sistema.

### Modelo operacional

```text
usuario -> identidade -> autorizacao -> contexto permitido -> ferramenta permitida -> auditoria
```

O prompt deve receber apenas o contexto que o usuario pode acessar. Ferramentas devem validar permissao novamente no servidor, mesmo que o modelo tenha escolhido a acao.

### Padroes importantes

- least privilege
- isolamento por tenant
- filtros de documento antes do retrieval
- autorizacao por ferramenta
- escopo temporal
- aprovacao para acoes sensiveis
- logs por usuario e acao

### The Lab

Modele permissoes para um agente que consulta documentos e abre chamados. Defina papeis, recursos, ferramentas, acoes proibidas, aprovacao humana e exemplos de tentativa bloqueada.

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
