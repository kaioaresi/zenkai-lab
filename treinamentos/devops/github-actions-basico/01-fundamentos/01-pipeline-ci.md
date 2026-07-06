# Modulo 01 - Fundamentos e Pipeline CI

> Crie uma pipeline basica de GitHub Actions com lint, testes, build, variaveis e artefatos.

---

## Indice

1. [O Que e GitHub Actions](#1-o-que-e-github-actions)
2. [O Modelo Mental Correto](#2-o-modelo-mental-correto)
3. [Workflow Basico](#3-workflow-basico)
4. [Boas Praticas Essenciais](#4-boas-praticas-essenciais)
5. [Env, Vars, Secrets e Environments](#5-env-vars-secrets-e-environments)
6. [Artefatos](#6-artefatos)
7. [Build de Imagem Docker na Main](#7-build-de-imagem-docker-na-main)
8. [Lab Pratico](#8-lab-pratico)
9. [Rubrica de Avaliacao](#9-rubrica-de-avaliacao)

---

## 1. O Que e GitHub Actions

GitHub Actions e a plataforma de automacao do GitHub. Ela permite executar tarefas quando algo acontece no repositorio: um commit, um pull request, uma tag, uma execucao manual ou um agendamento.

O caso mais comum para iniciar e **CI**, continuous integration:

```text
commit -> pipeline -> lint/test/build -> feedback no pull request
```

O objetivo da primeira pipeline nao e fazer deploy. O objetivo e responder uma pergunta simples:

> Esta mudanca ainda deixa o projeto em um estado valido?

---

## 2. O Modelo Mental Correto

Um workflow do GitHub Actions e um arquivo YAML versionado no repositorio.

```text
.github/
└── workflows/
    └── ci.yml
```

Os blocos principais sao:

| Conceito | Significado |
|----------|-------------|
| `workflow` | Arquivo YAML que descreve uma automacao |
| `event` | Gatilho que inicia o workflow, como `push` ou `pull_request` |
| `job` | Unidade de trabalho executada em um runner |
| `step` | Uma etapa dentro de um job |
| `action` | Bloco reutilizavel chamado com `uses` |
| `runner` | Maquina que executa o job, como `ubuntu-latest` |
| `artifact` | Arquivo produzido pela pipeline e armazenado no GitHub |

### `uses` vs `run`

Use `uses` quando quiser chamar uma action pronta:

```yaml
- name: Checkout repository
  uses: actions/checkout@v4
```

Use `run` quando quiser executar um comando:

```yaml
- name: Run tests
  run: npm test
```

---

## 3. Workflow Basico

Exemplo para projeto Node.js:

```yaml
name: CI

on:
  push:
    branches: [main]
  pull_request:
    branches: [main]

env:
  NODE_ENV: test

jobs:
  quality:
    name: Quality checks
    runs-on: ubuntu-latest

    steps:
      - name: Checkout repository
        uses: actions/checkout@v4

      - name: Setup Node.js
        uses: actions/setup-node@v4
        with:
          node-version: 22
          cache: npm

      - name: Install dependencies
        run: npm ci

      - name: Run lint
        run: npm run lint --if-present

      - name: Run tests
        run: npm test --if-present

      - name: Build project
        run: npm run build --if-present

      - name: Upload build artifact
        if: success()
        uses: actions/upload-artifact@v4
        with:
          name: build-output
          path: dist/
          retention-days: 7
```

### Como ler esse arquivo

- `name`: nome exibido na aba Actions.
- `on`: eventos que disparam a pipeline.
- `env`: variaveis disponiveis para os jobs.
- `jobs.quality`: job chamado `quality`.
- `runs-on`: sistema operacional do runner.
- `steps`: lista de acoes e comandos.
- `with`: parametros enviados para uma action.
- `if`: condicao para executar um step.

---

## 4. Boas Praticas Essenciais

### Comece por CI, nao por deploy

Primeiro valide o codigo. Depois automatize entrega. Misturar CI e deploy no primeiro workflow aumenta o risco e dificulta o debug.

### Rode em pull requests

O valor principal da CI e impedir que codigo quebrado entre na branch principal.

```yaml
on:
  pull_request:
    branches: [main]
```

### Use nomes claros

Prefira:

```yaml
- name: Run unit tests
```

Evite:

```yaml
- name: Run command
```

### Use instalacao deterministica

Para Node.js, prefira:

```bash
npm ci
```

Para Go:

```bash
go test ./...
```

Para Python:

```bash
pip install -r requirements.txt
pytest
```

### Nao exponha credenciais

Nunca faca isso:

```yaml
env:
  API_TOKEN: "token-real-aqui"
```

Use secrets:

```yaml
env:
  API_TOKEN: ${{ secrets.API_TOKEN }}
```

### Evite `pull_request_target` no inicio

`pull_request_target` executa com contexto privilegiado do repositorio base. Ele e util em casos especificos, mas perigoso para iniciantes, especialmente com contribuicoes externas.

---

## 5. Env, Vars, Secrets e Environments

### `env`

Use para configuracoes nao sensiveis:

```yaml
env:
  NODE_ENV: test
  LOG_LEVEL: warn
```

Pode existir no nivel do workflow, job ou step.

### `vars`

Use para configuracoes gerenciadas no GitHub, mas que nao sao secretas:

```yaml
env:
  PUBLIC_API_URL: ${{ vars.PUBLIC_API_URL }}
```

Exemplos:

- URL publica de ambiente
- Nome de bucket nao sensivel
- Flag de configuracao

### `secrets`

Use para tokens, senhas, chaves privadas e credenciais:

```yaml
env:
  DEPLOY_TOKEN: ${{ secrets.DEPLOY_TOKEN }}
```

Regra pratica:

> Se voce nao colocaria o valor em um README publico, use `secrets`.

### `environments`

Use environments para separar ambientes como `staging` e `production`.

```yaml
jobs:
  deploy:
    runs-on: ubuntu-latest
    environment: production
```

Isso permite configurar aprovacao manual, secrets especificos por ambiente e protecoes antes de deploy.

---

## 6. Artefatos

Artefatos sao arquivos produzidos pela pipeline e armazenados pelo GitHub para consulta posterior.

Exemplos:

- Pasta `dist/`
- Relatorio de cobertura
- Binario compilado
- Logs de diagnostico
- Relatorio de testes

Upload basico:

```yaml
- name: Upload coverage report
  uses: actions/upload-artifact@v4
  with:
    name: coverage-report
    path: coverage/
    retention-days: 7
```

Boas praticas:

- Publique apenas o que precisa ser inspecionado ou reutilizado.
- Defina `retention-days` para evitar acumulacao desnecessaria.
- Nunca publique `.env`, chaves, dumps de banco ou diretorios sensiveis.
- Use nomes claros: `frontend-dist`, `coverage-report`, `linux-binary`.

---

## 7. Build de Imagem Docker na Main

Algumas pipelines nao devem rodar em todo pull request. Um exemplo comum e build e publicacao de imagem Docker oficial do projeto.

Nesse caso, faz sentido executar apenas quando a branch principal recebe alteracao:

```yaml
on:
  push:
    branches: [main]
```

Isso significa:

> Execute este workflow somente quando houver `push` na branch `main`.

### Build local da imagem

Use este modelo quando voce quer apenas validar que a imagem Docker consegue ser construida:

```yaml
name: Build Docker Image

on:
  push:
    branches: [main]

jobs:
  build-image:
    name: Build Docker image
    runs-on: ubuntu-latest

    steps:
      - name: Checkout repository
        uses: actions/checkout@v4

      - name: Build image
        run: docker build -t minha-app:${{ github.sha }} .
```

Pontos importantes:

- `${{ github.sha }}` cria uma tag ligada ao commit exato.
- Esse workflow nao roda em pull requests.
- A imagem e construida no runner, mas nao e publicada em um registry.

### Build e push para GHCR

Use este modelo quando a imagem precisa ser publicada no GitHub Container Registry:

```yaml
name: Build and Push Docker Image

on:
  push:
    branches: [main]

env:
  IMAGE_NAME: ghcr.io/${{ github.repository }}

jobs:
  build-and-push:
    name: Build and push Docker image
    runs-on: ubuntu-latest

    permissions:
      contents: read
      packages: write

    steps:
      - name: Checkout repository
        uses: actions/checkout@v4

      - name: Login to GitHub Container Registry
        uses: docker/login-action@v3
        with:
          registry: ghcr.io
          username: ${{ github.actor }}
          password: ${{ secrets.GITHUB_TOKEN }}

      - name: Build image
        run: docker build -t $IMAGE_NAME:${{ github.sha }} -t $IMAGE_NAME:latest .

      - name: Push image
        run: |
          docker push $IMAGE_NAME:${{ github.sha }}
          docker push $IMAGE_NAME:latest
```

### Boas praticas para imagem Docker

- Use `latest` apenas para a branch principal.
- Sempre publique tambem uma tag imutavel, como `${{ github.sha }}`.
- Use `permissions` minimas no workflow.
- Nao passe secrets via `--build-arg` se eles ficarem gravados em layers da imagem.
- Mantenha o `Dockerfile` no repositorio e revise o contexto enviado para o build.
- Use `.dockerignore` para evitar copiar arquivos desnecessarios ou sensiveis.

---

## 8. Lab Pratico

### Objetivo

Criar uma pipeline CI basica em um repositorio GitHub.

### Escopo

Crie o arquivo:

```text
.github/workflows/ci.yml
```

### Requisitos

- [ ] O workflow tem nome claro.
- [ ] O workflow roda em `push` para `main`.
- [ ] O workflow roda em `pull_request` para `main`.
- [ ] O job usa `ubuntu-latest`.
- [ ] O primeiro step usa `actions/checkout@v4`.
- [ ] O runtime do projeto e configurado.
- [ ] As dependencias sao instaladas.
- [ ] Lint, testes ou build rodam quando existirem.
- [ ] Um artifact e publicado quando houver saida de build.
- [ ] Nenhum segredo aparece em texto puro no YAML.

### Requisito extra para repositorios com Docker

- [ ] Existe uma pipeline separada para imagem Docker quando necessario.
- [ ] A pipeline de imagem roda apenas em `push` na `main`.
- [ ] A imagem recebe tag com `${{ github.sha }}`.
- [ ] A tag `latest` e usada apenas para a branch principal.
- [ ] O workflow usa permissoes minimas para publicar no registry.

### Template para Node.js

```yaml
name: CI

on:
  push:
    branches: [main]
  pull_request:
    branches: [main]

env:
  NODE_ENV: test

jobs:
  quality:
    name: Quality checks
    runs-on: ubuntu-latest

    steps:
      - name: Checkout repository
        uses: actions/checkout@v4

      - name: Setup Node.js
        uses: actions/setup-node@v4
        with:
          node-version: 22
          cache: npm

      - name: Install dependencies
        run: npm ci

      - name: Run lint
        run: npm run lint --if-present

      - name: Run tests
        run: npm test --if-present

      - name: Build project
        run: npm run build --if-present

      - name: Upload build artifact
        if: success()
        uses: actions/upload-artifact@v4
        with:
          name: build-output
          path: dist/
          retention-days: 7
```

### Template para Go

```yaml
name: CI

on:
  push:
    branches: [main]
  pull_request:
    branches: [main]

jobs:
  test:
    name: Go tests
    runs-on: ubuntu-latest

    steps:
      - name: Checkout repository
        uses: actions/checkout@v4

      - name: Setup Go
        uses: actions/setup-go@v5
        with:
          go-version: "1.22"
          cache: true

      - name: Run tests
        run: go test ./...

      - name: Build binary
        run: go build -o app ./...

      - name: Upload binary artifact
        uses: actions/upload-artifact@v4
        with:
          name: app-binary
          path: app
          retention-days: 7
```

### Template para Python

```yaml
name: CI

on:
  push:
    branches: [main]
  pull_request:
    branches: [main]

jobs:
  test:
    name: Python tests
    runs-on: ubuntu-latest

    steps:
      - name: Checkout repository
        uses: actions/checkout@v4

      - name: Setup Python
        uses: actions/setup-python@v5
        with:
          python-version: "3.12"
          cache: pip

      - name: Install dependencies
        run: pip install -r requirements.txt

      - name: Run tests
        run: pytest
```

---

## 9. Rubrica de Avaliacao

| Criterio | Basico | Bom | Forte |
|----------|--------|-----|-------|
| Estrutura | Workflow executa | Jobs e steps tem nomes claros | Estrutura facil de evoluir |
| Eventos | Roda em `push` | Roda em `push` e PR | Evita eventos perigosos sem necessidade |
| Dependencias | Instala pacotes | Usa instalacao deterministica | Usa cache com criterio |
| Validacao | Roda um comando | Roda lint/test/build | Falhas bloqueiam PR de forma clara |
| Seguranca | Nao expoe token | Usa `secrets` corretamente | Separa env/config/secrets com clareza |
| Artefatos | Faz upload | Publica apenas saida relevante | Define nomes e retencao adequados |
| Imagem Docker | Faz build da imagem | Publica com tag do commit | Usa permissoes minimas e tags previsiveis |

### Checkpoint Final

Responda sem consultar:

1. O que dispara seu workflow?
2. Quantos jobs ele tem?
3. Quais steps usam actions prontas?
4. Quais steps executam comandos?
5. Onde voce colocaria um token de deploy?
6. Qual artifact e publicado?
7. O que aconteceria se os testes falhassem?

Se voce consegue responder essas perguntas olhando para o YAML, voce domina o basico operacional de GitHub Actions.
