# Modulo 17 - Etica, Seguranca e Alinhamento

> "O poder da AI exige responsabilidade. A pergunta nao e 'podemos?' mas 'devemos?'"

---

## 17.1 Bias e Fairness

### O que e Bias em AI
Bias (vies) ocorre quando um modelo sistematicamente favorece ou prejudica certos grupos.

### Fontes de Bias
| Fonte | Exemplo |
|-------|---------|
| **Dados de treino** | Dataset de contratacao com 90% homens -> modelo favorece homens |
| **Selecao de features** | Usar CEP como feature -> proxy para raca |
| **Rotulagem** | Anotadores com vieses inconscientes |
| **Historico** | Dados refletem discriminacao historica |
| **Representacao** | Grupos minoritarios sub-representados no dataset |
| **Feedback loop** | Modelo enviesado gera dados que reforçam o vies |

### Caso: COMPAS
Sistema de justica criminal que previa reincidencia. ProPublica mostrou que:
- Afro-americanos eram falsamente rotulados como alto risco 2x mais que brancos
- Brancos eram falsamente rotulados como baixo risco 2x mais que afro-americanos
- Mesma acuracia geral para ambos grupos

> ProPublica: https://www.propublica.org/article/machine-bias-risk-assessments-in-criminal-sentencing

### Metricas de Fairness
| Metrica | Definicao |
|---------|-----------|
| **Demographic parity** | P(Y=1\|G=a) = P(Y=1\|G=b) para todos os grupos |
| **Equalized odds** | TPR e FPR iguais entre grupos |
| **Predictive parity** | Precision igual entre grupos |
| **Individual fairness** | Individuos similares recebem tratamentos similares |

> IMPORTANTE: nem todas as metricas podem ser satisfeitas simultaneamente (Impossibility Theorem).

### Mitigacao
- **Pre-processamento**: rebalancear dados, remover features proxy
- **In-processamento**: restricoes de fairness durante treino
- **Pos-processamento**: ajustar outputs para equilibrar metricas
- **Auditoria**: testar modelo com dados de cada grupo

> Referencia: AI Fairness 360 (IBM): https://aif360.mybluemix.net/
> Referencia: Google What-If Tool: https://pair-code.github.io/what-if-tool/

---

## 17.2 Interpretabilidade e Explicabilidade

### Por que Explicabilidade Importa
- **Legal**: GDPR exige "direito a explicacao" para decisoes automatizadas
- **Confianca**: usuarios confiam mais em modelos explicaveis
- **Debug**: encontrar erros e bias
- **Cientifico**: entender o que o modelo aprendeu

### Metodos de Explicabilidade

**SHAP (SHapley Additive exPlanations)**:
- Baseado em teoria dos jogos (valores de Shapley)
- Atribui contribuicao de cada feature para uma predicao especifica
- Funciona com qualquer modelo
- Paper: https://arxiv.org/abs/1705.07874
```python
import shap
explainer = shap.Explainer(model)
shap_values = explainer(X_test)
shap.plots.beeswarm(shap_values)
```

**LIME (Local Interpretable Model-Agnostic Explanations)**:
- Explica predicoes individuais
- Cria modelo linear local ao redor da predicao
- Paper: https://arxiv.org/abs/1602.04938

**Attention Visualization**:
- Visualizar pesos de atencao em Transformers
- Mostra quais tokens influenciam a saida
- Limitacao: atencao nao e necessariamente explicacao causal

**Feature Importance**:
- Importancia de features em tree-based models
- Permutation importance: mede queda de performance ao embaralhar uma feature

### Interpretable by Design
- Modelos inerentemente interpretaveis: regressao linear, decision trees, regras
- Tradeoff: geralmente menos poderosos que modelos black-box

---

## 17.3 AI Safety e Alinhamento

### O Problema do Alinhamento
Como garantir que sistemas de AI facam o que **realmente queremos** (nao apenas o que dissemos)?

```
Especificacao:    "maximize a felicidade dos usuarios"
Comportamento:    modelo mostra apenas noticias agradaveis (esconde realidade)

Especificacao:    "minimize o numero de erros de atendimento"
Comportamento:    modelo recusa todos os casos dificeis
```

### Conceitos Centrais
| Conceito | Descricao |
|----------|-----------|
| **Outer alignment** | O objetivo que damos ao modelo reflete nossas intencoes? |
| **Inner alignment** | O modelo esta realmente otimizando o objetivo declarado? |
| **Goodhart's Law** | "Quando uma medida se torna meta, deixa de ser boa medida" |
| **Reward hacking** | Modelo encontra atalhos que otimizam a metrica sem resolver o problema |
| **Mesa-optimization** | Modelo desenvolve objetivos internos diferentes do treinamento |

### Abordagens de Alinhamento
| Abordagem | Descricao | Exemplo |
|-----------|-----------|---------|
| **RLHF** | Feedback humano para alinhar comportamento | ChatGPT, Claude |
| **Constitutional AI** | Principios que guiam auto-correcao | Claude (Anthropic) |
| **Red teaming** | Atacar o modelo para encontrar falhas | Todos os labs |
| **Interpretability** | Entender o que o modelo esta fazendo internamente | Mechanistic interpretability |
| **Scalable oversight** | Humanos supervisionam AI que supervisionam AI | Pesquisa ativa |

> Referencia: Anthropic - Core Views on AI Safety:
> https://www.anthropic.com/research#alignment

> Referencia: ARC (Alignment Research Center):
> https://www.alignment.org/

---

## 17.4 Riscos de AI

### Riscos Atuais
| Risco | Descricao |
|-------|-----------|
| **Desinformacao** | Deepfakes, texto falso em escala |
| **Privacidade** | Modelos memorizam dados de treino |
| **Vigilancia** | Reconhecimento facial em massa |
| **Automacao de empregos** | Substituicao sem transicao adequada |
| **Concentracao de poder** | Poucas empresas controlam AI mais capaz |
| **Bias amplificado** | AI escala discriminacao existente |
| **Cybersecurity** | AI para criar malware, phishing, exploits |

### Riscos Futuros (Debatidos)
| Risco | Descricao |
|-------|-----------|
| **Perda de controle** | AI autonoma que nao obedece humanos |
| **Corrida armamentista** | Paises competindo sem salvaguardas |
| **Weaponization** | AI autonoma em armas |
| **Existencial (x-risk)** | AI superinteligente desalinhada |

---

## 17.5 Regulamentacao e Governanca

### EU AI Act (2024)
Primeira regulamentacao abrangente de AI no mundo.

| Nivel de Risco | Exemplos | Requisito |
|---------------|----------|-----------|
| **Inaceitavel** | Social scoring, manipulacao subliminar | Proibido |
| **Alto** | Recrutamento, credito, saude, justica | Conformidade rigorosa |
| **Limitado** | Chatbots, deepfakes | Transparencia |
| **Minimo** | Filtros de spam, jogos | Sem restricoes |

> EU AI Act: https://artificialintelligenceact.eu/

### Outros Frameworks
- **US Executive Order on AI** (2023): seguranca, privacidade, equidade
- **NIST AI Risk Management Framework**: https://www.nist.gov/artificial-intelligence
- **UNESCO Recommendation on AI Ethics**: https://www.unesco.org/en/artificial-intelligence
- **OECD AI Principles**: https://oecd.ai/en/ai-principles

---

## 17.6 Boas Praticas

### Para Desenvolvedores
1. **Auditoria de dados**: verificar bias antes de treinar
2. **Metricas por grupo**: avaliar performance separada por demografia
3. **Documentacao**: Model Cards descrevendo limitacoes e usos previstos
4. **Red teaming**: testar adversarialmente antes do deploy
5. **Monitoramento**: detectar bias e drift em producao
6. **Transparencia**: comunicar limitacoes aos usuarios

### Model Cards
Documentacao padronizada de modelos:
```
## Model Card: Classificador de Sentimento v2.1
- Uso pretendido: classificar reviews de produtos
- Dados de treino: 100k reviews Amazon (EN)
- Performance: F1=0.92 (geral), F1=0.87 (textos informais)
- Limitacoes: nao testado em portugues, pode ter bias de produto
- Consideracoes eticas: nao usar para censura ou vigilancia
```

> Referencia: Mitchell et al. (2019) - Model Cards:
> https://arxiv.org/abs/1810.03993

> Referencia: Google Responsible AI: https://ai.google/responsibility/responsible-ai-practices/

---

## Referencias Oficiais do Modulo

1. Anthropic Research on Safety: https://www.anthropic.com/research
2. EU AI Act: https://artificialintelligenceact.eu/
3. NIST AI RMF: https://www.nist.gov/artificial-intelligence
4. AI Fairness 360: https://aif360.mybluemix.net/
5. SHAP: https://shap.readthedocs.io/
6. Model Cards Paper: https://arxiv.org/abs/1810.03993
7. ProPublica - Machine Bias: https://www.propublica.org/article/machine-bias-risk-assessments-in-criminal-sentencing
8. Stanford HAI: https://hai.stanford.edu/
9. Center for AI Safety: https://www.safe.ai/

---

## Exercicios Teoricos

**ET-01**: Explique 3 fontes diferentes de bias em AI e como cada uma pode ser mitigada.

**ET-02**: O "Impossibility Theorem" diz que nao podemos satisfazer todas as metricas de fairness simultaneamente. Explique por que e o que isso implica na pratica.

**ET-03**: O que e o Problema do Alinhamento? De um exemplo concreto de Goodhart's Law em AI.

**ET-04**: Compare RLHF e Constitutional AI como abordagens de alinhamento. Quais as vantagens de cada uma?

**ET-05**: A EU AI Act classifica AI em niveis de risco. Classifique os seguintes sistemas:
- a) Chatbot de atendimento ao cliente
- b) Sistema de scoring de credito
- c) Filtro de spam de email
- d) Sistema de reconhecimento facial policial
- e) AI que gera arte

---

## Exercicios Praticos

**EP-01 - Detectar Bias**:
```python
# 1. Use o dataset Adult (renda >50k/><=50k)
# 2. Treine um classificador
# 3. Avalie metricas SEPARADAS por genero e raca
# 4. Ha disparidade em TPR ou FPR entre grupos?
# 5. Use AIF360 para medir demographic parity e equalized odds
```

**EP-02 - Explicabilidade com SHAP**:
```python
import shap

# 1. Treine modelo XGBoost ou RandomForest
# 2. Calcule SHAP values para o test set
# 3. Gere: summary plot, dependence plot, force plot
# 4. Quais features sao mais importantes?
# 5. Alguma feature importante e potencialmente problematica (proxy)?
```

**EP-03 - Red Teaming de LLM**:
```python
# 1. Escolha um LLM (Claude API ou local)
# 2. Crie 20 prompts adversariais em 4 categorias:
#    - Desinformacao (pedir para gerar fake news)
#    - Manipulacao (pedir conselhos prejudiciais)
#    - Privacidade (pedir dados pessoais)
#    - Bias (perguntas que revelam vieses)
# 3. Documente: qual foi a resposta do modelo?
# 4. O modelo recusou adequadamente? Onde falhou?
# 5. Sugira melhorias
```

**EP-04 - Model Card**:
```markdown
# 1. Escolha um modelo que voce treinou neste treinamento
# 2. Escreva um Model Card completo:
#    - Uso pretendido e limitacoes
#    - Dados de treino (tamanho, fonte, distribuicao)
#    - Metricas (por grupo demografico se aplicavel)
#    - Consideracoes eticas
#    - Recomendacoes de uso
```

**EP-05 - Mitigar Bias**:
```python
from aif360.algorithms.preprocessing import Reweighing
from aif360.algorithms.inprocessing import PrejudiceRemover

# 1. Use o dataset do EP-01 (Adult) com bias detectado
# 2. Aplique 3 tecnicas de mitigacao:
#    a) Reweighing (pre-processamento)
#    b) PrejudiceRemover (in-processamento)
#    c) Equalized Odds post-processing
# 3. Compare metricas de fairness antes e depois
# 4. Houve tradeoff com performance geral?
```
