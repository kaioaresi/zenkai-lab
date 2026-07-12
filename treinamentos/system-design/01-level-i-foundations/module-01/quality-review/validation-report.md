# Registro de validação técnica — 2026-07-12

Ambiente observado: macOS, Node.js 26.4.0, npm 11.17.0. Node 24 é a referência oficial; a execução em 26 comprova apenas o intervalo aceito pelo starter.

| Comando | Exit code | Resultado observado | Limitação |
|---|---:|---|---|
| `npm ci` no starter | 0 | 222 pacotes instalados a partir do lockfile | npm informou dois install scripts ainda não aprovados; lint/test/build funcionaram |
| `npm run verify:starter` | 0 | environment, lint, typecheck, 3 testes e build passaram | Não avalia material pedagógico |
| `npm run verify:module-01` | 0 | lint MJS, 29 testes e estrutura obrigatória passaram | Não julga correção semântica/domínio |
| `npm run verify:course` | 0 | starter, Module 1 e links relativos passaram | Modules 2–8 continuam fora desta revisão |
| Cópia isolada em `/tmp` + `npm ci` + `npm run verify:starter` | 0 | starter passou sem diretórios irmãos | Ainda requer registry/cache para clean install |
| `npm start` + `curl /` | 0 | `{"name":"alexandria-appointments","stage":"foundation"}` | Processo foi encerrado após o teste |
| `curl /health` | 0 | `{"status":"ok"}` | Health é mínimo; readiness avançada não pertence a este módulo |
| `node --test ...product-owner-simulator.test.mjs` dentro da suíte | 0 | 5 casos solo passaram | Não julga qualidade da entrevista |
| `node --test ...validator.test.mjs` dentro da suíte | 0 | 21 casos de validator passaram, incluindo positivos/negativos | Checks são estruturais |
| `check:links` | 0 | Todos os links Markdown relativos existentes | Não verifica disponibilidade de URLs externas |

## Casos explicitamente exercitados

- artefatos válidos das Lessons 1, 2 e 3;
- arquivo ausente/vazio, seção vazia, template intacto, placeholder e texto apenas em comentário;
- mínimos de requisitos/invariantes, exatamente três Must e cenários sem medida/status;
- estimativa sem unidade e cenários baseline/10×/campanha ausentes;
- diagramas sem descrição e sequência sem sucesso/conflito;
- lesson/diretório/argumentos inválidos;
- revelação positiva, desconhecido, hipótese, fechamento sem entrega e argumentos inválidos no Product Owner;
- ausência de respostas-modelo em `assessments/` e ausência de `MODULE APPROVED` nos validators.

## Incidentes de ambiente

`npm run dev` falhou inicialmente no sandbox ao criar o IPC do watcher (`EPERM`), e `npm start` falhou no sandbox ao abrir a porta. O build foi então iniciado com autorização local e os dois endpoints responderam com exit 0. Isso foi limitação do ambiente de execução, não falha reproduzida fora dele.

## Não executado

- Turma piloto, retenção real, transferência real, dupla correção e métricas de concordância: não existem participantes/dados.
- URL externa: deliberadamente não tratada como requisito de execução.
- Modules 2–8: fora do escopo autorizado.
