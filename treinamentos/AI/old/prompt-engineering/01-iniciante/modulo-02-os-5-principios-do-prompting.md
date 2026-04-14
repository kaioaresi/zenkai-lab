# Modulo 02 - Os 5 Principios do Prompting

> Analogia Feynman: Escrever um prompt e como pedir comida num restaurante. Se voce diz "quero comida", vai receber qualquer coisa. Mas se diz "quero uma pizza margherita, massa fina, sem azeitona, cortada em 8 pedacos, para comer aqui" - voce recebe exatamente o que quer. Os 5 principios sao o checklist para fazer pedidos perfeitos.

---

## Teoria (30%)

Os 5 principios do prompting vem do livro "Prompt Engineering for Generative AI" (Phoenix & Taylor) e formam um framework pratico para transformar qualquer prompt ruim em um prompt excelente.

### Principio 1: Dar Direcao (Give Direction)

Diga ao LLM QUEM ele e e COMO deve se comportar.

**Sem direcao:**
```
Me da nomes para um produto de sapato.
/ Give me product names for shoes.
```

**Com direcao:**
```
Voce e o Steve Jobs da industria de calcados. Pense em nomes
de produtos que sejam minimalistas, memoraveis e que transmitam
inovacao e status.

/ You are the Steve Jobs of the shoe industry. Think of product
names that are minimalist, memorable and convey innovation and status.
```

Direcao inclui: persona, tom de voz, estilo, publico-alvo, nivel de expertise.

### Principio 2: Especificar Formato (Specify Format)

Defina COMO a resposta deve ser estruturada.

**Sem formato:**
```
Liste alguns nomes.
/ List some names.
```

**Com formato:**
```
Liste exatamente 10 nomes, separados por virgula, em uma unica linha.
Cada nome deve ter no maximo 2 palavras. Nao inclua explicacoes.

/ List exactly 10 names, comma-separated, in a single line.
Each name should have at most 2 words. Do not include explanations.
```

Formato inclui: tipo de saida (lista, tabela, JSON), tamanho, restricoes, organizacao.

### Principio 3: Fornecer Exemplos (Provide Examples)

Mostre ao LLM o que voce quer atraves de exemplos concretos. Isso e chamado de **few-shot prompting**.

**Sem exemplos:**
```
Crie nomes criativos para produtos de tecnologia.
/ Create creative names for tech products.
```

**Com exemplos:**
```
Crie nomes criativos para produtos de tecnologia.
Exemplos do estilo que eu quero:
- iBarFridge (geladeira inteligente)
- QuantumBrew (cafeteira IoT)
- NeuralNest (hub de casa inteligente)

Agora crie 5 nomes para um fone de ouvido com cancelamento de ruido.

/ Create creative names for tech products.
Examples of the style I want:
- iBarFridge (smart fridge)
- QuantumBrew (IoT coffee maker)
- NeuralNest (smart home hub)

Now create 5 names for noise-cancelling headphones.
```

Quanto mais diversos os exemplos, melhor o LLM entende o padrao.

### Principio 4: Avaliar Qualidade (Evaluate Quality)

Peca ao LLM para avaliar e refinar o proprio trabalho.

```
Para cada nome gerado, de uma nota de 0 a 10 considerando:
- Memorabilidade (facil de lembrar?)
- Sonoridade (soa bem em portugues e ingles?)
- Relevancia (remete ao produto?)
Depois, melhore os nomes com nota abaixo de 7.

/ For each generated name, give a score from 0 to 10 considering:
- Memorability (easy to remember?)
- Sound (sounds good in Portuguese and English?)
- Relevance (relates to the product?)
Then, improve the names scored below 7.
```

### Principio 5: Dividir o Trabalho (Divide Labor)

Quebre tarefas complexas em etapas sequenciais.

**Sem divisao:**
```
Crie nomes de produto, avalie, descreva e faca prompts de imagem.
/ Create product names, evaluate, describe and make image prompts.
```

**Com divisao:**
```
Vamos fazer isso em 4 etapas:

Etapa 1: Gere 10 nomes criativos para um fone de ouvido.
Etapa 2: Avalie cada nome de 0 a 10 e selecione os 3 melhores.
Etapa 3: Para os 3 melhores, crie uma descricao de marketing de 2 frases.
Etapa 4: Para o melhor nome, crie um prompt de geracao de imagem no estilo Apple.

Comece pela Etapa 1.

/ Let's do this in 4 steps:

Step 1: Generate 10 creative names for headphones.
Step 2: Rate each name 0-10 and select the top 3.
Step 3: For the top 3, create a 2-sentence marketing description.
Step 4: For the best name, create an Apple-style image generation prompt.

Start with Step 1.
```

### A Evolucao Completa: De Prompt Ingenuo a Engenharia de Prompt

Veja a transformacao passo a passo:

**Prompt ingenuo:**
```
Me da nomes de produtos para sapatos.
```

**Prompt com os 5 principios:**
```
[DIRECAO] Voce e um diretor de marketing da Nike, conhecido por criar
nomes de produtos icônicos que combinam esporte com cultura urbana.

[FORMATO] Gere exatamente 8 nomes. Apresente em formato de tabela com
colunas: Nome | Inspiracao | Publico-alvo.

[EXEMPLOS] Estilo de referencia:
- "Air Max" (leveza + superioridade)
- "Ultraboost" (performance + energia)
- "Yeezy" (personalidade + exclusividade)

[AVALIACAO] Apos gerar, avalie cada nome de 0 a 10 em: sonoridade,
memorabilidade e potencial de marca. Descarte os abaixo de 7.

[DIVISAO]
Etapa 1: Gere os 8 nomes com tabela.
Etapa 2: Avalie e filtre.
Etapa 3: Para os aprovados, crie um slogan de 5 palavras.
```

### Tecnica Bonus: Prewarming (Preaquecimento)

Uma tecnica poderosa e pedir ao LLM para listar as melhores praticas ANTES de executar a tarefa:

```
Quais sao as 5 melhores praticas para criar nomes de produtos memoraveis?
```

E depois:

```
Otimo. Agora, seguindo essas 5 praticas que voce listou, crie 10 nomes
para uma linha de tenis de corrida.

/ Great. Now, following those 5 practices you listed, create 10 names
for a running shoe line.
```

Isso forca o LLM a "aquecer" os padroes corretos na memoria antes de gerar.

---

## Pratica (70%)

### Exercicio 1: Evolucao Progressiva de um Prompt

**Objetivo:** Aplicar cada principio isoladamente e documentar a melhoria incremental.

**Instrucoes:**
1. Comece com o prompt ingenuo abaixo
2. Aplique UM principio por vez
3. Execute cada versao e anote a diferenca

**Prompt inicial (ingenuo):**
```
Escreve um email profissional.
/ Write a professional email.
```

**Passo 1 - Adicione Direcao:**
```
Voce e um gerente de projetos em uma empresa de tecnologia.
Escreva um email profissional para a equipe sobre um atraso no projeto.

/ You are a project manager at a tech company. Write a professional
email to the team about a project delay.
```

**Passo 2 - Adicione Formato:**
```
Voce e um gerente de projetos em uma empresa de tecnologia.
Escreva um email profissional para a equipe sobre um atraso no projeto.
Formato: Assunto | Saudacao | Contexto (2 frases) | Impacto (2 frases) |
Proximo passo (lista de 3 acoes) | Encerramento.

/ [Same as above with format specification]
```

**Passo 3-5:** Continue adicionando Exemplos, Avaliacao e Divisao do trabalho.

**O que observar:**
- Qual principio causou a maior melhoria?
- Em que ponto voce sentiu que o prompt ficou "bom o suficiente"?
- Todos os 5 principios sao necessarios para todo prompt?

**Resultado esperado:** Voce percebera que Direcao e Formato geralmente causam o maior impacto. Exemplos ajudam em tarefas criativas. Avaliacao e Divisao sao mais uteis em tarefas complexas.

---

### Exercicio 2: Gerador de Nomes de Produto Completo

**Objetivo:** Criar um prompt que aplique os 5 principios simultaneamente para gerar nomes de produtos.

**Instrucoes:**
1. Escolha um tipo de produto (app, comida, roupa, gadget)
2. Construa um prompt usando TODOS os 5 principios
3. Execute e avalie o resultado

**Prompt para usar (adapte ao seu produto):**
```
[DIRECAO] Voce e um consultor de branding com 20 anos de experiencia,
especializado em marcas de tecnologia para o mercado brasileiro.

[EXEMPLOS] Nomes que admiro e por que:
- Nubank (simples, memoravel, prefixo "Nu" transmite transparencia)
- iFood (direto, funcional, o "i" remete a tecnologia)
- 99 (curto, numerico, facil de lembrar)

[FORMATO] Gere 10 nomes para [SEU PRODUTO]. Para cada nome, apresente:
| Nome | Significado | Facilidade de pronuncia (1-5) | Disponibilidade provavel de dominio .com.br |

[AVALIACAO] Avalie cada nome considerando:
1. Funciona em portugues E ingles?
2. E facil de digitar e pesquisar?
3. Transmite a proposta de valor?
De uma nota final de 0 a 10.

[DIVISAO]
Etapa 1: Gere os 10 nomes com tabela.
Etapa 2: Selecione os 3 melhores (nota >= 7).
Etapa 3: Para os 3 finalistas, crie um tagline de ate 6 palavras.

/ [DIRECTION] You are a branding consultant with 20 years of experience,
specialized in tech brands for the Brazilian market.

[EXAMPLES] Names I admire and why:
- Nubank (simple, memorable, "Nu" prefix conveys transparency)
- iFood (direct, functional, "i" refers to technology)
- 99 (short, numeric, easy to remember)

[FORMAT] Generate 10 names for [YOUR PRODUCT]. For each name, present:
| Name | Meaning | Ease of pronunciation (1-5) | Likely .com.br domain availability |

[EVALUATION] Evaluate each name considering:
1. Does it work in Portuguese AND English?
2. Is it easy to type and search?
3. Does it convey the value proposition?
Give a final score from 0 to 10.

[DIVISION]
Step 1: Generate the 10 names with table.
Step 2: Select the top 3 (score >= 7).
Step 3: For the 3 finalists, create a tagline of up to 6 words.
```

**O que observar:**
- Os nomes gerados realmente seguem o padrao dos exemplos?
- A autoavaliacao do LLM faz sentido?
- O resultado da etapa 3 e coerente com as etapas anteriores?

**Resultado esperado:** Um conjunto de nomes criativos e relevantes, filtrados por qualidade, com taglines prontas para uso. O processo em etapas garante refinamento progressivo.

---

### Exercicio 3: Outline de Artigo com Formato Hierarquico

**Objetivo:** Usar o principio de Formato para gerar uma estrutura hierarquica de artigo.

**Instrucoes:**
1. Escolha um tema que voce conhece bem
2. Peca ao LLM para gerar um outline estruturado
3. Use exemplos para definir o formato exato

**Prompt para usar:**
```
Crie um outline para um artigo sobre "Como comecar a programar em 2025".

Formato hierarquico obrigatorio:
# Titulo do Artigo
## Secao (3-5 secoes)
### Subsecao (2-4 por secao)
- Ponto chave (2-3 por subsecao)
  - Detalhe ou exemplo

Exemplo de como quero o formato:
# Guia de Culinaria para Iniciantes
## 1. Equipamentos Essenciais
### 1.1 Facas
- Tipos basicos de faca
  - Faca do chef: a mais versátil
  - Faca de legumes: para cortes pequenos
### 1.2 Panelas
- Material importa
  - Inox: durabilidade
  - Antiaderente: praticidade

Agora crie o outline completo sobre programacao seguindo esse formato exato.

/ Create an outline for an article about "How to start programming in 2025".

Mandatory hierarchical format:
[same format specification in English]

Example of the format I want:
[same example in English]

Now create the complete outline about programming following this exact format.
```

**O que observar:**
- O LLM seguiu o formato hierarquico exatamente?
- O conteudo e logico e progressivo?
- Precisou de ajustes ou o formato ficou correto de primeira?

**Resultado esperado:** Um outline bem estruturado e hierarquico que pode ser usado diretamente como base para escrever o artigo. O exemplo no prompt guia o formato de forma precisa.

---

### Exercicio 4: Tecnica de Prewarming

**Objetivo:** Usar a tecnica de preaquecimento para obter resultados superiores.

**Instrucoes:**
1. Primeiro, peca ao LLM para listar melhores praticas
2. Depois, peca para ele seguir as proprias recomendacoes
3. Compare com um resultado sem prewarming

**Prompt para usar (2 etapas):**

Etapa 1 - Aquecer:
```
Quais sao as 7 melhores praticas para escrever um README de projeto
open-source que atrai contribuidores?

/ What are the 7 best practices for writing an open-source project
README that attracts contributors?
```

Etapa 2 - Executar (na mesma conversa):
```
Perfeito. Agora, seguindo rigorosamente essas 7 praticas que voce
acabou de listar, escreva um README para o seguinte projeto:
- Nome: TaskFlow
- Descricao: Uma CLI em Python para gerenciar tarefas com integracao
  ao Google Calendar
- Stack: Python 3.11, Click, Google Calendar API
- Licenca: MIT

/ Perfect. Now, strictly following those 7 practices you just listed,
write a README for the following project:
- Name: TaskFlow
- Description: A Python CLI for task management with Google Calendar integration
- Stack: Python 3.11, Click, Google Calendar API
- License: MIT
```

**O que observar:**
- O README realmente aplica as 7 praticas que o LLM listou?
- Compare com um README gerado sem prewarming (prompt direto). Qual e melhor?
- O prewarming funciona como um "few-shot interno"?

**Resultado esperado:** O README com prewarming sera significativamente mais completo e estruturado. A tecnica forca o LLM a ativar os padroes de qualidade antes de gerar, funcionando como uma auto-instrucao.

---

### Exercicio 5: Feynman - Explique para uma Crianca de 10 Anos

**Objetivo:** Consolidar os 5 principios explicando cada um de forma ultra-simples.

**Instrucoes:**
1. Para cada principio, escreva UMA frase que uma crianca de 10 anos entenderia
2. Use analogias do cotidiano da crianca (escola, jogos, comida, YouTube)
3. Depois, peca ao LLM para avaliar

**Prompt para usar (avaliacao):**
```
Estou aprendendo os 5 Principios do Prompting. Escrevi uma explicacao
de cada um em uma frase simples, como se fosse para uma crianca de 10 anos.
Avalie se esta claro e correto:

1. Dar Direcao: [SUA FRASE]
2. Especificar Formato: [SUA FRASE]
3. Fornecer Exemplos: [SUA FRASE]
4. Avaliar Qualidade: [SUA FRASE]
5. Dividir Trabalho: [SUA FRASE]

Para cada um, diga se a crianca entenderia (sim/nao) e sugira melhorias.

/ I'm learning the 5 Principles of Prompting. I wrote an explanation
of each in one simple sentence, as if for a 10-year-old child.
Evaluate if it's clear and correct:

1. Give Direction: [YOUR SENTENCE]
2. Specify Format: [YOUR SENTENCE]
3. Provide Examples: [YOUR SENTENCE]
4. Evaluate Quality: [YOUR SENTENCE]
5. Divide Labor: [YOUR SENTENCE]

For each one, say if the child would understand (yes/no) and suggest improvements.
```

**O que observar:**
- Quais principios foram mais dificeis de simplificar?
- As analogias que voce usou sao precisas?
- A avaliacao do LLM concordou com sua simplicidade?

**Resultado esperado:** Explicacoes como "Dar Direcao e como dizer pro garcom que voce quer pizza, nao so 'comida'" ou "Dividir Trabalho e como quando a professora manda fazer o dever etapa por etapa em vez de tudo de uma vez".

---

## Nota Importante: System Prompts

Ao longo deste modulo, voce aprendeu a dar direcao, formato e regras para o LLM usando o prompt. Mas em aplicacoes reais (chatbots, assistentes, apps), existe uma separacao fundamental: o **system prompt** e o **user prompt**. O system prompt e escrito pelo desenvolvedor e define o "DNA" do assistente -- sua persona, regras e restricoes. O user prompt e o que o usuario final envia. Essa separacao e crucial porque permite que o desenvolvedor controle o comportamento da IA de forma persistente, sem que o usuario possa facilmente sobrescrever as instrucoes.

Quando voce escreve "Voce e um gerente de projetos" diretamente no prompt, esta misturando instrucao e input no mesmo nivel. Em producao, isso vai no system prompt separado, dando mais controle e seguranca. Entender essa separacao tambem abre a porta para entender **prompt injection** -- quando usuarios mal-intencionados tentam manipular a IA para ignorar as instrucoes do system prompt.

Voce vai aprender isso em profundidade no Modulo 05b.

---

## Checkpoint Feynman

Antes de avancar para o proximo modulo, responda SEM consultar o material:

1. **Quais sao os 5 principios do prompting?** Liste todos e de um exemplo pratico de cada um em uma frase.
2. **O que e a tecnica de prewarming e por que funciona?** (Dica: pense no LLM "ativando" padroes)
3. **Qual a diferenca entre um prompt ingenuo e um prompt engenheirado?** De um exemplo real de cada.

Se nao conseguiu responder com confianca, releia o modulo antes de prosseguir.

### Gabarito Resumido

> Tente responder antes de ler.

<details>
<summary>Clique para ver as respostas de referencia</summary>

1. **Os 5 principios sao:** (1) **Dar Direcao** -- definir persona/tom ("Voce e um nutricionista"), (2) **Especificar Formato** -- definir estrutura da saida ("Responda em tabela com 3 colunas"), (3) **Fornecer Exemplos** -- mostrar padroes via few-shot ("Exemplos: iFood, Nubank, 99"), (4) **Avaliar Qualidade** -- pedir ao LLM para revisar seu trabalho ("Avalie cada nome de 0-10"), (5) **Dividir Trabalho** -- quebrar em etapas sequenciais ("Etapa 1: gere, Etapa 2: avalie, Etapa 3: refine").

2. **Prewarming** e pedir ao LLM para listar melhores praticas antes de executar a tarefa. Funciona porque forca o LLM a "ativar" os padroes de qualidade corretos na memoria (contexto) antes de gerar, funcionando como uma auto-instrucao. A IA tende a seguir melhor regras que ela mesma gerou.

3. **Prompt ingenuo:** "Escreve um email profissional." -- vago, sem contexto, sem formato. **Prompt engenheirado:** "Voce e um gerente de projetos. Escreva um email para a equipe sobre atraso no projeto. Formato: Assunto | Saudacao | Contexto (2 frases) | 3 acoes | Encerramento." -- tem direcao, formato, restricoes. A diferenca e especificidade e controle sobre o resultado.

</details>

---

## Resumo

- **Dar Direcao** define QUEM o LLM e e COMO deve se comportar - persona, tom, estilo, expertise.
- **Especificar Formato** define a ESTRUTURA da saida - tabela, lista, JSON, tamanho, restricoes.
- **Fornecer Exemplos (few-shot)** mostra ao LLM o PADRAO desejado atraves de casos concretos.
- **Avaliar Qualidade** faz o LLM revisar e refinar o proprio trabalho com criterios especificos.
- **Dividir Trabalho** quebra tarefas complexas em etapas sequenciais, melhorando a qualidade de cada parte.
- **Prewarming** e pedir ao LLM para listar melhores praticas antes de executar, ativando os padroes certos.
