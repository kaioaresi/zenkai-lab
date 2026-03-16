# Modulo 12 - Ferramentas Built-in (TS 2.5)

## Pergunta Gatilho

> Voce pede ao Claude Code: "encontre todos os arquivos TypeScript que importam o modulo `auth`". Ele usa `Grep "*.ts"` e retorna uma lista de caminhos. Funcionou? Ou ele deveria ter usado outra ferramenta?

Pense com cuidado. A confusao entre Grep e Glob e uma das armadilhas mais comuns do exame.

---

## Analogia Feynman

Pense nas ferramentas built-in como **utensarios de cozinha**:

- **Grep** = **Peneira**. Voce despeja o conteudo (texto dos arquivos) e filtra o que passa (matches de regex). Grep olha **dentro** dos arquivos. E sobre **conteudo**.
- **Glob** = **Etiquetadora**. Voce organiza os potes pela etiqueta (nome do arquivo, extensao, caminho). Glob olha **os nomes** dos arquivos. E sobre **caminhos**.
- **Edit** = **Bisturi**. Faz uma incisao precisa - troca um trecho exato por outro. Precisa que o trecho seja **unico** no arquivo.
- **Read + Write** = **Transplante completo**. Quando o bisturi nao serve (trecho repetido, reescrita total), voce le tudo, modifica, e reescreve.

A **estrategia incremental** e como um detetive: voce nao le todos os livros da biblioteca. Voce consulta o indice (Grep), pega o livro certo (Read), e so entao le o capitulo relevante.

---

## Teoria (30%)

### Grep vs Glob - A Regra de Ouro

```
GREP = CONTEUDO (o que esta DENTRO dos arquivos)
GLOB = CAMINHOS  (os NOMES dos arquivos)

NUNCA confunda. NUNCA.
```

| Quero encontrar... | Ferramenta | Exemplo |
|---|---|---|
| Arquivos que contem `import auth` | **Grep** | `Grep "import auth" --glob="*.ts"` |
| Todos os arquivos `.ts` no projeto | **Glob** | `Glob "**/*.ts"` |
| Onde a funcao `validateToken` e definida | **Grep** | `Grep "function validateToken"` |
| Se existe um arquivo chamado `auth.config.ts` | **Glob** | `Glob "**/auth.config.ts"` |
| Linhas que contem `TODO` ou `FIXME` | **Grep** | `Grep "TODO|FIXME"` |
| Todos os arquivos de teste | **Glob** | `Glob "**/*.test.ts"` |

### Edit vs Read+Write

**Edit** e a ferramenta preferida para modificacoes. Mas tem uma restricao critica:

```
Edit EXIGE que o old_string seja UNICO no arquivo.
Se o texto aparece 2+ vezes, Edit FALHA.
```

| Situacao | Ferramenta | Por que |
|---|---|---|
| Trocar nome de uma funcao unica | **Edit** | Trecho unico, cirurgico |
| Trocar todas as ocorrencias de uma variavel | **Edit** com `replace_all: true` | Renomear em lote |
| Trecho aparece em multiplos contextos diferentes | **Read + Write** | Edit nao consegue diferenciar |
| Reescrever arquivo inteiro | **Read + Write** | Edit nao faz sentido para reescrita total |
| Adicionar uma linha apos um trecho unico | **Edit** | old_string = contexto, new_string = contexto + linha nova |

### Estrategia Incremental (Padrao Detetive)

**ERRADO** (anti-pattern):
```
1. Read arquivo1.ts          # 500 linhas
2. Read arquivo2.ts          # 800 linhas
3. Read arquivo3.ts          # 300 linhas
4. Read arquivo4.ts          # 600 linhas
... agora analisa tudo       # 2200 linhas de contexto desperdicado
```

**CERTO** (incremental):
```
1. Grep "functionName"       # Descobre: arquivo2.ts:42, arquivo3.ts:100
2. Read arquivo2.ts:40-60    # Le SO o trecho relevante (20 linhas)
3. Grep "import.*modulo"     # Descobre dependencias
4. Read dependencia.ts:1-30  # Le so os imports
```

A estrategia incremental segue tres passos:

1. **Grep entry points**: Encontre ONDE o codigo relevante esta
2. **Read imports**: Leia as dependencias e contexto imediato
3. **NAO leia tudo upfront**: Resista a tentacao de ler arquivos inteiros "por precaucao"

---

## Armadilhas do Exame

1. **"Use Glob para encontrar arquivos que contem X"**: ERRADO. Glob busca por **nome/caminho**, nao conteudo. Use Grep.

2. **"Use Grep para listar todos os `.py`"**: ERRADO. Grep busca **conteudo**. Para listar por extensao, use Glob.

3. **"Use Read para explorar o codebase"**: ERRADO como primeiro passo. Comece com Grep para encontrar entry points, depois Read so o necessario.

4. **"Edit falhou, use Write"**: Meio certo. Primeiro tente Edit com mais contexto (old_string maior). Se realmente nao for unico, ai sim Read+Write.

5. **"Leia todos os arquivos primeiro para entender o projeto"**: ERRADO. Isso despertica contexto. Estrategia incremental sempre.

6. **Grep com glob parameter**: Grep aceita `--glob="*.ts"` para filtrar QUAIS ARQUIVOS buscar. Isso NAO muda o fato de que Grep busca conteudo. O glob em Grep e um filtro de escopo.

---

## Lab Pratico (70%)

### Lab 12.1 - Grep vs Glob: Classifique Corretamente

**Exercicio**: Para cada tarefa abaixo, escreva qual ferramenta usar e o comando aproximado.

| # | Tarefa | Sua Resposta |
|---|---|---|
| 1 | Encontrar onde `useAuth()` e chamado | |
| 2 | Listar todos os arquivos `.yaml` no projeto | |
| 3 | Encontrar a definicao de `interface User` | |
| 4 | Verificar se existe `docker-compose.yml` | |
| 5 | Encontrar todos os `console.log` em arquivos `.ts` | |
| 6 | Listar todos os Makefiles do projeto | |

**Respostas**:

| # | Ferramenta | Comando |
|---|---|---|
| 1 | **Grep** | `Grep "useAuth()" --glob="*.{ts,tsx}"` |
| 2 | **Glob** | `Glob "**/*.yaml"` |
| 3 | **Grep** | `Grep "interface User" --glob="*.ts"` |
| 4 | **Glob** | `Glob "**/docker-compose.yml"` |
| 5 | **Grep** | `Grep "console.log" --glob="*.ts"` |
| 6 | **Glob** | `Glob "**/Makefile"` |

### Lab 12.2 - Edit vs Read+Write: Decisao Pratica

**Cenario**: Voce tem este arquivo `config.ts`:

```typescript
// config.ts
export const API_URL = "https://api.dev.example.com";
export const TIMEOUT = 5000;
export const API_URL_BACKUP = "https://api.dev.example.com";
export const RETRY_COUNT = 3;
```

**Tarefa 1**: Mudar `TIMEOUT` de `5000` para `10000`.

```
Ferramenta: Edit
old_string: 'export const TIMEOUT = 5000;'
new_string: 'export const TIMEOUT = 10000;'
Justificativa: Trecho unico no arquivo.
```

**Tarefa 2**: Mudar `API_URL` (primeira ocorrencia) para `https://api.prod.example.com`, mas manter `API_URL_BACKUP` como esta.

```
Ferramenta: Edit (com contexto expandido)
old_string: 'export const API_URL = "https://api.dev.example.com";
export const TIMEOUT'
new_string: 'export const API_URL = "https://api.prod.example.com";
export const TIMEOUT'
Justificativa: O valor "https://api.dev.example.com" aparece 2x.
Expandimos o old_string para incluir contexto unico (a linha seguinte).
```

**Tarefa 3**: Reescrever o arquivo inteiro com novo formato.

```
Ferramenta: Read + Write
Justificativa: Reescrita total - Edit nao faz sentido.
```

### Lab 12.3 - Estrategia Incremental em Acao

**Cenario**: Voce recebeu um bug report: "A funcao `calculateDiscount` retorna valor negativo para cupons expirados."

Ordene os passos da investigacao (numere de 1 a 6):

```
( ) Read todo o arquivo `checkout.ts` (450 linhas)
( ) Grep "calculateDiscount" para encontrar onde e definida
( ) Read o arquivo inteiro de testes `checkout.test.ts` (300 linhas)
( ) Grep "expired\|expirado\|isValid" nos arquivos encontrados
( ) Read apenas as linhas 80-120 de `discount.ts` onde a funcao esta
( ) Glob "**/*.test.ts" para encontrar arquivos de teste
```

**Ordem correta**:

```
(2) Grep "calculateDiscount" para encontrar onde e definida
(3) Read apenas as linhas 80-120 de discount.ts onde a funcao esta
(4) Grep "expired|expirado|isValid" nos arquivos encontrados
(5) Glob "**/*.test.ts" para encontrar arquivos de teste relevantes
(1) NAO FACA: Read todo o arquivo checkout.ts (450 linhas)
(6) NAO FACA: Read o arquivo inteiro de testes (300 linhas)
```

**Principio**: Comece estreito, expanda so quando necessario. Nunca leia arquivos inteiros "por via das duvidas".

### Lab 12.4 - Cenario Completo de Investigacao

**Simulacao**: Voce precisa adicionar validacao de email em um projeto desconhecido.

**Passo 1 - Descubra entry points**:
```
Grep "email" --glob="*.ts" --output_mode="files_with_matches"
# Resultado: src/user/validation.ts, src/auth/register.ts, src/types/user.ts
```

**Passo 2 - Leia so os imports e a area relevante**:
```
Read src/user/validation.ts (linhas 1-30 para imports, depois a funcao relevante)
```

**Passo 3 - Descubra dependencias**:
```
Grep "import.*from.*validation" --glob="*.ts"
# Quem usa esse modulo?
```

**Passo 4 - Faca a edicao cirurgica**:
```
Edit src/user/validation.ts
old_string: 'function validateUser(user: User) {'
new_string: 'function validateUser(user: User) {
  if (!isValidEmail(user.email)) {
    throw new ValidationError("Invalid email");
  }'
```

Perceba: em nenhum momento lemos o projeto inteiro. Cada passo e guiado pelo anterior.

---

## Questoes de Simulado

### Questao 1
Voce precisa encontrar todos os arquivos Python no diretorio `src/`. Qual ferramenta usar?

- A) `Grep "*.py" path="src/"`
- B) `Glob "src/**/*.py"`
- C) `Read "src/"`
- D) `Bash "find src/ -name '*.py'"`

<details>
<summary>Resposta</summary>

**B)** Glob busca por **caminhos/nomes** de arquivo. Grep (A) busca conteudo, nao nomes. Read (C) le arquivos, nao lista diretorios. Bash com find (D) funciona mas nao e a ferramenta built-in recomendada.

</details>

### Questao 2
O Edit falhou com "old_string is not unique in the file". Qual a melhor acao?

- A) Usar Write para reescrever o arquivo inteiro
- B) Expandir o old_string com mais contexto ao redor para torna-lo unico
- C) Usar Bash com sed para fazer a substituicao
- D) Dividir o arquivo em dois menores

<details>
<summary>Resposta</summary>

**B)** Antes de recorrer a Read+Write, tente expandir o `old_string` incluindo linhas acima ou abaixo que tornem o trecho unico. So use Read+Write se realmente impossivel diferenciar. Reescrever o arquivo inteiro (A) e desproporcional. Sed (C) nao e a ferramenta built-in preferida. Dividir (D) e irrelevante.

</details>

### Questao 3
Qual e a estrategia correta para investigar um bug em um codebase desconhecido?

- A) Read todos os arquivos do diretorio principal para ter contexto completo
- B) Grep para encontrar entry points, Read apenas trechos relevantes, expandir conforme necessario
- C) Glob para listar todos os arquivos, depois Read cada um sequencialmente
- D) Usar Bash para rodar os testes e ver o que falha

<details>
<summary>Resposta</summary>

**B)** A estrategia incremental: Grep entry points -> Read trechos relevantes -> NAO leia tudo upfront. Ler tudo (A, C) despertica contexto. Rodar testes (D) pode ajudar mas nao e a estrategia de investigacao com ferramentas built-in.

</details>

### Questao 4
Voce precisa encontrar onde a string "DATABASE_URL" aparece nos arquivos do projeto. Qual ferramenta?

- A) `Glob "**/*DATABASE_URL*"`
- B) `Grep "DATABASE_URL"`
- C) `Read ".env"`
- D) `Bash "env | grep DATABASE_URL"`

<details>
<summary>Resposta</summary>

**B)** Grep busca **conteudo** dentro dos arquivos. Glob (A) busca por nomes de arquivo, e nenhum arquivo se chama "DATABASE_URL". Read (C) le um arquivo especifico, nao busca no projeto. Bash (D) busca em variaveis de ambiente, nao em arquivos.

</details>

---

## Checkpoint Feynman

Explique sem consultar o material:

1. **Complete a frase**: "Grep e para _______, Glob e para _______."
2. **Quando Edit falha**: Descreva duas estrategias para resolver, em ordem de preferencia.
3. **Estrategia incremental**: Um colega junior quer ler 10 arquivos inteiros antes de comecar a investigar um bug. Explique por que isso e ruim e qual a alternativa, como se fosse para uma crianca de 10 anos.

Se conseguiu os tres, voce dominou o TS 2.5.
