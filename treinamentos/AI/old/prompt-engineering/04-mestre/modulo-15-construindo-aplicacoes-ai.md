# Modulo 15 - Construindo Aplicacoes com AI

> Analogia Feynman: Construir uma aplicacao com IA e como montar uma cozinha de restaurante. Cada estacao (prep, grill, saladas, sobremesas) tem uma funcao especifica. Nenhum cozinheiro faz tudo sozinho - eles se especializam e passam o resultado para a proxima estacao. O prato final (sua aplicacao) e o resultado de todas as estacoes trabalhando em sequencia, cada uma fazendo sua parte com excelencia.

---

## Teoria (30%)

### Arquitetura End-to-End de uma Aplicacao com IA

Aplicacoes reais com IA nao sao um unico prompt. Sao **pipelines** - sequencias de etapas onde cada etapa usa IA de forma especializada, e a saida de uma alimenta a entrada da proxima.

**A cozinha do restaurante:**

```
PEDIDO (input do usuario)
    |
    v
[ESTACAO 1: Prep / Pesquisa]
    Pesquisa o topico, coleta informacoes brutas
    |
    v
[ESTACAO 2: Sous Chef / Planejamento]
    Organiza as informacoes em uma estrutura/outline
    |
    v
[ESTACAO 3: Cozinheiro Principal / Geracao]
    Gera o conteudo principal baseado no plano
    |
    v
[ESTACAO 4: Controle de Qualidade / Revisao]
    Revisa, melhora, corrige erros
    |
    v
[ESTACAO 5: Apresentacao / Formatacao]
    Formata, estiliza, prepara para o usuario final
    |
    v
PRATO FINAL (output para o usuario)
```

### Caso de Estudo: AI Blog Writer

Vamos estudar uma aplicacao real - um **AI Blog Writer** que gera artigos completos de blog. Este e o caso de estudo do livro "Prompt Engineering for Generative AI" adaptado.

**O pipeline completo:**

| Etapa | Funcao | Tecnica de Prompt |
|-------|--------|-------------------|
| 1. Pesquisa do topico | Coletar informacoes e pontos-chave | Zero-shot + structured output |
| 2. Entrevista com especialista | Simular perguntas e respostas com um expert | Role prompting |
| 3. Geracao do outline | Criar a estrutura hierarquica do artigo | Chain-of-thought + structured output |
| 4. Geracao do texto | Escrever cada secao do artigo | Prompt chaining |
| 5. Ajuste de estilo | Adaptar o tom e estilo de escrita | Few-shot + style transfer |
| 6. Otimizacao de titulo | Gerar e ranquear opcoes de titulo | Self-eval + ranking |
| 7. Imagens do blog | Gerar imagens ilustrativas | Image prompting |
| 8. Interface do usuario | Apresentar tudo ao usuario final | Template + formatacao |

### Por que Pipeline e Nao Um Prompt So?

**Prompt unico (ruim):**
```
Escreva um artigo completo sobre energia solar com titulo otimizado,
imagens, estilo profissional, pesquisa aprofundada...
```

**Problemas:**
- O modelo tenta fazer tudo de uma vez e faz tudo mediocremente
- Sem controle sobre cada etapa
- Impossivel iterar em partes especificas
- Limite de tokens pode ser atingido
- Sem consistencia de estilo ao longo do texto

**Pipeline (bom):**
- Cada etapa e otimizada individualmente
- Voce pode iterar e melhorar cada passo
- Cada prompt e curto, focado e eficiente
- Diferentes modelos podem ser usados para diferentes etapas
- Resultados intermediarios podem ser revisados pelo humano

### Combinando Todas as Tecnicas Anteriores

Este modulo e onde tudo converge. Cada modulo anterior ensinou uma tecnica que agora se torna uma "estacao" no pipeline:

| Modulo | Tecnica | Uso no Pipeline |
|--------|---------|-----------------|
| 01-02 | Fundamentos de prompting | Base de todos os prompts |
| 03-04 | Formato e estrutura | Output estruturado (JSON, outlines) |
| 05 | Role prompting | Simular especialistas |
| 06 | Few-shot | Exemplos de estilo de escrita |
| 07 | Chain-of-thought | Raciocinio em etapas complexas |
| 08 | Avaliacao | Revisar e pontuar a qualidade |
| 09 | Prompt chaining | Conectar todas as etapas |
| 10 | Frameworks (LangChain) | Implementar o pipeline em codigo |
| 11 | RAG | Pesquisa com dados reais |
| 12 | Agentes | Automacao e tomada de decisao |
| 13-14 | Imagens | Gerar ilustracoes |

---

## Pratica (70%)

### Exercicio 1: Construindo o Pesquisador de Topicos

**Objetivo:** Criar a primeira estacao do pipeline - o pesquisador que recebe um topico e gera material de pesquisa estruturado.

**Instrucoes:**
1. Crie um prompt que recebe um topico qualquer
2. O output deve ser: perguntas de pesquisa, pontos-chave, dados relevantes e fontes sugeridas
3. O formato deve ser JSON estruturado
4. Teste com 3 topicos diferentes

**Prompt do pesquisador:**
```
Voce e um pesquisador academico especializado em criar briefings
de pesquisa abrangentes. Dado o topico abaixo, gere um documento
de pesquisa estruturado.

TOPICO: [INSIRA O TOPICO]

Responda em formato JSON com a seguinte estrutura:
{
  "topico": "titulo do topico",
  "resumo_executivo": "2-3 frases resumindo o topico",
  "perguntas_de_pesquisa": [
    "pergunta 1 que um leitor teria",
    "pergunta 2...",
    "pergunta 3...",
    "pergunta 4...",
    "pergunta 5..."
  ],
  "pontos_chave": [
    {"ponto": "afirmacao chave", "importancia": "alta/media/baixa"},
    ...
  ],
  "dados_e_estatisticas": [
    {"dado": "estatistica ou fato", "contexto": "por que e relevante"}
  ],
  "controversias_ou_debates": ["ponto controverso 1", ...],
  "fontes_sugeridas": ["tipo de fonte para pesquisa 1", ...],
  "palavras_chave_seo": ["keyword1", "keyword2", ...]
}

/ You are an academic researcher specialized in creating comprehensive
research briefings. Given the topic below, generate a structured
research document.

TOPIC: [INSERT TOPIC]

Respond in JSON format with the following structure:
[same JSON structure as above, with English field names]
```

**Teste com estes topicos:**
1. "Energia solar residencial no Brasil"
2. "O impacto da IA no mercado de trabalho"
3. "Alimentacao plant-based e saude"

**O que observar:**
- O JSON esta valido e bem estruturado?
- As perguntas de pesquisa sao relevantes e diversas?
- Os pontos-chave cobrem multiplas perspectivas?
- As fontes sugeridas sao uteis para pesquisa real?

**Resultado esperado:** Um briefing de pesquisa que serviria como base solida para escrever um artigo. Se o JSON for colado em outro prompt, ele deve conter informacao suficiente para alimentar a proxima etapa.

---

### Exercicio 2: Simulador de Entrevista com Especialista

**Objetivo:** Criar um sistema que simula uma entrevista com um especialista no topico, aprofundando o conhecimento.

**Instrucoes:**
1. Use o output do Exercicio 1 como contexto
2. Crie um prompt que faz o LLM "ser" um especialista no assunto
3. Gere uma entrevista com 5-7 perguntas e respostas
4. As respostas devem adicionar profundidade ao que a pesquisa ja cobriu

**Prompt do entrevistador:**
```
CONTEXTO DE PESQUISA:
[COLE O JSON DO EXERCICIO 1 AQUI]

---

Voce agora vai simular uma entrevista. Existem dois papeis:

ENTREVISTADOR: Um jornalista curioso que faz perguntas instigantes
baseadas na pesquisa acima.

ESPECIALISTA: Um PhD com 20 anos de experiencia no topico, que
responde com profundidade mas de forma acessivel.

Gere uma entrevista com 6 perguntas e respostas. As perguntas devem:
1. Ir alem do que a pesquisa ja cobriu
2. Explorar nuances e complexidades
3. Pedir exemplos concretos e analogias
4. Abordar controversias com equilibrio
5. Terminar com uma previsao para o futuro

Formato:
**P: [pergunta do entrevistador]**
R: [resposta do especialista, 3-5 frases, com exemplos concretos]

/ RESEARCH CONTEXT:
[PASTE EXERCISE 1 JSON HERE]

---

You will now simulate an interview. There are two roles:

INTERVIEWER: A curious journalist who asks insightful questions
based on the research above.

EXPERT: A PhD with 20 years of experience in the topic, who
answers with depth but accessibly.

Generate an interview with 6 questions and answers. Questions should:
1. Go beyond what the research already covered
2. Explore nuances and complexities
3. Ask for concrete examples and analogies
4. Address controversies with balance
5. End with a prediction for the future

Format:
**Q: [interviewer question]**
A: [expert answer, 3-5 sentences, with concrete examples]
```

**O que observar:**
- O "especialista" adicionou informacao alem da pesquisa inicial?
- As respostas incluem exemplos concretos e dados?
- O tom e profissional mas acessivel?
- A entrevista flui naturalmente?

**Resultado esperado:** A entrevista deve funcionar como um "aprofundamento" da pesquisa. O conteudo gerado aqui enriquecera o artigo final com perspectivas de "especialista" e exemplos concretos.

---

### Exercicio 3: Gerador de Outline Hierarquico

**Objetivo:** Construir um gerador que transforma pesquisa + entrevista em uma estrutura organizada para o artigo.

**Instrucoes:**
1. Combine os outputs dos Exercicios 1 e 2
2. Gere um outline hierarquico completo
3. Cada secao deve ter descricao do conteudo e estimativa de palavras

**Prompt do gerador de outline:**
```
MATERIAL DE PESQUISA:
[JSON do Exercicio 1]

ENTREVISTA COM ESPECIALISTA:
[Output do Exercicio 2]

---

Voce e um editor-chefe de um blog de tecnologia premiado. Com base
no material acima, crie um outline detalhado para um artigo de blog
de ~2000 palavras.

Regras:
1. O artigo deve ser acessivel para um publico geral mas com profundidade
2. Cada secao deve ter um titulo engajante (nao generico)
3. Inclua pontos da entrevista como citacoes no outline
4. O outline deve seguir uma progressao logica: contexto → problema → solucao → futuro
5. Inclua sugestoes de onde inserir dados/estatisticas e imagens

Formato do outline:

# [Titulo provisorio do artigo]

## 1. [Titulo da secao] (~X palavras)
- Objetivo: [o que esta secao deve comunicar]
- Pontos a cobrir:
  - ponto 1
  - ponto 2
- Citacao da entrevista a incluir: "[trecho]"
- Imagem sugerida: [descricao da imagem]

## 2. [Titulo da secao] (~X palavras)
[mesma estrutura]

[Continue para todas as secoes necessarias]

## Conclusao (~X palavras)
- Call to action:
- Mensagem final:

/ [Same prompt translated to English]
```

**O que observar:**
- O outline tem uma progressao logica clara?
- Os titulos das secoes sao engajantes (nao genericos como "Introducao")?
- As estimativas de palavras somam ~2000?
- As citacoes da entrevista estao posicionadas estrategicamente?
- As sugestoes de imagem fazem sentido para cada secao?

**Resultado esperado:** Um outline tao detalhado que qualquer escritor (humano ou IA) poderia gerar o artigo completo a partir dele. Cada secao deve ter clareza sobre O QUE escrever e POR QUE.

---

### Exercicio 4: Analisador e Transferidor de Estilo de Escrita

**Objetivo:** Criar um sistema que analisa o estilo de um texto e replica esse estilo em conteudo novo.

**Instrucoes:**
1. Colete um texto de exemplo (2-3 paragrafos) de um autor/blog que voce admira
2. Use o LLM para extrair as caracteristicas de estilo
3. Use essas caracteristicas para gerar conteudo novo no mesmo estilo

**Passo 1 - Analise de estilo:**
```
Analise o estilo de escrita do texto abaixo e extraia suas caracteristicas.
Responda em formato estruturado.

TEXTO:
[COLE 2-3 PARAGRAFOS DO AUTOR/BLOG QUE VOCE ADMIRA]

Extraia:
{
  "tom": "[formal/informal/conversacional/academico/outro]",
  "complexidade_vocabular": "[simples/moderado/avancado]",
  "tamanho_medio_frases": "[curtas/medias/longas/variadas]",
  "uso_de_analogias": "[frequente/ocasional/raro]",
  "estrutura_paragrafos": "[curtos/medios/longos]",
  "voz": "[ativa/passiva/mista]",
  "recursos_retoricos": ["lista de recursos usados"],
  "pontuacao_caracteristica": ["uso de travessoes, parenteses, etc"],
  "nivel_de_humor": "[nenhum/sutil/moderado/alto]",
  "persona_do_autor": "[descricao em uma frase]",
  "exemplo_frase_tipica": "[frase que exemplifica o estilo]"
}

/ Analyze the writing style of the text below and extract its characteristics.
Respond in structured format.

TEXT:
[PASTE 2-3 PARAGRAPHS FROM THE AUTHOR/BLOG YOU ADMIRE]

Extract:
[same JSON structure with English field names]
```

**Passo 2 - Geracao com estilo transferido:**
```
PERFIL DE ESTILO:
[COLE O JSON DO PASSO 1]

CONTEUDO A ESCREVER:
Escreva 2 paragrafos sobre "[TOPICO DO SEU ARTIGO]" usando EXATAMENTE
o estilo descrito no perfil acima. Replique o tom, complexidade vocabular,
tamanho das frases, uso de analogias e todos os recursos retoricos identificados.

O conteudo deve soar como se o autor original o tivesse escrito.

/ STYLE PROFILE:
[PASTE JSON FROM STEP 1]

CONTENT TO WRITE:
Write 2 paragraphs about "[YOUR ARTICLE TOPIC]" using EXACTLY
the style described in the profile above. Replicate the tone,
vocabulary complexity, sentence length, use of analogies, and all
identified rhetorical devices.

The content should sound as if the original author wrote it.
```

**Passo 3 - Validacao:**
```
Aqui estao dois textos. O TEXTO A e do autor original. O TEXTO B
foi gerado para imitar o estilo. Avalie de 1 a 10 quao similar
e o estilo do TEXTO B em relacao ao TEXTO A.

TEXTO A (original):
[cole o texto original]

TEXTO B (gerado):
[cole o texto gerado]

Avalie: tom, ritmo, vocabulario, recursos retoricos, "voz" geral.
Aponte o que esta bom e o que precisa melhorar.

/ Here are two texts. TEXT A is from the original author. TEXT B
was generated to mimic the style. Rate from 1 to 10 how similar
TEXT B's style is to TEXT A.

[same structure in English]
```

**O que observar:**
- A analise de estilo capturou as nuances do autor?
- O texto gerado soa como o autor original?
- Quais aspectos do estilo sao mais faceis/dificeis de replicar?
- A validacao identificou gaps que voce nao percebeu?

**Resultado esperado:** Style transfer funciona melhor para autores com estilo marcante. O texto gerado deve ser "reconhecivelmente similar" mesmo que nao identico. Essa tecnica e essencial para manter consistencia ao longo de um artigo longo.

---

### Exercicio 5: Otimizador de Titulos

**Objetivo:** Criar um sistema que gera, avalia e seleciona o melhor titulo para o artigo.

**Instrucoes:**
1. Gere 10 opcoes de titulo
2. Avalie cada um com criterios especificos
3. Selecione o melhor com justificativa

**Prompt gerador de titulos:**
```
OUTLINE DO ARTIGO:
[Cole o outline do Exercicio 3]

---

Gere 10 opcoes de titulo para este artigo de blog. Os titulos devem variar em:
- Estilo: pergunta, lista, declaracao, how-to, controverso
- Tom: serio, curioso, urgente, inspirador, provocativo
- Comprimento: curto (5-7 palavras), medio (8-12), longo (13+)

Para cada titulo, indique:
1. O titulo
2. O estilo usado
3. O tom
4. Por que funcionaria (em uma frase)

Formato:
1. "[Titulo]" | Estilo: X | Tom: Y | Razao: Z

/ ARTICLE OUTLINE:
[Paste Exercise 3 outline]

---

Generate 10 title options for this blog article. Titles should vary in:
- Style: question, list, statement, how-to, controversial
- Tone: serious, curious, urgent, inspirational, provocative
- Length: short (5-7 words), medium (8-12), long (13+)

[same format as above]
```

**Prompt avaliador de titulos:**
```
Avalie os 10 titulos abaixo de 1 a 10 em cada criterio:
- Clareza: O leitor sabe do que se trata?
- Curiosidade: Gera vontade de clicar?
- SEO: Contem palavras-chave relevantes?
- Originalidade: Se destaca de titulos genericos?
- Precisao: Reflete fielmente o conteudo do artigo?

TITULOS:
[COLE OS 10 TITULOS]

CONTEXTO DO ARTIGO:
[COLE O RESUMO DO OUTLINE]

Para cada titulo, de notas nos 5 criterios e uma nota final media.
Depois, ranqueie do melhor ao pior e justifique sua escolha do #1.

Formato:
| # | Titulo | Clareza | Curiosidade | SEO | Original | Precisao | Media |
|---|--------|---------|-------------|-----|----------|----------|-------|

Top 3 e justificativa:
1. [melhor] - por que: ___
2. [segundo] - por que: ___
3. [terceiro] - por que: ___

/ [Same prompt in English]
```

**O que observar:**
- Quais estilos de titulo geraram as notas mais altas?
- Existe um trade-off entre SEO e criatividade?
- O titulo #1 e realmente o melhor na sua opiniao, ou o LLM priorizou algo diferente?
- Voce mudaria os pesos dos criterios para seu caso de uso?

**Resultado esperado:** Voce deve ter um titulo vencedor que equilibra engajamento (clique), clareza (promessa) e SEO (busca). O processo de gerar muitos e filtrar e mais eficaz do que tentar criar o titulo perfeito na primeira tentativa.

---

### Exercicio 6: Pipeline Completo - AI Blog Writer

**Objetivo:** Integrar todos os exercicios anteriores em um pipeline funcional de ponta a ponta.

**Instrucoes:**
1. Escolha um topico novo (nao use os anteriores)
2. Execute cada etapa na sequencia, usando o output de uma como input da proxima
3. Documente o processo e o resultado final

**Pipeline passo a passo:**

```
ETAPA 1: PESQUISA
- Input: "Inteligencia Artificial na educacao publica brasileira"
- Prompt: [Exercicio 1]
- Output: JSON de pesquisa
  |
  v
ETAPA 2: ENTREVISTA
- Input: JSON de pesquisa
- Prompt: [Exercicio 2]
- Output: Entrevista com especialista
  |
  v
ETAPA 3: OUTLINE
- Input: JSON de pesquisa + Entrevista
- Prompt: [Exercicio 3]
- Output: Outline hierarquico completo
  |
  v
ETAPA 4: ESTILO
- Input: Texto de referencia do blog alvo
- Prompt: [Exercicio 4 - Passo 1]
- Output: Perfil de estilo
  |
  v
ETAPA 5: GERACAO DO TEXTO
- Input: Outline + Perfil de estilo
- Prompt: [ver abaixo]
- Output: Artigo completo rascunho
  |
  v
ETAPA 6: TITULO
- Input: Outline + Artigo rascunho
- Prompt: [Exercicio 5]
- Output: Titulo otimizado
  |
  v
ETAPA 7: REVISAO E MELHORIA
- Input: Artigo rascunho
- Prompt: [ver abaixo]
- Output: Artigo final revisado
  |
  v
ETAPA 8: IMAGENS
- Input: Outline (sugestoes de imagem)
- Prompt: [Tecnicas dos Modulos 13-14]
- Output: Imagens ilustrativas
```

**Prompt da Etapa 5 - Geracao do texto (secao por secao):**
```
OUTLINE:
[Cole o outline completo]

PERFIL DE ESTILO:
[Cole o perfil de estilo]

---

Escreva a secao "[TITULO DA SECAO]" do artigo, seguindo:
1. O conteudo descrito no outline para esta secao
2. O estilo de escrita do perfil acima
3. A estimativa de palavras indicada (~X palavras)
4. Inclua a citacao da entrevista onde indicado
5. Transicao suave da secao anterior

Secao anterior (ultimos 2 paragrafos para contexto de transicao):
[Cole os ultimos paragrafos da secao anterior, ou "Esta e a primeira secao"]

/ [Same prompt in English]
```

**Prompt da Etapa 7 - Revisao:**
```
Revise o artigo abaixo como um editor profissional. Verifique:

1. COERENCIA: O texto flui logicamente de uma secao para outra?
2. REDUNDANCIA: Alguma ideia se repete desnecessariamente?
3. CLAREZA: Alguma frase e confusa ou ambigua?
4. DADOS: As estatisticas e afirmacoes sao plausíveis?
5. ENGAJAMENTO: O leitor se manteria interessado ate o final?
6. ESTILO: O tom e consistente ao longo de todo o artigo?

Para cada problema encontrado:
- Cite a frase/trecho problematico
- Explique o problema
- Sugira a correcao

Depois, reescreva o artigo inteiro com todas as correcoes aplicadas.

ARTIGO:
[COLE O ARTIGO RASCUNHO COMPLETO]

/ [Same prompt in English]
```

**Checklist do pipeline completo:**
- [ ] Pesquisa gerou material rico e estruturado?
- [ ] Entrevista adicionou profundidade?
- [ ] Outline tem progressao logica?
- [ ] Estilo e consistente ao longo do texto?
- [ ] Titulo e atrativo e preciso?
- [ ] Revisao melhorou a qualidade?
- [ ] Imagens complementam o conteudo?
- [ ] O resultado final e publicavel?

**O que observar:**
- Quanto tempo levou o pipeline completo?
- Qual etapa teve mais impacto na qualidade final?
- Onde um humano precisaria intervir?
- O resultado e realmente publicavel ou precisa de mais edicao?

**Resultado esperado:** Um artigo completo de ~2000 palavras, com titulo otimizado e sugestoes de imagens. O artigo deve ser de qualidade "90% publicavel" - bom o suficiente para publicar com revisoes minimas.

---

### Exercicio 7: Feynman - A Cozinha do Restaurante

**Objetivo:** Explicar o conceito de pipeline de aplicacao IA usando a analogia de uma cozinha de restaurante.

**Instrucoes:**
1. SEM consultar o material, explique como funciona um pipeline de aplicacao IA
2. Use a analogia da cozinha do restaurante
3. Mapeie cada "estacao" para uma etapa do pipeline
4. Explique por que NAO funciona ter um unico cozinheiro fazendo tudo

**Prompt para avaliacao:**
```
Vou colar minha explicacao sobre como aplicacoes de IA funcionam
usando a analogia de uma cozinha de restaurante. Avalie de 1 a 10 em:
- Clareza (alguem sem conhecimento tecnico entenderia?)
- Precisao (a analogia mapeia corretamente para conceitos reais?)
- Completude (cobriu por que pipeline > prompt unico?)
- Persuasao (convenceu sobre a importancia da abordagem?)

Minha explicacao:
[COLE SUA EXPLICACAO AQUI]

/ I will paste my explanation of how AI applications work using
the restaurant kitchen analogy. Rate from 1 to 10 on:
- Clarity (would a non-technical person understand?)
- Accuracy (does the analogy correctly map to real concepts?)
- Completeness (covered why pipeline > single prompt?)
- Persuasion (convinced about the importance of the approach?)

My explanation:
[PASTE YOUR EXPLANATION HERE]
```

**Pontos que sua explicacao deveria cobrir:**
- Cada estacao (etapa) se especializa em uma funcao
- O resultado de uma estacao alimenta a proxima (prompt chaining)
- Um unico cozinheiro fazendo tudo = prompt unico (sobrecarrega e resultado mediano)
- O chef (voce) coordena e garante qualidade em cada ponto
- Diferentes estacoes podem usar "equipamentos" diferentes (modelos diferentes)
- O pedido do cliente (input) e transformado passo a passo no prato final (output)

**Resultado esperado:** Se voce conseguiu explicar o pipeline completo sem jargao e seu ouvinte entendeu por que cada etapa importa, voce dominou a arquitetura de aplicacoes com IA.

---

## Checkpoint Feynman

Antes de avancar para o proximo modulo, responda SEM consultar o material:

1. **Por que um pipeline de etapas e melhor do que um unico prompt gigante?** (Dica: especializacao vs generalismo)
2. **Quais sao as etapas do AI Blog Writer e por que elas seguem essa ordem?** (Dica: voce nao cozinha o prato antes de comprar os ingredientes)
3. **Como style transfer funciona e por que e importante para consistencia?** (Dica: analisar → extrair → replicar)
4. **Onde um humano deveria intervir no pipeline e por que?** (Dica: revisao, validacao de fatos, decisoes editoriais)

Se nao conseguiu responder com confianca, releia o modulo antes de prosseguir.

---

## Resumo

- **Aplicacoes com IA sao pipelines, nao prompts unicos** - cada etapa e especializada, como estacoes em uma cozinha de restaurante.
- **O output de uma etapa alimenta a proxima** - pesquisa → entrevista → outline → texto → revisao → titulo → imagens.
- **Style transfer garante consistencia** - analise o estilo desejado, extraia caracteristicas, e aplique na geracao.
- **Gerar muitos e filtrar e melhor que acertar de primeira** - titulos, estruturas, e conteudo se beneficiam de gerar opcoes e selecionar.
- **O humano e o chef** - voce coordena, revisa pontos criticos e garante qualidade. A IA cozinha, voce supervisiona.
- **Pipeline completo e reutilizavel** - uma vez construido, voce pode trocar o topico e rodar novamente. O processo e o produto real.
