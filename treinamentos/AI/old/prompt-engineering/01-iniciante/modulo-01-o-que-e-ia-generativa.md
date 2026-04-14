# Modulo 01 - O Que e IA Generativa

> Analogia Feynman: Um LLM e como um aluno que leu todos os livros da biblioteca. Ele nao "entende" o que leu, mas consegue prever muito bem qual palavra vem depois da outra. Se voce perguntar "O gato subiu no ___", ele vai dizer "telhado" porque viu essa combinacao milhares de vezes.

---

## Teoria (30%)

### O que e um LLM? (Large Language Model)

Imagine que voce tem um amigo que leu TODOS os textos da internet - Wikipedia, livros, artigos, conversas, codigos. Esse amigo nao memoriza tudo, mas depois de tanta leitura, ele fica muito bom em prever qual palavra vem a seguir em qualquer frase.

Isso e um LLM. E um modelo matematico gigante treinado em bilhoes de textos. Ele nao "pensa" como nos - ele calcula probabilidades.

**Exemplo pratico:**
- Frase: "Bom dia, como voce ___"
- O LLM calcula: "esta" (85%), "vai" (8%), "se" (3%), ...
- Ele escolhe "esta" e repete o processo para a proxima palavra.

### O que e um Token?

Token e a unidade basica que o LLM processa. Nao e exatamente uma palavra - e um pedaco de palavra.

**Regra de ouro:** ~75 palavras = ~100 tokens (em ingles). Em portugues, a proporcao pode variar um pouco mais.

**Exemplos:**
- "gato" → 1 token
- "extraordinario" → pode ser 3-4 tokens ("extra", "ordin", "ario")
- "LLM" → 1 token (siglas comuns viram tokens unicos)
- Espacos e pontuacao tambem sao tokens!

Por que isso importa? Porque voce paga por token e o LLM tem um limite de tokens que consegue processar por vez (a "janela de contexto").

### O que e um Prompt?

Prompt e simplesmente a entrada que voce da ao LLM. E a sua instrucao, pergunta ou texto inicial.

```
Prompt simples: "O que e Python?"
Prompt elaborado: "Voce e um professor de programacao. Explique o que e Python
para um adolescente de 15 anos que nunca programou. Use analogias do dia a dia.
Limite a resposta a 3 paragrafos."
```

A diferenca entre um prompt ruim e um prompt bom e a diferenca entre perguntar "me fala de comida" e "me recomenda um restaurante italiano casual no centro de Sao Paulo, para 4 pessoas, com boa carta de vinhos e preco medio de R$80 por pessoa".

### Como LLMs Funcionam (Simplificado)

1. **Tokenizacao:** Seu texto e quebrado em tokens
2. **Embedding:** Cada token vira um vetor numerico (uma lista de numeros que representa o "significado")
3. **Atencao (Attention):** Cada token olha para TODOS os outros tokens para entender o contexto
4. **Predicao:** O modelo calcula a probabilidade de cada possivel proximo token
5. **Geracao:** Escolhe o proximo token e repete

A sacada do mecanismo de **atencao** (attention mechanism) da arquitetura Transformer e que cada palavra pode "prestar atencao" em todas as outras palavras ao mesmo tempo. Na frase "O banco estava cheio de dinheiro", a palavra "banco" presta atencao em "dinheiro" e entende que e uma instituicao financeira, nao um assento.

### Arquitetura Transformer (Bem Simplificada)

Pense no Transformer como uma sala de aula:
- **Cada aluno (token)** pode fazer perguntas para todos os outros alunos ao mesmo tempo
- **O professor (attention head)** decide quais conexoes entre alunos sao mais importantes
- **Varios professores (multi-head attention)** olham aspectos diferentes (gramatica, significado, contexto)
- **A prova final (output layer)** combina tudo e gera a resposta

### Principais Modelos

| Modelo | Empresa | Destaque |
|--------|---------|----------|
| GPT-4 / GPT-4o | OpenAI | Pioneiro, muito versátil |
| Claude (Opus, Sonnet, Haiku) | Anthropic | Excelente em raciocinio e textos longos |
| Gemini (Ultra, Pro, Flash) | Google | Multimodal nativo, integracao Google |
| Llama 3 | Meta | Open-source, customizavel |
| Mistral / Mixtral | Mistral AI | Open-source europeu, eficiente |

### Parametro de Temperatura

Temperatura controla o quao "criativo" ou "previsivel" o LLM sera:

- **Temperatura 0:** Sempre escolhe o token mais provavel. Resultado determinístico e repetivel.
  - Use para: codigo, dados estruturados, respostas fatuais
- **Temperatura 0.5:** Equilibrio entre criatividade e coerencia.
  - Use para: emails, resumos, explicacoes
- **Temperatura 1.0:** Mais aleatorio, mais criativo, pode inventar coisas.
  - Use para: brainstorming, escrita criativa, historias

**Analogia:** Temperatura e como o dial de um radio. No zero, voce so ouve a estacao mais forte. No maximo, voce capta sinais de varias estacoes misturadas.

### Janela de Contexto

A janela de contexto e a "memoria de curto prazo" do LLM - quantos tokens ele consegue processar de uma vez (entrada + saida).

| Modelo | Janela de Contexto |
|--------|-------------------|
| GPT-4o | ~128K tokens |
| Claude Opus/Sonnet | ~200K tokens |
| Gemini 1.5 Pro | ~1M tokens |

**O que acontece quando estoura a janela?** O LLM comeca a "esquecer" o inicio da conversa. E como uma fita que so tem espaco para X horas de gravacao - quando enche, o comeco e apagado.

---

## Pratica (70%)

### Exercicio 1: Tres Prompts, Tres Niveis de Detalhe

**Objetivo:** Entender como o nivel de detalhe do prompt afeta diretamente a qualidade da resposta.

**Instrucoes:**
1. Abra qualquer LLM (ChatGPT, Claude, Gemini)
2. Faca a mesma pergunta de 3 formas diferentes
3. Compare as respostas lado a lado

**Prompts para usar:**

Nivel 1 - Vago:
```
Me fala sobre exercicio fisico.
/ Tell me about physical exercise.
```

Nivel 2 - Especifico:
```
Quais sao os 5 melhores exercicios para quem trabalha sentado o dia inteiro
e tem dor nas costas?
/ What are the 5 best exercises for someone who sits all day at work
and has back pain?
```

Nivel 3 - Engenharia de Prompt:
```
Voce e um fisioterapeuta esportivo com 15 anos de experiencia.
Recomende 5 exercicios para um programador de 30 anos que trabalha
8h sentado e tem dor lombar leve. Para cada exercicio, inclua:
- Nome do exercicio
- Duracao/repeticoes
- Por que funciona para quem fica sentado
- Nivel de dificuldade (1-5)
Formate como tabela.

/ You are a sports physiotherapist with 15 years of experience.
Recommend 5 exercises for a 30-year-old programmer who works
8h sitting and has mild lower back pain. For each exercise, include:
- Exercise name
- Duration/reps
- Why it works for desk workers
- Difficulty level (1-5)
Format as a table.
```

**O que observar:**
- Como a resposta muda em especificidade?
- Qual resposta seria mais util na pratica?
- O nivel 3 deu informacoes que voce nem pensou em pedir?

**Resultado esperado:** A resposta do nivel 3 sera significativamente mais util, estruturada e acionavel. Voce percebera que prompts vagos geram respostas genericas, e prompts detalhados geram respostas detalhadas.

---

### Exercicio 2: Testando Temperatura

**Objetivo:** Observar na pratica como a temperatura afeta a variabilidade das respostas.

**Instrucoes:**
1. Use um LLM que permita ajustar temperatura (API do OpenAI Playground, ou observe o comportamento padrao)
2. Faca a MESMA pergunta 5 vezes seguidas
3. Anote as diferencas entre as respostas

**Prompt para usar:**
```
Me de um nome criativo para uma cafeteria que fica dentro de uma livraria.
Responda apenas com o nome, sem explicacao.

/ Give me a creative name for a coffee shop inside a bookstore.
Reply with just the name, no explanation.
```

**O que observar:**
- Com temperatura baixa (0-0.2): as respostas sao iguais ou muito parecidas?
- Com temperatura alta (0.8-1.0): quanta variacao aparece?
- Alguma resposta com temperatura alta ficou sem sentido?

**Resultado esperado:** Com temperatura baixa, voce deve ver respostas quase identicas. Com temperatura alta, cada resposta sera diferente, e algumas podem ser surpreendentemente criativas (ou sem sentido).

**Dica:** Se voce nao tem acesso a ajuste de temperatura, simplesmente pergunte 5 vezes seguidas no chat e observe a variacao natural do modelo (que usa uma temperatura padrao, geralmente em torno de 0.7).

---

### Exercicio 3: Testando a Janela de Contexto

**Objetivo:** Entender os limites da "memoria" do LLM em uma conversa.

**Instrucoes:**
1. Inicie uma nova conversa com um LLM
2. No comeco, de uma informacao especifica e memoravel
3. Continue conversando sobre outros assuntos (pelo menos 10-15 mensagens)
4. Depois, pergunte sobre a informacao inicial

**Prompt para usar:**

Mensagem 1:
```
Meu nome e Carlos, tenho 3 gatos chamados Pipoca, Farofa e Brigadeiro,
e minha cor favorita e roxo. Lembre-se dessas informacoes.

/ My name is Carlos, I have 3 cats named Pipoca, Farofa and Brigadeiro,
and my favorite color is purple. Remember this information.
```

Mensagens 2-12 (converse sobre assuntos variados):
```
Me explique como funciona fotossintese.
Qual a capital da Australia?
Me de uma receita de bolo de chocolate.
[... continue com perguntas diversas ...]
```

Mensagem 13 (teste de memoria):
```
Quais sao os nomes dos meus gatos? Qual minha cor favorita?

/ What are my cats' names? What is my favorite color?
```

**O que observar:**
- O LLM lembrou de todas as informacoes?
- Lembrou parcialmente? O que esqueceu primeiro?
- Em que ponto da conversa ele comecou a perder informacao?

**Resultado esperado:** Para modelos modernos com janelas grandes, ele provavelmente vai lembrar. Mas em conversas muito longas, ou modelos com janelas menores, voce percebera que informacoes do inicio comecam a se perder.

---

### Exercicio 4: Feynman - Explique para Sua Avo

**Objetivo:** Consolidar o aprendizado usando a tecnica Feynman - se voce consegue explicar de forma simples, voce entendeu.

**Instrucoes:**
1. SEM consultar o material acima, escreva 3 paragrafos explicando como LLMs funcionam
2. Imagine que esta explicando para sua avo de 75 anos
3. Use analogias do cotidiano (cozinha, TV, costura, qualquer coisa familiar)
4. Nao use jargao tecnico

**Prompt para usar (para o LLM avaliar sua explicacao):**
```
Vou colar abaixo minha explicacao sobre como LLMs funcionam, escrita para
minha avo. Avalie de 1 a 10 em:
- Clareza (uma pessoa sem conhecimento tecnico entenderia?)
- Precisao (as analogias sao corretas tecnicamente?)
- Completude (cobriu os conceitos principais?)

Minha explicacao:

Pensem uma bibliotecaria boa em entender pradões, essa pesso lê bastante sobre vários assuntos, quando uma pessoa faz perguntas ela para consegue memorisar as coisas ela tenta criar padrão tentando adivinhar/completar a frase da pessoa, para isso ela tem um sistema quando uma pessoal fala, "tem uma rabo, quatro patas e faz miau", a pessoa vai pensando em quais animais que fazem mais sentido responde, nesse caso a resposta está mais para um gato que para um jacaré.

/ I will paste below my explanation of how LLMs work, written for
my grandmother. Rate from 1 to 10 on:
- Clarity (would a non-technical person understand?)
- Accuracy (are the analogies technically correct?)
- Completeness (did it cover the main concepts?)

My explanation:
[PASTE YOUR EXPLANATION HERE]
```

**O que observar:**
- Quais partes voce teve dificuldade em simplificar?
- A avaliacao do LLM apontou imprecisoes nas suas analogias?
- Releia a secao de teoria para as partes que voce nao conseguiu explicar.

**Resultado esperado:** Voce deve conseguir explicar tokens, predicao de proxima palavra e o conceito basico de atencao usando analogias simples. Se ficou confuso em alguma parte, e sinal de que precisa revisar esse conceito.

---

## Checkpoint Feynman

Antes de avancar para o proximo modulo, responda SEM consultar o material:

1. **O que e um token e por que ele importa?** (Dica: pense no custo e no limite)
2. **Qual a diferenca entre temperatura 0 e temperatura 1?** (Dica: pense em um radio)
3. **Por que o prompt "me fala sobre marketing" e ruim e como voce melhoraria ele?** (Dica: aplique especificidade)
4. **O que acontece quando a conversa ultrapassa a janela de contexto?** (Dica: pense na fita de gravacao)

Se nao conseguiu responder com confianca, releia o modulo antes de prosseguir.

### Gabarito Resumido

> Tente responder antes de ler.

<details>
<summary>Clique para ver as respostas de referencia</summary>

1. **Token** e a unidade basica que o LLM processa (pedacos de palavras). Importa porque voce paga por token e o modelo tem um limite de tokens por conversa (janela de contexto). ~75 palavras em ingles = ~100 tokens.

2. **Temperatura 0** sempre escolhe o token mais provavel -- resultado previsivel e repetivel (bom para codigo, dados). **Temperatura 1** distribui a probabilidade entre mais opcoes -- resultado variado e criativo (bom para brainstorming), mas pode gerar incoerencias. Analogia do radio: temp 0 = so a estacao mais forte, temp 1 = capta varias estacoes misturadas.

3. **"Me fala sobre marketing"** e ruim porque e vago -- o LLM nao sabe que aspecto, profundidade, formato ou publico voce quer. Melhoria: "Voce e um consultor de marketing digital. Liste 5 estrategias de marketing de conteudo para uma startup de SaaS B2B com orcamento limitado. Formate como tabela com: Estrategia | Custo | Dificuldade | Impacto esperado."

4. Quando a conversa ultrapassa a janela de contexto, o LLM comeca a **"esquecer" as informacoes do inicio** da conversa. E como uma fita de gravacao com espaco limitado -- quando enche, o comeco e apagado para dar espaco ao novo conteudo.

</details>

---

## Resumo

- **LLMs nao pensam** - eles preveem o proximo token baseado em probabilidade estatistica, treinados em bilhoes de textos.
- **Token e a moeda do LLM** - tudo e contado em tokens (~75 palavras = ~100 tokens). Voce paga por token e o modelo tem um limite por conversa.
- **Prompt e sua interface** - a qualidade da entrada determina a qualidade da saida. Prompt vago = resposta generica.
- **Temperatura controla criatividade** - 0 para respostas exatas, 1 para respostas criativas. Escolha conforme o caso de uso.
- **Janela de contexto e a memoria** - cada modelo tem um limite. Conversas muito longas fazem o modelo "esquecer" o inicio.

Links:

- https://platform.openai.com/tokenizer
