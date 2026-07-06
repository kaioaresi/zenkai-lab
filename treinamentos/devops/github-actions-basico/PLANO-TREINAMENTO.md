# GitHub Actions Basico - Plano de Treinamento

> Plano operacional para conduzir uma aula pratica de ate 1 hora.

---

## Visao Geral

| Item | Detalhe |
|------|---------|
| **Duracao** | 60 minutos |
| **Publico** | Desenvolvedores iniciantes em CI/CD |
| **Objetivo** | Criar uma pipeline CI simples e defensavel |
| **Ferramenta** | GitHub Actions |
| **Entregavel** | `.github/workflows/ci.yml` funcional |

---

## Persona Pedagogica

Este treinamento combina:

- **CMU**: foco em sistemas mantiveis, robustez, logs, validacao e seguranca operacional.
- **NUS**: foco em aplicacao pratica rapida, uso real em pull requests e melhoria incremental.

---

## Modulo 01 - Fundamentos e Pipeline CI

### 1.1 Modelo Mental

- GitHub Actions como automacao baseada em eventos
- Workflow como arquivo YAML versionado no repositorio
- Event como gatilho: `push`, `pull_request`, `workflow_dispatch`
- Job como unidade de execucao
- Step como comando ou action reutilizavel
- Runner como maquina onde o job roda

### 1.2 Workflow Basico

- Pasta padrao: `.github/workflows/`
- Arquivo recomendado: `ci.yml`
- Estrutura minima:
  - `name`
  - `on`
  - `jobs`
  - `runs-on`
  - `steps`
  - `uses`
  - `run`

### 1.3 Boas Praticas

- Rodar CI em `pull_request`
- Usar actions oficiais quando possivel
- Fixar versoes de actions por major version estavel
- Usar gerenciador deterministico de dependencias
- Separar informacao sensivel de configuracao comum
- Nomear jobs e steps com clareza
- Evitar deploy automatico no primeiro workflow

### 1.4 Env, Vars e Secrets

- `env`: variaveis comuns do workflow, job ou step
- `vars`: configuracoes do repositorio ou ambiente
- `secrets`: valores sensiveis, tokens e credenciais
- `environments`: controle de ambiente, protecao e aprovacao manual

### 1.5 Artefatos

- Quando publicar artefatos
- Diferenca entre build, release e artifact
- Upload com `actions/upload-artifact`
- Retencao com `retention-days`
- Cuidados para nao publicar credenciais, `.env`, chaves ou dumps sensiveis

### 1.6 Build de Imagem Docker na Main

- Disparo apenas em `push` na branch `main`
- Build local da imagem com `docker build`
- Tag por commit com `${{ github.sha }}`
- Tag movel `latest` apenas para a branch principal
- Push opcional para GitHub Container Registry
- Permissoes minimas com `contents: read` e `packages: write`

---

## Distribuicao de Tempo

| Tempo | Bloco | Resultado |
|-------|-------|-----------|
| 0-10 min | Fundamentos | Aluno entende os blocos do GitHub Actions |
| 10-25 min | Workflow minimo | Aluno le e explica um `ci.yml` simples |
| 25-35 min | Boas praticas | Aluno identifica riscos comuns |
| 35-45 min | Env, vars, secrets e artifacts | Aluno entende configuracao e saidas |
| 45-52 min | Build de imagem Docker | Aluno entende pipeline acionada apenas na `main` |
| 52-60 min | Lab pratico | Aluno cria ou adapta uma pipeline real |

---

## Lab Obrigatorio

Criar uma pipeline que:

- Rode em `push` e `pull_request`
- Use `actions/checkout`
- Configure runtime da linguagem do projeto
- Instale dependencias
- Rode lint, testes e build quando existirem
- Publique artefato de build quando aplicavel
- Opcionalmente faca build de imagem Docker em `push` na `main`

---

## Criterios de Dominio

O aluno domina o basico quando consegue:

- Apontar qual evento disparou o workflow
- Explicar a diferenca entre job e step
- Explicar a diferenca entre `uses` e `run`
- Corrigir erro simples lendo logs
- Usar `env` sem confundir com `secrets`
- Publicar artefato sem vazar arquivo sensivel
- Defender por que a pipeline deve rodar em pull requests
- Explicar quando uma pipeline deve rodar apenas em `push` na `main`

---

## Erros Comuns que Devem Ser Corrigidos

- Colocar token diretamente no YAML
- Rodar deploy junto com CI no primeiro workflow
- Usar `pull_request_target` sem entender o risco
- Ignorar lockfile no processo de instalacao
- Fazer steps com nomes genericos como `Run command`
- Publicar o repositorio inteiro como artifact
- Usar cache antes de entender invalidacao
