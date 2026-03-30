# GitHub Actions: Pipeline CI/CD Direto ao Ponto

> Aprenda o minimo necessario para sair criando pipelines de CI e deploy em 2 horas

---

## Visao Geral

Este treinamento foi desenhado para um objetivo bem especifico: **te deixar operacional rapido**. Nao e um curso enciclopedico sobre GitHub Actions. E um guia de arranque para voce entender a estrutura, copiar os modelos certos, rodar, quebrar e ajustar.

Ao final deste treinamento, voce sera capaz de:

- Entender a anatomia de um workflow GitHub Actions
- Criar uma pipeline basica de CI para projetos Node.js ou Go
- Separar validacao e deploy em jobs distintos
- Usar `secrets`, `env`, `if` e `needs` sem se enrolar
- Ler logs e corrigir os erros mais comuns

**Tempo estimado**: 2 horas

---

## Indice

1. [O Modelo Mental Correto](#1-o-modelo-mental-correto)
2. [Anatomia de um Workflow](#2-anatomia-de-um-workflow)
3. [Pipeline Minima que Voce Deve Decorar](#3-pipeline-minima-que-voce-deve-decorar)
4. [O Minimo de Teoria que Importa](#4-o-minimo-de-teoria-que-importa)
5. [Treino de 2 Horas](#5-treino-de-2-horas)
6. [Pipelines Prontas para Copiar](#6-pipelines-prontas-para-copiar)
7. [Erros Mais Comuns](#7-erros-mais-comuns)
8. [Checklist para Qualquer Pipeline](#8-checklist-para-qualquer-pipeline)
9. [Checkpoint Final](#9-checkpoint-final)

---

## Pre-requisitos

- Conta no GitHub
- Repositorio com pelo menos uma aplicacao simples
- Conhecimento basico de Git (`push`, `pull_request`, branch)
- Conhecimento basico da stack da sua aplicacao

> Regra pratica: para aprender GitHub Actions, voce nao precisa dominar YAML. Precisa dominar o fluxo do seu projeto: instalar, testar, buildar e opcionalmente deployar.

---

## 1. O Modelo Mental Correto

GitHub Actions e so isto:

```txt
workflow -> arquivo YAML
trigger  -> quando roda
job      -> bloco de execucao
step     -> comando ou action
runner   -> maquina que executa
```

Se voce entender essa sequencia, o resto vira combinacao.

Um workflow sempre responde a 4 perguntas:

1. Quando deve rodar?
2. Em qual maquina vai rodar?
3. Quais passos ele executa?
4. O que depende do que?

### A ideia central

Uma pipeline de CI quase sempre segue esta ordem:

1. Fazer checkout do codigo
2. Preparar o runtime
3. Instalar dependencias
4. Rodar lint
5. Rodar testes
6. Rodar build

Uma pipeline de deploy e a mesma ideia, so que depois da validacao:

1. Validar
2. Esperar sucesso
3. Executar deploy

---

## 2. Anatomia de um Workflow

O arquivo mora em:

```txt
.github/workflows/ci.yml
```

Exemplo minimo:

```yaml
name: Hello Pipeline

on:
  workflow_dispatch:

jobs:
  hello:
    runs-on: ubuntu-latest
    steps:
      - run: echo "ola pipeline"
```

### O que cada bloco faz

| Bloco | Funcao |
|---|---|
| `name` | Nome do workflow |
| `on` | Gatilho de execucao |
| `jobs` | Lista de jobs |
| `runs-on` | Runner usado pelo job |
| `steps` | Passos do job |
| `uses` | Usa uma action pronta |
| `run` | Executa comando shell |

### Os gatilhos que importam no comeco

| Trigger | Quando usar |
|---|---|
| `push` | Validar branch principal ou branchs especificas |
| `pull_request` | Validar PR antes de merge |
| `workflow_dispatch` | Rodar manualmente |
| `schedule` | Tarefas agendadas |

---

## 3. Pipeline Minima que Voce Deve Decorar

Se sua stack for Node.js, memorize esta:

```yaml
name: CI

on:
  pull_request:
  push:
    branches: [main]

jobs:
  ci:
    runs-on: ubuntu-latest

    steps:
      - uses: actions/checkout@v4

      - uses: actions/setup-node@v4
        with:
          node-version: 20
          cache: npm

      - run: npm ci
      - run: npm run lint
      - run: npm test
      - run: npm run build
```

Leitura direta:

- roda em PR e push para `main`
- baixa o codigo com `checkout`
- instala Node
- instala dependencias com `npm ci`
- valida lint, teste e build

Se voce souber adaptar esse template para sua stack, ja consegue criar pipeline util hoje.

---

## 4. O Minimo de Teoria que Importa

### `uses` vs `run`

`uses` chama uma action pronta:

```yaml
- uses: actions/checkout@v4
```

`run` executa shell:

```yaml
- run: npm test
```

### `job`

Um `job` e um grupo de passos que roda no mesmo runner.

### `needs`

`needs` cria dependencia entre jobs.

```yaml
jobs:
  test:
    runs-on: ubuntu-latest
    steps:
      - run: echo "testando"

  deploy:
    needs: test
    runs-on: ubuntu-latest
    steps:
      - run: echo "deployando"
```

`deploy` so executa se `test` passar.

### `env` e `secrets`

Variavel comum:

```yaml
env:
  APP_ENV: test
```

Uso:

```yaml
- run: echo $APP_ENV
```

Segredo:

```yaml
- run: echo "${{ secrets.MY_TOKEN }}"
```

Regra pratica:

- `env` para configuracao comum
- `secrets` para token, senha, chave ou host privado

### `if`

Executar deploy apenas na `main`:

```yaml
- name: Deploy
  if: github.ref == 'refs/heads/main'
  run: ./deploy.sh
```

### Runner

Na maioria dos casos, comecar com isso basta:

```yaml
runs-on: ubuntu-latest
```

---

## 5. Treino de 2 Horas

## Bloco 1 - 0 a 20 min

**Objetivo:** entender a estrutura minima.

Crie este workflow:

```yaml
name: Hello Pipeline

on:
  workflow_dispatch:

jobs:
  hello:
    runs-on: ubuntu-latest
    steps:
      - run: echo "ola pipeline"
```

### O que voce deve fazer

1. Criar o arquivo em `.github/workflows/hello.yml`
2. Fazer push para o repositorio
3. Rodar manualmente pela aba Actions
4. Abrir os logs e confirmar a execucao

### O que voce deve aprender

- `workflow_dispatch` roda manualmente
- `jobs` agrupa execucoes
- `steps` sao os comandos

## Bloco 2 - 20 a 45 min

**Objetivo:** criar sua primeira CI real.

Se for Node:

```yaml
name: CI

on:
  pull_request:
  push:
    branches: [main]

jobs:
  ci:
    runs-on: ubuntu-latest

    steps:
      - uses: actions/checkout@v4

      - uses: actions/setup-node@v4
        with:
          node-version: 20
          cache: npm

      - run: npm ci
      - run: npm test
```

Depois acrescente:

```yaml
- run: npm run lint
- run: npm run build
```

Se for Go:

```yaml
name: Go CI

on:
  pull_request:
  push:
    branches: [main]

jobs:
  ci:
    runs-on: ubuntu-latest

    steps:
      - uses: actions/checkout@v4

      - uses: actions/setup-go@v5
        with:
          go-version: '1.24'

      - run: go mod download
      - run: go test ./...
      - run: go build ./...
```

### O que voce deve aprender

- `pull_request` protege merge
- `push` protege branch principal
- `actions/checkout` quase sempre e obrigatorio

## Bloco 3 - 45 a 70 min

**Objetivo:** aprender configuracao e segredo.

Teste variavel:

```yaml
env:
  APP_ENV: test
```

Teste secret:

```yaml
- run: echo "${{ secrets.MY_TOKEN }}"
```

Cadastre o secret em:

```txt
Settings > Secrets and variables > Actions
```

### O que voce deve aprender

- segredo nao vai no YAML em texto puro
- `env` e bom para configuracao simples
- `secrets` e obrigatorio para credenciais

## Bloco 4 - 70 a 95 min

**Objetivo:** separar CI e deploy.

```yaml
name: CI Deploy

on:
  push:
    branches: [main]

jobs:
  test:
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@v4
      - uses: actions/setup-node@v4
        with:
          node-version: 20
      - run: npm ci
      - run: npm test
      - run: npm run build

  deploy:
    needs: test
    runs-on: ubuntu-latest
    steps:
      - run: echo "deploy aqui"
```

### O que voce deve aprender

- validar antes de deployar
- `needs` controla a ordem
- um job separado simplifica manutencao

## Bloco 5 - 95 a 120 min

**Objetivo:** ler erro e corrigir rapido.

Adicione uma condicao:

```yaml
- name: Deploy
  if: github.ref == 'refs/heads/main'
  run: echo "deployando"
```

Agora quebre de proposito:

1. Troque `npm ci` por um comando invalido
2. Rode a pipeline
3. Leia o log
4. Corrija

> GitHub Actions se aprende mais rapido pelos logs do que pela teoria.

---

## 6. Pipelines Prontas para Copiar

### 6.1 Node CI

```yaml
name: Node CI

on:
  pull_request:
  push:
    branches: [main]

jobs:
  ci:
    runs-on: ubuntu-latest

    steps:
      - uses: actions/checkout@v4

      - uses: actions/setup-node@v4
        with:
          node-version: 20
          cache: npm

      - run: npm ci
      - run: npm run lint
      - run: npm test
      - run: npm run build
```

### 6.2 Go CI

```yaml
name: Go CI

on:
  pull_request:
  push:
    branches: [main]

jobs:
  ci:
    runs-on: ubuntu-latest

    steps:
      - uses: actions/checkout@v4

      - uses: actions/setup-go@v5
        with:
          go-version: '1.24'

      - run: go mod download
      - run: go test ./...
      - run: go build ./...
```

### 6.3 CI + Deploy Basico

```yaml
name: CI and Deploy

on:
  push:
    branches: [main]
  pull_request:

jobs:
  ci:
    runs-on: ubuntu-latest

    steps:
      - uses: actions/checkout@v4

      - uses: actions/setup-node@v4
        with:
          node-version: 20
          cache: npm

      - run: npm ci
      - run: npm test
      - run: npm run build

  deploy:
    if: github.ref == 'refs/heads/main'
    needs: ci
    runs-on: ubuntu-latest

    steps:
      - run: echo "executar deploy aqui"
```

### 6.4 Template Universal

```yaml
name: CI

on:
  pull_request:
  push:
    branches: [main]

jobs:
  ci:
    runs-on: ubuntu-latest

    steps:
      - uses: actions/checkout@v4

      - name: Setup runtime
        run: echo "trocar pelo setup da sua stack"

      - name: Install dependencies
        run: echo "trocar pelo install"

      - name: Lint
        run: echo "trocar pelo lint"

      - name: Test
        run: echo "trocar pelo test"

      - name: Build
        run: echo "trocar pelo build"
```

---

## 7. Erros Mais Comuns

- Esquecer `actions/checkout@v4`
- Configurar a branch errada em `push.branches`
- Usar versao errada de Node ou Go
- Usar `npm install` em CI quando deveria usar `npm ci`
- Referenciar um secret que nao foi cadastrado
- Rodar deploy antes de estabilizar a CI
- Assumir que o runner tem ferramentas locais da sua maquina

### Regra de ouro

Se funciona localmente mas quebra na Actions, confira nesta ordem:

1. Runtime
2. Dependencias
3. Variaveis e secrets
4. Caminho de arquivos
5. Permissoes

---

## 8. Checklist para Qualquer Pipeline

Antes de escrever YAML, responda:

1. Quando a pipeline deve rodar?
2. Qual e a stack da aplicacao?
3. Qual comando instala dependencias?
4. Qual comando roda lint?
5. Qual comando roda testes?
6. Qual comando gera build?
7. Existe deploy?
8. Quais secrets sao necessarios?

Se voce souber responder isso, o YAML fica simples.

### Checklist operacional

- workflow criado em `.github/workflows/`
- gatilho definido
- `checkout` adicionado
- runtime configurado
- install funcionando
- test funcionando
- build funcionando
- deploy separado, se existir

---

## 9. Checkpoint Final

Se voce consegue explicar isso sem consultar, ja tem o basico necessario:

1. Qual a diferenca entre `uses` e `run`?
2. Para que servem `jobs` e `steps`?
3. O que `needs` resolve?
4. Quando usar `env` e quando usar `secrets`?
5. Como impedir deploy fora da branch `main`?
6. Qual e a pipeline minima da sua stack hoje?

### Exercicio final

Pegue uma aplicacao sua e faca nesta ordem:

1. Criar `.github/workflows/ci.yml`
2. Configurar `pull_request` e `push`
3. Adicionar `actions/checkout@v4`
4. Configurar o runtime da stack
5. Rodar install
6. Rodar lint
7. Rodar teste
8. Rodar build
9. Separar deploy com `needs`

> Meta final: abrir o repositrio, criar o workflow, fazer push, ver passar, quebrar uma vez, corrigir e repetir.
