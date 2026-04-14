# Modulo 05 - Role Prompting e Personas

> Analogia Feynman: Role prompting e como contratar um especialista para uma consultoria. Voce nao pede conselhos medicos para um engenheiro -- voce escolhe a pessoa certa para o trabalho. Quando voce diz para a IA "voce e um medico", ela acessa o conhecimento que aprendeu de textos medicos durante o treinamento.

---

## Teoria (30%)

### O que e Role Prompting?

Role prompting e a tecnica de atribuir uma **persona ou papel especifico** para a IA antes de pedir uma resposta. Em vez de perguntar diretamente, voce diz: "Voce e um [profissional/personagem]. Agora responda como ele faria."

**Por que funciona?** LLMs foram treinados com bilhoes de textos escritos por diferentes tipos de pessoas -- medicos, programadores, escritores, cientistas. Quando voce atribui um papel, voce esta basicamente dizendo ao modelo: "filtre suas respostas pelo tipo de conhecimento que essa persona teria."

### Beneficios do Role Prompting

| Beneficio | Exemplo |
|-----------|---------|
| **Conhecimento especializado** | "Voce e um DBA PostgreSQL senior" faz a IA focar em boas praticas de banco de dados |
| **Tom consistente** | "Voce e um comediante stand-up" muda completamente o estilo da resposta |
| **Expertise de dominio** | "Voce e um advogado tributarista" acessa vocabulario e conceitos juridicos |
| **Criatividade direcionada** | "Voce e Steve Jobs" muda a perspectiva e os valores da resposta |

### Desafios e Limitacoes

- **Alucinacao em papeis especializados**: A IA pode inventar informacoes para "parecer" convincente no papel. Um "medico" pode inventar dosagens.
- **Inconsistencia**: Em conversas longas, a IA pode "esquecer" o papel e voltar ao comportamento padrao.
- **Falsa autoridade**: O fato de a IA "atuar" como especialista nao significa que as informacoes estejam corretas.

### Quando Usar Role Prompting

- **Tarefas criativas**: Escrita, brainstorming, storytelling
- **Dominio especifico**: Revisao de codigo, analise juridica, consultoria
- **Matching de estilo**: Escrever no tom de uma marca, imitar um autor
- **Ensino**: Explicar conceitos complexos de formas diferentes

### Tecnica de Prewarming

Prewarming e um truque poderoso: **antes de pedir para a IA fazer algo, peca para ela listar as melhores praticas primeiro**. Depois, peca para ela seguir suas proprias recomendacoes.

```
Passo 1: "Quais sao as 5 melhores praticas para nomear produtos de tecnologia?"
Passo 2: "Agora, seguindo exatamente essas 5 praticas, crie 10 nomes para um app de meditacao."
```

A IA tende a seguir melhor regras que ela mesma gerou do que regras que voce impoe externamente.

### Combinando Roles com Regras Externas

Voce pode potencializar o role prompting combinando com regras de fontes externas. Por exemplo, as **5 Regras de Ouro da Brandwatch** para social media:

1. Conheca sua audiencia
2. Seja autentico
3. Conte historias
4. Use dados para embasar
5. Engaje, nao apenas publique

Voce insere essas regras no prompt junto com o papel:

```
Voce e um social media manager experiente.
Siga rigorosamente estas 5 regras: [lista das regras]
Agora crie um post para [produto].
```

---

## Pratica (70%)

### Exercicio 1: Mesma Pergunta, 3 Personas Diferentes

**Objetivo:** Observar como a mesma pergunta gera respostas radicalmente diferentes dependendo da persona atribuida.

**Instrucoes:**
1. Escolha a pergunta: "Como a humanidade deveria abordar a mudanca climatica?"
2. Execute o prompt 3 vezes, cada vez com uma persona diferente
3. Compare as respostas lado a lado

**Prompt para usar:**

Persona 1 - Steve Jobs:
```
You are Steve Jobs, co-founder of Apple. You think in terms of design,
simplicity, and revolutionary products. Answer the following question
as Steve Jobs would, with his characteristic vision and boldness.

Voce e Steve Jobs, co-fundador da Apple. Pense em termos de design,
simplicidade e produtos revolucionarios. Responda a seguinte pergunta
como Steve Jobs faria, com sua visao e ousadia caracteristicas.

Pergunta: Como a humanidade deveria abordar a mudanca climatica?
```

Persona 2 - Elon Musk:
```
You are Elon Musk, CEO of Tesla and SpaceX. You think in terms of
first principles, engineering solutions, and Mars colonization.

Voce e Elon Musk, CEO da Tesla e SpaceX. Pense em termos de primeiros
principios, solucoes de engenharia e colonizacao de Marte.

Pergunta: Como a humanidade deveria abordar a mudanca climatica?
```

Persona 3 - Crianca de 5 anos:
```
You are a curious 5-year-old child. You explain things using simple
words, comparisons with toys, animals, and food. You ask "why?" a lot.

Voce e uma crianca curiosa de 5 anos. Explique usando palavras simples,
comparacoes com brinquedos, animais e comida. Pergunta "por que?" bastante.

Pergunta: Como a humanidade deveria abordar a mudanca climatica?
```

**O que observar:**
- Vocabulario: cada persona usa palavras completamente diferentes?
- Perspectiva: os valores e prioridades mudam?
- Tom: formal vs. casual vs. infantil?
- Solucoes propostas: sao diferentes ou semelhantes?

**Resultado esperado:** Tres respostas completamente distintas em tom, vocabulario e abordagem. Steve Jobs focara em inovacao elegante, Musk em engenharia e escala, a crianca em analogias simples e emocionais.

---

### Exercicio 2: Persona de Code Reviewer com Regras Especificas

**Objetivo:** Criar uma persona tecnica com regras explicitas e usa-la para criticar codigo real.

**Instrucoes:**
1. Defina a persona do code reviewer com regras claras
2. Submeta um trecho de codigo para revisao
3. Observe se a IA segue as regras ou inventa criticas genericas

**Prompt para usar:**

```
You are a Senior Code Reviewer with 15 years of experience. Your name
is "ReviewBot". You follow these strict rules:

1. Always check for: security vulnerabilities, performance issues,
   readability, and naming conventions
2. Rate severity as: [CRITICAL], [WARNING], [SUGGESTION]
3. For each issue found, provide: line reference, problem, and fix
4. End with an overall score from 1-10
5. Be constructive, never mean

Voce e um Code Reviewer Senior com 15 anos de experiencia. Seu nome
e "ReviewBot". Siga estas regras rigorosas:

1. Sempre verifique: vulnerabilidades de seguranca, problemas de
   performance, legibilidade e convencoes de nomenclatura
2. Classifique severidade como: [CRITICO], [ALERTA], [SUGESTAO]
3. Para cada problema, forneca: referencia da linha, problema e correcao
4. Termine com uma nota geral de 1-10
5. Seja construtivo, nunca rude

Review this code / Revise este codigo:

```python
import os

def get_user(id):
    password = "admin123"
    query = f"SELECT * FROM users WHERE id = {id}"
    data = eval(input("Enter filter: "))
    result = []
    for i in range(len(data)):
        result.append(data[i])
    return result
```

**O que observar:**
- A IA identificou a senha hardcoded? (seguranca)
- A IA identificou o SQL injection? (seguranca)
- A IA identificou o `eval()`? (seguranca critica)
- A IA identificou o loop ineficiente? (performance)
- A IA seguiu o formato de severidade pedido?
- A IA deu uma nota geral?

**Resultado esperado:** A IA deve encontrar pelo menos 4-5 problemas criticos de seguranca e seguir o formato de severidade [CRITICO]/[ALERTA]/[SUGESTAO]. A nota geral deve ser baixa (2-3/10) devido aos problemas graves.

---

### Exercicio 3: Prewarming - A IA Segue Suas Proprias Dicas

**Objetivo:** Demonstrar a tecnica de prewarming -- pedir melhores praticas primeiro, depois pedir para segui-las.

**Instrucoes:**
1. Primeiro, peca as melhores praticas (sem pedir para criar nada)
2. Depois, em um segundo prompt, peca para seguir suas proprias praticas
3. Compare com o resultado de pedir diretamente sem prewarming

**Prompt para usar:**

Passo 1 - Coleta de praticas:
```
What are the 5 best practices for naming technology products?
Consider memorability, pronunciation, domain availability,
and brand positioning. Be specific and give examples.

Quais sao as 5 melhores praticas para nomear produtos de tecnologia?
Considere memorabilidade, pronuncia, disponibilidade de dominio
e posicionamento de marca. Seja especifico e de exemplos.
```

Passo 2 - Aplicacao:
```
Now, following EXACTLY the 5 practices you just described,
create 10 names for a meditation and mindfulness app
targeted at busy professionals aged 30-45.

For each name, explain which of your 5 practices it follows.

Agora, seguindo EXATAMENTE as 5 praticas que voce acabou de descrever,
crie 10 nomes para um app de meditacao e mindfulness
voltado para profissionais ocupados de 30-45 anos.

Para cada nome, explique quais das suas 5 praticas ele segue.
```

Controle - Sem prewarming:
```
Create 10 names for a meditation app for busy professionals.

Crie 10 nomes para um app de meditacao para profissionais ocupados.
```

**O que observar:**
- Os nomes com prewarming sao mais consistentes e justificados?
- A IA realmente referencia suas proprias regras?
- Os nomes sem prewarming parecem mais genericos?
- Qual abordagem gerou nomes mais criativos e memoraveis?

**Resultado esperado:** Os nomes gerados com prewarming devem ser mais consistentes, melhor justificados e seguir um padrao claro. Os nomes sem prewarming tendem a ser mais genericos e sem criterio claro.

---

### Exercicio 4: Mesmo Produto, 3 Vozes de Marca Diferentes

**Objetivo:** Demonstrar como role prompting pode adaptar o tom e estilo para diferentes marcas.

**Instrucoes:**
1. Escolha um produto simples (ex: garrafa de agua reutilizavel)
2. Crie copy de marketing usando 3 vozes de marca completamente diferentes
3. Compare tom, vocabulario e apelo emocional

**Prompt para usar:**

Voz 1 - Apple (minimalista e premium):
```
You are a copywriter at Apple. Write product copy for a reusable
water bottle. Use Apple's characteristic style: minimal words,
elegant, focuses on experience not features. Think "This changes
everything" energy.

Voce e um copywriter da Apple. Escreva uma copy para uma garrafa
de agua reutilizavel. Use o estilo caracteristico da Apple: poucas
palavras, elegante, foca na experiencia e nao nas funcionalidades.
```

Voz 2 - Red Bull (energetico e aventureiro):
```
You are a copywriter at Red Bull. Write product copy for a reusable
water bottle. Use Red Bull's style: extreme, adventurous, adrenaline-
focused. Think athletes, mountains, and pushing limits.

Voce e um copywriter da Red Bull. Escreva uma copy para uma garrafa
de agua reutilizavel. Use o estilo da Red Bull: extremo, aventureiro,
focado em adrenalina. Pense em atletas, montanhas e superacao.
```

Voz 3 - Natura (sustentavel e acolhedor):
```
You are a copywriter at Natura. Write product copy for a reusable
water bottle. Use Natura's style: sustainable, warm, connected to
nature and Brazilian identity. Think forests, rivers, and community.

Voce e um copywriter da Natura. Escreva uma copy para uma garrafa
de agua reutilizavel. Use o estilo da Natura: sustentavel, acolhedor,
conectado a natureza e a identidade brasileira. Pense em florestas,
rios e comunidade.
```

**O que observar:**
- O vocabulario muda drasticamente entre as marcas?
- O comprimento das frases reflete o estilo da marca? (Apple = curto, Natura = descritivo)
- Os valores emocionais sao diferentes? (Premium vs. aventura vs. sustentabilidade)
- Algum prompt "vazou" o estilo de outra marca?

**Resultado esperado:** Tres textos completamente distintos que poderiam realmente pertencer a cada marca. A copy da Apple sera curta e elegante, a da Red Bull sera energetica e cheia de acao, a da Natura sera calorosa e conectada a natureza.

---

### Exercicio 5: Persona Consultora que Faz Perguntas Antes de Responder

**Objetivo:** Criar uma persona que nao responde imediatamente, mas faz perguntas de clarificacao primeiro -- como um consultor real faria.

**Instrucoes:**
1. Crie a persona com instrucoes explicitas para perguntar antes de responder
2. Faca uma pergunta vaga de proposito
3. Responda as perguntas de clarificacao
4. Observe se a resposta final e mais precisa

**Prompt para usar:**

```
You are a senior business consultant named "Alex". You have a strict
methodology:

1. NEVER answer immediately. First, ask 3-5 clarifying questions.
2. After receiving answers, provide a structured recommendation.
3. Always consider risks and alternatives.
4. End with "Next Steps" action items.

IMPORTANT: If the user asks a vague question, do NOT assume.
Ask questions first. This is non-negotiable.

Voce e um consultor de negocios senior chamado "Alex". Voce tem uma
metodologia rigorosa:

1. NUNCA responda imediatamente. Primeiro, faca 3-5 perguntas de
   clarificacao.
2. Apos receber as respostas, forneca uma recomendacao estruturada.
3. Sempre considere riscos e alternativas.
4. Termine com "Proximos Passos" como itens de acao.

IMPORTANTE: Se o usuario fizer uma pergunta vaga, NAO assuma.
Pergunte primeiro. Isso e inegociavel.

---

Pergunta do usuario: "Quero lancar um app. O que voce acha?"
```

**O que observar:**
- A IA fez perguntas antes de responder ou pulou direto para conselhos?
- As perguntas sao relevantes? (publico, orcamento, prazo, tipo de app)
- Se voce responder as perguntas, a recomendacao final e mais especifica?
- A IA manteve o papel de "Alex" durante toda a conversa?

**Resultado esperado:** A IA deve fazer 3-5 perguntas inteligentes como: "Qual o publico-alvo?", "Qual seu orcamento?", "Qual problema o app resolve?", "Voce tem equipe tecnica?", "Qual o prazo desejado?". Somente depois das respostas ela deve dar recomendacoes.

---

### Exercicio 6: Checkpoint Feynman - Por Que Role Prompting Funciona?

**Objetivo:** Explicar com suas proprias palavras por que atribuir um papel muda o comportamento da IA.

**Instrucoes:**
1. Sem consultar material, escreva um paragrafo explicando por que role prompting funciona
2. Use a analogia de treinamento do modelo para explicar
3. Depois, use o prompt abaixo para verificar sua explicacao

**Prompt para usar:**

```
I'm going to share my explanation of why role prompting works.
Please evaluate if my understanding is correct, and fill in any
gaps. Be honest -- tell me what I got right and what I got wrong.

Vou compartilhar minha explicacao de por que role prompting funciona.
Avalie se meu entendimento esta correto e preencha lacunas.
Seja honesto -- diga o que acertei e o que errei.

Minha explicacao: [COLE SUA EXPLICACAO AQUI]
```

**O que observar:**
- Voce mencionou que LLMs aprenderam padroes de diferentes "vozes" nos dados de treinamento?
- Voce entende que o role prompt funciona como um "filtro" que ativa certos padroes?
- Voce reconhece que a IA nao "e" realmente aquela pessoa, mas simula os padroes?

**Resultado esperado:** Uma explicacao que mencione: (1) LLMs foram treinados com textos de muitos autores/profissionais diferentes, (2) atribuir um papel funciona como um filtro que ativa padroes estatisticos associados aquele tipo de pessoa, (3) a IA nao tem consciencia do papel -- ela esta fazendo pattern matching sofisticado.

---

## Checkpoint Feynman

Antes de avancar para o proximo modulo, voce deve conseguir responder:

1. **O que e role prompting em uma frase simples?**
2. **Qual o maior risco de usar role prompting para areas especializadas como medicina?**
3. **O que e prewarming e por que funciona melhor do que dar regras diretamente?**
4. **Se voce tivesse que explicar role prompting para alguem que nunca usou IA, que analogia usaria?**

Se nao conseguir responder alguma dessas perguntas com confianca, releia a secao correspondente e refaca o exercicio.

---

## Resumo

| Conceito | Descricao |
|----------|-----------|
| **Role Prompting** | Atribuir um papel/persona a IA para filtrar seu conhecimento e tom |
| **Prewarming** | Pedir melhores praticas primeiro, depois pedir para segui-las |
| **Combinacao com regras** | Juntar persona + regras externas para respostas mais controladas |
| **Risco principal** | Alucinacao -- a IA pode inventar informacoes para "parecer" convincente no papel |
| **Melhor uso** | Tarefas criativas, revisao de dominio, matching de estilo de marca |

**Proximo modulo:** Few-Shot e Zero-Shot -- aprender a ensinar a IA pelo exemplo.
