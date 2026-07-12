# Setup e recuperação — Level I

Todos os comandos abaixo partem da raiz:

```text
/Users/kaioaresi/Projetos/zenkai-lab
```

Em outro clone, substitua o caminho absoluto pela raiz correspondente.

## Requisitos

| Item | Obrigatório | Verificação | Saída/exit esperados |
|---|---|---|---|
| Node.js 24 LTS (oficial); Node 26 Current aceito para compatibilidade | Caminho nativo | `node --version` | `v24.x` ou `v26.x`; exit 0 |
| npm 10 ou 11 | Caminho nativo | `npm --version` | major 10/11; exit 0 |
| Git | Sim | `git --version` | versão; exit 0 |
| curl | Sim | `curl --version` | versão; exit 0 |
| Docker + Compose v2 | Caminho container | `docker version` e `docker compose version` | client/server + Compose; exit 0 |
| jq | Não | `command -v jq` | opcional; use resposta crua sem ele |

Node 24 LTS é a referência do container. Node 20 e Node 25 estão EOL em 2026; Node 26 é Current, não a recomendação para o aluno. Consulte a [tabela oficial de releases](https://nodejs.org/en/about/previous-releases).

## Instalação reproduzível com lockfile

```bash
cd /Users/kaioaresi/Projetos/zenkai-lab
npm --prefix treinamentos/system-design/01-level-i-foundations/starter ci
npm --prefix treinamentos/system-design/01-level-i-foundations/starter run verify:starter
```

Esperado: exit 0; lint, typecheck, 3 starter tests e build passam. Registre command, exit code, versões e trecho final da saída.

`npm ci` precisa do registry na primeira instalação, salvo se todos os pacotes já estiverem no cache. Depois de `node_modules` instalado, `npm run dev/test/build` não precisa de rede. Não existe clean install offline garantido sem cache/artefato previamente preparado; não trate timeout de rede como erro do código.

## Execução nativa

```bash
npm --prefix treinamentos/system-design/01-level-i-foundations/starter run dev
```

Em outro terminal, sem `jq`:

```bash
curl --fail --silent --show-error http://localhost:3000/
curl --fail --silent --show-error http://localhost:3000/health
```

Esperado: `{"name":"alexandria-appointments","stage":"foundation"}` e `{"status":"ok"}`; exit 0. Se possuir `jq`, acrescente `| jq .` apenas para formatação. Stop: `Ctrl+C`.

## Execução Docker

```bash
cd /Users/kaioaresi/Projetos/zenkai-lab/treinamentos/system-design/01-level-i-foundations/starter
docker compose up --build --wait
curl --fail --silent --show-error http://localhost:3000/health
docker compose down --volumes --remove-orphans
```

Se `docker` existe, mas `docker compose version` falha, Compose v2 não está instalado/configurado. Instale o plugin/atualize Docker Desktop. `docker-compose` legado pode funcionar em alguns hosts, mas não é o caminho oficial portátil.

## Verificações separadas

Da raiz do repositório:

```bash
# Starter isolado: não depende de module-01
npm --prefix treinamentos/system-design/01-level-i-foundations/starter run verify:starter

# Module 1: depende da árvore completa do Level I
npm --prefix treinamentos/system-design/01-level-i-foundations/starter run verify:module-01

# Curso: starter + módulo + links
npm --prefix treinamentos/system-design/01-level-i-foundations/starter run verify:course
```

## Diagnóstico e recuperação

| Sintoma | Comando/diagnóstico | Recuperação | Evidência |
|---|---|---|---|
| Diretório inicial incorreto | `pwd`; erro `package.json not found` | Voltar à raiz e usar `npm --prefix ...` | `pwd` + comando corrigido |
| Node incompatível | `node --version`; verify exit 1 | Instalar/selecionar Node 24 LTS ou usar container; Node 25 não é aceito | versões antes/depois |
| npm incompatível | `npm --version` | Usar npm do Node 24; não fazer upgrade global ad hoc | major final |
| Docker ausente | `docker --version` exit 127 | Usar caminho nativo ou instalar Docker | decisão registrada |
| Compose v2 ausente | `docker compose version` falha | Instalar plugin/Desktop atualizado | versão Compose |
| Daemon indisponível | `docker info` não mostra Server | Iniciar Desktop/Engine/Colima conforme ambiente | `docker info` exit 0 |
| Porta 3000 ocupada | macOS/Linux: `lsof -i :3000` | Parar owner ou `PORT=3001 npm ... run dev` | PID/porta escolhida |
| jq ausente | `command -v jq` exit 1 | Remover `| jq .`; não é requisito | JSON cru válido |
| Rede indisponível no `npm ci` | timeout/DNS/registry | Restaurar rede/cache autorizado; não apagar lockfile | erro original + retry |
| Lockfile divergente | `npm ci` informa mismatch | Corrigir `package.json`/lock via mudança intencional e review | diff do lockfile |
| Health falha | `curl -v`, logs da app/container | Confirmar host/port/process e corrigir erro real | logs + novo curl |
| Starter isolado falha no module | Script errado | Use `verify:starter`; module scripts exigem árvore completa | script executado |

Nunca remova lockfile, credencial ou diretório arbitrário como “recovery”. Preserve a primeira falha para diagnóstico.

## Registro

Use [validation-results.md](./validation-results.md). Cada registro contém ambiente, command, exit code, result, limitação e evidence path. Expectativa escrita não substitui execução observada.
