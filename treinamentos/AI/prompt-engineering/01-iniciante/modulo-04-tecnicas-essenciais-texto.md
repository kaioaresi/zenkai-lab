# Modulo 04 - Tecnicas Essenciais de Texto

> Analogia Feynman: Um LLM e como um tradutor universal que nao traduz apenas idiomas, mas tambem traduz complexidade. Ele pode pegar um texto de fisica quantica e "traduzir" para linguagem de crianca, pegar um texto formal e "traduzir" para informal, ou pegar um sentimento vago e "traduzir" para uma classificacao precisa. Dominar essas traducoes e a essencia da engenharia de prompt para texto.

---

## Teoria (30%)

### Tecnica "Explain Like I'm 5" (ELI5)

A tecnica ELI5 pede ao LLM para simplificar conceitos complexos ao maximo. Funciona porque forca o modelo a:
- Eliminar jargao tecnico
- Usar analogias do cotidiano
- Reduzir a complexidade mantendo a essencia

Essa tecnica e a aplicacao direta do metodo Feynman: se voce nao consegue explicar de forma simples, voce nao entendeu de verdade.

**Niveis de simplificacao:**
- "Explique para um PhD" → maximo detalhe tecnico
- "Explique para um universitario" → conceitos com algum jargao
- "Explique para um adolescente" → analogias simples
- "Explique para uma crianca de 5 anos" → analogias do dia a dia, sem jargao

### Traducao Universal com LLMs

LLMs nao sao apenas tradutores de idiomas. Eles fazem **traducao de registro** (formal ↔ informal), **traducao de complexidade** (tecnico ↔ leigo) e **traducao de formato** (prosa ↔ bullet points).

Voce pode encadear traducoes:
```
Texto simples PT → Texto complexo PT → Texto complexo ES → Texto simples EN
```

Cada etapa da cadeia revela como o LLM interpreta e transforma informacao.

### Text Style Unbundling (Desmontagem de Estilo)

Essa tecnica consiste em pedir ao LLM para **analisar as caracteristicas de estilo** de um texto e depois **replicar essas caracteristicas** em um novo texto.

O processo:
1. Forneca um texto de referencia
2. Peca ao LLM para identificar as features (tom, vocabulario, estrutura, ritmo, figuras de linguagem)
3. Peca para gerar novo texto com as mesmas features

Isso e util para: ghostwriting, consistencia de marca, analise literaria, treinamento de escrita.

### Ask for Context Pattern (Pedir Contexto)

Em vez de tentar criar o prompt perfeito de primeira, peca ao LLM para perguntar o que ele precisa saber:

**Antes (prompt incompleto):**
```
Devo usar MongoDB ou PostgreSQL?
```

**Depois (com ask for context):**
```
Preciso decidir entre MongoDB e PostgreSQL para um novo projeto.
Antes de me dar uma recomendacao, me faca 5 perguntas sobre meu
projeto que voce precisa saber para dar a melhor resposta.
```

O LLM vai perguntar sobre volume de dados, tipo de queries, necessidade de transacoes, equipe, etc. - coisas que voce talvez nao pensasse em mencionar.

### Estrategias de Sumarizacao

Sumarizacao e uma das tarefas mais comuns com LLMs. Estrategias:

1. **Sumarizacao direta:** "Resuma em X palavras"
2. **Sumarizacao progressiva:** 500 → 200 → 50 → 1 frase (cada etapa comprime mais)
3. **Sumarizacao por aspecto:** "Resuma apenas os pontos financeiros"
4. **Sumarizacao para contexto:** Quando um texto e maior que a janela de contexto, voce divide em partes, resume cada parte e depois resume os resumos

A sumarizacao progressiva e especialmente poderosa porque forca priorizacao: o que e realmente essencial?

### Chunking de Texto

Quando um texto e grande demais para processar de uma vez, voce precisa dividir em pedacos (chunks). Metodos:

1. **Por sentenca:** Cada frase e um chunk. Simples mas pode perder contexto.
2. **Sliding window (janela deslizante):** Chunks com sobreposicao. Chunk 1 = frases 1-5, Chunk 2 = frases 3-8, etc. Mantem contexto entre chunks.
3. **Por tokens:** Usa a biblioteca `tiktoken` para contar tokens reais e dividir em chunks de tamanho exato.
4. **Semantico:** Agrupa frases por similaridade de significado (mais avancado).

```python
import tiktoken

def contar_tokens(texto: str, modelo: str = "gpt-4") -> int:
    """Conta tokens de um texto para um modelo especifico."""
    enc = tiktoken.encoding_for_model(modelo)
    return len(enc.encode(texto))

def chunkar_por_tokens(texto: str, max_tokens: int = 500) -> list[str]:
    """Divide texto em chunks de no maximo max_tokens."""
    enc = tiktoken.encoding_for_model("gpt-4")
    tokens = enc.encode(texto)
    chunks = []
    for i in range(0, len(tokens), max_tokens):
        chunk_tokens = tokens[i:i + max_tokens]
        chunks.append(enc.decode(chunk_tokens))
    return chunks
```

### Analise de Sentimento

LLMs sao excelentes para classificar o sentimento de textos:
- **Positivo / Negativo / Neutro** (classificacao basica)
- **Escala numerica** (1-5 estrelas, -1.0 a 1.0)
- **Emocoes especificas** (alegria, raiva, tristeza, surpresa, medo)
- **Aspectos** (o produto e bom, mas o atendimento e ruim)

A chave e dar criterios claros e exemplos no prompt.

### Tokenizacao e Encodings

**O que e tokenizacao?** O processo de quebrar texto em tokens que o LLM entende.

**Exemplo com a palavra "apple":**
- Tokenizacao por palavra: ["apple"] → 1 token
- Tokenizacao por caractere: ["a", "p", "p", "l", "e"] → 5 tokens
- **BPE (Byte-Pair Encoding):** O metodo real usado pelos LLMs

**Como BPE funciona (simplificado):**
1. Comeca com caracteres individuais: ["a", "p", "p", "l", "e"]
2. Encontra o par mais frequente no corpus de treino: "p" + "p" → "pp"
3. Substitui: ["a", "pp", "l", "e"]
4. Proximo par mais frequente: "pp" + "l" → "ppl"
5. Substitui: ["a", "ppl", "e"]
6. Proximo: "a" + "ppl" → "appl"
7. Substitui: ["appl", "e"]
8. Final: "appl" + "e" → "apple"

Para palavras comuns como "apple", o resultado final geralmente e 1 token. Para palavras raras como "desoxirribonucleico", serao varios tokens.

**Por que isso importa?**
- Palavras comuns = poucos tokens = mais barato
- Palavras raras = muitos tokens = mais caro
- Idiomas nao-ingleses geralmente usam mais tokens (portugues usa ~1.3x mais que ingles)

---

## Pratica (70%)

### Exercicio 1: ELI5 - Simplificando Textos Academicos

**Objetivo:** Dominar a tecnica de simplificacao progressiva usando ELI5.

**Instrucoes:**
1. Copie um resumo academico complexo (ou use o exemplo abaixo)
2. Peca ao LLM para simplificar em niveis progressivos
3. Avalie se a essencia foi preservada

**Prompt para usar:**
```
Texto original (resumo academico):
"A arquitetura Transformer, proposta por Vaswani et al. (2017),
revolucionou o processamento de linguagem natural ao introduzir o
mecanismo de self-attention, que permite ao modelo ponderar a
relevancia de cada token em relacao a todos os outros tokens da
sequencia de entrada, eliminando a necessidade de recorrencia
sequencial e possibilitando paralelizacao massiva durante o treinamento."

Simplifique este texto em 4 niveis:

Nivel 1 - Para um estudante de pos-graduacao em computacao:
(mantenha termos tecnicos, reduza jargao desnecessario)

Nivel 2 - Para um estudante universitario de humanas:
(elimine termos tecnicos, use analogias)

Nivel 3 - Para um adolescente de 15 anos:
(use linguagem do dia a dia, analogias de redes sociais/jogos)

Nivel 4 - ELI5 (para uma crianca de 5 anos):
(use analogias de brinquedos, escola, familia)

Para cada nivel, limite a 2-3 frases.

/ Original text (academic abstract):
"The Transformer architecture, proposed by Vaswani et al. (2017),
revolutionized natural language processing by introducing the
self-attention mechanism, which allows the model to weigh the
relevance of each token relative to all other tokens in the input
sequence, eliminating the need for sequential recurrence and enabling
massive parallelization during training."

Simplify this text at 4 levels:
[same 4 levels in English]
For each level, limit to 2-3 sentences.
```

**O que observar:**
- Em qual nivel a informacao tecnica comeca a se perder?
- As analogias sao precisas ou sacrificam exatidao?
- O nivel ELI5 ainda transmite a ideia central?

**Resultado esperado:** Cada nivel deve ser progressivamente mais simples. O nivel 4 (ELI5) deve usar algo como "e como quando voce esta lendo uma historia e olha para todas as palavras ao mesmo tempo para entender o que cada uma quer dizer".

---

### Exercicio 2: Cadeia de Traducao

**Objetivo:** Entender como LLMs transformam texto atraves de multiplas traducoes e registros.

**Instrucoes:**
1. Comece com um texto simples em portugues
2. Transforme em sequencia, observando como o conteudo muda

**Prompt para usar (execute cada etapa e use a saida como entrada da proxima):**

Etapa 1 - Texto simples PT:
```
Texto original: "O cafe da manha e importante porque da energia
pro corpo funcionar de manha. Sem comer, a gente fica cansado e
nao consegue pensar direito."

Reescreva este texto em linguagem academica formal, como se fosse
um trecho de um artigo cientifico de nutricao. Mantenha em portugues.

/ Original text: "Breakfast is important because it gives energy
for the body to function in the morning. Without eating, we get
tired and can't think straight."

Rewrite in formal academic language, as if from a nutrition
scientific paper. Keep in Portuguese.
```

Etapa 2 - Traduzir para espanhol (mantenha o tom academico):
```
Traduza o texto academico gerado para espanhol, mantendo o tom formal:
[COLE A SAIDA DA ETAPA 1]

/ Translate the generated academic text to Spanish, keeping the formal tone:
[PASTE STEP 1 OUTPUT]
```

Etapa 3 - Simplificar em ingles:
```
Traduza este texto para ingles e simplifique para linguagem informal,
como se estivesse explicando para um amigo no WhatsApp:
[COLE A SAIDA DA ETAPA 2]

/ Translate to English and simplify to informal language, as if
explaining to a friend on WhatsApp:
[PASTE STEP 2 OUTPUT]
```

Etapa 4 - Compare:
```
Compare o texto original em portugues com a versao final em ingles.
O significado central foi preservado? O que mudou? O que se perdeu?

Texto original PT: "O cafe da manha e importante porque da energia
pro corpo funcionar de manha."

Texto final EN: [COLE A SAIDA DA ETAPA 3]

/ Compare the original Portuguese text with the final English version.
Was the core meaning preserved? What changed? What was lost?
```

**O que observar:**
- A essencia sobreviveu a 3 transformacoes?
- O que se ganha e perde em cada transformacao?
- O "jogo do telefone" com LLMs preserva mais ou menos informacao do que entre humanos?

**Resultado esperado:** O significado central ("cafe da manha da energia") deve sobreviver, mas detalhes e nuances mudam. E um excelente exercicio para entender os limites da transformacao de texto.

---

### Exercicio 3: Text Style Unbundling

**Objetivo:** Extrair as caracteristicas de estilo de um texto e usa-las para gerar novo conteudo.

**Instrucoes:**
1. Forneca um texto com estilo marcante
2. Peca ao LLM para analisar o estilo
3. Peca para gerar novo texto com o mesmo estilo

**Prompt para usar - Etapa 1 (analise):**
```
Analise as caracteristicas de estilo do texto abaixo. Identifique:
1. Tom (formal, informal, ironico, etc.)
2. Vocabulario (simples, rebuscado, tecnico, coloquial)
3. Estrutura das frases (curtas, longas, fragmentadas)
4. Figuras de linguagem usadas
5. Ritmo (rapido, lento, variado)
6. Publico-alvo implicito
7. Recursos estilisticos (repeticao, perguntas retoricas, listas, etc.)

Texto:
"Sabe aquela sensacao de abrir a geladeira e nao ter nada? Pois e.
Programar sem saber logica e igual. Voce fica ali, olhando pro codigo,
com fome de solucao, mas a geladeira ta vazia. A logica e o supermercado
da programacao. Sem ir la primeiro, nao tem milagre. Nao tem framework
que salve. Nao tem Stack Overflow que resolva. E logica. Ponto."

Liste cada caracteristica de forma objetiva.

/ Analyze the style characteristics of the text below. Identify:
[same 7 items in English]
```

**Prompt para usar - Etapa 2 (replicacao):**
```
Usando EXATAMENTE as mesmas caracteristicas de estilo que voce
identificou acima, escreva um novo texto sobre o tema:
"Por que e importante aprender ingles na area de tecnologia"

O texto deve ter tamanho similar ao original (5-8 frases).
Mantenha o tom, vocabulario, ritmo e recursos estilisticos identicos.

/ Using EXACTLY the same style characteristics you identified above,
write a new text about the topic:
"Why it's important to learn English in the tech field"

The text should be similar in length (5-8 sentences).
Keep the tone, vocabulary, rhythm and stylistic resources identical.
```

**O que observar:**
- O novo texto realmente "soa" como o original?
- Quais features foram mais faceis de replicar (tom, estrutura)?
- Quais features o LLM teve mais dificuldade?

**Resultado esperado:** O novo texto deve manter o tom coloquial, frases curtas e impactantes, analogias do cotidiano e o ritmo de repeticao. Esse exercicio e a base para ghostwriting e consistencia de marca.

---

### Exercicio 4: Ask for Context Pattern

**Objetivo:** Aprender a fazer o LLM pedir as informacoes que ele precisa antes de responder.

**Instrucoes:**
1. Faca uma pergunta vaga
2. Depois, use o padrao "ask for context"
3. Compare a qualidade das respostas

**Prompt para usar - Versao Vaga:**
```
Devo usar MongoDB ou PostgreSQL?
/ Should I use MongoDB or PostgreSQL?
```

**Prompt para usar - Versao Ask for Context:**
```
Preciso decidir entre MongoDB e PostgreSQL para um novo projeto.

Antes de me dar uma recomendacao:
1. Me faca as 5 perguntas mais importantes sobre meu projeto que
   voce precisa saber para dar a melhor recomendacao
2. Para cada pergunta, explique por que ela e relevante para a decisao
3. Para cada pergunta, de 2-3 opcoes de resposta comuns

Depois que eu responder, me de uma recomendacao fundamentada.

/ I need to decide between MongoDB and PostgreSQL for a new project.

Before giving me a recommendation:
1. Ask me the 5 most important questions about my project that
   you need to know to give the best recommendation
2. For each question, explain why it's relevant to the decision
3. For each question, give 2-3 common answer options

After I answer, give me a well-founded recommendation.
```

**O que observar:**
- As perguntas do LLM revelaram aspectos que voce nao tinha pensado?
- A recomendacao final (apos responder as perguntas) e mais personalizada?
- Compare com a resposta da versao vaga - qual e mais util?

**Resultado esperado:** A versao vaga dara uma resposta generica tipo "depende do caso de uso". A versao com ask for context vai perguntar sobre tipo de dados, volume, necessidade de transacoes ACID, experiencia da equipe, etc. - e depois dar uma recomendacao especifica.

---

### Exercicio 5: Sumarizacao Progressiva

**Objetivo:** Dominar a tecnica de compressao progressiva de texto.

**Instrucoes:**
1. Use um texto longo (artigo, noticia, ou gere um)
2. Comprima em etapas progressivas
3. Observe o que sobrevive a cada compressao

**Prompt para usar:**
```
Primeiro, gere um texto de aproximadamente 500 palavras sobre
"A historia e o impacto da inteligencia artificial na medicina".
Inclua dados, exemplos concretos e previsoes futuras.

Depois, faca sumarizacao progressiva:

Etapa 1: Resuma em ~200 palavras (mantenha os pontos mais importantes)
Etapa 2: Resuma a Etapa 1 em ~50 palavras (so o essencial)
Etapa 3: Resuma a Etapa 2 em exatamente 1 frase
Etapa 4: Resuma a Etapa 3 em exatamente 3 palavras

Para cada etapa, indique o que foi cortado e por que.

/ First, generate a ~500 word text about "The history and impact
of artificial intelligence in medicine". Include data, concrete
examples and future predictions.

Then, do progressive summarization:

Step 1: Summarize in ~200 words (keep the most important points)
Step 2: Summarize Step 1 in ~50 words (only the essential)
Step 3: Summarize Step 2 in exactly 1 sentence
Step 4: Summarize Step 3 in exactly 3 words

For each step, indicate what was cut and why.
```

**O que observar:**
- O que sobrevive ate o final? (geralmente: sujeito + acao principal)
- A frase unica (Etapa 3) captura a essencia do texto de 500 palavras?
- As 3 palavras (Etapa 4) ainda fazem sentido?

**Resultado esperado:** Algo como: 500 palavras → 200 palavras (detalhes cortados) → 50 palavras (exemplos cortados) → 1 frase (contexto cortado) → 3 palavras ("IA transforma medicina"). Esse exercicio ensina priorizacao de informacao.

---

### Exercicio 6: Analise de Sentimento em Escala

**Objetivo:** Usar LLMs para classificar sentimento de multiplos textos de forma estruturada.

**Instrucoes:**
1. Forneca 10 avaliacoes de produtos
2. Peca classificacao estruturada
3. Valide a consistencia

**Prompt para usar:**
```
Classifique o sentimento das 10 avaliacoes de produto abaixo.

Para cada avaliacao, retorne em formato de tabela:
| # | Sentimento | Confianca | Aspecto Principal | Resumo (5 palavras) |

Sentimento: POSITIVO, NEGATIVO ou NEUTRO
Confianca: ALTA, MEDIA ou BAIXA
Aspecto Principal: o que mais influenciou o sentimento

Avaliacoes:
1. "Produto excelente! Chegou antes do prazo e funciona perfeitamente."
2. "Nao recomendo. Quebrou depois de 2 semanas de uso."
3. "O produto e ok, faz o que promete mas nada de especial."
4. "Amei a embalagem, mas o produto em si e medio."
5. "Pessimo atendimento ao cliente, mas o produto e bom."
6. "Melhor compra que fiz esse ano, sem duvida!"
7. "Veio com defeito, pedi troca e resolveram rapido."
8. "Pelo preco, esperava mais qualidade."
9. "Uso ha 6 meses sem nenhum problema. Recomendo."
10. "Bonito mas fragil. Caiu uma vez e ja trincou."

/ Classify the sentiment of the 10 product reviews below.

For each review, return in table format:
| # | Sentiment | Confidence | Main Aspect | Summary (5 words) |

Sentiment: POSITIVE, NEGATIVE or NEUTRAL
Confidence: HIGH, MEDIUM or LOW
Main Aspect: what most influenced the sentiment

Reviews:
[same reviews translated to English]
```

**O que observar:**
- As avaliacoes mistas (4, 5, 7) foram classificadas como que?
- A confianca reflete a ambiguidade do texto?
- O aspecto principal faz sentido?

**Resultado esperado:** Avaliacoes claras (1, 2, 6) devem ter confianca ALTA. Avaliacoes mistas (4, 5, 7) devem ter confianca MEDIA ou classificacao NEUTRO. O aspecto principal deve identificar o tema dominante (produto, atendimento, preco, durabilidade).

---

### Exercicio 7: Feynman - Explique Tokenizacao com BPE

**Objetivo:** Consolidar o entendimento de tokenizacao usando o metodo Feynman.

**Instrucoes:**
1. Sem consultar o material, explique tokenizacao e BPE
2. Use a palavra "apple" como exemplo
3. Peca ao LLM para avaliar

**Prompt para usar (avaliacao):**
```
Estou aprendendo sobre tokenizacao e BPE (Byte-Pair Encoding).
Escrevi uma explicacao usando a palavra "apple" como exemplo.

Avalie minha explicacao de 1 a 10 em:
- Clareza: Uma pessoa nao-tecnica entenderia?
- Precisao tecnica: O processo de BPE esta correto?
- Completude: Cobri os pontos essenciais?

Minha explicacao:
[COLE SUA EXPLICACAO AQUI]

Apos avaliar, corrija qualquer erro e sugira melhorias.

Tambem, me mostre como as seguintes palavras seriam tokenizadas
de forma diferente e por que:
- "apple" (palavra comum em ingles)
- "maca" (palavra comum em portugues)
- "desoxirribonucleico" (palavra rara e longa)
- "ChatGPT" (neologismo tecnico)

/ I'm learning about tokenization and BPE (Byte-Pair Encoding).
I wrote an explanation using the word "apple" as an example.

Rate my explanation from 1 to 10 on:
- Clarity: Would a non-technical person understand?
- Technical accuracy: Is the BPE process correct?
- Completeness: Did I cover the essential points?

My explanation:
[PASTE YOUR EXPLANATION HERE]

After evaluating, correct any errors and suggest improvements.

Also, show me how the following words would be tokenized
differently and why:
- "apple" (common English word)
- "maca" (common Portuguese word)
- "desoxirribonucleico" (rare, long word)
- "ChatGPT" (technical neologism)
```

**O que observar:**
- Voce conseguiu explicar BPE sem consultar o material?
- A diferenca de tokenizacao entre ingles e portugues ficou clara?
- Por que palavras raras custam mais tokens?

**Resultado esperado:** Voce deve entender que BPE e um algoritmo que comeca com caracteres individuais e vai agrupando os pares mais frequentes. Palavras comuns em ingles viram 1 token. Palavras em portugues e palavras raras sao quebradas em mais tokens, custando mais.

---

## Checkpoint Feynman

Antes de avancar para o proximo modulo, responda SEM consultar o material:

1. **O que e a tecnica ELI5 e por que ela e util alem de simplificar texto?** (Dica: pense no metodo Feynman)
2. **O que e Text Style Unbundling e como voce usaria na pratica?** (Dica: pense em ghostwriting)
3. **Por que o padrao "ask for context" gera respostas melhores do que tentar criar o prompt perfeito de primeira?** (Dica: pense no que voce nao sabe que nao sabe)
4. **Qual a diferenca entre tokenizacao por palavra e BPE?** (Dica: pense na palavra "desoxirribonucleico")

Se nao conseguiu responder com confianca, releia o modulo antes de prosseguir.

### Gabarito Resumido

> Tente responder antes de ler.

<details>
<summary>Clique para ver as respostas de referencia</summary>

1. **ELI5 (Explain Like I'm 5)** e a tecnica de pedir ao LLM para simplificar conceitos complexos ao maximo, usando analogias do cotidiano. E util **alem de simplificar** porque aplica o metodo Feynman: se voce (ou o LLM) nao consegue explicar algo de forma simples, o conceito nao esta realmente claro. Funciona como teste de compreensao e como ferramenta pedagogica.

2. **Text Style Unbundling** e decompor as caracteristicas de estilo de um texto (tom, vocabulario, estrutura, ritmo, figuras de linguagem) e depois usar essas features para gerar novo conteudo com o mesmo estilo. Na pratica, e a base para ghostwriting (escrever no estilo de outra pessoa), consistencia de marca (manter a mesma "voz" em todos os textos) e analise literaria.

3. **"Ask for context"** gera respostas melhores porque resolve o problema do "nao saber o que nao sabe". Em vez de tentar criar o prompt perfeito de primeira (adivinhando quais informacoes sao relevantes), voce pede ao LLM para fazer perguntas de clarificacao. O LLM conhece os fatores relevantes para a decisao e vai perguntar coisas que voce talvez nao pensasse em mencionar.

4. **Tokenizacao por palavra** trata cada palavra como um token unico. **BPE (Byte-Pair Encoding)** comeca com caracteres individuais e vai agrupando os pares mais frequentes do corpus de treino. Resultado: palavras comuns como "apple" viram 1 token, mas palavras raras como "desoxirribonucleico" sao quebradas em muitos sub-tokens. BPE e mais eficiente porque equilibra vocabulario finito com capacidade de representar qualquer palavra.

</details>

---

## Resumo

- **ELI5** nao e so simplificar - e uma ferramenta para testar e consolidar entendimento. Se o LLM (ou voce) nao consegue explicar de forma simples, o conceito nao esta claro.
- **Traducao com LLMs** vai alem de idiomas - voce pode traduzir complexidade, tom, formato e registro.
- **Text Style Unbundling** permite analisar e replicar qualquer estilo de escrita, decompondo-o em features objetivas.
- **Ask for Context** inverte o prompt: em vez de voce adivinhar o que informar, o LLM pergunta o que precisa saber.
- **Sumarizacao progressiva** ensina priorizacao e e essencial para lidar com limites de janela de contexto.
- **Tokenizacao (BPE)** explica por que prompts em portugues custam mais que em ingles e por que palavras raras sao mais caras.
