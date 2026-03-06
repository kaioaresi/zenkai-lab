# Modulo 11 - NLP: Processamento de Linguagem Natural

> "Linguagem e o sistema de representacao mais complexo que humanos criaram."

---

## 11.1 O que e NLP

Natural Language Processing e o campo que permite computadores entender, interpretar e gerar linguagem humana.

### Niveis de Processamento
```
Texto bruto
    |
Tokenizacao (dividir em tokens)
    |
Analise Morfologica (estrutura das palavras)
    |
Analise Sintatica (estrutura das frases)
    |
Analise Semantica (significado)
    |
Analise Pragmatica (intencao e contexto)
```

### Tarefas Classicas de NLP
| Tarefa | Descricao | Exemplo |
|--------|-----------|---------|
| **Classificacao de texto** | Categorizar documentos | Sentimento, spam, topico |
| **NER** | Identificar entidades nomeadas | "Apple" -> ORG, "Paris" -> LOC |
| **POS Tagging** | Etiquetar partes do discurso | "cat/NOUN sat/VERB" |
| **Traducao** | Converter entre idiomas | EN -> PT |
| **Sumarizacao** | Resumir textos longos | Artigo -> 3 frases |
| **Question Answering** | Responder perguntas | "Quem escreveu X?" -> "Y" |
| **Geracao de texto** | Criar texto novo | Chatbots, completacao |
| **Similaridade semantica** | Medir significado proximo | "feliz" ≈ "alegre" |

> Referencia: Stanford CS224n - NLP with Deep Learning:
> https://web.stanford.edu/class/cs224n/

---

## 11.2 Tokenizacao

Primeiro passo: transformar texto em unidades processaveis.

### Tipos de Tokenizacao

**Word-level**: divide por espacos e pontuacao
```
"I don't like cats" -> ["I", "don't", "like", "cats"]
Problema: vocabulario enorme, palavras raras nao cobertas
```

**Character-level**: cada caractere e um token
```
"cat" -> ["c", "a", "t"]
Problema: sequencias muito longas, perde significado
```

**Subword (BPE - Byte Pair Encoding)**: equilibrio
```
"unhappiness" -> ["un", "happiness"]  ou  ["un", "happ", "iness"]
"playing" -> ["play", "ing"]
```
- **O metodo dominante** em LLMs modernos
- Vocabulario finito (~32k-100k tokens)
- Lida com palavras raras decompondo em subwords
- Usado por: GPT (BPE), BERT (WordPiece), T5 (SentencePiece)

### BPE (Byte Pair Encoding) - Como Funciona
```
1. Comeca com vocabulario de caracteres: a, b, c, ..., z
2. Conta pares mais frequentes no corpus: ("t", "h") aparece 1000x
3. Merge: "t" + "h" -> "th" (novo token)
4. Repete: "th" + "e" -> "the"
5. Para quando vocabulario atinge tamanho desejado (ex: 50k)
```

> Referencia: Sennrich et al. (2015) - BPE:
> https://arxiv.org/abs/1508.07909

> Referencia: Hugging Face Tokenizers:
> https://huggingface.co/docs/tokenizers/

---

## 11.3 Representacao de Palavras (Embeddings)

### One-Hot Encoding (Classico)
```
"cat" = [0, 0, 1, 0, 0, ..., 0]  (vetor esparso, tamanho = vocabulario)
"dog" = [0, 1, 0, 0, 0, ..., 0]
```
**Problema**: todos os vetores sao igualmente distantes (sem nocao de similaridade)

### Word2Vec (2013) - Mikolov et al.
Treina vetores densos (50-300 dims) onde palavras similares ficam proximas.

```
Espaco de embeddings (2D simplificado):
     rei * --------- * rainha
         |           |
     homem * ------- * mulher

rei - homem + mulher ≈ rainha   (aritmetica vetorial!)
```

**Dois metodos**:
- **CBOW**: preve palavra central a partir do contexto
- **Skip-gram**: preve contexto a partir da palavra central

> Paper: https://arxiv.org/abs/1301.3781

### GloVe (2014) - Pennington et al.
- Combina contagem de co-ocorrencia global com aprendizado
- Captura relacoes estatisticas do corpus inteiro
- Paper: https://nlp.stanford.edu/pubs/glove.pdf
- Vetores: https://nlp.stanford.edu/projects/glove/

### Limitacao de Word2Vec/GloVe
**Um vetor fixo por palavra**, independente do contexto:
```
"banco" de sentar  -> mesmo vetor que "banco" de dinheiro
```

### Embeddings Contextuais (ELMo, BERT, GPT)
- Cada ocorrencia de uma palavra tem vetor **diferente** dependendo do contexto
- "banco de sangue" vs "banco do parque" -> vetores diferentes para "banco"
- ELMo (2018): LSTM bidirecional para gerar embeddings contextuais
  - Paper: https://arxiv.org/abs/1802.05365
- BERT/GPT: Transformer para embeddings contextuais (dominantes)

---

## 11.4 Modelos de Linguagem Pre-treinados

### BERT (Bidirectional Encoder Representations from Transformers)

**Pre-treino**:
1. **Masked Language Model (MLM)**: mascara 15% dos tokens, modelo preve
   ```
   Input:  "The [MASK] sat on the [MASK]"
   Target: "The cat sat on the mat"
   ```
2. **Next Sentence Prediction (NSP)**: prevê se duas frases sao consecutivas (nota: estudos posteriores como RoBERTa mostraram que NSP nao e essencial e pode ser removido sem perda de performance)

**Fine-tuning**: adicionar camada de saida para tarefa especifica
```
[CLS] token -> classificacao (sentimento, NLI)
Cada token -> NER, POS tagging
```

- Bidirecional: ve contexto esquerdo E direito
- Encoder-only: bom para entendimento, nao para geracao
- Tamanhos: Base (110M), Large (340M)
- Paper: https://arxiv.org/abs/1810.04805

### GPT (Generative Pre-trained Transformer)

**Pre-treino**: next token prediction (autoregressive)
```
Input:  "The cat sat on"
Target: "the" (proximo token)
```

**Evolucao**:
| Modelo | Ano | Parametros | Contexto |
|--------|-----|-----------|----------|
| GPT-1 | 2018 | 117M | 512 |
| GPT-2 | 2019 | 1.5B | 1024 |
| GPT-3 | 2020 | 175B | 2048 |
| GPT-4 | 2023 | ~1.8T (rumor) | 128k |

- Decoder-only: autoregressive (gera um token por vez)
- Escala traz capacidades emergentes
- Paper GPT-3: https://arxiv.org/abs/2005.14165

### T5 (Text-to-Text Transfer Transformer)
- Encoder-decoder: tudo formulado como "texto para texto"
```
Classificacao: "classify: I love this movie" -> "positive"
Traducao: "translate English to French: Hello" -> "Bonjour"
Sumarizacao: "summarize: [texto longo]" -> "[resumo]"
```
- Paper: https://arxiv.org/abs/1910.10683

---

## 11.5 Metricas de NLP

### Perplexity (Language Models)
```
PPL = exp(-1/N * sum(log P(token_i | contexto)))
```
- Quao "surpreso" o modelo fica ao ver o texto
- Menor = melhor (modelo preve melhor os tokens)
- PPL = 10 significa que o modelo esta "confuso" entre ~10 opcoes por token

### BLEU (Traducao)
```
BLEU = BP * exp(sum(wn * log(precision_n)))
```
- Mede sobreposicao de n-grams entre traducao e referencia
- 0 a 1 (maior = melhor)
- Limitado: nao captura significado, apenas sobreposicao
- Paper: https://aclanthology.org/P02-1040/

### ROUGE (Sumarizacao)
- **ROUGE-1**: sobreposicao de unigrams
- **ROUGE-2**: sobreposicao de bigrams
- **ROUGE-L**: longest common subsequence
- Foco em recall (referencia coberta pelo resumo)

### BERTScore
- Usa embeddings de BERT para medir similaridade semantica
- Mais robusto que BLEU/ROUGE (captura parafrases)
- Paper: https://arxiv.org/abs/1904.09675

### Human Evaluation
- Para LLMs, avaliacao humana e o gold standard
- Criterios: fluencia, coerencia, factualidade, utilidade
- Caro e lento, mas necessario

---

## 11.6 Tarefas Praticas com Transformers

### Classificacao de Texto
```python
from transformers import pipeline

classifier = pipeline("sentiment-analysis")
result = classifier("I love this product!")
# {'label': 'POSITIVE', 'score': 0.9998}
```

### Named Entity Recognition
```python
ner = pipeline("ner", grouped_entities=True)
result = ner("Apple was founded by Steve Jobs in Cupertino")
# [{'entity_group': 'ORG', 'word': 'Apple'},
#  {'entity_group': 'PER', 'word': 'Steve Jobs'},
#  {'entity_group': 'LOC', 'word': 'Cupertino'}]
```

### Question Answering
```python
qa = pipeline("question-answering")
result = qa(question="Who founded Apple?",
            context="Apple was founded by Steve Jobs and Steve Wozniak in 1976.")
# {'answer': 'Steve Jobs and Steve Wozniak', 'score': 0.95}
```

### Geracao de Texto
```python
generator = pipeline("text-generation", model="gpt2")
result = generator("The future of AI is", max_length=50)
```

---

## 11.7 Sentence Embeddings e Busca Semantica

Embeddings de frases inteiras (nao apenas palavras) permitem busca por significado.

### Sentence Transformers
```python
from sentence_transformers import SentenceTransformer

model = SentenceTransformer('all-MiniLM-L6-v2')
sentences = ["I love dogs", "I adore puppies", "The weather is nice"]
embeddings = model.encode(sentences)

# Similaridade coseno entre frases
from sklearn.metrics.pairwise import cosine_similarity
sim = cosine_similarity(embeddings)
# "I love dogs" e "I adore puppies" terao alta similaridade
```

### RAG (Retrieval-Augmented Generation) - Preview
```
1. Indexar documentos como embeddings em vector database
2. Pergunta do usuario -> embedding da pergunta
3. Buscar documentos mais similares (nearest neighbor)
4. Enviar documentos + pergunta para LLM
5. LLM gera resposta baseada nos documentos recuperados
```

> Referencia: Sentence Transformers:
> https://www.sbert.net/

---

## Referencias Oficiais do Modulo

1. Stanford CS224n: https://web.stanford.edu/class/cs224n/
2. Hugging Face NLP Course: https://huggingface.co/learn/nlp-course
3. Hugging Face Transformers: https://huggingface.co/docs/transformers/
4. BERT Paper: https://arxiv.org/abs/1810.04805
5. GPT-3 Paper: https://arxiv.org/abs/2005.14165
6. Word2Vec Paper: https://arxiv.org/abs/1301.3781
7. Sentence Transformers: https://www.sbert.net/
8. Jay Alammar - Illustrated Word2Vec: https://jalammar.github.io/illustrated-word2vec/
9. Jay Alammar - Illustrated BERT: https://jalammar.github.io/illustrated-bert/

---

## Exercicios Teoricos

**ET-01**: Explique por que subword tokenization (BPE) e superior a word-level e character-level. Quais problemas de cada abordagem ela resolve?

**ET-02**: O que significa "king - man + woman ≈ queen" em termos de Word2Vec? O que essa aritmetica revela sobre o espaco de embeddings?

**ET-03**: Qual a diferenca fundamental entre BERT e GPT em termos de pre-treinamento? Por que BERT e melhor para classificacao e GPT melhor para geracao?

**ET-04**: Explique Perplexity em termos intuitivos. Se um modelo tem PPL=5 vs PPL=100, o que isso significa na pratica?

**ET-05**: Por que BLEU e ROUGE sao metricas limitadas para avaliar geracao de texto? O que BERTScore faz de diferente?

---

## Exercicios Praticos

**EP-01 - Tokenizacao na Pratica**:
```python
from transformers import AutoTokenizer

# 1. Carregue tokenizers de: BERT, GPT-2, Llama
# 2. Tokenize a mesma frase em portugues e ingles
# 3. Compare: numero de tokens, subwords gerados
# 4. Teste com palavra inventada: como cada tokenizer lida?
# 5. Calcule: quantos tokens custa um paragrafo em cada modelo?
```

**EP-02 - Word Embeddings**:
```python
import gensim.downloader as api

# 1. Carregue Word2Vec pre-treinado: api.load("word2vec-google-news-300")
# 2. Encontre as 10 palavras mais similares a "python", "king", "paris"
# 3. Teste analogias: king-man+woman, paris-france+japan
# 4. Visualize 50 palavras em 2D com t-SNE
# 5. As palavras semanticamente similares ficam juntas?
```

**EP-03 - Classificacao com BERT**:
```python
from transformers import AutoModelForSequenceClassification, Trainer

# 1. Use dataset IMDB (sentimento) do Hugging Face
# 2. Fine-tune bert-base-uncased para classificacao binaria
# 3. Treine por 3 epochs
# 4. Avalie: accuracy, F1, matriz de confusao
# 5. Compare com um modelo mais leve (distilbert-base-uncased)
# 6. Tradeoff: performance vs velocidade
```

**EP-04 - NER (Named Entity Recognition)**:
```python
from transformers import pipeline

# 1. Use pipeline NER com modelo pre-treinado
# 2. Teste em 10 frases diversas (noticias, textos tecnicos)
# 3. Avalie: quais entidades acerta? Quais erra?
# 4. Fine-tune em dataset CoNLL-2003
# 5. O fine-tuning melhorou para entidades especificas do seu dominio?
```

**EP-05 - Busca Semantica**:
```python
from sentence_transformers import SentenceTransformer
import numpy as np

# 1. Crie um mini "knowledge base" com 50 frases sobre um topico
# 2. Encode todas as frases com SentenceTransformer
# 3. Implemente busca semantica:
#    - Recebe pergunta do usuario
#    - Calcula embedding da pergunta
#    - Retorna as 5 frases mais similares (cosine similarity)
# 4. Compare com busca por keyword (TF-IDF)
# 5. Quando a busca semantica supera keyword search?
```

**EP-06 - Pipeline NLP Completo**:
```python
# 1. Colete 100 reviews de um produto (ou use dataset existente)
# 2. Pipeline completo:
#    a) Tokenizacao
#    b) Classificacao de sentimento (positive/negative)
#    c) Extracao de entidades (produto, feature mencionada)
#    d) Sumarizacao dos reviews
#    e) Geracao de resposta automatica para reviews negativos
# 3. Use Hugging Face pipelines para cada etapa
# 4. Integre tudo em um script unico
```
