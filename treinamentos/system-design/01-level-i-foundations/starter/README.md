# Alexandria Appointments — Official Starter

Base executável mínima. Não contém business endpoints porque os pré-requisitos serão ensinados depois.

## Starter isolado

Dentro de uma cópia apenas desta pasta:

```bash
npm ci
npm run verify:starter
npm run dev
```

`verify:starter` verifica environment, lint, typecheck, Vitest e build. Não acessa diretórios irmãos.

## Verificações que exigem a árvore do Level I

Execute somente no repositório completo:

```bash
npm run verify:module-01
npm run verify:course
```

- `verify:module-01`: lint/test/structure do `../module-01`.
- `verify:course`: starter + Module 1 + links do curso.

Falha por diretório irmão ausente não é falha silenciosa do starter: use o script correto ao contexto. Setup e recovery: [setup/README.md](../setup/README.md).
