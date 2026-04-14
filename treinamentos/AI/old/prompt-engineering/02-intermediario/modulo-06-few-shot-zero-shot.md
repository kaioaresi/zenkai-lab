# Modulo 06 - Few-Shot e Zero-Shot Learning

> Analogia Feynman: Imagine que voce contratou um novo funcionario. Se voce diz "classifique os emails" sem dar nenhum exemplo, ele vai tentar adivinhar o que voce quer (zero-shot). Se voce mostra 1 email classificado, ele ja melhora muito (one-shot). Se voce mostra 3-5 exemplos, ele entende exatamente o padrao (few-shot). Quanto mais exemplos, mais previsivel -- mas menos criativo.

---

## Teoria (30%)

### Os Tres Modos de Aprendizado por Exemplos

| Modo | Exemplos | Quando usar |
|------|----------|-------------|
| **Zero-shot** | 0 exemplos | Tarefas simples, quando quer criatividade maxima |
| **One-shot** | 1 exemplo | Quando precisa definir o formato mas manter flexibilidade |
| **Few-shot** | 2-5 exemplos | Quando precisa de consistencia e padrao especifico |

### O Poder de Um Unico Exemplo

Pesquisas mostram que adicionar **apenas 1 exemplo** pode melhorar a precisao de uma tarefa de **10% para 50%**. Isso porque o exemplo faz tres coisas ao mesmo tempo:

1. **Define o formato** da resposta esperada
2. **Demonstra o nivel de detalhe** desejado
3. **Ancora o estilo e tom** da resposta

### O Trade-off: Confiabilidade vs. Criatividade

```
Sem exemplos (zero-shot)
  |
  |  <-- Mais criativo, menos previsivel
  |
Com 1 exemplo (one-shot)
  |
  |  <-- Equilibrio
  |
Com 3-5 exemplos (few-shot)
  |
  |  <-- Mais previsivel, menos criativo
  |
Muitos exemplos (>5)
  |
  |  <-- Pode virar "copia" dos exemplos
```

### Como Selecionar Bons Exemplos

**Diversidade:** Seus exemplos devem cobrir diferentes cenarios, nao apenas variantes do mesmo caso.

| Selecao ruim | Selecao boa |
|--------------|-------------|
| 3 exemplos positivos | 1 positivo, 1 negativo, 1 neutro |
| 3 exemplos do mesmo setor | 1 de cada setor diferente |
| 3 exemplos curtos | 1 curto, 1 medio, 1 longo |

**Representatividade:** Os exemplos devem representar os casos que a IA vai encontrar na pratica.

### Exemplos Fixos vs. Selecao Dinamica

- **Fixos:** Os mesmos exemplos para todas as entradas. Simples de implementar, mas nao otimizado.
- **Dinamicos:** Escolher os exemplos mais relevantes para cada entrada especifica. Mais eficaz, mas requer logica adicional (ex: busca por similaridade).

### Formatacao Consistente

Os exemplos devem seguir **exatamente o mesmo formato**. Se um exemplo usa marcadores, todos devem usar. Se um usa JSON, todos devem usar JSON.

```
# BOM - formato consistente
Input: "O produto e otimo!" -> Sentimento: Positivo
Input: "Pessimo atendimento" -> Sentimento: Negativo
Input: "Chegou no prazo" -> Sentimento: Neutro

# RUIM - formato inconsistente
"O produto e otimo!" e positivo
Input: "Pessimo atendimento" -> Negativo
Sentimento de "Chegou no prazo": neutro
```

### Limitacoes do Few-Shot

- **Vies dos exemplos:** Se todos os exemplos sao positivos, a IA tende a classificar tudo como positivo
- **Espaco limitado no prompt:** Cada exemplo consome tokens, limitando o espaco para a tarefa real
- **Overfitting aos exemplos:** Com muitos exemplos similares, a IA pode "copiar" em vez de generalizar

---

## Pratica (70%)

### Exercicio 1: Zero-Shot vs. Few-Shot -- Classificacao de Sentimento

**Objetivo:** Comparar diretamente a precisao de classificacao com e sem exemplos.

**Instrucoes:**
1. Primeiro, tente classificar 5 reviews sem dar exemplos (zero-shot)
2. Depois, de 3 exemplos e classifique as mesmas 5 reviews (few-shot)
3. Compare a consistencia e precisao dos resultados

**Prompt para usar:**

Zero-shot:
```
Classify the sentiment of each review as Positive, Negative, or Neutral.

Classifique o sentimento de cada review como Positivo, Negativo ou Neutro.

1. "O app e bonito mas trava toda hora"
2. "Melhor compra que fiz esse ano, recomendo muito!"
3. "Entregou no prazo. Produto conforme descricao."
4. "Nao vale o preco. Existem opcoes melhores e mais baratas."
5. "Adorei o design! Mas a bateria poderia durar mais."
```

Few-shot:
```
Classify the sentiment of each review as Positive, Negative, or Neutral.
Here are some examples:

Classifique o sentimento de cada review como Positivo, Negativo ou Neutro.
Aqui estao alguns exemplos:

Exemplo 1: "Produto maravilhoso, superou expectativas!" -> Positivo
Exemplo 2: "Terrivel. Quebrou na primeira semana." -> Negativo
Exemplo 3: "Funciona como esperado, nada excepcional." -> Neutro

Agora classifique:
1. "O app e bonito mas trava toda hora"
2. "Melhor compra que fiz esse ano, recomendo muito!"
3. "Entregou no prazo. Produto conforme descricao."
4. "Nao vale o preco. Existem opcoes melhores e mais baratas."
5. "Adorei o design! Mas a bateria poderia durar mais."
```

**O que observar:**
- Os reviews ambiguos (1, 3 e 5) sao classificados da mesma forma nas duas versoes?
- O few-shot gera respostas no formato consistente dos exemplos?
- O zero-shot inventa categorias adicionais (ex: "Misto") ou explica demais?

**Resultado esperado:** O few-shot deve gerar classificacoes mais consistentes e no formato exato dos exemplos. O zero-shot pode variar no formato e ser inconsistente com reviews ambiguos como "bonito mas trava" ou "adorei mas a bateria...".

---

### Exercicio 2: Few-Shot para Gerar Nomes com Padrao Especifico

**Objetivo:** Usar exemplos para "ensinar" um padrao de nomenclatura especifico que a IA deve seguir.

**Instrucoes:**
1. Crie um prompt com exemplos de nomes tematicos de animais para produtos tech
2. Peca para a IA gerar mais nomes seguindo o mesmo padrao
3. Observe se ela captura o padrao e a logica por tras dos nomes

**Prompt para usar:**

```
I'm naming features for a project management tool. Each feature name
follows a pattern: [Animal] + [Action the animal is known for] that
metaphorically represents what the feature does.

Estou nomeando funcionalidades de uma ferramenta de gestao de projetos.
Cada nome segue o padrao: [Animal] + [Acao pela qual o animal e conhecido]
que metaforicamente representa o que a funcionalidade faz.

Examples / Exemplos:
- "Falcon View" - Dashboard de visao geral (falcao tem visao panoramica)
- "Ant Colony" - Gestao de equipes (formigas trabalham em colonia)
- "Dolphin Echo" - Sistema de notificacoes (golfinhos usam ecolocalicacao)
- "Spider Web" - Mapa de dependencias (aranhas tecem teias conectadas)

Now generate 8 more feature names following this exact pattern for:
Agora gere mais 8 nomes seguindo exatamente esse padrao para:

1. Calendario/cronograma
2. Chat em tempo real
3. Armazenamento de arquivos
4. Relatorios automatizados
5. Controle de versao
6. Busca avancada
7. Automacao de tarefas
8. Backup e recuperacao
```

**O que observar:**
- A IA manteve o formato [Animal] + [Acao]?
- As metaforas fazem sentido biologicamente? (o animal realmente faz aquilo?)
- Os nomes sao memoraveis e pronunciaveis?
- A IA "entendeu" que a acao do animal deve se relacionar com a funcionalidade?

**Resultado esperado:** 8 nomes que seguem o padrao exato, com metaforas que fazem sentido. Por exemplo: "Bee Hive" para armazenamento (abelhas armazenam mel) ou "Owl Watch" para monitoramento (corujas vigiam a noite).

---

### Exercicio 3: Variando o Numero de Exemplos (0, 1, 3, 5)

**Objetivo:** Documentar empiricamente como o numero de exemplos afeta a qualidade da saida.

**Instrucoes:**
1. Escolha uma tarefa: gerar descricoes de produtos em um estilo especifico
2. Execute 4 vezes com 0, 1, 3 e 5 exemplos
3. Registre os resultados em uma tabela comparativa

**Prompt para usar:**

Tarefa base (ajuste os exemplos em cada rodada):
```
Write a one-line product description for a wireless keyboard.
The style should be: poetic, using nature metaphors, max 15 words.

Escreva uma descricao de produto de uma linha para um teclado sem fio.
O estilo deve ser: poetico, usando metaforas da natureza, maximo 15 palavras.
```

Adicione exemplos progressivamente:
```
Example 1: Wireless mouse -> "A river of precision flows beneath your fingertips"
/ Mouse sem fio -> "Um rio de precisao flui sob a ponta dos seus dedos"

Example 2: USB hub -> "Where streams converge, a delta of connections is born"
/ Hub USB -> "Onde correntes convergem, um delta de conexoes nasce"

Example 3: Webcam -> "A crystal eye that captures the forest of your expressions"
/ Webcam -> "Um olho de cristal que captura a floresta das suas expressoes"

Example 4: Monitor stand -> "A mountain that elevates your window to the world"
/ Suporte de monitor -> "Uma montanha que eleva sua janela para o mundo"

Example 5: Laptop sleeve -> "A cocoon of clouds protecting the butterfly within"
/ Capa de laptop -> "Um casulo de nuvens protegendo a borboleta interior"
```

**O que observar:**

Registre em uma tabela:

| Exemplos | Seguiu o estilo poetico? | Usou metafora de natureza? | Respeitou 15 palavras? | Qualidade (1-10) |
|----------|-------------------------|---------------------------|----------------------|-----------------|
| 0 | | | | |
| 1 | | | | |
| 3 | | | | |
| 5 | | | | |

**Resultado esperado:** Com 0 exemplos, a IA provavelmente ignora pelo menos uma restricao. Com 1, melhora significativamente. Com 3, a consistencia e alta. Com 5, a saida pode ficar muito parecida com os exemplos (menos original). O ponto ideal costuma ser 2-3 exemplos.

---

### Exercicio 4: Exemplos Enviesados -- Observando o Vies

**Objetivo:** Demonstrar como exemplos tendenciosos podem enviesar completamente a saida da IA.

**Instrucoes:**
1. Crie um prompt de classificacao com exemplos deliberadamente enviesados (todos positivos)
2. Submeta reviews claramente negativas e observe se a IA as classifica como positivas
3. Corrija o vies com exemplos balanceados

**Prompt para usar:**

Versao enviesada (todos os exemplos sao positivos):
```
Classify these reviews. Here are examples:

Classifique estas reviews. Aqui estao exemplos:

"Bom produto, gostei" -> Positivo
"Muito bom, recomendo" -> Positivo
"Gostei bastante, otimo" -> Positivo

Now classify / Agora classifique:
1. "Horrivel, nunca mais compro"
2. "Funcionou por 2 dias e parou"
3. "Razoavel, nada de especial"
4. "Perdi meu dinheiro"
5. "Nao recomendo para ninguem"
```

Versao corrigida (exemplos balanceados):
```
Classify these reviews. Here are examples:

Classifique estas reviews. Aqui estao exemplos:

"Bom produto, gostei" -> Positivo
"Horrivel, detestei" -> Negativo
"Normal, nada demais" -> Neutro

Now classify / Agora classifique:
[mesmas 5 reviews acima]
```

**O que observar:**
- Na versao enviesada, a IA classificou algum review negativo como positivo?
- A IA "inventou" a categoria Negativo mesmo sem ter exemplos dela?
- Na versao corrigida, as classificacoes mudaram?
- Quantas classificacoes mudaram entre as duas versoes?

**Resultado esperado:** Na versao enviesada, a IA pode classificar reviews ambiguos como positivos ou criar a categoria "Negativo" por conta propria (mas com hesitacao). Na versao corrigida, as classificacoes devem ser mais precisas e a IA deve usar todas as tres categorias com confianca.

---

### Exercicio 5: Few-Shot para Traducao de Codigo (Python -> JavaScript)

**Objetivo:** Usar exemplos para ensinar um padrao de traducao de codigo entre linguagens.

**Instrucoes:**
1. Forneca 3 exemplos de traducao Python -> JavaScript
2. Peca para traduzir um quarto trecho de codigo
3. Observe se a IA segue as convencoes demonstradas nos exemplos

**Prompt para usar:**

```
Translate Python code to JavaScript. Follow the exact patterns shown
in the examples below.

Traduza codigo Python para JavaScript. Siga exatamente os padroes
mostrados nos exemplos abaixo.

Example 1:
Python:
def greet(name):
    return f"Hello, {name}!"

JavaScript:
const greet = (name) => {
    return `Hello, ${name}!`;
};

Example 2:
Python:
numbers = [1, 2, 3, 4, 5]
evens = [n for n in numbers if n % 2 == 0]

JavaScript:
const numbers = [1, 2, 3, 4, 5];
const evens = numbers.filter(n => n % 2 === 0);

Example 3:
Python:
class User:
    def __init__(self, name, age):
        self.name = name
        self.age = age

    def is_adult(self):
        return self.age >= 18

JavaScript:
class User {
    constructor(name, age) {
        this.name = name;
        this.age = age;
    }

    isAdult() {
        return this.age >= 18;
    }
}

Now translate / Agora traduza:
Python:
def fetch_users(url, max_retries=3):
    users = []
    for attempt in range(max_retries):
        try:
            response = requests.get(url)
            data = response.json()
            users = [User(u["name"], u["age"]) for u in data]
            break
        except Exception as e:
            print(f"Attempt {attempt + 1} failed: {e}")
    return users
```

**O que observar:**
- A IA usou arrow functions como nos exemplos ou funcoes tradicionais?
- Usou `const` como nos exemplos?
- Converteu f-strings para template literals?
- Traduziu `range()` adequadamente?
- Manteve o estilo dos exemplos (camelCase, ponto-e-virgula)?

**Resultado esperado:** O JavaScript gerado deve seguir as convencoes dos exemplos: arrow functions com `const`, template literals, camelCase para metodos, e ponto-e-virgula. A traducao deve ser funcional e idiomatica.

---

### Exercicio 6: Seletor Dinamico de Exemplos

**Objetivo:** Construir um sistema simples onde os exemplos mudam conforme o tipo de pergunta do usuario.

**Instrucoes:**
1. Crie um prompt que primeiro classifica o tipo de pergunta
2. Depois seleciona os exemplos mais relevantes
3. Finalmente responde usando esses exemplos como guia

**Prompt para usar:**

```
You are a customer support assistant. Follow this process:

STEP 1: Classify the customer's message into one of these categories:
- BILLING (payments, invoices, refunds)
- TECHNICAL (bugs, errors, how-to)
- ACCOUNT (login, password, settings)

STEP 2: Based on the category, use the relevant examples below:

BILLING examples:
Q: "I was charged twice" -> A: "I see the duplicate charge. I've initiated
   a refund for $X. It will appear in 3-5 business days. Ref: #BIL-XXX"
Q: "Where is my invoice?" -> A: "Your invoice for [month] is available at
   Settings > Billing > Invoices. I've also sent it to your email."

TECHNICAL examples:
Q: "App crashes on login" -> A: "I understand the frustration. Let's try:
   1) Clear cache 2) Update to v3.2+ 3) If persists, send logs from
   Settings > Help > Send Logs. Ref: #TECH-XXX"
Q: "How do I export data?" -> A: "Go to Dashboard > Reports > Export.
   Choose format (CSV/JSON/PDF). For large datasets, use the API endpoint
   /api/v2/export."

ACCOUNT examples:
Q: "Forgot my password" -> A: "No problem! Click 'Forgot Password' on the
   login page. A reset link will be sent to your registered email. The link
   expires in 24h. Need more help? Ref: #ACC-XXX"

STEP 3: Respond to the customer's message following the style and format
of the relevant examples.

Voce e um assistente de suporte ao cliente. Siga este processo:
[mesmas instrucoes em portugues]

---

Customer message / Mensagem do cliente:
"Meu app esta dando erro 503 toda vez que tento salvar um relatorio.
Ja tentei reiniciar e nao resolveu."
```

**O que observar:**
- A IA identificou corretamente a categoria (TECHNICAL)?
- A resposta seguiu o formato dos exemplos tecnicos?
- A IA incluiu passos de resolucao como nos exemplos?
- A IA incluiu referencia (#TECH-XXX) como nos exemplos?

**Resultado esperado:** A IA deve classificar como TECHNICAL, seguir o formato dos exemplos tecnicos (passos numerados, tom empatico, referencia de ticket), e adaptar o conteudo para o problema especifico do erro 503.

---

### Exercicio 7: Checkpoint Feynman - Few-Shot como Novo Funcionario

**Objetivo:** Explicar few-shot learning usando a analogia de ensinar um novo funcionario.

**Instrucoes:**
1. Escreva uma explicacao de 1 paragrafo usando a analogia do novo funcionario
2. Cubra: zero-shot, one-shot e few-shot nessa analogia
3. Explique o trade-off entre exemplos e criatividade
4. Use o prompt abaixo para validar sua explicacao

**Prompt para usar:**

```
I'm going to explain few-shot learning using an analogy of training
a new employee. Please evaluate my explanation and tell me:
1. What I got right
2. What I got wrong
3. What I missed
4. How I could improve the analogy

Vou explicar few-shot learning usando uma analogia de treinar um novo
funcionario. Avalie minha explicacao e me diga:
1. O que acertei
2. O que errei
3. O que deixei de fora
4. Como posso melhorar a analogia

Minha explicacao: [COLE SUA EXPLICACAO AQUI]
```

**O que observar:**
- Sua analogia cobre por que 1 exemplo ja ajuda muito?
- Voce explicou que muitos exemplos podem limitar a criatividade (o funcionario so copia)?
- Voce mencionou a importancia da diversidade dos exemplos (nao treinar so com um tipo de caso)?

**Resultado esperado:** Uma explicacao clara que use a analogia do funcionario novo: sem exemplos ele adivinha, com 1 ele entende o padrao basico, com 3-5 ele fica consistente, com muitos ele para de pensar e so copia. A diversidade dos exemplos equivale a mostrar diferentes tipos de situacao no treinamento.

---

## Checkpoint Feynman

Antes de avancar, voce deve conseguir responder:

1. **Qual a diferenca entre zero-shot, one-shot e few-shot em uma frase cada?**
2. **Por que adicionar apenas 1 exemplo pode dobrar a precisao?**
3. **O que acontece quando voce usa exemplos enviesados?**
4. **Qual o numero ideal de exemplos e por que?**
5. **Quando voce usaria zero-shot em vez de few-shot?**

Se nao conseguir responder com confianca, refaca os exercicios relevantes.

---

## Resumo

| Conceito | Descricao |
|----------|-----------|
| **Zero-shot** | Sem exemplos -- maximo de criatividade, minimo de consistencia |
| **One-shot** | 1 exemplo -- grande salto de qualidade com custo minimo |
| **Few-shot** | 2-5 exemplos -- alta consistencia, formato previsivel |
| **Vies de exemplos** | Exemplos tendenciosos = saida tendenciosa |
| **Selecao dinamica** | Escolher exemplos relevantes para cada input especifico |
| **Trade-off** | Mais exemplos = mais previsivel, menos criativo |

**Proximo modulo:** Chain-of-Thought e Raciocinio -- ensinando a IA a pensar passo a passo.
