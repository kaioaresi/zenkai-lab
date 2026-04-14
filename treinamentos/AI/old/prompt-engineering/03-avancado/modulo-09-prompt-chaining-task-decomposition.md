# Modulo 09 - Prompt Chaining e Task Decomposition

> **Nivel**: Avancado
> **Tema**: Encadear prompts e dividir tarefas complexas
> **Metodo**: Feynman (30% teoria, 70% pratica)
> **Referencia**: Cap. 9 - "Prompt Engineering for Generative AI" (Phoenix & Taylor)

---

## Teoria (30%)

### Por que um unico prompt tem limites?

Imagine que voce pede para alguem fazer 10 coisas ao mesmo tempo: lavar a louca, cozinhar, varrer, passar roupa... A chance de algo sair errado e enorme. Com LLMs acontece a mesma coisa.

**Problemas de prompts longos e complexos:**

- **Menos deterministico** - quanto mais instrucoes, mais variavel e o resultado
- **Mais alucinacoes** - o modelo "inventa" informacoes para preencher lacunas
- **Perda de foco** - instrucoes do inicio do prompt sao "esquecidas" no final
- **Dificil de debugar** - quando o resultado sai errado, onde esta o problema?

> **Analogia Feynman**: Um prompt gigante e como dar uma receita de 50 passos de uma vez para alguem que nunca cozinhou. E muito melhor ensinar passo a passo: "primeiro, ferva a agua", depois "agora coloque o macarrao"...

### Task Decomposition (Decomposicao de Tarefas)

Decomposicao de tarefas e a arte de quebrar um problema complexo em partes menores e gerenciaveis. Cada parte pode ser resolvida independentemente.

**Principio**: Se uma tarefa parece complicada demais para um unico prompt, divida-a.

```
TAREFA COMPLEXA: "Crie um plano de marketing completo para uma startup"

DECOMPOSTA:
  Passo 1: Definir o publico-alvo
  Passo 2: Analisar concorrentes
  Passo 3: Definir proposta de valor
  Passo 4: Escolher canais de marketing
  Passo 5: Criar calendario de conteudo
  Passo 6: Definir metricas de sucesso
```

### Prompt Chaining (Encadeamento de Prompts)

Prompt chaining e quando a **saida de um prompt se torna a entrada do proximo**. Voce cria uma corrente onde cada elo depende do anterior.

```
[Prompt 1] --> resultado_1 --> [Prompt 2 + resultado_1] --> resultado_2 --> [Prompt 3 + resultado_2] --> resultado_final
```

**Tipos de cadeia:**

| Tipo | Descricao | Exemplo |
|------|-----------|---------|
| **Sequencial** | Cada passo depende do anterior | Pesquisar → Resumir → Traduzir |
| **Paralela** | Varios prompts executam ao mesmo tempo | Gerar 3 versoes diferentes → Escolher a melhor |
| **Condicional** | O proximo passo depende do resultado | Se positivo → expandir; Se negativo → reformular |

### AI Chaining - Multiplas Chamadas de IA

AI chaining e o conceito mais amplo: usar **multiplas chamadas de IA** para atingir um objetivo complexo. Nao e apenas encadear texto - e orquestrar um fluxo inteligente.

```
Exemplo classico do livro:

[1. Gerar nomes de produto]
         |
         v
[2. Avaliar/pontuar cada nome]
         |
         v
[3. Escrever descricao do melhor]
         |
         v
[4. Gerar prompt de imagem para o produto]
```

Cada etapa usa o modelo de IA de forma focada e especializada.

### Tecnica Least-to-Most (Do Menor ao Maior)

A tecnica Least-to-Most consiste em **comecar pelo subproblema mais simples** e ir construindo ate resolver o problema completo. Cada solucao parcial e usada como contexto para o proximo nivel.

```
Problema: "Construa um web scraper completo"

Least-to-Most:
  1. "Como fazer uma requisicao HTTP em Python?" → resposta_1
  2. "Dado que sei fazer requisicoes (resposta_1), como extrair HTML?" → resposta_2
  3. "Dado que sei extrair HTML (resposta_2), como fazer parsing com BeautifulSoup?" → resposta_3
  4. "Agora combine tudo em um scraper funcional" → solucao_completa
```

> **Por que funciona?** Porque cada passo e simples o suficiente para o modelo acertar com alta confianca. E cada resposta anterior da contexto real para o proximo passo.

### Resumo Visual

```
PROMPT UNICO (fragil)          PROMPT CHAIN (robusto)
========================       ========================
|                      |       | Passo 1 | --> ok
| Faca tudo de uma vez | →?    | Passo 2 | --> ok
| (resultado incerto)  |       | Passo 3 | --> ok
|                      |       | Passo 4 | --> ok
========================       ========================
                               Cada passo e verificavel!
```

---

## Pratica (70%)

### Exercicio 1 - Chain de 3 Passos: Nomeacao de Produto

**Objetivo**: Criar uma cadeia de 3 prompts onde cada saida alimenta o proximo.

**Passo 1 - Gerar nomes de produto:**

```
Voce e um especialista em branding e nomes de produtos.

Estou lancando um aplicativo de meditacao focado em profissionais de tecnologia
que sofrem com burnout.

Gere 5 nomes criativos para este aplicativo. Para cada nome, inclua:
- O nome
- Significado/motivacao por tras do nome
- Tom que transmite (calmo, tech, moderno, etc.)

Formato: lista numerada.

---

You are a branding and product naming expert.

I'm launching a meditation app focused on tech professionals suffering from burnout.

Generate 5 creative names for this app. For each name include:
- The name
- Meaning/motivation behind the name
- Tone it conveys (calm, tech, modern, etc.)

Format: numbered list.
```

**Passo 2 - Avaliar os nomes (use a saida do Passo 1):**

```
Voce e um analista de marketing. Avalie os seguintes nomes de produto
para um app de meditacao para profissionais de tech:

[COLE AQUI A SAIDA DO PASSO 1]

Para cada nome, de uma nota de 1 a 10 nos criterios:
- Memorabilidade
- Facilidade de pronuncia
- Relevancia para o publico-alvo
- Potencial de marca (dominio, redes sociais)

No final, indique qual nome e o MELHOR e por que.

---

You are a marketing analyst. Evaluate the following product names
for a meditation app for tech professionals:

[PASTE STEP 1 OUTPUT HERE]

For each name, rate 1-10 on:
- Memorability
- Ease of pronunciation
- Target audience relevance
- Brand potential (domain, social media)

At the end, indicate which name is BEST and why.
```

**Passo 3 - Escrever descricao do melhor nome (use a saida do Passo 2):**

```
Voce e um copywriter especialista em apps.

O nome escolhido para nosso app de meditacao e: [NOME VENCEDOR DO PASSO 2]
Motivo da escolha: [MOTIVO DO PASSO 2]

Escreva:
1. Uma descricao de 3 linhas para a App Store
2. Um slogan de ate 6 palavras
3. Uma descricao longa (1 paragrafo) para o site oficial
4. 3 bullet points de funcionalidades principais

Tom: profissional, empatico, moderno.

---

You are a copywriter specialized in apps.

The chosen name for our meditation app is: [WINNING NAME FROM STEP 2]
Reason for choice: [REASON FROM STEP 2]

Write:
1. A 3-line App Store description
2. A slogan of up to 6 words
3. A long description (1 paragraph) for the official website
4. 3 bullet points of key features

Tone: professional, empathetic, modern.
```

**O que observar:**
- A qualidade aumenta a cada passo?
- O resultado final seria possivel com um unico prompt?
- Onde a cadeia poderia falhar?

---

### Exercicio 2 - Least-to-Most: Construindo um Web Scraper

**Objetivo**: Usar a tecnica least-to-most para construir um web scraper completo, passo a passo.

**Passo 1 - O subproblema mais simples:**

```
Sou iniciante em Python. Mostre-me como fazer uma requisicao HTTP GET
para uma URL e obter o conteudo HTML da pagina.

Use a biblioteca requests.
Inclua tratamento de erros basico.
Mostre um exemplo funcional completo.

---

I'm a Python beginner. Show me how to make an HTTP GET request
to a URL and get the HTML content of the page.

Use the requests library.
Include basic error handling.
Show a complete working example.
```

**Passo 2 - Adicionar complexidade (use o codigo do Passo 1):**

```
Dado que ja sei fazer requisicoes HTTP com este codigo:

[COLE O CODIGO DO PASSO 1]

Agora me ensine a extrair elementos especificos do HTML usando BeautifulSoup.
Quero extrair:
- Todos os titulos (h1, h2, h3)
- Todos os links (tags <a>)
- Todo o texto de paragrafos (<p>)

Adapte o codigo anterior para incluir essa funcionalidade.

---

Given that I already know how to make HTTP requests with this code:

[PASTE STEP 1 CODE]

Now teach me to extract specific elements from HTML using BeautifulSoup.
I want to extract:
- All headings (h1, h2, h3)
- All links (<a> tags)
- All paragraph text (<p>)

Adapt the previous code to include this functionality.
```

**Passo 3 - Construir mais:**

```
Tenho este codigo que faz requisicoes e extrai elementos HTML:

[COLE O CODIGO DO PASSO 2]

Agora adicione:
1. Uma funcao para salvar os dados extraidos em um arquivo CSV
2. Capacidade de percorrer multiplas paginas (paginacao)
3. Um delay entre requisicoes para nao sobrecarregar o servidor
4. Logging basico para acompanhar o progresso

Mantenha o codigo organizado em funcoes separadas.

---

I have this code that makes requests and extracts HTML elements:

[PASTE STEP 2 CODE]

Now add:
1. A function to save extracted data to a CSV file
2. Ability to traverse multiple pages (pagination)
3. A delay between requests to avoid overloading the server
4. Basic logging to track progress

Keep the code organized in separate functions.
```

**Passo 4 - Combinar tudo:**

```
Combine todo o codigo desenvolvido nos passos anteriores em uma classe
Python chamada WebScraper com os seguintes metodos:

[COLE OS CODIGOS DOS PASSOS 1, 2 E 3]

A classe deve ter:
- __init__(self, base_url, delay=1)
- fetch_page(self, url) -> str
- parse_elements(self, html, tags) -> dict
- scrape_multiple_pages(self, urls) -> list
- save_to_csv(self, data, filename)

Inclua docstrings e type hints.
Inclua um bloco if __name__ == "__main__" com exemplo de uso.

---

Combine all code from previous steps into a Python class
called WebScraper with the following methods:

[PASTE CODE FROM STEPS 1, 2, AND 3]

The class should have:
- __init__(self, base_url, delay=1)
- fetch_page(self, url) -> str
- parse_elements(self, html, tags) -> dict
- scrape_multiple_pages(self, urls) -> list
- save_to_csv(self, data, filename)

Include docstrings and type hints.
Include an if __name__ == "__main__" block with usage example.
```

**O que observar:**
- Compare com pedir tudo de uma vez - qual abordagem gera codigo melhor?
- O modelo "lembra" do contexto anterior de forma util?
- Em qual passo voce poderia intervir para corrigir algo?

---

### Exercicio 3 - Content Pipeline: Pipeline de Conteudo

**Objetivo**: Criar um pipeline completo de producao de conteudo em 5 etapas encadeadas.

**Etapa 1 - Pesquisa do topico:**

```
Voce e um pesquisador de conteudo. Pesquise sobre o topico:
"Impacto da inteligencia artificial no mercado de trabalho brasileiro em 2025"

Faca um levantamento de:
- 5 pontos-chave sobre o tema
- 3 estatisticas relevantes (use dados reais se souber, senao indique que sao estimativas)
- 2 perspectivas opostas sobre o tema
- Publico-alvo sugerido para um artigo sobre isso

---

You are a content researcher. Research the topic:
"Impact of artificial intelligence on the Brazilian job market in 2025"

Provide:
- 5 key points about the topic
- 3 relevant statistics (use real data if known, otherwise indicate estimates)
- 2 opposing perspectives on the topic
- Suggested target audience for an article about this
```

**Etapa 2 - Gerar outline:**

```
Com base nesta pesquisa:

[COLE A SAIDA DA ETAPA 1]

Crie um outline detalhado para um artigo de blog com:
- Titulo principal (atraente, SEO-friendly)
- 5 secoes com subtitulos
- 2-3 bullet points do que cobrir em cada secao
- Uma estrutura de introducao (gancho, contexto, tese)
- Uma estrutura de conclusao (resumo, call-to-action)
```

**Etapa 3 - Escrever a introducao:**

```
Com base neste outline:

[COLE A SAIDA DA ETAPA 2]

Escreva APENAS a introducao do artigo (2-3 paragrafos).

Requisitos:
- Comece com um gancho que prenda a atencao (estatistica, pergunta ou cenario)
- Contextualize o problema
- Termine com a tese/promessa do artigo
- Tom: informativo, acessivel, levemente provocativo
- Tamanho: 150-200 palavras
```

**Etapa 4 - Escrever cada secao:**

```
Introducao ja escrita:

[COLE A INTRODUCAO DA ETAPA 3]

Outline do artigo:

[COLE O OUTLINE DA ETAPA 2]

Agora escreva as secoes 1, 2 e 3 do artigo.
Cada secao deve ter:
- 150-250 palavras
- Pelo menos um exemplo concreto ou dado
- Transicao suave entre secoes
- Mantenha o mesmo tom da introducao

(Repita este prompt para as secoes 4 e 5, incluindo as secoes ja escritas como contexto)
```

**Etapa 5 - Resumo e conclusao:**

```
Artigo completo ate agora:

[COLE TUDO: INTRODUCAO + SECOES]

Escreva:
1. A conclusao do artigo (1-2 paragrafos)
2. Um resumo executivo de 3 linhas (TL;DR)
3. 5 meta tags para SEO
4. Uma sugestao de CTA (Call-to-Action)

A conclusao deve:
- Retomar a tese da introducao
- Sintetizar os principais argumentos
- Terminar com uma reflexao ou provocacao
```

**O que observar:**
- O artigo final tem coerencia de tom do inicio ao fim?
- A cadeia manteve o contexto ou houve "deslizes"?
- Compare: pedir o artigo inteiro de uma vez vs. este pipeline. Qual e melhor?

---

### Exercicio 4 - Decision Chain: Cadeia de Decisao

**Objetivo**: Criar uma cadeia de prompts que analisa um problema, gera solucoes, avalia cada uma e recomenda a melhor.

**Passo 1 - Analisar o problema:**

```
Voce e um consultor de negocios. Analise o seguinte problema:

"Uma empresa de e-commerce com 50 funcionarios esta perdendo 30% dos clientes
no carrinho de compras. O checkout tem 5 etapas e o tempo medio de conclusao
e de 8 minutos. A taxa de conversao caiu de 3.2% para 1.8% nos ultimos 6 meses."

Faca uma analise estruturada:
1. Identifique as possiveis causas raiz (minimo 5)
2. Classifique cada causa por probabilidade (alta/media/baixa)
3. Identifique dados adicionais que seriam uteis
4. Resuma o problema em uma frase

---

You are a business consultant. Analyze the following problem:

"A 50-employee e-commerce company is losing 30% of customers at the shopping cart.
The checkout has 5 steps and the average completion time is 8 minutes. The conversion
rate dropped from 3.2% to 1.8% in the last 6 months."

Provide a structured analysis:
1. Identify possible root causes (minimum 5)
2. Classify each cause by probability (high/medium/low)
3. Identify additional data that would be useful
4. Summarize the problem in one sentence
```

**Passo 2 - Listar solucoes:**

```
Com base nesta analise do problema:

[COLE A SAIDA DO PASSO 1]

Gere 5 solucoes concretas para resolver este problema.
Para cada solucao inclua:
- Nome da solucao
- Descricao em 2-3 frases
- Custo estimado (baixo/medio/alto)
- Tempo de implementacao (dias/semanas/meses)
- Impacto esperado na taxa de conversao
```

**Passo 3 - Avaliar cada solucao:**

```
Analise do problema:
[COLE PASSO 1]

Solucoes propostas:
[COLE PASSO 2]

Agora avalie cada solucao em uma matriz de decisao.
Criterios (peso de 1-5):
- ROI esperado (peso 5)
- Facilidade de implementacao (peso 4)
- Velocidade de resultado (peso 3)
- Risco (peso 2, menor = melhor)
- Escalabilidade (peso 3)

Para cada solucao, de nota de 1-10 em cada criterio.
Calcule a pontuacao ponderada final.
Apresente em formato de tabela.
```

**Passo 4 - Recomendar:**

```
Matriz de decisao:
[COLE PASSO 3]

Contexto original do problema:
[COLE PASSO 1]

Com base na avaliacao, elabore uma recomendacao executiva:

1. TOP 1 solucao recomendada - justifique com os dados da matriz
2. Plano de implementacao em 3 fases (quick win, medio prazo, longo prazo)
3. KPIs para medir o sucesso
4. Riscos e mitigacoes
5. Proximo passo imediato (o que fazer amanha)

Formato: relatorio executivo de 1 pagina.
```

**O que observar:**
- A recomendacao final e coerente com a analise inicial?
- Cada passo adiciona valor real ou poderia ser pulado?
- Em qual passo voce discordaria da IA e interviria?

---

### Exercicio 5 - Translation Pipeline: Pipeline de Traducao

**Objetivo**: Construir um pipeline de traducao com verificacao de qualidade em 5 etapas.

**Etapa 1 - Texto original:**

```
Aqui esta um texto para traduzir. Primeiro, analise-o:

"A inteligencia artificial esta transformando a maneira como as empresas
brasileiras lidam com atendimento ao cliente. Chatbots inteligentes ja
respondem por 40% das interacoes iniciais, liberando atendentes humanos
para casos mais complexos. Porem, o desafio da personalizacao e da
compreensao de giriase regionalismos ainda persiste."

Identifique:
1. Idioma de origem
2. Nivel de formalidade
3. Jargoes ou termos tecnicos presentes
4. Expressoes idiomaticas ou regionais
5. Tom geral do texto
6. Publico-alvo provavel
```

**Etapa 2 - Traduzir:**

```
Analise linguistica:
[COLE ETAPA 1]

Texto original:
[TEXTO]

Traduza o texto para ingles, mantendo:
- O mesmo nivel de formalidade identificado
- Equivalentes culturais para expressoes regionais (nao traducao literal)
- Tom e intencao do original
- Precisao tecnica dos termos

Forneca a traducao e, para cada decisao nao-obvia de traducao,
explique por que escolheu aquela versao.
```

**Etapa 3 - Verificar qualidade:**

```
Texto original (portugues):
[TEXTO ORIGINAL]

Traducao (ingles):
[COLE ETAPA 2]

Voce e um revisor de traducao profissional. Avalie a traducao nos criterios:

1. Fidelidade ao original (1-10) - o significado foi preservado?
2. Fluencia (1-10) - soa natural em ingles?
3. Adequacao cultural (1-10) - as referencias foram bem adaptadas?
4. Consistencia terminologica (1-10)
5. Tom e registro (1-10)

Para cada nota abaixo de 8, sugira uma melhoria especifica.
De uma nota geral e indique se a traducao esta "aprovada" ou "precisa revisao".
```

**Etapa 4 - Aplicar correcoes (se necessario):**

```
Traducao atual:
[COLE ETAPA 2]

Feedback do revisor:
[COLE ETAPA 3]

Aplique todas as correcoes sugeridas pelo revisor.
Para cada correcao, mostre:
- ANTES: [trecho original]
- DEPOIS: [trecho corrigido]
- MOTIVO: [por que mudou]

Apresente a versao final revisada completa.
```

**Etapa 5 - Simplificar para diferentes publicos:**

```
Traducao final revisada:
[COLE ETAPA 4]

Agora crie 3 versoes simplificadas:
1. Para um executivo C-level (maximo 2 frases)
2. Para um post de LinkedIn (informal, 3-4 frases, com emoji)
3. Para um relatorio tecnico (formal, com dados em destaque)

Mantenha a essencia da mensagem em todas as versoes.
```

**O que observar:**
- O pipeline de verificacao realmente pega erros?
- As versoes simplificadas mantiveram a mensagem central?
- Em qual etapa a intervencao humana e mais importante?

---

### Exercicio 6 - Feynman: Explique Prompt Chaining

**Objetivo**: Testar seu entendimento explicando o conceito de forma simples.

```
Explique o conceito de Prompt Chaining para uma crianca de 10 anos
usando a analogia de uma linha de montagem de uma fabrica.

A explicacao deve cobrir:
1. Por que nao damos TODAS as tarefas para uma unica pessoa
2. Como cada estacao da fabrica faz UMA coisa bem feita
3. Como o produto de uma estacao vai para a proxima
4. O que acontece se uma estacao falhar
5. Por que o produto final e melhor do que se uma pessoa fizesse tudo sozinha

Use exemplos concretos (ex: fabrica de brinquedos).
Maximo: 200 palavras.

---

Explain Prompt Chaining to a 10-year-old child using a factory
assembly line analogy.

The explanation should cover:
1. Why we don't give ALL tasks to a single person
2. How each station does ONE thing well
3. How the product from one station goes to the next
4. What happens if one station fails
5. Why the final product is better than if one person did everything alone

Use concrete examples (e.g., toy factory).
Maximum: 200 words.
```

**Desafio extra**: Depois de receber a resposta, avalie se a explicacao esta:
- Clara o suficiente para uma crianca entender?
- Tecnicamente precisa?
- Se nao, refine o prompt e tente novamente.

---

### Dica Pratica: Chains em uma Unica Conversa

> **Dica**: Sempre que possivel, faca os passos do chain **dentro de uma mesma conversa** com o LLM. Isso evita perda de contexto e elimina o trabalho de copiar/colar saidas entre conversas. A maioria dos LLMs modernos (ChatGPT, Claude, Gemini) mantém o contexto da conversa, entao voce pode simplesmente pedir "agora faca o passo 2 usando o resultado acima".

### Ferramentas Visuais (No-Code)

Se voce prefere uma abordagem visual para construir chains, existem ferramentas que permitem arrastar e conectar blocos sem escrever codigo:

- **FlowiseAI** (https://flowiseai.com) - open source, interface drag-and-drop para criar chains com LangChain
- **Langflow** (https://langflow.org) - open source da DataStax, similar ao Flowise com foco em prototipagem rapida
- **n8n** (https://n8n.io) - automacao de workflows com nodes de IA integrados

Essas ferramentas sao otimas para prototipar chains rapidamente antes de implementar em codigo.

---

## Checkpoint Feynman

Antes de avancar para o proximo modulo, responda SEM consultar o material:

1. **Por que prompts longos e complexos sao problematicos?** De pelo menos 3 razoes e explique com um exemplo.
2. **Qual a diferenca entre prompt chaining sequencial, paralelo e condicional?** De um exemplo pratico de cada.
3. **O que e a tecnica least-to-most e por que ela funciona?** Explique como se estivesse ensinando a um colega.
4. **Em que situacoes voce escolheria um pipeline de prompts encadeados em vez de um unico prompt?** Justifique com criterios claros.

Se nao conseguiu responder com confianca, releia o modulo antes de prosseguir.

---

## Resumo

- **Task Decomposition** e a arte de quebrar problemas complexos em partes menores e gerenciaveis - cada parte pode ser resolvida independentemente.
- **Prompt Chaining** encadeia prompts onde a saida de um se torna a entrada do proximo, criando pipelines verificaveis passo a passo.
- **Cadeias sequenciais** executam passos em ordem; **paralelas** executam ao mesmo tempo; **condicionais** decidem o proximo passo com base no resultado.
- **Least-to-Most** comeca pelo subproblema mais simples e vai construindo ate resolver o problema completo, acumulando contexto.
- **Chains em conversa unica** preservam contexto e simplificam o fluxo; **ferramentas visuais** (FlowiseAI, Langflow) permitem prototipar sem codigo.

---

## Conexao com o Proximo Modulo

Voce acabou de aprender a encadear prompts manualmente - copiando e colando saidas entre passos. No **Modulo 10 (LangChain e Frameworks)**, voce vai aprender a **automatizar tudo isso com codigo**. As cadeias que voce fez manualmente vao se tornar pipelines programaticos que rodam sozinhos.

> **Proximo**: Modulo 10 - LangChain e Frameworks
