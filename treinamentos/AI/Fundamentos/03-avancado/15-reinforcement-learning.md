# Modulo 15 - Reinforcement Learning

> "Aprender por tentativa e erro, guiado por recompensas."

---

## 15.1 O que e Reinforcement Learning

RL e aprender a tomar **acoes sequenciais** em um **ambiente** para **maximizar recompensa acumulada**.

```
     ┌─────────────────────────────────┐
     │                                 │
     v                                 │
  [Agente] --acao a_t--> [Ambiente]    │
     ^                      |          │
     |                      |          │
     +--- estado s_{t+1} ---+          │
     +--- recompensa r_t ---+          │
     │                                 │
     └─────────────────────────────────┘
```

**Diferenca de outros paradigmas**:
| ML Tipo | Aprende de | Feedback |
|---------|-----------|----------|
| Supervisionado | Rotulos corretos | Imediato, exato |
| Nao-supervisionado | Estrutura dos dados | Nenhum |
| **Reforco** | **Recompensas atrasadas** | **Escasso, atrasado** |

---

## 15.2 Markov Decision Process (MDP)

Formalizacao matematica de RL. Um MDP e definido por:

| Componente | Notacao | Descricao |
|-----------|---------|-----------|
| **States** | S | Conjunto de estados possiveis |
| **Actions** | A | Conjunto de acoes possiveis |
| **Transition** | P(s'|s,a) | Probabilidade de ir para s' dado estado s e acao a |
| **Reward** | R(s,a,s') | Recompensa por transicao |
| **Discount** | gamma (0-1) | Importancia de recompensas futuras |

### Propriedade de Markov
"O futuro depende apenas do estado presente, nao do historico."
```
P(s_{t+1} | s_t, a_t) = P(s_{t+1} | s_1, a_1, ..., s_t, a_t)
```

### Retorno (Return)
```
G_t = r_t + gamma*r_{t+1} + gamma^2*r_{t+2} + ...
```
- gamma = 0: so recompensa imediata (miope)
- gamma = 1: recompensas futuras valem igual (pode divergir)
- gamma = 0.99: tipico (valoriza futuro, mas com desconto)

### Politica (Policy)
```
pi(a|s) = probabilidade de tomar acao a no estado s
```
- Objetivo: encontrar politica pi* que maximiza retorno esperado

### Value Function
```
V_pi(s) = E[G_t | s_t = s, pi]  (valor de estar no estado s seguindo pi)
Q_pi(s,a) = E[G_t | s_t = s, a_t = a, pi]  (valor de tomar acao a em estado s)
```

> Referencia: Sutton & Barto - Reinforcement Learning: An Introduction (livro gratuito):
> http://incompleteideas.net/book/the-book-2nd.html

---

## 15.3 Algoritmos Classicos

### Q-Learning (Value-Based)
Aprende funcao Q(s,a) diretamente, sem modelar o ambiente.

```
Q(s,a) <- Q(s,a) + alpha * [r + gamma * max_a' Q(s',a') - Q(s,a)]
```

- **Off-policy**: aprende politica otima independente da politica de exploracao
- **Tabular**: funciona quando estados/acoes sao discretos e poucos
- Epsilon-greedy: com probabilidade epsilon, explora (acao aleatoria); senao, explota (melhor acao)

### Deep Q-Network (DQN)
- Q-Learning + rede neural para aproximar Q(s,a)
- Quando espaco de estados e muito grande (ex: pixels de jogo Atari)
- Inovacoes: Experience Replay, Target Network

> Referencia: Mnih et al. (2015) - Playing Atari with Deep RL:
> https://www.nature.com/articles/nature14236

### SARSA (On-Policy)
```
Q(s,a) <- Q(s,a) + alpha * [r + gamma * Q(s',a') - Q(s,a)]
```
- Diferenca: usa a acao que realmente tomou (a'), nao a melhor possivel

---

## 15.4 Policy Gradient Methods

Em vez de aprender Q-values, aprende a **politica diretamente**.

### REINFORCE
```
theta <- theta + alpha * G_t * grad(log pi(a_t | s_t; theta))
```
- Coleta episodio inteiro
- Atualiza politica na direcao que aumenta probabilidade de acoes com alto retorno
- Alta variancia (cada episodio gera um G_t diferente, exigindo muitas amostras)

### Actor-Critic
```
Actor: aprende politica pi(a|s)      (o que fazer)
Critic: aprende valor V(s) ou Q(s,a) (quao bom e)
```
- Combina policy gradient (actor) com value function (critic)
- Menor variancia que REINFORCE puro

### PPO (Proximal Policy Optimization)
- **O algoritmo mais usado em RL moderno**
- Limita o tamanho da atualizacao da politica (clipping)
- Estavel, eficiente, facil de implementar
- Usado no RLHF de ChatGPT/Claude

```
L_CLIP = E[min(ratio * A, clip(ratio, 1-epsilon, 1+epsilon) * A)]
```
- ratio = pi_nova / pi_antiga
- A = advantage (quao melhor que a media)
- clip previne mudancas muito grandes

> Referencia: Schulman et al. (2017) - PPO:
> https://arxiv.org/abs/1707.06347

---

## 15.5 RL em AI Moderna

### AlphaGo e AlphaZero
```
AlphaGo (2016): RL + supervisionado + MCTS + jogos profissionais
AlphaZero (2017): RL puro + MCTS + self-play (sem exemplos de jogadas humanas, mas com regras do jogo)
```
- Derrotou campeao mundial de Go
- AlphaZero: aprendeu Go, Xadrez e Shogi do zero
- Paper AlphaGo: https://www.nature.com/articles/nature16961
- Paper AlphaZero: https://arxiv.org/abs/1712.01815

### RLHF (RL from Human Feedback)
```
1. LLM gera respostas
2. Humanos rankeiam: resposta A > B > C
3. Reward model aprende a pontuar
4. PPO otimiza LLM para maximizar reward
```
- Alinha LLMs com preferencias humanas
- Torna modelos uteis, seguros e honestos
- Base do ChatGPT, Claude, Gemini

### Robotica
- Manipulacao de objetos (DeepMind, Google)
- Locomocao (OpenAI, Tesla)
- Sim-to-real: treinar em simulacao, transferir para robo real

### Outros
- **Drug discovery**: otimizar moleculas (recompensa = propriedades desejadas)
- **Controle de trafico**: otimizar semaforos
- **Recomendacao**: sequencia de recomendacoes que maximiza engajamento
- **Chip design**: layout de circuitos (AlphaChip/Google)

---

## 15.6 Explorar vs Explotar (Exploration vs Exploitation)

O dilema central de RL:
- **Explorar**: tentar acoes novas para descobrir recompensas
- **Explotar**: usar o melhor que ja sabe para maximizar recompensa

| Estrategia | Descricao |
|-----------|-----------|
| **Epsilon-greedy** | Com prob. epsilon, acao aleatoria |
| **Boltzmann** | Amostra proporcional a Q-values |
| **UCB** | Prioriza acoes menos testadas |
| **Curiosity-driven** | Recompensa intrinseca por novidade |

---

## 15.7 Desafios de RL

| Desafio | Descricao |
|---------|-----------|
| **Sparse rewards** | Recompensa so no fim do episodio |
| **Credit assignment** | Qual acao causou a recompensa? |
| **Sample efficiency** | Precisa de muitas interacoes |
| **Sim-to-real gap** | Simulacao != mundo real |
| **Safety** | Explorar pode ser perigoso no mundo real |
| **Reward hacking** | Agente encontra "atalhos" nao intencionais |

---

## Referencias Oficiais do Modulo

1. Sutton & Barto - RL Book (gratuito): http://incompleteideas.net/book/the-book-2nd.html
2. OpenAI Spinning Up (tutorial pratico): https://spinningup.openai.com/
3. DeepMind x UCL RL Course: https://www.deepmind.com/learning-resources/reinforcement-learning-lecture-series-2021
4. PPO Paper: https://arxiv.org/abs/1707.06347
5. DQN Paper: https://www.nature.com/articles/nature14236
6. AlphaGo Paper: https://www.nature.com/articles/nature16961
7. Stable Baselines3 (implementacoes): https://stable-baselines3.readthedocs.io/
8. Gymnasium (ambientes): https://gymnasium.farama.org/

---

## Exercicios Teoricos

**ET-01**: Explique o dilema exploration vs exploitation. De um exemplo do dia-a-dia (ex: escolher restaurante).

**ET-02**: Qual a diferenca entre Q-Learning (value-based) e Policy Gradient (policy-based)? Quando usar cada um?

**ET-03**: O que e o discount factor gamma? O que acontece com gamma=0 e gamma=1?

**ET-04**: Explique RLHF no contexto de LLMs. Por que PPO e usado e nao Q-Learning?

**ET-05**: O que e reward hacking? De um exemplo de como um agente pode "trapacear" ao otimizar uma recompensa mal definida.

---

## Exercicios Praticos

**EP-01 - Q-Learning Tabular**:
```python
import gymnasium as gym
import numpy as np

# 1. Crie ambiente FrozenLake-v1 (4x4)
# 2. Implemente Q-Learning tabular
# 3. Treine por 10.000 episodios
# 4. Plote recompensa media ao longo do treino
# 5. Visualize a Q-table final
# 6. O agente resolve o ambiente consistentemente?
```

**EP-02 - DQN para CartPole**:
```python
import gymnasium as gym
import torch
import torch.nn as nn

# 1. Ambiente: CartPole-v1
# 2. Implemente DQN com:
#    - Replay buffer
#    - Target network (atualizada a cada N steps)
#    - Epsilon-greedy com decay
# 3. Treine ate resolver (reward medio >= 475)
# 4. Plote reward por episodio
# 5. Quanto tempo levou para resolver?
```

**EP-03 - Policy Gradient (REINFORCE)**:
```python
# 1. Ambiente: CartPole-v1
# 2. Implemente REINFORCE:
#    - Rede que gera distribuicao sobre acoes
#    - Coleta episodio inteiro
#    - Calcula retorno descontado
#    - Atualiza politica
# 3. Compare com DQN: qual converge mais rapido?
# 4. Adicione baseline (media dos retornos) - melhora?
```

**EP-04 - Stable Baselines3**:
```python
from stable_baselines3 import PPO, A2C, DQN

# 1. Ambiente: LunarLander-v2
# 2. Treine PPO, A2C e DQN
# 3. Compare: reward final, tempo de treino
# 4. Visualize o agente jogando (env.render())
# 5. Qual algoritmo performou melhor?
```

**EP-05 - Multi-Armed Bandit**:
```python
# 1. Implemente o problema do bandido de K bracos
# 2. K=10 slot machines, cada uma com reward medio diferente
# 3. Implemente 4 estrategias:
#    a) Epsilon-greedy (epsilon=0.1)
#    b) Decaying epsilon (epsilon decai ao longo do tempo)
#    c) UCB (Upper Confidence Bound)
#    d) Thompson Sampling
# 4. Execute 1000 rounds, 100 simulacoes
# 5. Compare: regret acumulado de cada estrategia
```
