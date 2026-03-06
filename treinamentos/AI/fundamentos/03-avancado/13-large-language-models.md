# Modulo 13 - Large Language Models (LLMs)

> "Escala e tudo que voce precisa." - a tese central por tras dos LLMs

---

## 13.1 O que sao LLMs

Large Language Models sao Transformers decoder-only treinados em quantidades massivas de texto para prever o proximo token. A escala (dados + parametros + compute) e o que os torna tao capazes.

```
Treino:  "O gato sentou no" -> proximo token: "tapete" (probabilidade mais alta)

Inferencia (geracao):
  "Explique quantum computing" -> gera token por token autoregressivamente
```

### Escala Importa

| Modelo | Ano | Parametros | Dados de Treino |
|--------|-----|-----------|-----------------|
| GPT-2 | 2019 | 1.5B | 40GB texto |
| GPT-3 | 2020 | 175B | 570GB texto |
| PaLM | 2022 | 540B | 780B tokens |
| Llama 2 | 2023 | 70B | 2T tokens |
| GPT-4 | 2023 | ~1.8T (MoE) | Desconhecido |
| Claude 3 | 2024 | Desconhecido | Desconhecido |
| Llama 3 | 2024 | 405B | 15T tokens |

---

## 13.2 Pre-treinamento

### Objetivo: Next Token Prediction
```
Loss = -log P(token_t | token_1, ..., token_{t-1})
```

O modelo aprende a distribuicao de probabilidade sobre o vocabulario para cada posicao, dado o contexto anterior.

### Dados de Treino
- **Common Crawl**: web scrape filtrado
- **Wikipedia**: enciclopedia
- **Livros**: BookCorpus, Books3
- **Codigo**: GitHub, Stack Overflow
- **Cientificos**: arXiv, PubMed
- **Curadoria**: filtragem de qualidade, deduplicacao, balanceamento

### Scaling Laws (Leis de Escala)

Kaplan et al. (2020) descobriram que performance melhora de forma **previsivel** com:
```
Loss ∝ 1/N^α  (N = parametros)
Loss ∝ 1/D^β  (D = dados)
Loss ∝ 1/C^γ  (C = compute)
```

**Chinchilla Scaling** (Hoffmann et al., 2022): o tamanho ideal de dados e ~20x o numero de parametros.
- Modelo 10B -> 200B tokens de treino
- Paper: https://arxiv.org/abs/2203.15556

> Kaplan et al. (2020) - Scaling Laws:
> https://arxiv.org/abs/2001.08361

---

## 13.3 Fine-tuning e Alignment

### Supervised Fine-Tuning (SFT)
```
Pre-trained model + dataset de instrucoes (prompt, resposta) -> SFT model
```
- Ensina o modelo a seguir instrucoes
- Dataset: milhares de pares (instrucao, resposta ideal)
- Datasets: FLAN, Alpaca, ShareGPT

### RLHF (Reinforcement Learning from Human Feedback)

O processo que torna LLMs uteis e seguros:

```
1. SFT: Fine-tune inicial com instrucoes
   |
2. Reward Model: Treinar modelo de recompensa
   - Humanos rankeiam respostas: A > B > C
   - Reward model aprende a pontuar qualidade
   |
3. PPO (Proximal Policy Optimization):
   - LLM gera respostas
   - Reward model pontua
   - PPO otimiza LLM para maximizar reward
   - KL penalty: nao divergir muito do modelo base
```

> Referencia: Ouyang et al. (2022) - InstructGPT:
> https://arxiv.org/abs/2203.02155

### DPO (Direct Preference Optimization)
- Alternativa simplificada ao RLHF
- Nao precisa de reward model separado
- Otimiza diretamente a partir de preferencias humanas
- Paper: https://arxiv.org/abs/2305.18290

### Constitutional AI (Anthropic)
- Modelo e treinado para criticar e revisar suas proprias respostas com base em principios
- Baseado em principios ("constituicao") ao inves de apenas dados humanos
- Reduz necessidade de feedback humano (o comportamento resulta do treinamento, nao e emergente)
- Paper: https://arxiv.org/abs/2212.08073

---

## 13.4 Capacidades Emergentes

Capacidades que aparecem **apenas** quando o modelo atinge certa escala:

| Capacidade | Descricao | Escala Minima |
|-----------|-----------|---------------|
| **In-context learning** | Aprender de exemplos no prompt | ~100B |
| **Chain-of-thought** | Raciocinio passo a passo | ~10B |
| **Codigo** | Gerar e entender codigo | ~10B |
| **Raciocinio matematico** | Resolver problemas complexos | ~50B |
| **Multilingual** | Fluencia em multiplos idiomas | ~10B |
| **Tool use** | Usar ferramentas externas | ~50B |

> Referencia: Wei et al. (2022) - Emergent Abilities:
> https://arxiv.org/abs/2206.07682

---

## 13.5 Tecnicas de Prompting

### Zero-Shot
```
Classifique o sentimento: "Este filme e incrivel!" -> Positivo
```

### Few-Shot (In-Context Learning)
```
Classifique o sentimento:
"Amei o produto" -> Positivo
"Pessimo atendimento" -> Negativo
"Este filme e incrivel!" -> ?
```

### Chain-of-Thought (CoT)
```
Pergunta: Se Maria tem 3 macas e da 1 para Joao, quantas sobram?
Pensamento: Maria comeca com 3. Da 1 para Joao. 3 - 1 = 2.
Resposta: 2 macas.
```

### System Prompt
```
System: Voce e um especialista em Python. Responda sempre com codigo e explicacao.
User: Como faço para ler um CSV?
```

### Structured Output
```
Extraia as entidades do texto em formato JSON:
{"nome": "", "empresa": "", "cargo": ""}

Texto: "Maria Silva e CEO da TechCorp."
```

> Referencia: Prompt Engineering Guide:
> https://www.promptingguide.ai/

---

## 13.6 Inferencia e Otimizacao

### Decoding Strategies
| Estrategia | Como funciona | Quando usar |
|-----------|--------------|-------------|
| **Greedy** | Escolhe token com maior probabilidade | Deterministico, rapido |
| **Top-k** | Amostra dos k tokens mais provaveis | Mais diversidade |
| **Top-p (nucleus)** | Amostra dos tokens que somam probabilidade p | Diversidade controlada |
| **Temperature** | Escala logits antes de softmax | t=0: deterministico, t=1: criativo |
| **Beam search** | Mantém k hipoteses em paralelo | Traducao, tarefas estruturadas |

### Quantizacao
Reduzir precisao dos pesos para economizar memoria e acelerar inferencia:
```
FP32 (32 bits) -> FP16 (16 bits) -> INT8 (8 bits) -> INT4 (4 bits)

Llama 70B em FP32: ~280 GB
Llama 70B em INT4: ~35 GB  (cabe em GPU consumer!)
```

### KV Cache
- Durante geracao, armazena Keys e Values de tokens anteriores
- Evita recomputar atencao para tokens ja processados
- Tradeoff: usa memoria, mas acelera significativamente

### Mixture of Experts (MoE)
```
Input -> Router -> Expert 1 (ativado)
                -> Expert 2 (desativado)
                -> Expert 3 (ativado)     -> Combinacao -> Output
                -> Expert 4 (desativado)
```
- Ativa apenas subconjunto de parametros por token
- GPT-4 e Mixtral usam MoE
- 8x7B MoE ≈ performance de 70B dense, custo de 13B

> Referencia: Mistral - Mixtral: https://arxiv.org/abs/2401.04088

---

## 13.7 Fine-tuning Eficiente (PEFT)

### LoRA (Low-Rank Adaptation)
```
Original:  W (d x d)           -> milhoes de parametros

LoRA:      W + A*B             -> A (d x r), B (r x d)
           onde r << d         -> poucos milhares de parametros

Treina apenas A e B, congela W original
```
- Treina ~0.1-1% dos parametros
- Performance proxima ao full fine-tuning
- Paper: https://arxiv.org/abs/2106.09685

### QLoRA
- Combina quantizacao 4-bit + LoRA
- Fine-tune de modelo 65B em uma unica GPU de 48GB
- Paper: https://arxiv.org/abs/2305.14314

---

## 13.8 Modelos Open Source vs Proprietarios

| Modelo | Tipo | Organizacao | Destaques |
|--------|------|------------|-----------|
| **GPT-4/4o** | Proprietario | OpenAI | Raciocinio forte, multimodal |
| **Claude 3/4** | Proprietario | Anthropic | Seguranca, longo contexto, codigo |
| **Gemini** | Proprietario | Google | Multimodal nativo, grande contexto |
| **Llama 3** | Open weights | Meta | Melhor open source, licenca permissiva |
| **Mistral** | Open weights | Mistral AI | Eficiente, MoE, europeu |
| **Qwen** | Open weights | Alibaba | Forte em codigo e matematica |
| **DeepSeek** | Open weights | DeepSeek | Pesquisa, eficiente |

---

## Referencias Oficiais do Modulo

1. Scaling Laws - Kaplan et al.: https://arxiv.org/abs/2001.08361
2. InstructGPT (RLHF): https://arxiv.org/abs/2203.02155
3. Constitutional AI: https://arxiv.org/abs/2212.08073
4. LoRA: https://arxiv.org/abs/2106.09685
5. Chinchilla Scaling: https://arxiv.org/abs/2203.15556
6. DPO: https://arxiv.org/abs/2305.18290
7. Prompt Engineering Guide: https://www.promptingguide.ai/
8. Anthropic Research: https://www.anthropic.com/research
9. Meta AI - Llama: https://ai.meta.com/llama/
10. Hugging Face Open LLM Leaderboard: https://huggingface.co/spaces/HuggingFaceH4/open_llm_leaderboard

---

## Exercicios Teoricos

**ET-01**: Explique o processo completo de treinamento de um LLM: pre-treino -> SFT -> RLHF. Qual o objetivo de cada etapa?

**ET-02**: O que sao Scaling Laws e por que sao importantes para planejamento de treino? O que Chinchilla mostrou de diferente?

**ET-03**: Qual a diferenca entre RLHF e DPO? Quais as vantagens de cada abordagem?

**ET-04**: Explique LoRA. Por que funciona treinar apenas ~1% dos parametros e obter performance proxima ao full fine-tuning?

**ET-05**: O que e Mixture of Experts? Como permite modelos com mais parametros sem aumentar proporcional o custo de inferencia?

**ET-06**: Compare temperatura 0 vs temperatura 1 na geracao. Para quais tarefas voce usaria cada configuracao?

---

## Exercicios Praticos

**EP-01 - Prompting Avancado**:
```python
# Use a API da Anthropic (ou OpenAI)
# 1. Mesmo problema, 4 tecnicas de prompting:
#    a) Zero-shot
#    b) Few-shot (3 exemplos)
#    c) Chain-of-thought
#    d) System prompt especialista
# 2. Problema: classificar tickets de suporte (urgente/normal/baixo)
# 3. Compare qualidade e consistencia de cada tecnica
```

**EP-02 - Fine-tune com LoRA**:
```python
from transformers import AutoModelForCausalLM, AutoTokenizer
from peft import LoraConfig, get_peft_model

# 1. Carregue um modelo pequeno (ex: Llama-3.2-1B ou Phi-3-mini)
# 2. Configure LoRA (r=8, alpha=16)
# 3. Fine-tune em um dataset de instrucoes (ex: Alpaca)
# 4. Compare resposta antes e depois do fine-tune
# 5. Meça: quantos parametros treinaveis vs total?
```

**EP-03 - Quantizacao e Benchmark**:
```python
# 1. Carregue o mesmo modelo em FP16 e INT4 (bitsandbytes)
# 2. Compare:
#    a) Memoria GPU usada
#    b) Tokens por segundo (throughput)
#    c) Qualidade das respostas (avaliacao manual em 10 prompts)
# 3. O trade-off de qualidade e aceitavel?
```

**EP-04 - RAG Simples**:
```python
from sentence_transformers import SentenceTransformer
import numpy as np

# 1. Crie uma base de conhecimento (50+ paragrafos sobre um tema)
# 2. Encode todos os paragrafos como embeddings
# 3. Para uma pergunta do usuario:
#    a) Encode a pergunta
#    b) Encontre os 3 paragrafos mais similares
#    c) Construa prompt com contexto recuperado
#    d) Envie para LLM gerar resposta
# 4. Compare resposta COM e SEM RAG
```

**EP-05 - Comparacao de Modelos**:
```python
# 1. Crie um benchmark com 20 perguntas em 4 categorias:
#    - Raciocinio logico
#    - Codigo
#    - Conhecimento factual
#    - Criatividade
# 2. Teste 3 modelos (ex: GPT-4, Claude, Llama)
# 3. Avalie cada resposta (1-5) por criterio
# 4. Qual modelo e melhor em que categoria?
# 5. Custo por resposta de cada modelo
```
