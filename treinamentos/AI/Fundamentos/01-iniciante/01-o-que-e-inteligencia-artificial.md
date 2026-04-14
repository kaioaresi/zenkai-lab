# Modulo 01 - O que e Inteligencia Artificial

## 1.1 Definicao de Inteligencia Artificial

AI e o campo da ciencia da computacao dedicado a criar sistemas capazes de realizar tarefas que normalmente requerem inteligencia humana: perceber, raciocinar, aprender, decidir e gerar linguagem.

Existem multiplas definicoes academicas, organizadas em dois eixos:

| | **Pensamento** | **Comportamento** |
|---|---|---|
| **Humano** | Sistemas que pensam como humanos (ciencia cognitiva) | Sistemas que agem como humanos (Teste de Turing) |
| **Racional** | Sistemas que pensam racionalmente (logica formal) | Sistemas que agem racionalmente (agentes racionais) |

> Referencia: Russell & Norvig, *Artificial Intelligence: A Modern Approach* - o livro-texto padrao da area.
> https://aima.cs.berkeley.edu/

A definicao moderna dominante e a de **agente racional**: um sistema que percebe seu ambiente e toma acoes para maximizar alguma medida de desempenho.

---

## 1.2 Breve Historia da AI

### Nascimento (1943-1956)
- **1943**: McCulloch & Pitts criam o primeiro modelo matematico de neuronio artificial
- **1950**: Alan Turing publica *Computing Machinery and Intelligence* e propoe o Teste de Turing
  - Paper original: https://academic.oup.com/mind/article/LIX/236/433/986238
- **1956**: Conferencia de Dartmouth - John McCarthy cunha o termo "Artificial Intelligence"
  - Proposta original: http://jmc.stanford.edu/articles/dartmouth/dartmouth.pdf

### Primeiros Avancos (1956-1974)
- **1957**: Frank Rosenblatt cria o Perceptron (primeiro algoritmo de aprendizado)
- **1966**: ELIZA - primeiro chatbot (Joseph Weizenbaum, MIT)
- **1969**: Minsky & Papert publicam *Perceptrons*, mostrando limitacoes de redes de camada unica

### AI Winters (1974-1993)
- **Primeiro inverno (1974-1980)**: expectativas infladas, financiamento cortado
- **Sistemas especialistas (1980s)**: regras if-then codificadas manualmente (MYCIN, XCON)
- **Segundo inverno (1987-1993)**: sistemas especialistas nao escalavam

### Renascimento (1993-2011)
- **1997**: Deep Blue (IBM) derrota Kasparov no xadrez
- **2006**: Geoffrey Hinton revive redes neurais profundas ("Deep Learning")
  - Paper: https://www.cs.toronto.edu/~hinton/absps/fastnc.pdf
- **2011**: Watson (IBM) vence Jeopardy!

### Era do Deep Learning (2012-presente)
- **2012**: AlexNet vence ImageNet por margem massiva - inicio da era deep learning
  - Paper: https://papers.nips.cc/paper/2012/hash/c399862d3b9d6b76c8436e924a68c45b-Abstract.html
- **2014**: GANs (Goodfellow) - redes que geram conteudo
- **2016**: AlphaGo (DeepMind) derrota Lee Sedol no Go
- **2017**: Paper "Attention Is All You Need" - arquitetura Transformer
  - Paper: https://arxiv.org/abs/1706.03762
- **2018-2020**: BERT, GPT-2, GPT-3 - revolucao dos language models
- **2022-presente**: ChatGPT, Claude, Gemini, Llama - AI generativa mainstream

> Timeline interativa: https://www.aihistory.org/

---

## 1.3 Taxonomia da AI

### Por Capacidade
| Tipo | Descricao | Status |
|------|-----------|--------|
| **Narrow AI (ANI)** | Especialista em uma tarefa (ex: jogar xadrez, traduzir) | Existe hoje |
| **General AI (AGI)** | Capaz de qualquer tarefa intelectual humana | Em pesquisa |
| **Super AI (ASI)** | Supera humanos em todas as tarefas cognitivas | Teorico |

Tudo que usamos hoje (GPT, Claude, reconhecimento facial, carros autonomos) e **Narrow AI**, mesmo que parecam "inteligentes". Um modelo de linguagem nao sabe jogar xadrez nativamente; um modelo de xadrez nao sabe conversar.

### Por Abordagem
| Abordagem | Metodo | Exemplo |
|-----------|--------|---------|
| **Simbolica (GOFAI)** | Regras logicas, representacao de conhecimento | Sistemas especialistas, Prolog |
| **Conexionista** | Redes neurais, aprendizado por exemplos | Deep learning, transformers |
| **Evolutiva** | Algoritmos geneticos, selecao natural | Neuroevolucao, programacao genetica |
| **Bayesiana** | Probabilidade, inferencia estatistica | Redes bayesianas, filtros de Kalman |
| **Hibrida** | Combinacao de abordagens | Neurosimbolico, AlphaProof |

### Por Tipo de Aprendizado (Preview - detalhado no Modulo 03)
- **Supervisionado**: aprende de exemplos rotulados (input -> output desejado)
- **Nao-supervisionado**: encontra padroes sem rotulos
- **Por reforco**: aprende por tentativa e erro com recompensas
- **Auto-supervisionado**: gera seus proprios rotulos a partir dos dados

---

## 1.4 AI vs Machine Learning vs Deep Learning

```
┌─────────────────────────────────────────┐
│           Inteligencia Artificial        │
│  ┌───────────────────────────────────┐  │
│  │        Machine Learning           │  │
│  │  ┌─────────────────────────────┐  │  │
│  │  │       Deep Learning         │  │  │
│  │  │  ┌───────────────────────┐  │  │  │
│  │  │  │   Generative AI       │  │  │  │
│  │  │  │   (LLMs, Diffusion)   │  │  │  │
│  │  │  └───────────────────────┘  │  │  │
│  │  └─────────────────────────────┘  │  │
│  └───────────────────────────────────┘  │
└─────────────────────────────────────────┘
```

- **AI**: qualquer tecnica que faz maquinas "inteligentes" (inclui regras manuais)
- **ML**: subconjunto de AI que **aprende dos dados** sem ser explicitamente programado
- **DL**: subconjunto de ML que usa **redes neurais profundas** (muitas camadas)
- **GenAI**: subconjunto de DL que **gera novo conteudo** (texto, imagem, codigo)

---

## 1.5 Aplicacoes Atuais da AI

| Dominio | Aplicacoes | Tecnologia |
|---------|-----------|------------|
| **Linguagem** | Traducao, resumo, chatbots, geracao de codigo | NLP, Transformers, LLMs |
| **Visao** | Reconhecimento facial, diagnostico medico, carros autonomos | CNNs, Vision Transformers |
| **Audio** | Reconhecimento de fala, sintese de voz, geracao musical | RNNs, Transformers |
| **Jogos** | Xadrez, Go, videogames, simulacoes | Reinforcement Learning |
| **Ciencia** | Descoberta de farmacos, previsao de proteinas (AlphaFold) | GNNs, DL |
| **Negocios** | Recomendacao, deteccao de fraude, previsao de demanda | ML classico, DL |
| **Criacao** | Geracao de imagens, video, musica, texto | GANs, Diffusion, LLMs |

> AlphaFold: https://alphafold.ebi.ac.uk/
> Papers With Code - State of the Art: https://paperswithcode.com/sota

---

## 1.6 Conceitos Fundamentais que Voce Vai Encontrar

Estes termos aparecem repetidamente no estudo de AI. Nao precisa dominar agora - serao aprofundados nos proximos modulos:

| Conceito | Significado Simples |
|----------|-------------------|
| **Modelo** | Uma funcao matematica que mapeia inputs para outputs |
| **Treinamento** | Processo de ajustar o modelo usando dados |
| **Inferencia** | Usar o modelo treinado para fazer previsoes |
| **Parametros** | Valores internos que o modelo aprende (pesos) |
| **Hiperparametros** | Configuracoes que voce define antes do treinamento |
| **Dataset** | Conjunto de dados usado para treinar/avaliar |
| **Loss/Custo** | Funcao que mede o quao errado o modelo esta |
| **Gradiente** | Direcao e intensidade para ajustar parametros |
| **Epoch** | Uma passada completa por todo o dataset |
| **Batch** | Subconjunto de dados processado por vez |

---

## Referencias Oficiais do Modulo

1. Russell & Norvig - AIMA: https://aima.cs.berkeley.edu/
2. Turing (1950) - Computing Machinery and Intelligence: https://academic.oup.com/mind/article/LIX/236/433/986238
3. McCarthy et al. (1956) - Dartmouth Proposal: http://jmc.stanford.edu/articles/dartmouth/dartmouth.pdf
4. Stanford Encyclopedia of Philosophy - AI: https://plato.stanford.edu/entries/artificial-intelligence/
5. MIT Technology Review - AI Timeline: https://www.technologyreview.com/topic/artificial-intelligence/
6. Google AI Education: https://ai.google/education/
7. Elements of AI (curso gratuito): https://www.elementsofai.com/

---

## Exercicios Teoricos

**ET-01**: Explique a diferenca entre AI simbolica e AI conexionista. De um exemplo pratico de cada.

**ET-02**: Por que os "AI Winters" aconteceram? Quais foram os fatores que levaram ao corte de financiamento em cada periodo?

**ET-03**: Classifique cada aplicacao abaixo como ANI, AGI ou ASI:
- a) Um modelo que detecta tumores em raio-X
- b) Um assistente que conversa, programa, analisa dados e joga xadrez igualmente bem
- c) Um sistema que resolve todos os problemas do milenio em matematica sozinho
- d) ChatGPT/Claude

**ET-04**: O Teste de Turing e suficiente para determinar se uma maquina e "inteligente"? Argumente a favor E contra.

**ET-05**: Explique com suas palavras a diferenca entre AI, ML, DL e GenAI. Use uma analogia do dia-a-dia.

---

## Exercicios Praticos

**EP-01 - Timeline Visual**: Crie uma timeline (pode ser em markdown, HTML ou desenho) com os 10 marcos mais importantes da historia da AI, incluindo o paper/evento original e por que foi importante.

**EP-02 - Teste de Turing Caseiro**: Acesse o Claude (https://claude.ai) e o ChatGPT (https://chat.openai.com). Faca a mesma pergunta ambigua para ambos (ex: "O que voce sente quando erra?"). Analise as respostas sob a perspectiva do Teste de Turing.

**EP-03 - Mapeamento de AI no Seu Dia**: Liste todas as interacoes que voce teve com AI em um dia inteiro (sugestoes de streaming, autocomplete, GPS, feed de redes sociais, etc). Classifique cada uma por tipo de AI (ML classico, DL, GenAI).

**EP-04 - Leitura de Paper**: Leia o abstract e a introducao do paper "Attention Is All You Need" (https://arxiv.org/abs/1706.03762). Resuma em 5 frases o que o paper propoe e por que foi revolucionario. Nao precisa entender a matematica ainda.

**EP-05 - Explorar Papers With Code**: Acesse https://paperswithcode.com/sota e escolha 3 tarefas diferentes (ex: image classification, question answering, object detection). Para cada uma, anote: (a) qual e o modelo SOTA atual, (b) quando foi publicado, (c) qual dataset e usado como benchmark.
