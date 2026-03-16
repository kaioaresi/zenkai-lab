# Modulo 20 - Few-Shot Prompting (Task Statement 4.2)

> Dominio 4: Prompt Engineering & Structured Output (20% do exame)

---

## Pergunta Gatilho

Voce configurou Claude para extrair dados de faturas de fornecedores diferentes. As instrucoes sao detalhadas e claras, mas Claude extrai o campo "data de vencimento" corretamente em 60% das faturas e erra nas outras 40%. Voce ja tentou adicionar mais instrucoes, reescrever de formas diferentes, e ate aumentar o detalhe. Nada resolve a inconsistencia. Qual tecnica resolve esse problema?

---

## Analogia Feynman

Imagine que voce esta treinando um novo estagiario para classificar emails de suporte. Voce pode dar duas abordagens:

**Abordagem 1 - Mais instrucoes:**
"Classifique os emails. Urgentes sao aqueles que precisam de resposta rapida. Nao-urgentes podem esperar. Use bom senso. Seja consistente."

O estagiario leu, entendeu as palavras, mas na pratica classifica um email de cliente reclamando de lentidao como "urgente" em uma hora e "nao-urgente" na outra.

**Abordagem 2 - Exemplos:**
"Olha esses 3 emails que eu ja classifiquei:
- 'Sistema fora do ar, ninguem consegue trabalhar' -> URGENTE (impacto total no negocio)
- 'A cor do botao poderia ser mais azul' -> NAO-URGENTE (preferencia estetica)
- 'Nao consigo fazer login desde ontem' -> URGENTE (bloqueio de acesso)

Agora classifica os proximos seguindo esse padrao."

O estagiario acerta 95% dos casos porque VIU o raciocinio aplicado a casos concretos -- inclusive os ambiguos.

Few-shot prompting e a Abordagem 2. E a tecnica mais eficaz para consistencia.

---

## Teoria (30%)

### O Principio Central: Exemplos > Instrucoes para Consistencia

Few-shot prompting e a tecnica mais eficaz para resolver inconsistencia em tarefas de classificacao, extracao e formatacao. Nao mais instrucoes. Nao thresholds de confianca. Nao reescrita do prompt.

**Quando few-shot e a resposta:**
- Formatacao inconsistente entre execucoes
- Julgamento inconsistente em casos ambiguos
- Campos vazios para informacao que existe no documento
- Claude "inventa" dados em vez de retornar null

### Quando Deployar Few-Shot

| Sintoma | Causa Provavel | Few-Shot Resolve? |
|---------|---------------|-------------------|
| Formato varia entre execucoes | Modelo nao tem ancora de formato | Sim -- exemplo ancora o formato |
| Casos ambiguos julgados diferente | Modelo nao tem referencia de decisao | Sim -- exemplos mostram o criterio |
| Campos ficam vazios quando info existe | Modelo nao sabe onde procurar | Sim -- exemplos mostram variacao de estrutura |
| Modelo inventa dados inexistentes | Modelo prefere preencher a deixar vazio | Sim -- exemplos mostram null explicito |
| Modelo nao detecta um padrao especifico | Capacidade do modelo | Nao -- limitacao, nao inconsistencia |

### Como Construir Few-Shot Eficaz

**Regra 1: 2-4 exemplos focados em casos AMBIGUOS**

Nao desperdice exemplos com casos obvios. O modelo ja acerta esses. Use exemplos para os casos onde ele erra -- os ambiguos, os edge cases, os que exigem julgamento.

**Regra 2: Cada exemplo deve mostrar o RACIOCINIO, nao so a resposta**

```
# ERRADO -- so resposta
Entrada: "O prazo de pagamento e 30 dias da emissao"
Saida: {"due_date": "2024-02-15"}

# CERTO -- raciocinio + resposta
Entrada: "O prazo de pagamento e 30 dias da emissao"
Data de emissao no documento: 2024-01-16
Raciocinio: "30 dias da emissao" = 2024-01-16 + 30 dias = 2024-02-15.
O documento nao tem data de vencimento explicita, mas o prazo permite calculo.
Saida: {"due_date": "2024-02-15", "due_date_source": "calculated_from_terms"}
```

**Regra 3: Mostre a escolha sobre alternativas**

O exemplo deve mostrar POR QUE escolheu uma opcao E POR QUE rejeitou as outras:

```
Entrada: "Valor: R$ 1.500,00 | Desconto para pgto antecipado: 5%"
Raciocinio: O valor nominal e R$ 1.500,00. Existe desconto condicional de 5%.
- Opcao A: Extrair R$ 1.500,00 (valor nominal) -> CORRETO, e o valor da fatura
- Opcao B: Extrair R$ 1.425,00 (com desconto) -> ERRADO, desconto e condicional
- Opcao C: Extrair ambos -> IDEAL, mas so se o schema tiver campo para desconto
Saida: {"amount": 1500.00, "early_payment_discount_pct": 5}
```

### Few-Shot Ensina Generalizacao, Nao Pattern-Matching

Um erro conceitual comum: achar que few-shot so funciona para casos identicos aos exemplos. Na verdade, exemplos bem construidos ensinam o PRINCIPIO DE DECISAO, e Claude generaliza para casos novos.

Se voce mostra 3 exemplos de faturas com formatos diferentes e raciocinio explicito, Claude aprende:
- "Ah, datas podem estar em formatos variados"
- "Quando nao ha data explicita, devo calcular a partir dos termos"
- "Quando a informacao nao existe, devo retornar null, nao inventar"

### Reducao de Alucinacao com Exemplos de Estrutura Variada

Um caso especifico e critico: extracao de dados de documentos com estruturas diferentes. Se todos os seus exemplos vem de faturas com o mesmo layout, Claude "espera" aquele layout e pode:
- Extrair dados do campo errado quando o layout muda
- Fabricar dados que "deveriam estar la" mas nao estao

**Solucao:** Inclua exemplos de documentos com estruturas DIFERENTES:

```
# Exemplo 1: Fatura com layout padrao
Documento: [cabecalho com CNPJ, tabela de itens, total no rodape]
Extracao: {"vendor": "...", "total": 1500.00, "due_date": "2024-02-15"}

# Exemplo 2: Fatura simplificada (sem tabela de itens)
Documento: [apenas texto corrido com valores no paragrafo]
Extracao: {"vendor": "...", "total": 800.00, "due_date": null}
Raciocinio: Documento nao contem data de vencimento. Retornar null, nao calcular.

# Exemplo 3: Nota fiscal com campos fora de ordem
Documento: [total antes dos itens, fornecedor no rodape]
Extracao: {"vendor": "...", "total": 3200.00, "due_date": "2024-03-01"}
Raciocinio: Fornecedor encontrado no rodape, nao no cabecalho. Total acima da
tabela de itens (layout invertido). Extrair de onde a informacao ESTA, nao de
onde "deveria estar".
```

---

## Armadilhas do Exame

1. **"Adicionar mais instrucoes" como solucao para inconsistencia**: Se o cenario descreve inconsistencia em formatacao ou julgamento, a resposta correta e few-shot, NAO "reescrever as instrucoes com mais detalhe."

2. **"Aumentar exemplos para 10-20"**: O exame pode oferecer uma opcao de "adicionar 15 exemplos variados." ERRADO. 2-4 exemplos FOCADOS em casos ambiguos sao mais eficazes que muitos exemplos genericos. Mais exemplos = mais tokens = mais custo, sem ganho proporcional.

3. **Few-shot vs fine-tuning**: Se a questao menciona inconsistencia resolvivel com exemplos, a resposta e few-shot. Fine-tuning e para mudancas fundamentais de comportamento, nao para calibracao de julgamento.

4. **Exemplos sem raciocinio**: Se uma opcao mostra exemplos apenas com entrada/saida (sem raciocinio), e uma opcao inferior a exemplos com cadeia de raciocinio explicita.

5. **Confidence thresholds**: "Peca ao modelo para reportar apenas com confianca acima de X%" e SEMPRE errado como solucao primaria para inconsistencia.

---

## Lab Pratico (70%)

### Lab 1: Diagnosticando a Necessidade de Few-Shot

**Cenario:** Voce tem um prompt para classificar tickets de suporte em: BUG, FEATURE_REQUEST, QUESTION, COMPLAINT. Execute o prompt abaixo 3 vezes contra os mesmos 5 tickets e observe a inconsistencia.

**Prompt SEM few-shot:**
```
Classifique cada ticket de suporte em uma das categorias:
BUG, FEATURE_REQUEST, QUESTION, COMPLAINT.

Retorne no formato: {"ticket_id": "...", "category": "..."}

Tickets:
1. "O botao de salvar nao funciona no Firefox, mas funciona no Chrome"
2. "Seria otimo se tivesse modo escuro"
3. "Varias vezes o sistema fica lento depois das 14h. E normal?"
4. "Paguei o plano Pro mas nao apareceram as features premium"
5. "Como eu exporto meus dados para CSV?"
```

**Tarefa:**
1. Execute 3 vezes e anote as respostas
2. Identifique quais tickets tiveram classificacao INCONSISTENTE entre execucoes
3. Esses sao seus "casos ambiguos" -- os candidatos para few-shot

**Resultado esperado:** Tickets 3 e 4 provavelmente variam. O ticket 3 pode ser BUG ou QUESTION. O ticket 4 pode ser BUG ou COMPLAINT. Esses sao seus alvos.

---

### Lab 2: Construindo Few-Shot para Casos Ambiguos

**Tarefa:** Usando os casos ambiguos identificados no Lab 1, construa exemplos few-shot com raciocinio.

**Template:**
```
Classifique cada ticket de suporte em: BUG, FEATURE_REQUEST, QUESTION, COMPLAINT.

## Exemplos de Classificacao (siga este raciocinio):

Ticket: "As notificacoes chegam com 2 horas de atraso no Android"
Raciocinio: O usuario reporta um COMPORTAMENTO INCORRETO especifico
(atraso de 2h). Nao e uma pergunta, nao e uma sugestao, nao e reclamacao
sobre atendimento. E um defeito no produto.
Classificacao: BUG

Ticket: "Estou muito frustrado, ja e a terceira vez que perco meus dados"
Raciocinio: Embora haja frustracaco (tom de reclamacao), o CONTEUDO e sobre
perda de dados -- um defeito no produto. Classificar pelo CONTEUDO, nao pelo TOM.
Classificacao: BUG

Ticket: "O sistema fica lento toda tarde. Isso e esperado ou e um problema?"
Raciocinio: O usuario relata um padrao (lentidao toda tarde) E faz uma pergunta.
Quando ha um padrao de comportamento potencialmente incorreto + pergunta,
priorizar a investigacao de BUG. O padrao de lentidao recorrente sugere
um problema real, nao uma duvida generica.
Classificacao: BUG

Ticket: "Comprei o plano premium mas nao recebi acesso. Quero reembolso."
Raciocinio: Ha dois elementos: (1) falha no provisionamento = BUG, (2) pedido
de reembolso = COMPLAINT. Quando ha falha tecnica + insatisfacao, classificar
como BUG porque a causa raiz e tecnica. A insatisfacao e consequencia.
Classificacao: BUG

## Agora classifique estes tickets:
[seus tickets aqui]
```

**Validacao:** Execute 3 vezes e compare a consistencia com o Lab 1. A taxa de concordancia deve subir de ~60% para ~90%+.

---

### Lab 3: Few-Shot para Extracao de Dados

**Cenario:** Voce precisa extrair dados de 3 formatos diferentes de faturas.

**Fatura A (formato tabular):**
```
FATURA #2024-001
Fornecedor: TechCorp Ltda | CNPJ: 12.345.678/0001-90
Data de Emissao: 15/01/2024
Vencimento: 14/02/2024

| Item          | Qtd | Valor Unit | Total    |
|---------------|-----|------------|----------|
| Licenca SW    | 10  | R$ 150,00  | R$ 1.500 |
| Suporte Anual | 1   | R$ 500,00  | R$ 500   |

TOTAL: R$ 2.000,00
```

**Fatura B (texto corrido):**
```
Prezado cliente, segue cobranca referente aos servicos prestados em janeiro/2024.
Empresa: DataFlow Servicos - CNPJ 98.765.432/0001-10
Valor dos servicos de consultoria: dois mil e quinhentos reais.
Favor efetuar pagamento em ate 30 dias.
Emitida em 20 de janeiro de 2024.
```

**Fatura C (minimalista):**
```
NF-e 789
CloudHost Inc
R$ 899,90/mes
Ref: Jan/2024
```

**Tarefa:**
1. Construa um prompt com 1 exemplo few-shot que mostra extracao de formato variado
2. O exemplo deve mostrar raciocinio para campos ausentes (retornar null)
3. Execute contra as 3 faturas
4. Verifique: Fatura C deve retornar null para CNPJ e due_date (genuinamente ausentes)

**Schema de saida:**
```json
{
  "invoice_number": "string | null",
  "vendor_name": "string",
  "vendor_cnpj": "string | null",
  "issue_date": "YYYY-MM-DD | null",
  "due_date": "YYYY-MM-DD | null",
  "total_amount": 0.00,
  "line_items": [{"description": "string", "amount": 0.00}],
  "extraction_notes": "string"
}
```

---

### Lab 4: Few-Shot vs Instrucoes Detalhadas -- Teste A/B

**Cenario:** Voce quer provar ao seu time que few-shot e mais eficaz que instrucoes detalhadas para consistencia.

**Tarefa:**
1. Crie o **Prompt A** (so instrucoes, sem exemplos): escreva 200+ palavras de instrucoes detalhadas sobre como classificar severidade de bugs (CRITICO, ALTO, MEDIO, BAIXO)
2. Crie o **Prompt B** (few-shot com 3 exemplos): escreva 3 exemplos com raciocinio, cada um mostrando um caso ambiguo
3. Execute ambos contra estes 5 bugs:
   - "Botao de login nao funciona em mobile Safari"
   - "Timestamp no log mostra timezone errado"
   - "Pagamento duplicado quando usuario clica 2x rapido"
   - "Tooltip some rapido demais para ler"
   - "API retorna 200 mas corpo vazio em 5% das requests"
4. Execute cada prompt 3 vezes e calcule a taxa de concordancia

**Resultado esperado:** Prompt B (few-shot) tera concordancia >85%. Prompt A (instrucoes) tera ~60-70%.

---

## Questoes de Simulado

### Questao 1

Uma equipe usa Claude para extrair dados de faturas. As instrucoes do prompt sao detalhadas (500 palavras), mas a extracao do campo "data de vencimento" e inconsistente -- acerta em 60% das faturas e erra ou retorna vazio nas outras 40%. A equipe ja reescreveu as instrucoes 3 vezes. Qual e a proxima acao mais eficaz?

A) Reescrever as instrucoes uma quarta vez com ainda mais detalhe e especificidade.

B) Adicionar 2-4 exemplos few-shot focados nas faturas onde a extracao falha, mostrando o raciocinio para localizar a data em formatos variados.

C) Configurar um threshold de confianca de 90% e descartar extracoes abaixo desse valor.

D) Trocar para um modelo maior (de Sonnet para Opus) que tenha melhor capacidade de extracao.

<details>
<summary>Resposta</summary>

**B) Adicionar 2-4 exemplos few-shot focados nas faturas onde a extracao falha, mostrando o raciocinio para localizar a data em formatos variados.**

- A) ERRADO: Mais instrucoes ja foram tentadas 3 vezes sem sucesso. Inconsistencia de extracao e um sintoma classico de falta de exemplos, nao de falta de instrucoes.
- B) CERTO: Few-shot e a tecnica mais eficaz para consistencia. 2-4 exemplos focados nos casos que falham, com raciocinio explicito, ensinam Claude a generalizar para estruturas variadas.
- C) ERRADO: Confidence thresholds auto-reportados nao sao confiaveis. Alem disso, descartar 40% das extracoes nao resolve o problema.
- D) ERRADO: Trocar de modelo e um over-engineering. O problema e de calibracao do prompt (inconsistencia), nao de capacidade do modelo.

</details>

### Questao 2

Ao construir exemplos few-shot para uma tarefa de classificacao, qual abordagem produz a melhor generalizacao?

A) 10 exemplos variados cobrindo todos os casos possiveis, cada um mostrando apenas entrada e saida.

B) 2-4 exemplos focados nos casos AMBIGUOS, cada um mostrando o raciocinio para a escolha e por que alternativas foram rejeitadas.

C) 1 exemplo perfeito do caso mais comum, detalhado com todas as nuances possiveis.

D) 6-8 exemplos dos casos mais faceis para estabelecer uma baseline de formato antes dos casos dificeis.

<details>
<summary>Resposta</summary>

**B) 2-4 exemplos focados nos casos AMBIGUOS, cada um mostrando o raciocinio para a escolha e por que alternativas foram rejeitadas.**

- A) ERRADO: 10 exemplos sem raciocinio ensinam pattern-matching, nao generalizacao. Alem disso, muitos exemplos consomem tokens desnecessariamente.
- B) CERTO: Exemplos ambiguos com raciocinio explicito ensinam o PRINCIPIO DE DECISAO. Claude ja acerta casos obvios; o ganho esta nos edge cases. Mostrar alternativas rejeitadas ancora o criterio.
- C) ERRADO: 1 exemplo nao fornece contraste suficiente para generalizacao. O modelo precisa ver variacao para entender o principio.
- D) ERRADO: Exemplos faceis nao agregam valor -- Claude ja acerta esses casos. E um desperdicio de tokens.

</details>

### Questao 3

Uma equipe nota que Claude extrai dados corretamente de faturas com layout padrao, mas FABRICA dados quando o layout e diferente (ex: retorna uma data de vencimento que nao existe no documento). Qual tecnica resolve esse problema?

A) Adicionar "Nao invente dados. Se a informacao nao existir, retorne null" ao prompt.

B) Incluir exemplos few-shot de documentos com estruturas DIFERENTES, onde um dos exemplos mostra explicitamente o retorno de null para campo ausente com raciocinio.

C) Reduzir a temperatura para 0 para eliminar a "criatividade" do modelo.

D) Adicionar uma etapa de validacao pos-extracao que verifica se os dados extraidos existem no documento original.

<details>
<summary>Resposta</summary>

**B) Incluir exemplos few-shot de documentos com estruturas DIFERENTES, onde um dos exemplos mostra explicitamente o retorno de null para campo ausente com raciocinio.**

- A) ERRADO: Instrucoes genericas como "nao invente dados" sao menos eficazes que exemplos concretos mostrando o comportamento desejado. Claude pode ainda fabricar dados porque a instrucao e abstrata.
- B) CERTO: Exemplos com estruturas variadas ensinam Claude que layouts mudam. Um exemplo explicito de null com raciocinio ("campo nao encontrado no documento, retornando null") ancora o comportamento correto para campos ausentes.
- C) ERRADO: Temperatura 0 reduz variabilidade na geracao, mas nao resolve o problema de fabricacao. A causa e falta de referencia para o comportamento correto em layouts diferentes.
- D) ERRADO: Validacao pos-extracao e uma boa pratica complementar, mas nao resolve a causa raiz. A pergunta pede a tecnica que RESOLVE o problema, nao que mitiga as consequencias.

</details>

---

## Checkpoint Feynman

Responda SEM consultar o material:

1. **Por que few-shot e mais eficaz que instrucoes detalhadas para resolver inconsistencia?** Explique com a analogia do estagiario.

2. **Quais sao os 3 sinais de que voce precisa de few-shot?** Liste os sintomas que indicam que mais instrucoes nao vao resolver.

3. **Qual a diferenca entre exemplos que ensinam pattern-matching vs exemplos que ensinam generalizacao?** De um exemplo de cada.

4. **Como few-shot reduz alucinacao em extracao de dados?** Explique o papel dos exemplos com estruturas variadas.

Se nao conseguiu responder com confianca, releia o modulo antes de prosseguir.

<details>
<summary>Gabarito Resumido</summary>

1. **Instrucoes** dizem O QUE fazer em abstrato. **Exemplos** mostram COMO fazer em concreto. Assim como o estagiario entende melhor vendo 3 emails ja classificados com justificativa do que lendo um paragrafo de regras, Claude generaliza melhor a partir de casos concretos com raciocinio do que a partir de descricoes abstratas.

2. **3 sinais**: (1) Formatacao inconsistente entre execucoes, (2) Julgamento diferente para casos ambiguos similares, (3) Campos vazios para informacao que existe ou dados fabricados para informacao que nao existe.

3. **Pattern-matching**: Entrada: "X" -> Saida: "Y" (so pares, sem raciocinio). Claude copia o padrao mas falha em casos novos. **Generalizacao**: Entrada: "X" -> Raciocinio: "Escolhi Y porque Z, e rejeitei W porque Q" -> Saida: "Y". Claude aprende o PRINCIPIO e aplica a casos novos.

4. Exemplos com **estruturas variadas** ensinam Claude que layouts mudam. Um exemplo com null explicito e raciocinio ("campo nao encontrado, retornando null") ancora o comportamento correto. Sem isso, Claude "espera" o layout do primeiro exemplo e fabrica dados quando nao encontra.

</details>
