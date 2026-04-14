# Fase 1 - Fundamentos

> Objetivo: construir o modelo mental minimo e correto para estudar LLMs sem depender de slogans, analogias soltas ou receitas superficiais.

## Perfil da fase

- Formato dominante: `50% teoria / 50% pratica`
- Tipo de pratica: perguntas guiadas, explicacao estruturada, diagramas, discussao com AI e pequenas inspecoes tecnicas
- Pre-requisito: nenhum
- Saida esperada: o aluno consegue explicar como um LLM funciona, onde estao seus limites e por que isso importa para as fases seguintes

## Ordem dos modulos

1. [modulo-01-llms-visao-geral.md](./modulo-01-llms-visao-geral.md)
2. [modulo-02-tokens-e-tokenizacao.md](./modulo-02-tokens-e-tokenizacao.md)
3. [modulo-03-embeddings.md](./modulo-03-embeddings.md)
4. [modulo-04-arquitetura-transformer.md](./modulo-04-arquitetura-transformer.md)
5. [modulo-05-janela-de-contexto.md](./modulo-05-janela-de-contexto.md)
6. [modulo-06-inferencia-e-decoding.md](./modulo-06-inferencia-e-decoding.md)
7. [modulo-07-pos-treinamento-e-alignment.md](./modulo-07-pos-treinamento-e-alignment.md)
8. [modulo-08-overfitting-e-underfitting-em-llms.md](./modulo-08-overfitting-e-underfitting-em-llms.md)

## Regra de uso

Cada modulo deve ser estudado nesta sequencia:

1. ler os conceitos
2. desenhar o fluxo ou mapa do tema
3. responder as perguntas sem consultar material
4. discutir os trade-offs com AI
5. registrar a propria explicacao final

## Projeto integrador da fase

Ao final desta fase, o aluno deve entregar:

- uma explicacao escrita do pipeline `texto -> tokens -> embeddings -> transformer -> logits -> token`
- uma explicacao escrita de como a geracao muda entre `greedy`, `sampling`, `temperature` e `top-p`
- uma comparacao entre modelo base, modelo instruido e modelo alinhado
- um mapa dos limites de contexto de um LLM
- uma comparacao entre problema de modelo, problema de prompt e problema de contexto

## Referencias-base do acervo

- `~/Documentos/livros/livros/ia-llms-e-agentes/fundamentos-basicos/modelos-praticos-de-linguas-grandes.pdf`
- `~/Documentos/livros/livros/ia-llms-e-agentes/intermediario/foundation-of-large-language-models.pdf`
- `~/Documentos/livros/livros/ia-llms-e-agentes/avancado/llm-engineers-handbook.pdf`

## Observacao pedagogica

Esta fase deliberadamente evita excesso de implementacao. O foco aqui e formar criterio tecnico. Quando houver pratica, ela deve servir para testar compreensao, nao para fingir profundidade com demos vazias.
