# Prompt Engineering para IA Generativa - Treinamento Completo

> Baseado no livro "Prompt Engineering for Generative AI" de James Phoenix e Mike Taylor (O'Reilly, 2024)

> Metodo de ensino: Richard Feynman - "Se voce nao consegue explicar de forma simples, voce nao entendeu bem o suficiente"

---

## Filosofia do Treinamento

**30% Teoria | 70% Pratica**

Cada modulo segue o ciclo Feynman:
1. **Aprenda** - Conceito explicado como se fosse para uma crianca
2. **Ensine** - Voce explica o conceito com suas proprias palavras
3. **Pratique** - Exercicios mao-na-massa com prompts reais
4. **Quebre** - Tente fazer o prompt falhar para entender os limites
5. **Refine** - Melhore iterativamente ate dominar

---

## Visao Geral

| Item | Detalhe |
|------|---------|
| **Niveis** | 4 (Iniciante, Intermediario, Avancado, Mestre) |
| **Modulos** | 17 modulos (16 + modulo 05b) + Desafio Final |
| **Pre-requisitos** | Nenhum - parte absoluto zero |
| **Ferramentas** | Qualquer LLM (ChatGPT, Claude, Gemini, Llama) |
| **Formato** | 30% teoria (conceito Feynman) + 70% pratica (exercicios hands-on) |
| **Idioma dos prompts** | Portugues e Ingles (bilingue) |

---

## Estrutura dos Niveis

### NIVEL 1 - Iniciante (Zero ao Primeiro Prompt Profissional)

| Modulo | Tema | Foco |
|--------|------|------|
| 01 | O que e IA Generativa | LLMs, tokens, como funciona "por baixo dos panos" |
| 02 | Os 5 Principios do Prompting | Direcao, formato, exemplos, avaliacao, divisao |
| 03 | Praticas Padrao de Geracao de Texto | Listas, JSON, YAML, CSV, formatos estruturados |
| 04 | Tecnicas Essenciais de Texto | Traducao, resumo, analise de sentimento, classificacao |

### NIVEL 2 - Intermediario (Prompts que Resolvem Problemas Reais)

| Modulo | Tema | Foco |
|--------|------|------|
| 05 | Role Prompting e Personas | Atribuir papeis, prewarming, contexto especialista |
| 05b | System Prompts e Seguranca | System prompts, guardrails, defesa contra prompt injection, limites eticos |
| 06 | Few-Shot e Zero-Shot | Quando usar exemplos, quantos, como selecionar |
| 07 | Chain-of-Thought e Raciocinio | "Vamos pensar passo a passo", monologos internos |
| 08 | Avaliacao e Qualidade de Prompts | Metricas, A/B testing, feedback loop, hallucinations |

### NIVEL 3 - Avancado (Sistemas e Automacao com Prompts)

| Modulo | Tema | Foco |
|--------|------|------|
| 09 | Prompt Chaining e Task Decomposition | Encadear prompts, dividir tarefas complexas |
| 10 | LangChain e Frameworks | Templates, LCEL, output parsers, function calling |
| 11 | RAG - Retrieval Augmented Generation | Embeddings, vector databases, FAISS, Pinecone |
| 12 | Agentes Autonomos | ReAct, tools, memory, plan-and-execute |

### NIVEL 4 - Mestre (Fronteira e Aplicacoes de Producao)

| Modulo | Tema | Foco |
|--------|------|------|
| 13 | Prompt Engineering para Imagens | Midjourney, DALL-E, Stable Diffusion, modifiers |
| 14 | Tecnicas Avancadas de Imagem | Inpainting, outpainting, ControlNet, fine-tuning |
| 15 | Construindo Aplicacoes com AI | Blog writer, pipelines end-to-end, UI |
| 16 | Meta Prompting e Fronteiras | Prompts que geram prompts, self-eval, futuro |

### DESAFIO FINAL

| Desafio | Descricao |
|---------|-----------|
| **Projeto Capstone** | Construir um sistema completo de AI do zero usando todas as tecnicas aprendidas |

---

## Mapa de Progressao

```
ZERO CONHECIMENTO
       |
       v
[NIVEL 1] Iniciante -----> Voce sabe conversar com IA de forma eficiente
       |
       v
[NIVEL 2] Intermediario --> Voce resolve problemas reais com prompts sofisticados
       |
       v
[NIVEL 3] Avancado -------> Voce constroi sistemas automatizados com AI
       |
       v
[NIVEL 4] Mestre ---------> Voce cria aplicacoes de producao e inova com AI
       |
       v
[DESAFIO FINAL] ----------> Voce prova que domina o campo inteiro
       |
       v
    TOPO
```

---

## Como Usar Este Treinamento

1. **Siga a ordem** - Os modulos sao incrementais. Nao pule.
2. **Faca TODOS os exercicios** - A pratica e 70% do aprendizado.
3. **Use o metodo Feynman** - Apos cada modulo, explique o conceito para alguem (ou para si mesmo).
4. **Teste com diferentes LLMs** - O mesmo prompt pode dar resultados diferentes.
5. **Documente seus aprendizados** - Anote o que funcionou e o que nao funcionou.
6. **Quebre as coisas** - Tente fazer os prompts falharem. E assim que se aprende os limites.

---

## Nota sobre o Modulo 05b - System Prompts e Seguranca

O modulo 05b foi adicionado como complemento ao modulo 05 (Role Prompting e Personas). Ele cobre um topico critico que nao fazia parte da estrutura original mas e essencial para qualquer profissional que trabalhe com LLMs em producao:

- **System Prompts:** Como configurar instrucoes de sistema que definem o comportamento base do LLM
- **Guardrails:** Tecnicas para limitar respostas indesejadas ou perigosas
- **Prompt Injection:** O que e, como funciona e como se defender
- **Limites Eticos:** Quando NAO usar IA e como identificar usos problematicos

> Este modulo deve ser estudado logo apos o modulo 05, antes de prosseguir para o modulo 06.

---

## Recursos Gratuitos

Todas as ferramentas usadas neste treinamento possuem alternativas gratuitas. Voce NAO precisa gastar dinheiro para completar o curso.

### LLMs para Texto (Geracao e Analise)

| Ferramenta | Tier Gratuito | Observacoes |
|------------|---------------|-------------|
| [ChatGPT](https://chat.openai.com) | GPT-4o mini gratuito | Limite diario de mensagens |
| [Claude](https://claude.ai) | Versao gratuita disponivel | Limite diario de mensagens |
| [Google Gemini](https://gemini.google.com) | Gratuito | Integrado ao ecossistema Google |
| [Microsoft Copilot](https://copilot.microsoft.com) | Gratuito | Baseado em GPT-4, acesso via navegador |
| [HuggingChat](https://huggingface.co/chat) | 100% gratuito | Modelos open-source (Llama, Mistral, etc.) |
| [Groq](https://groq.com) | Gratuito com limites | Inferencia ultra-rapida de modelos open-source |
| [Ollama](https://ollama.com) | 100% gratuito e local | Rode LLMs na sua propria maquina (precisa de GPU) |

### Geracao de Imagens (Modulos 13-14)

| Ferramenta | Tier Gratuito | Observacoes |
|------------|---------------|-------------|
| [Bing Image Creator](https://www.bing.com/images/create) | Gratuito | Baseado em DALL-E 3 |
| [Leonardo.AI](https://leonardo.ai) | 150 creditos/dia | Varios modelos de imagem |
| [Playground AI](https://playground.ai) | 500 imagens/dia | Stable Diffusion e outros |
| [Craiyon](https://craiyon.com) | 100% gratuito | Qualidade mais basica mas funcional |
| [Ideogram](https://ideogram.ai) | Creditos gratuitos diarios | Bom para texto em imagens |
| [Stable Diffusion (local)](https://github.com/AUTOMATIC1111/stable-diffusion-webui) | 100% gratuito | Rode localmente (precisa de GPU) |

### Frameworks e Ferramentas de Codigo (Modulos 10-12)

| Ferramenta | Tier Gratuito | Observacoes |
|------------|---------------|-------------|
| [LangChain](https://langchain.com) | Open-source | Framework Python para LLMs |
| [LlamaIndex](https://llamaindex.ai) | Open-source | Especializado em RAG |
| [Google Colab](https://colab.research.google.com) | Gratuito com GPU | Ambiente Python na nuvem |
| [Streamlit](https://streamlit.io) | Open-source | Crie interfaces web com Python |
| [Gradio](https://gradio.app) | Open-source | Interfaces para modelos de ML |

### Bancos de Dados Vetoriais - RAG (Modulo 11)

| Ferramenta | Tier Gratuito | Observacoes |
|------------|---------------|-------------|
| [ChromaDB](https://www.trychroma.com) | Open-source e local | Simples de usar, ideal para aprendizado |
| [FAISS](https://github.com/facebookresearch/faiss) | Open-source | Biblioteca do Meta, alta performance |
| [Pinecone](https://www.pinecone.io) | Tier gratuito disponivel | Ate 100k vetores gratis |
| [Weaviate](https://weaviate.io) | Tier gratuito disponivel | Cloud ou local |

### Editores e Ambientes

| Ferramenta | Tier Gratuito | Observacoes |
|------------|---------------|-------------|
| [VS Code](https://code.visualstudio.com) | 100% gratuito | Editor de codigo com extensoes para IA |
| [Cursor](https://cursor.com) | Tier gratuito | Editor com IA integrada |
| [Google Colab](https://colab.research.google.com) | Gratuito | Notebooks Python na nuvem |
| [Replit](https://replit.com) | Tier gratuito | IDE online com IA |

> **Dica:** Para completar o treinamento inteiro sem gastar nada, use: HuggingChat ou Gemini (texto) + Bing Image Creator (imagens) + Google Colab (codigo) + ChromaDB (RAG).

---

## Referencia

- **Livro base**: "Prompt Engineering for Generative AI" - James Phoenix & Mike Taylor (O'Reilly, 2024)
- **ISBN**: 978-1-098-15343-4
