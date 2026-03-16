# Modulo 17 - Refinamento Iterativo (TS 3.5)

## Pergunta Gatilho

> Voce escreve no CLAUDE.md: "Use boas praticas de codigo." O Claude gera codigo que funciona, mas nao segue o estilo do seu time. Voce reescreve: "Use boas praticas de codigo limpo conforme Clean Code." Continua nao seguindo. O que esta faltando?

A resposta: **exemplos concretos**. Prose descriptions falham onde input/output examples vencem.

---

## Analogia Feynman

Refinamento iterativo e como **ensinar uma receita a alguem que nunca cozinhou**:

- **Descricao em prosa** = "Faca um bolo gostoso." Resultado: cada pessoa faz algo diferente.
- **Exemplos concretos** = "Input: 2 ovos, 200g farinha, 150g acucar. Output: bolo de 20cm, dourado, fofo." Resultado: todo mundo faz o mesmo bolo.
- **TDD (Test-Driven Development)** = Voce prova o bolo antes de terminar. "Esta doce demais? Ajuste o acucar." Os testes guiam a melhoria.
- **Interview Pattern** = Antes de cozinhar, o cozinheiro pergunta: "E para quantas pessoas? Alguem tem alergia? Prefere chocolate ou baunilha?" Resultado: bolo certo na primeira tentativa.
- **Batch vs Sequence** = Se dois ingredientes interagem (fermento e acidez), ajuste junto. Se sao independentes (decoracao e recheio), ajuste um de cada vez.

---

## Teoria (30%)

### Exemplos Concretos > Descricoes em Prosa

A regra mais importante do refinamento iterativo:

```
2-3 exemplos concretos de input/output
        SEMPRE vencem
paragrafos de descricao em prosa
```

**Ruim (prosa vaga)**:
```markdown
# CLAUDE.md
Siga boas praticas de nomenclatura para funcoes e variaveis.
Use nomes descritivos e significativos.
```

**Bom (exemplos concretos)**:
```markdown
# CLAUDE.md
## Nomenclatura

Exemplos de nomenclatura correta:
- Input: funcao que calcula desconto -> Output: `calculateDiscount()`
- Input: variavel com lista de usuarios -> Output: `activeUsers` (nao `list1` ou `data`)
- Input: booleano de status -> Output: `isEnabled` (nao `flag` ou `status`)

Exemplos de nomenclatura ERRADA:
- `getData()` -> muito generico. Prefira `fetchUserOrders()`
- `temp` -> sem significado. Prefira `discountPercentage`
```

### TDD: Testes Primeiro, Falhas Guiam Melhoria

O padrao TDD aplicado ao refinamento com Claude:

```
1. Escreva o teste ANTES do codigo
2. Peca ao Claude para implementar
3. Rode o teste -> FALHA
4. O erro do teste guia o proximo prompt
5. Repita ate passar
```

**Exemplo pratico**:

```typescript
// Passo 1: Voce escreve o teste
test('calculateDiscount deve retornar 0 para cupom expirado', () => {
  const expiredCoupon = { code: 'SAVE10', expiresAt: '2024-01-01' };
  expect(calculateDiscount(expiredCoupon, 100)).toBe(0);
});

// Passo 2: Pede ao Claude: "Implemente calculateDiscount para passar este teste"
// Passo 3: Teste falha? O erro mostra exatamente o que ajustar
// Passo 4: "O teste falhou com: Expected 0, received -10. Corrija o tratamento de cupons expirados"
```

As falhas dos testes sao **feedback estruturado** - muito mais preciso que "nao ficou bom, refaca".

### Interview Pattern: Claude Pergunta Antes de Implementar

Em vez de Claude assumir e implementar direto, instrua-o a **perguntar** primeiro:

```markdown
# CLAUDE.md
Antes de implementar qualquer feature nova, faca 2-3 perguntas para clarificar:
- Quais sao os edge cases esperados?
- Ha restricoes de performance?
- Deve ser compativel com alguma interface existente?

NAO assuma. PERGUNTE.
```

**Sem Interview Pattern**:
```
Voce: "Adicione autenticacao"
Claude: *implementa JWT com refresh tokens, OAuth, 2FA...*
Voce: "Era so basic auth para um script interno..."
```

**Com Interview Pattern**:
```
Voce: "Adicione autenticacao"
Claude: "Antes de implementar, preciso saber:
  1. E para uma API publica ou script interno?
  2. Precisa de refresh tokens?
  3. Qual o provider (JWT, OAuth, basic auth)?"
Voce: "Script interno, basic auth"
Claude: *implementa exatamente o necessario*
```

### Batch vs Sequence: Quando Agrupar, Quando Separar

```
As correcoes INTERAGEM entre si?
        /           \
      SIM            NAO
       |              |
       v              v
   BATCH           SEQUENCE
  (single prompt)  (um por vez)
```

| Cenario | Estrategia | Por que |
|---|---|---|
| Bug no calculo E no arredondamento do mesmo valor | **Batch** | Correcoes interagem - uma afeta a outra |
| Renomear variavel E adicionar novo endpoint | **Sequence** | Totalmente independentes |
| Refatorar interface E atualizar implementacoes | **Batch** | Interface muda -> implementacoes devem acompanhar |
| Corrigir typo no README E adicionar teste | **Sequence** | Sem relacao |

---

## Armadilhas do Exame

1. **"Descreva detalhadamente o estilo de codigo desejado"**: Se a questao oferece opcoes entre "descricao detalhada em prosa" e "2-3 exemplos de input/output", escolha os **exemplos**.

2. **"Implemente primeiro, teste depois"**: Invertido. TDD = teste primeiro, implementacao depois. As falhas dos testes guiam o refinamento.

3. **"Claude deve sempre implementar sem perguntar"**: ERRADO para features complexas. O Interview Pattern economiza iteracoes.

4. **"Faca todas as correcoes em um unico prompt"**: Depende. Se interagem, sim (batch). Se sao independentes, faca uma por vez (sequence) para isolar problemas.

5. **"Exemplos concretos sao opcionais quando a descricao e boa"**: Exemplos NUNCA sao opcionais. Ate a melhor descricao e ambigua comparada a um exemplo.

---

## Lab Pratico (70%)

### Lab 17.1 - De Prosa para Exemplos

**Exercicio**: Transforme cada instrucao em prosa em 2-3 exemplos concretos de input/output.

**Prosa 1**: "Use mensagens de commit significativas seguindo conventional commits."

**Seus exemplos**:
```markdown
## Mensagens de Commit

Exemplos corretos:
- Input: adicionou validacao de email -> Output: `feat: add email validation to registration form`
- Input: corrigiu bug de calculo -> Output: `fix: correct discount calculation for expired coupons`
- Input: atualizou dependencias -> Output: `chore: update eslint to v9.0.0`

Exemplos ERRADOS:
- `update` -> sem tipo, sem contexto
- `feat: changes` -> sem especificidade
- `fixed stuff` -> nao segue conventional commits
```

**Prosa 2**: "Trate erros adequadamente."

**Seus exemplos**:
```markdown
## Tratamento de Erros

Exemplos corretos:
- Input: chamada HTTP pode falhar -> Output:
  ```typescript
  try {
    const response = await fetch(url);
    if (!response.ok) throw new HttpError(response.status, response.statusText);
    return response.json();
  } catch (error) {
    if (error instanceof HttpError) throw error;
    throw new NetworkError(`Failed to reach ${url}: ${error.message}`);
  }
  ```
- Input: parametro pode ser null -> Output:
  ```typescript
  if (userId == null) {
    throw new ValidationError('userId is required');
  }
  ```

Exemplos ERRADOS:
- `catch (e) { console.log(e) }` -> engole o erro
- `catch (e) { throw e }` -> nao adiciona contexto
```

**Agora faca voce**: Transforme "Escreva funcoes pequenas e focadas" em exemplos concretos.

### Lab 17.2 - TDD como Refinamento

**Cenario**: Voce quer que o Claude implemente `parsePhoneNumber(input: string): PhoneNumber`.

**Passo 1** - Escreva os testes primeiro (voce faz isso, nao o Claude):

```typescript
describe('parsePhoneNumber', () => {
  test('formata numero brasileiro com DDD', () => {
    expect(parsePhoneNumber('11999887766')).toEqual({
      countryCode: '55',
      areaCode: '11',
      number: '999887766',
      formatted: '+55 (11) 99988-7766'
    });
  });

  test('aceita numero com +55', () => {
    expect(parsePhoneNumber('+5511999887766')).toEqual({
      countryCode: '55',
      areaCode: '11',
      number: '999887766',
      formatted: '+55 (11) 99988-7766'
    });
  });

  test('rejeita numero com menos de 10 digitos', () => {
    expect(() => parsePhoneNumber('1199988')).toThrow('Invalid phone number');
  });

  test('remove caracteres nao numericos', () => {
    expect(parsePhoneNumber('(11) 99988-7766')).toEqual({
      countryCode: '55',
      areaCode: '11',
      number: '999887766',
      formatted: '+55 (11) 99988-7766'
    });
  });
});
```

**Passo 2** - Peca ao Claude: "Implemente `parsePhoneNumber` para passar estes testes."

**Passo 3** - Se um teste falhar, o feedback e preciso:
```
"O teste 'rejeita numero com menos de 10 digitos' falhou:
Expected: throw 'Invalid phone number'
Received: retornou { countryCode: '55', ... }
Corrija: adicione validacao de comprimento minimo."
```

**Observe**: O teste falho diz EXATAMENTE o que falta. Sem ambiguidade.

### Lab 17.3 - Interview Pattern na Pratica

**Exercicio**: Adicione esta instrucao ao CLAUDE.md e simule o dialogo.

```markdown
# CLAUDE.md
Quando receber um pedido de nova feature, ANTES de implementar:
1. Pergunte sobre edge cases
2. Pergunte sobre restricoes
3. Confirme o escopo
```

**Simulacao de dialogo**:

```
USUARIO: "Adicione um sistema de cache"

CLAUDE (com interview pattern):
"Antes de implementar o cache, preciso esclarecer:
1. Qual o tempo de expiracao (TTL) desejado? Ex: 5min, 1h, sem expiracao?
2. E cache em memoria (Map/Redis) ou em disco?
3. Quais endpoints/funcoes devem usar cache?
4. Ha restricao de memoria?"

USUARIO: "Cache em memoria, TTL 5min, so para o endpoint GET /products"

CLAUDE: *implementa exatamente isso, sem over-engineering*
```

### Lab 17.4 - Batch vs Sequence

**Exercicio**: Classifique cada par de tarefas como Batch ou Sequence.

| # | Tarefa A | Tarefa B | Batch ou Sequence? |
|---|---|---|---|
| 1 | Renomear interface `IUser` para `User` | Atualizar todos os imports que usam `IUser` | |
| 2 | Adicionar campo `email` ao model | Corrigir typo no README | |
| 3 | Mudar retorno de `getUser` de `User` para `UserDTO` | Atualizar callers de `getUser` | |
| 4 | Adicionar lint rule para semicolons | Adicionar nova rota de API | |
| 5 | Corrigir validacao de CPF | Corrigir validacao de CNPJ (mesma funcao `validateDocument`) | |

**Respostas**:

| # | Resposta | Justificativa |
|---|---|---|
| 1 | **Batch** | Renomear sem atualizar imports quebra tudo |
| 2 | **Sequence** | Sem relacao alguma |
| 3 | **Batch** | Mudar retorno sem atualizar callers quebra tudo |
| 4 | **Sequence** | Totalmente independentes |
| 5 | **Batch** | Mesma funcao - correcoes podem interagir |

---

## Questoes de Simulado

### Questao 1
Qual abordagem e mais eficaz para instruir Claude sobre o estilo de codigo desejado?

- A) Um paragrafo detalhado descrevendo o estilo
- B) 2-3 exemplos concretos de input/output mostrando o estilo
- C) Um link para o style guide do time
- D) Confiar no conhecimento default do modelo

<details>
<summary>Resposta</summary>

**B)** Exemplos concretos de input/output sempre vencem descricoes em prosa. Um paragrafo (A) e ambiguo. Links (C) nao sao processados pelo CLAUDE.md. Conhecimento default (D) nao reflete as convencoes especificas do time.

</details>

### Questao 2
No padrao TDD aplicado ao refinamento iterativo com Claude, qual e a ordem correta?

- A) Claude implementa -> voce testa -> voce corrige
- B) Voce escreve testes -> Claude implementa -> falhas guiam o proximo prompt
- C) Claude escreve testes e implementa ao mesmo tempo
- D) Voce descreve o comportamento -> Claude implementa e testa

<details>
<summary>Resposta</summary>

**B)** TDD = testes primeiro. Voce define o comportamento esperado via testes, Claude implementa, e as falhas dos testes dao feedback preciso e estruturado para o proximo refinamento. A (implementa primeiro) nao e TDD. C (junto) perde o beneficio do feedback. D nao tem testes como guia.

</details>

### Questao 3
Voce precisa: (1) renomear a funcao `getData` para `fetchUserOrders` e (2) adicionar documentacao JSDoc a uma funcao nao relacionada. Qual estrategia?

- A) Batch - faca tudo em um prompt
- B) Sequence - faca a renomeacao primeiro, depois a documentacao
- C) Nao importa a ordem
- D) Faca os dois em prompts separados mas simultaneos

<details>
<summary>Resposta</summary>

**B)** As tarefas sao independentes (uma e renomeacao, outra e documentacao de funcao diferente). Sequence permite isolar problemas - se algo der errado, voce sabe exatamente qual mudanca causou. Batch (A) e para tarefas que interagem. C esta errado - a estrategia importa.

</details>

---

## Checkpoint Feynman

Sem consultar o material:

1. **Transforme**: "Escreva logs claros" em 2 exemplos concretos de input/output.
2. **Explique TDD para refinamento**: Por que um teste falhando e melhor feedback que "nao ficou bom, refaca"?
3. **Classifique**: "Mudar o tipo de retorno de uma funcao" + "Atualizar os callers dessa funcao" = Batch ou Sequence? Por que?

Se conseguiu os tres, voce dominou o TS 3.5.
