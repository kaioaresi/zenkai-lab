# Modulo 13 - Prompt Engineering para Imagens

> Analogia Feynman: Gerar uma imagem com IA e como descrever uma cena para um pintor cego talentoso. Ele nunca viu o mundo, mas aprendeu padroes incriveis de milhoes de descricoes. Quanto mais detalhada e precisa for sua descricao, mais proxima da sua visao sera a pintura. Se voce disser "pinte um gato", ele pinta algo generico. Se disser "pinte um gato persa laranja dormindo em uma janela com luz do por-do-sol, estilo aquarela", voce tera uma obra de arte.

---

## Teoria (30%)

### Como Modelos de Imagem Diferem de Modelos de Texto

Enquanto LLMs preveem o proximo token em uma sequencia de texto, modelos de imagem funcionam de forma fundamentalmente diferente. Eles usam um processo chamado **difusao** (diffusion).

**Analogia Feynman - Limpando um Quarto Bagunçado:**

Imagine um quarto completamente bagunçado - roupas no chao, livros espalhados, coisas fora do lugar. Isso e o "ruido" (noise). O modelo de difusao aprendeu a "limpar" esse quarto passo a passo, organizando tudo ate chegar em uma imagem perfeita.

O processo de treinamento funciona ao contrario:
1. Pega uma foto perfeita (quarto limpo)
2. Adiciona ruido gradualmente (vai bagunçando o quarto)
3. O modelo aprende a reverter cada passo de bagunca

Na hora de gerar, o modelo comeca com ruido puro (quarto totalmente bagunçado) e vai "limpando" ate formar a imagem que voce pediu.

### Principais Modelos de Geracao de Imagem

| Modelo | Empresa | Destaque | Acesso |
|--------|---------|----------|--------|
| DALL-E 3 | OpenAI | Integrado ao ChatGPT, bom com texto em imagens | API / ChatGPT (gratuito e Plus) |
| Midjourney | Midjourney Inc. | Qualidade artistica superior, estetica unica | Discord / Web |
| Stable Diffusion (SDXL) | Stability AI | Open-source, customizavel, local | Local / APIs |
| Google Gemini / Imagen 3 | Google | Multimodal nativo, integrado ao ecossistema Google | Gemini (gratuito) / API |
| Adobe Firefly | Adobe | Foco comercial, treinado em conteudo licenciado | Adobe Creative Suite |
| Leonardo AI | Leonardo AI | Interface intuitiva, bom free tier | Web (150 tokens/dia gratis) |
| Microsoft Designer | Microsoft | Gerador integrado ao ecossistema Microsoft | Web (gratuito) |
| Playground AI | Playground | Interface simples, boa qualidade | Web (gratuito) |
| Ideogram | Ideogram | Excelente com texto em imagens | Web (free tier) |

### Text to Video

A fronteira mais recente da IA generativa e a geracao de video a partir de texto:

- **Sora (OpenAI):** Videos realistas de ate 1 minuto a partir de prompts textuais
- **Runway Gen-3:** Ferramenta profissional para geracao e edicao de video com IA
- **Pika Labs:** Geracao de video com interface simples
- **Stable Video Diffusion:** Versao open-source para geracao de video

O principio e similar a imagens, mas adicionando a dimensao temporal - o modelo aprende a "limpar" frames sequenciais mantendo consistencia entre eles.

### Modificadores de Formato

Modificadores de formato dizem ao modelo COMO a imagem deve parecer em termos de midia ou tecnica:

| Modificador | Efeito | Exemplo de Prompt |
|-------------|--------|-------------------|
| `stock photo` | Foto profissional, limpa, corporativa | "stock photo of a team meeting" |
| `oil painting` | Pintura a oleo, texturas ricas, classica | "oil painting of a sunset over mountains" |
| `illustration` | Desenho ilustrado, estilo editorial | "illustration of a fox reading a book" |
| `dashcam footage` | Perspectiva de camera de carro, realista | "dashcam footage of a rainy highway" |
| `Minecraft screenshot` | Estilo pixelado, blocos, estetica de game | "Minecraft screenshot of a castle" |
| `watercolor` | Aquarela, cores fluidas, artistico | "watercolor of cherry blossoms" |
| `3D render` | Renderizacao 3D, CGI | "3D render of a futuristic city" |
| `pencil sketch` | Desenho a lapis, linhas finas | "pencil sketch of a portrait" |
| `pixel art` | Arte pixelada, retro gaming | "pixel art of a dragon" |
| `photograph` | Foto realista, alta resolucao | "photograph of a coffee shop interior" |

### Modificadores de Estilo Artistico

Modificadores de estilo adicionam uma estetica ou referencia artistica especifica:

- **Artistas classicos:** "in the style of Van Gogh", "Monet-inspired", "Rembrandt lighting"
- **Movimentos artisticos:** "Art Deco", "Bauhaus", "Art Nouveau", "Impressionist"
- **Estilos modernos:** "cyberpunk", "vaporwave", "steampunk", "solarpunk"
- **Estilos de design:** "minimalist", "flat design", "isometric", "brutalist"
- **Estilos de midia:** "anime", "comic book", "Pixar style", "Studio Ghibli"

### Quality Boosters

Termos que melhoram a qualidade geral da imagem gerada:

```
Resolucao/Qualidade: "8K", "ultra HD", "high resolution", "4K UHD"
Iluminacao: "dramatic lighting", "golden hour", "studio lighting", "rim lighting"
Detalhes: "highly detailed", "intricate details", "sharp focus", "hyperrealistic"
Composicao: "rule of thirds", "cinematic composition", "depth of field", "bokeh"
Renderizacao: "octane render", "unreal engine", "ray tracing", "photorealistic"
```

**Atencao:** Nem todos os quality boosters funcionam em todos os modelos. Alguns como "octane render" funcionam melhor no Stable Diffusion/Midjourney. Teste e ajuste para cada modelo.

### Negative Prompts

Negative prompts dizem ao modelo o que voce NAO quer na imagem. Sao extremamente uteis para remover artefatos e elementos indesejados.

```
Prompt: "portrait of a woman in a garden"
Negative prompt: "blurry, deformed hands, extra fingers, low quality,
                  watermark, text, ugly, disfigured"
```

**Negative prompts comuns e uteis:**
- Qualidade: `low quality, blurry, pixelated, jpeg artifacts, noisy`
- Anatomia: `deformed hands, extra fingers, extra limbs, bad anatomy`
- Elementos: `watermark, signature, text, logo, frame, border`
- Estilo: `cartoon, anime, illustration` (quando quer foto realista)

**Nota:** DALL-E 3 e Gemini nao suportam negative prompts diretamente da mesma forma que Stable Diffusion/Midjourney. Neles, voce integra as negacoes ao prompt principal: "a portrait without watermarks, no text overlays".

### Weighted Terms (Termos Ponderados)

Voce pode dar mais ou menos enfase a partes do prompt usando pesos:

**Sintaxe no Midjourney:**
```
a (cat:1.5) sitting on a (throne:0.8) --v 6
```
O gato tera mais destaque que o trono.

**Sintaxe no Stable Diffusion (AUTOMATIC1111):**
```
a (cat:1.5) sitting on a (throne:0.8)
```
Ou usando colchetes para reduzir peso:
```
a (cat) sitting on a [throne]
```

**Sintaxe no Midjourney com `::` (multi-prompt):**
```
cat::2 throne::1 royal setting::1.5
```

### Engenharia Reversa de Prompts

Engenharia reversa e olhar uma imagem gerada por IA e tentar deduzir qual prompt a gerou. E uma habilidade essencial para aprender com imagens que voce admira.

**Processo:**
1. Observe a imagem e identifique: sujeito, estilo, iluminacao, composicao, cores
2. Identifique o formato provavel (foto, ilustracao, pintura)
3. Identifique o estilo artistico (se houver)
4. Note detalhes de qualidade (resolucao, nivel de detalhe)
5. Monte um prompt que combinaria todos esses elementos

**Ferramentas uteis:**
- CLIP Interrogator: analisa imagens e sugere prompts
- Midjourney `/describe`: envia uma imagem e recebe sugestoes de prompts
- Sites como PromptHero e Civitai: repositorios de prompts com imagens

### Prompting com Imagem de Referencia

Muitos modelos permitem enviar uma imagem como referencia junto com o prompt textual:

- **Midjourney:** Arraste a imagem + prompt textual. Use `--iw` para controlar o peso da imagem
- **DALL-E 3:** Upload de imagem no ChatGPT como referencia de estilo
- **Stable Diffusion:** Img2Img permite usar uma imagem base e transformar com um prompt
- **Gemini:** Upload de imagem e peca modificacoes ou variacoes

```
Midjourney: [URL da imagem] a cat in this same style --iw 1.5

/ ChatGPT+DALL-E: "Generate an image in the same style as the uploaded
image, but replace the subject with a cat reading a book"
```

---

## Pratica (70%)

> **Ferramentas Gratuitas para os Exercicios**
>
> Voce NAO precisa de assinatura paga para fazer os exercicios deste modulo. Use qualquer uma destas opcoes gratuitas:
>
> | Ferramenta | Acesso | Observacoes |
> |------------|--------|-------------|
> | **DALL-E via ChatGPT gratuito** | [chat.openai.com](https://chat.openai.com) | Gera imagens diretamente no chat, com limite diario |
> | **Microsoft Designer** | [designer.microsoft.com](https://designer.microsoft.com) | Totalmente gratuito, gera imagens com DALL-E |
> | **Leonardo AI** | [leonardo.ai](https://leonardo.ai) | Free tier com 150 tokens/dia, interface completa |
> | **Playground AI** | [playground.ai](https://playground.ai) | Gratuito, interface intuitiva, bom para experimentar |
> | **Ideogram** | [ideogram.ai](https://ideogram.ai) | Free tier, excelente para texto em imagens |
>
> Todos os exercicios abaixo podem ser feitos com qualquer uma dessas ferramentas. Quando o exercicio mencionar Midjourney ou Stable Diffusion, adapte o prompt para a ferramenta que voce estiver usando - os conceitos sao os mesmos.

---

### Exercicio 1: Mesmo Sujeito, 3 Formatos Diferentes

**Objetivo:** Entender como modificadores de formato transformam completamente a mesma ideia.

**Instrucoes:**
1. Escolha um sujeito simples (ex: "um gato em um telhado" / "a cat on a rooftop")
2. Gere 3 imagens usando exatamente o mesmo sujeito, mudando apenas o formato
3. Compare os resultados lado a lado

**Prompts para usar:**

Formato 1 - Stock Photo:
```
stock photo of a cat sitting on a rooftop at sunset, professional photography

/ foto profissional de estoque de um gato sentado em um telhado ao por do sol
```

Formato 2 - Oil Painting:
```
oil painting of a cat sitting on a rooftop at sunset, rich textures, canvas

/ pintura a oleo de um gato sentado em um telhado ao por do sol, texturas ricas
```

Formato 3 - Illustration:
```
digital illustration of a cat sitting on a rooftop at sunset,
editorial style, clean lines

/ ilustracao digital de um gato sentado em um telhado ao por do sol,
estilo editorial, linhas limpas
```

**O que observar:**
- Como a mesma cena muda drasticamente com cada formato?
- Qual formato transmitiu melhor a "sensacao" do por do sol?
- Os detalhes do gato mudaram? (textura do pelo, proporcoes, expressao)
- Algum formato gerou artefatos ou problemas?

**Resultado esperado:** Voce deve perceber que o formato e tao importante quanto o sujeito. A mesma cena pode evocar emocoes completamente diferentes dependendo do formato escolhido.

---

### Exercicio 2: Adicionando Estilos Artisticos

**Objetivo:** Aprender a combinar sujeito + formato + estilo artistico para controle preciso.

**Instrucoes:**
1. Use o MESMO sujeito do Exercicio 1
2. Agora adicione modificadores de estilo artistico
3. Gere 3 variacoes e compare

**Prompts para usar:**

Estilo 1 - Van Gogh:
```
a cat sitting on a rooftop at sunset, in the style of Vincent van Gogh,
swirling brushstrokes, Starry Night color palette, post-impressionist

/ um gato em um telhado ao por do sol, no estilo de Vincent van Gogh,
pinceladas em espiral, paleta de cores de Noite Estrelada, pos-impressionista
```

Estilo 2 - Cyberpunk:
```
a cat sitting on a rooftop at sunset, cyberpunk style, neon lights,
futuristic cityscape, rain-soaked streets below, blade runner aesthetic

/ um gato em um telhado ao por do sol, estilo cyberpunk, luzes neon,
paisagem urbana futurista, ruas molhadas de chuva abaixo, estetica blade runner
```

Estilo 3 - Minimalist:
```
a cat sitting on a rooftop at sunset, minimalist style, simple shapes,
limited color palette, negative space, clean design, geometric

/ um gato em um telhado ao por do sol, estilo minimalista, formas simples,
paleta de cores limitada, espaco negativo, design limpo, geometrico
```

**O que observar:**
- Como o estilo muda a "historia" que a imagem conta?
- O estilo Van Gogh manteve o gato reconhecivel ou ficou abstrato demais?
- O cyberpunk adicionou elementos que voce nao pediu? (neon, hologramas, etc.)
- O minimalista removeu detalhes demais ou ficou na medida?

**Resultado esperado:** Voce percebera que estilos artisticos carregam "bagagem cultural" - cyberpunk automaticamente traz neon e chuva, Van Gogh traz pinceladas em espiral. O modelo associa o estilo a um conjunto de caracteristicas visuais.

---

### Exercicio 3: Dominando Negative Prompts

**Objetivo:** Aprender a usar negative prompts para refinar e corrigir imagens.

**Instrucoes:**
1. Gere uma imagem SEM negative prompts
2. Analise os problemas
3. Adicione negative prompts para corrigir cada problema
4. Compare antes e depois

**Passo 1 - Gere sem negative prompt:**
```
realistic portrait of a medieval knight in armor, forest background

/ retrato realista de um cavaleiro medieval em armadura, fundo de floresta
```

**Passo 2 - Anote os problemas tipicos:**
- Maos deformadas?
- Texto ou watermarks indesejados?
- Fundo confuso?
- Qualidade baixa em alguma area?
- Elementos anatomicos errados?

**Passo 3 - Adicione negative prompts (Stable Diffusion / Midjourney):**
```
Prompt: realistic portrait of a medieval knight in armor, forest background,
highly detailed, sharp focus, 8K

Negative prompt: blurry, deformed hands, extra fingers, bad anatomy,
low quality, watermark, text, signature, ugly, disfigured,
out of frame, cropped, worst quality, jpeg artifacts
```

**Para DALL-E 3 / Gemini (integre ao prompt):**
```
realistic portrait of a medieval knight in armor, forest background,
highly detailed, sharp focus. The image should have no watermarks,
no text overlays, no deformed features, proper hand anatomy,
high quality rendering.

/ retrato realista de um cavaleiro medieval em armadura, fundo de floresta,
muito detalhado, foco nitido. A imagem nao deve ter marcas d'agua,
sem texto sobreposto, sem deformacoes, anatomia correta das maos,
renderizacao de alta qualidade.
```

**O que observar:**
- Quais problemas os negative prompts resolveram?
- Algum negative prompt teve efeito inesperado? (ex: removeu detalhes desejados)
- Quantos negative prompts sao "demais"?

**Resultado esperado:** Voce deve notar melhoria significativa, especialmente em anatomia e qualidade. Negative prompts sao como um "filtro de qualidade" - eles nao adicionam nada, mas removem o que atrapalha.

---

### Exercicio 4: Termos Ponderados

**Objetivo:** Aprender a controlar a enfase visual em diferentes elementos do prompt.

**Instrucoes:**
1. Crie um prompt com 3 elementos distintos
2. Gere variacoes mudando os pesos de cada elemento
3. Compare como a enfase visual muda

**Versao A - Enfase equilibrada:**
```
Midjourney: a wizard casting spells in a enchanted forest with a dragon --v 6
Stable Diffusion: a wizard casting spells in an enchanted forest with a dragon
```

**Versao B - Enfase no mago:**
```
Midjourney: a wizard::3 casting spells in a enchanted forest::1 with a dragon::1 --v 6
Stable Diffusion: a (wizard:1.8) casting spells in an (enchanted forest:0.8) with a (dragon:0.8)
```

**Versao C - Enfase no dragao:**
```
Midjourney: a wizard::1 casting spells in a enchanted forest::1 with a dragon::3 --v 6
Stable Diffusion: a (wizard:0.8) casting spells in an (enchanted forest:0.8) with a (dragon:1.8)
```

**Versao D - Enfase na floresta:**
```
Midjourney: a wizard::1 casting spells in a enchanted forest::3 with a dragon::1 --v 6
Stable Diffusion: a (wizard:0.8) casting spells in an (enchanted forest:1.8) with a (dragon:0.8)
```

**O que observar:**
- O elemento com mais peso ficou mais proeminente/central na composicao?
- Os elementos com menos peso ficaram menores, mais ao fundo, ou menos detalhados?
- Algum peso muito alto causou artefatos ou distorcoes?
- Qual combinacao de pesos gerou a imagem mais harmoniosa?

**Resultado esperado:** Voce deve perceber que pesos altos (~1.5-2.0) funcionam bem, mas pesos excessivos (>2.5) podem causar distorcoes. O peso controla nao apenas o tamanho, mas o nivel de detalhe e a proeminencia na composicao.

---

### Exercicio 5: Engenharia Reversa de Imagem

**Objetivo:** Desenvolver a habilidade de "ler" uma imagem e traduzir seus elementos visuais em um prompt.

**Instrucoes:**
1. Encontre uma imagem gerada por IA que voce admira (sites como PromptHero, Civitai, ou r/midjourney)
2. SEM ver o prompt original, analise a imagem sistematicamente
3. Escreva seu prompt baseado na analise
4. Gere a imagem e compare com a original
5. Depois, se disponivel, compare seu prompt com o original

**Template de analise:**

```
ANALISE DA IMAGEM:

1. SUJEITO: O que/quem e o foco principal?
   Resposta: ___

2. FORMATO: Foto? Ilustracao? Pintura? 3D?
   Resposta: ___

3. ESTILO: Algum estilo artistico reconhecivel?
   Resposta: ___

4. ILUMINACAO: De onde vem a luz? Que tipo? (natural, neon, dramatica)
   Resposta: ___

5. CORES: Paleta dominante? Tons quentes ou frios?
   Resposta: ___

6. COMPOSICAO: Angulo da camera? Close-up? Wide shot?
   Resposta: ___

7. DETALHES: Texturas, padroes, elementos secundarios?
   Resposta: ___

8. ATMOSFERA: Que emocao a imagem transmite?
   Resposta: ___

MEU PROMPT RECONSTRUIDO:
[Combine todos os elementos acima em um prompt coeso]
```

**Prompt para o LLM ajudar na analise (se tiver modelo multimodal):**
```
Analyze this image as if you were reverse-engineering the prompt used
to generate it. Identify: subject, format, art style, lighting, color palette,
composition, notable details, and overall mood. Then write a prompt
that could reproduce a similar image.

/ Analise esta imagem como se voce estivesse fazendo engenharia reversa
do prompt usado para gera-la. Identifique: sujeito, formato, estilo artistico,
iluminacao, paleta de cores, composicao, detalhes notaveis e atmosfera geral.
Depois escreva um prompt que poderia reproduzir uma imagem similar.
```

**O que observar:**
- Quais elementos voce identificou que nao teria pensado em incluir?
- Seu prompt gerou algo parecido com o original?
- O que faltou no seu prompt para chegar mais perto?

**Resultado esperado:** Nas primeiras tentativas, sua imagem sera "parecida mas diferente". Com pratica, voce desenvolvera um olho treinado para identificar todos os elementos que compoem uma imagem gerada por IA.

---

### Exercicio 6: Permutation Prompting - Grid de Variacoes

**Objetivo:** Criar uma matriz sistematica testando combinacoes de formato x sujeito x estilo.

**Instrucoes:**
1. Defina 3 formatos, 3 sujeitos e 3 estilos
2. Gere todas as 27 combinacoes (ou pelo menos 9 para cobrir a diagonal)
3. Organize os resultados em uma grid visual

**Sua grid:**

| | Gato / Cat | Castelo / Castle | Astronauta / Astronaut |
|---|---|---|---|
| **Stock Photo + Minimalist** | [Gerar] | [Gerar] | [Gerar] |
| **Oil Painting + Van Gogh** | [Gerar] | [Gerar] | [Gerar] |
| **Illustration + Cyberpunk** | [Gerar] | [Gerar] | [Gerar] |

**Template de prompt:**
```
[FORMAT] of a [SUBJECT], [STYLE] style, highly detailed, 8K

Exemplos:
- "stock photo of a cat, minimalist style, highly detailed, 8K"
- "oil painting of a castle, Van Gogh style, highly detailed, 8K"
- "digital illustration of an astronaut, cyberpunk style, highly detailed, 8K"
```

**No Midjourney (permutation nativa):**
```
{stock photo, oil painting, digital illustration} of a {cat, castle, astronaut},
{minimalist, Van Gogh, cyberpunk} style, highly detailed --v 6
```

**O que observar:**
- Quais combinacoes funcionaram surpreendentemente bem?
- Quais combinacoes foram "estranhas" ou geraram resultados incoerentes?
- Algum sujeito se adaptou melhor a certos estilos do que outros?
- Quais padroes voce nota ao longo das linhas e colunas?

**Resultado esperado:** Voce tera uma visao panoramica de como formato, sujeito e estilo interagem. Algumas combinacoes serao magicas (astronauta + cyberpunk), outras serao curiosas (castelo + minimalista). Essa tecnica e essencial para explorar o espaco de possibilidades rapidamente.

---

### Exercicio 7: Text-to-Video - Primeiros Passos

**Objetivo:** Experimentar a geracao de video a partir de texto e entender as diferencas em relacao a imagens estaticas.

**Ferramentas gratuitas para este exercicio:**
- **Runway Gen-3** (free tier - 3 geracoes): [runwayml.com](https://runwayml.com)
- **Pika Labs** (free tier): [pika.art](https://pika.art)
- **Kling AI** (free tier): [klingai.com](https://klingai.com)
- **Luma Dream Machine** (free tier): [lumalabs.ai/dream-machine](https://lumalabs.ai/dream-machine)

**Instrucoes:**
1. Escolha uma das ferramentas acima e crie uma conta gratuita
2. Gere 3 videos curtos (3-5 segundos) usando os prompts abaixo
3. Compare os resultados com imagens estaticas geradas com o mesmo prompt

**Prompts para usar:**

Video 1 - Movimento simples:
```
A cat walking slowly across a sunlit windowsill, soft morning light,
photorealistic, smooth motion

/ Um gato caminhando lentamente por um parapeito de janela ensolarado,
luz suave da manha, fotorrealista, movimento suave
```

Video 2 - Camera em movimento:
```
Slow cinematic dolly shot through an enchanted forest,
glowing mushrooms, floating particles, magical atmosphere

/ Dolly shot cinematografico lento atraves de uma floresta encantada,
cogumelos brilhantes, particulas flutuantes, atmosfera magica
```

Video 3 - Acao:
```
A paper airplane flying through a colorful abstract sky,
looping and spinning, dynamic camera following the plane

/ Um aviao de papel voando por um ceu abstrato colorido,
fazendo loops e girando, camera dinamica seguindo o aviao
```

**O que observar:**
- O movimento ficou fluido ou "estranho"? (Artefatos de movimento sao comuns)
- A consistencia se manteve ao longo dos frames? (Objetos mudam de forma?)
- O prompt precisou de informacoes extras que nao seriam necessarias em imagens? (direcao de camera, tipo de movimento)
- Qual a diferenca entre descrever uma cena estatica e descrever uma cena em movimento?

**Resultado esperado:** Voce percebera que prompts para video exigem descricao de MOVIMENTO e CAMERA, alem dos elementos visuais. A qualidade atual ainda tem limitacoes (artefatos, inconsistencias), mas evolui rapidamente. A habilidade de descrever movimento sera cada vez mais valiosa.

---

### Exercicio 8: Feynman - Explique Difusao com a Analogia do Quarto

**Objetivo:** Consolidar o entendimento de como modelos de difusao funcionam usando a tecnica Feynman.

**Instrucoes:**
1. SEM consultar o material acima, escreva uma explicacao de como modelos de difusao geram imagens
2. Use a analogia de "limpar um quarto bagunçado"
3. Explique para alguem que nunca ouviu falar de IA
4. Cubra: treinamento, geracao, o papel do prompt, por que as vezes da errado

**Prompt para avaliacao:**
```
Vou colar abaixo minha explicacao sobre como modelos de difusao geram imagens.
Avalio de 1 a 10 em:
- Clareza (um leigo entenderia?)
- Precisao tecnica (a analogia e fiel ao processo real?)
- Completude (cobriu treinamento, geracao e o papel do prompt?)

Minha explicacao:
[COLE SUA EXPLICACAO AQUI]

/ I will paste below my explanation of how diffusion models generate images.
Rate from 1 to 10 on:
- Clarity (would a layperson understand?)
- Technical accuracy (is the analogy faithful to the real process?)
- Completeness (did it cover training, generation, and the role of the prompt?)

My explanation:
[PASTE YOUR EXPLANATION HERE]
```

**Pontos que sua explicacao deveria cobrir:**
- O treinamento e "bagunçar" fotos reais passo a passo e aprender a reverter
- A geracao e comecar do caos total e "limpar" seguindo as instrucoes do prompt
- O prompt e como um "manual de organizacao" que diz como o quarto deve ficar
- Erros acontecem quando o modelo "interpreta mal" as instrucoes (ambiguidade no prompt)
- Cada passo de "limpeza" (denoising step) remove um pouco de ruido

**Resultado esperado:** Se voce conseguiu explicar o processo completo usando apenas a analogia do quarto, sem jargao tecnico, voce dominou o conceito. Se alguma parte ficou confusa, volte a secao de teoria.

---

## Checkpoint Feynman

Antes de avancar para o proximo modulo, responda SEM consultar o material:

1. **Qual a diferenca fundamental entre como LLMs geram texto e como modelos de difusao geram imagens?** (Dica: um preve tokens, o outro "limpa" ruido)
2. **O que sao quality boosters e por que nao funcionam igualmente em todos os modelos?** (Dica: cada modelo foi treinado em dados diferentes)
3. **Quando usar negative prompts e quando integrar as negacoes ao prompt principal?** (Dica: depende do modelo)
4. **O que e engenharia reversa de prompts de imagem e por que e uma habilidade valiosa?** (Dica: aprender com o trabalho dos outros)

Se nao conseguiu responder com confianca, releia o modulo antes de prosseguir.

---

## Resumo

- **Modelos de difusao "limpam ruido"** - diferente de LLMs que preveem tokens, modelos de imagem aprendem a transformar caos em imagens organizadas, passo a passo.
- **Modificadores sao suas ferramentas** - formato (stock photo, oil painting), estilo (Van Gogh, cyberpunk), e quality boosters (8K, highly detailed) sao os "adjetivos" do seu prompt visual.
- **Negative prompts removem o indesejado** - em vez de so dizer o que quer, diga tambem o que NAO quer. E como um escultor removendo o excesso de marmore.
- **Pesos controlam enfase** - use termos ponderados para dizer ao modelo onde focar a atencao visual. Mas cuidado com pesos extremos.
- **Engenharia reversa e aprendizado** - analisar imagens que voce admira e reconstruir seus prompts e uma das formas mais rapidas de evoluir.
- **Permutation prompting e exploracao sistematica** - criar grids de variacoes permite mapear o espaco de possibilidades rapidamente.
- **Text-to-video e a proxima fronteira** - prompts para video exigem descricao de movimento e camera, alem dos elementos visuais. Ferramentas gratuitas como Pika e Luma ja permitem experimentar.
