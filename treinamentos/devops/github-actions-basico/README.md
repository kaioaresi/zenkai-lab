# GitHub Actions Basico: Pipeline CI em 1 Hora

> Aprenda o essencial para criar, entender e manter um pipeline simples no GitHub Actions.

---

## Sobre Este Treinamento

Este treinamento foi desenhado para quem precisa sair do zero e criar uma pipeline funcional no GitHub Actions em ate 1 hora. O foco nao e decorar toda a sintaxe do GitHub Actions, mas construir o modelo mental correto para ler, alterar e evoluir workflows reais.

| Item | Detalhe |
|------|---------|
| **Nivel** | Iniciante |
| **Pre-requisitos** | Git basico, GitHub basico, terminal basico |
| **Formato** | Aula curta com lab pratico obrigatorio |
| **Tempo Total** | 60 minutos |
| **Filosofia** | Aprender fazendo: conceito minimo, YAML real, execucao e validacao |

---

## Objetivos

Ao final do treinamento, voce deve conseguir:

- Explicar o que sao workflows, events, jobs, steps, actions e runners
- Criar um workflow em `.github/workflows/ci.yml`
- Rodar uma pipeline em `push` e `pull_request`
- Instalar dependencias e executar lint, testes e build
- Usar `env`, `vars` e `secrets` sem expor credenciais
- Publicar artefatos com `actions/upload-artifact`
- Criar uma pipeline que faz build de imagem Docker somente quando houver `push` na `main`
- Aplicar boas praticas basicas de seguranca, manutencao e performance

---

## Navegacao Rapida

| # | Modulo | Foco | Tempo |
|---|--------|------|-------|
| 01 | [Fundamentos e Pipeline CI](./01-fundamentos/01-pipeline-ci.md) | Workflow basico, boas praticas, env, secrets, artefatos e imagem Docker | 60 min |

---

## Estrutura do Repositorio

```text
treinamentos/devops/github-actions-basico/
├── README.md
├── PLANO-TREINAMENTO.md
└── 01-fundamentos/
    └── 01-pipeline-ci.md
```

---

## Como Usar

1. Leia o modulo completo uma vez sem copiar comandos.
2. Crie uma branch de treino em um repositorio real ou de laboratorio.
3. Adicione o arquivo `.github/workflows/ci.yml`.
4. Abra um pull request e observe a execucao da pipeline.
5. Corrija erros olhando logs, nao tentando adivinhar.

---

## Resultado Esperado

O resultado minimo e uma pipeline de CI que:

- Executa em `push` e `pull_request`
- Faz checkout do codigo
- Prepara o runtime da aplicacao
- Instala dependencias
- Executa verificacoes de qualidade
- Gera build quando existir script de build
- Publica artefato quando houver diretorio de saida
- Opcionalmente faz build e push de uma imagem Docker quando a branch `main` recebe alteracao
