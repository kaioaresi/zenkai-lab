# Entrevista solo com o Product Owner

Este caminho substitui a conversa ao vivo no Lab 1 sem revelar a ficha do instrutor durante a tentativa. Ele funciona offline, de forma determinística, em macOS e Linux com Node.js 24–26.

## Fluxo oficial

A partir da raiz do repositório:

```bash
mkdir -p portfolio/module-01
node treinamentos/system-design/01-level-i-foundations/module-01/solo/product-owner-simulator.mjs categories
node treinamentos/system-design/01-level-i-foundations/module-01/solo/product-owner-simulator.mjs start portfolio/module-01/interview-session.json
node treinamentos/system-design/01-level-i-foundations/module-01/solo/product-owner-simulator.mjs ask portfolio/module-01/interview-session.json pain "Qual problema as planilhas causam?"
```

Faça perguntas próprias. A ferramenta só revela um item quando categoria e pergunta são compatíveis. Quando não há informação, responde `DESCONHECIDO`; isso deve virar pergunta aberta, não fato inventado. Cada resposta informa `FATO`, `HIPÓTESE`, `RESTRIÇÃO` ou `DESCONHECIDO` e fica registrada na sessão.

Antes de fechar, produza `brief.md`, `context.md` e `interview-log.md`, faça commit e registre o hash. Depois:

```bash
node treinamentos/system-design/01-level-i-foundations/module-01/solo/product-owner-simulator.mjs close portfolio/module-01/interview-session.json portfolio/module-01/brief.md
```

O fechamento recusa entrega ausente ou vazia e só então mostra fatos relevantes não descobertos. Compare-os com a tentativa e registre remediação em novo commit.

## Alternativa manual acessível

Use [cartas manuais](./manual-cards.md). Elas funcionam com leitor de tela, teclado e Markdown puro. Abra apenas a categoria correspondente a uma pergunta registrada. Não é necessária ferramenta visual ou proprietária.

## Teste e limites

```bash
node --test treinamentos/system-design/01-level-i-foundations/module-01/solo/product-owner-simulator.test.mjs
```

O teste verifica revelação, resposta desconhecida, classificação, bloqueio do fechamento e argumentos inválidos. Ele não prova que a pergunta do aluno é investigativa nem que o brief é correto. O dataset e o código estão no checkout e podem ser inspecionados deliberadamente; o mecanismo reduz revelação acidental, mas não é um ambiente de exame antifraude.

