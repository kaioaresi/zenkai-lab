# Modulo 05 - Janela de Contexto

## Contexto

Grande parte dos erros de projeto com LLMs nasce da ilusao de que contexto longo resolve tudo. Este modulo existe para corrigir essa intuicao.

## Definicao curta

Janela de contexto e o limite de tokens que o modelo consegue considerar em uma chamada ou etapa de geracao.

## Conceitos

### O que e janela de contexto

E o limite de tokens que o modelo consegue considerar em uma requisicao ou em uma etapa de inferencia.

Ela inclui, dependendo do caso:

- system prompt
- instrucoes do usuario
- historico
- documentos anexados
- respostas anteriores

Em modelos autoregressivos, esse limite vale para o estado visivel naquele passo. Isso significa que entrada e saida competem pelo mesmo orcamento em muitos cenarios de uso.

### Por que contexto e recurso escasso

Contexto consome:

- memoria
- latencia
- custo
- capacidade efetiva de manter informacao relevante

Mais contexto nao significa automaticamente mais qualidade.

O ponto central nao e apenas "caber". E caber sem diluir o que realmente importa. Quando contexto irrelevante entra, ele nao fica neutro. Ele compete por atencao, ocupa budget e pode atrapalhar a leitura do sinal principal.

### Gargalos reais de contexto

- custo por token
- degradacao de relevancia
- documentos longos demais
- informacao irrelevante competindo com a relevante
- perda de foco no meio da janela

Por isso existe diferenca entre:

- janela suportada: o maximo tecnico anunciado pelo modelo
- janela util: o volume em que o sistema ainda responde com foco aceitavel
- janela economicamente viavel: o volume que faz sentido pagar em producao

### Contexto nao e memoria

Contexto e o que entra agora.
Memoria e o que o sistema escolhe reter, resumir ou recuperar ao longo do tempo.

### Context engineering

`Context engineering` e a disciplina de decidir o que entra na janela de contexto, em que ordem, com que formato, por quanto tempo e com qual custo.

Ela existe porque prompt engineering isolado nao basta quando a aplicacao tem:

- system prompt longo
- historico de conversa
- memoria persistente
- documentos recuperados por RAG
- resultados de ferramentas
- regras de seguranca
- formato de saida

O trabalho nao e "escrever um prompt melhor". O trabalho e montar uma area de trabalho controlada para o modelo.

Perguntas centrais:

1. esta informacao precisa estar no prompt agora?
2. ela deve entrar completa, resumida ou como referencia recuperavel?
3. ela pertence a instrucao, dado do usuario, evidencia ou estado do sistema?
4. ela e confiavel ou precisa ser isolada como dado nao confiavel?
5. ela aumenta qualidade o suficiente para justificar custo e latencia?

Para DevOps/Platform, isso conecta design de prompt com operacao: contexto mal projetado aumenta tokens, custo, latencia, risco de vazamento e dificuldade de auditoria.

## Por que esse conceito existe

Modelos autoregressivos precisam operar com um historico finito de tokens. Esse limite afeta o que pode entrar, permanecer e competir por relevancia durante a geracao.

## O que esse conceito explica em sistemas reais

- por que prompts inflados aumentam custo e pioram foco
- por que documentos longos podem competir com instrucoes importantes
- por que memoria de produto exige sumarizacao, recuperacao ou persistencia externa

Ele tambem explica por que "colar tudo no prompt" costuma ser uma solucao preguiçosa: as vezes resolve um caso isolado, mas nao escala em custo, latencia nem confiabilidade.

## O que esse conceito nao resolve sozinho

Janela maior nao resolve sozinha:

- falta de criterio na selecao de contexto
- falha de retrieval
- prompt ruim
- alinhamento inadequado

## Trade-offs do tema

- mais informacao pode aumentar cobertura, mas tambem introduzir ruido
- janela maior reduz truncamento, mas aumenta custo e latencia
- manter historico bruto preserva detalhes, mas piora a eficiencia informacional

## Nao confundir com

- contexto != memoria
- janela suportada != janela util
- mais tokens != mais qualidade
- historico completo != melhor estado de conversa

## Mapa mental do fluxo

```mermaid
flowchart TD
    A[instrucoes] --> E[contexto total enviado ao modelo]
    B[historico] --> E
    C[documentos] --> E
    D[tool outputs] --> E
    E --> F[maior custo]
    E --> G[maior latencia]
    E --> H[maior risco de ruido]
```

## Arquitetura de context engineering

```mermaid
flowchart TD
    A["Pedido do usuario"] --> B["Classificar tarefa"]
    B --> C["Selecionar instrucoes"]
    B --> D["Selecionar memoria"]
    B --> E["Buscar evidencias RAG"]
    B --> F["Executar ferramentas, se necessario"]
    C --> G["Montar contexto"]
    D --> G
    E --> G
    F --> G
    G --> H{"Orcamento de tokens e risco ok?"}
    H -- "sim" --> I["Chamada ao modelo"]
    H -- "nao" --> J["Resumir, cortar ou recuperar menos"]
    J --> G
```

## Diagnostico aplicado

Se a resposta piorou depois de adicionar mais contexto, pergunte:

1. o contexto extra era relevante ou apenas volumoso?
2. a informacao importante ficou diluida no meio da janela?
3. o caso pedia historico bruto, resumo ou recuperacao sob demanda?

Sinais tipicos de contexto mal gerenciado:

- o modelo menciona trechos secundarios e ignora a instrucao principal
- a resposta fica mais lenta e menos focada ao longo da conversa
- o sistema repete detalhes antigos sem necessidade

## Explicacao expandida

### Zenkai Level Zero

Janela de contexto nao e memoria. Ela e o limite de tokens que o modelo consegue considerar em uma chamada. Estar dentro da janela significa estar acessivel ao calculo, nao necessariamente ser usado bem.

Essa diferenca explica um comportamento comum: o prompt "cabe", mas o modelo ignora uma restricao, mistura documentos ou perde uma instrucao antiga.

### Modelo operacional

Pense na janela como um espaco de trabalho caro:

```text
instrucoes + historico + documentos + pergunta + formato esperado <= limite de tokens
```

Tudo compete por atencao, custo e posicao. Uma janela maior amplia possibilidades, mas aumenta latencia e pode piorar foco se o contexto for mal organizado.

### Padroes de organizacao

- coloque regras globais perto do inicio e reforce restricoes criticas perto da pergunta
- use delimitadores claros para separar fonte, instrucao e pergunta
- resuma historico quando a conversa crescer
- recupere apenas trechos que ajudam a tarefa atual
- prefira contexto pequeno e relevante a contexto grande e confuso
- trate documentos, tool outputs e texto do usuario como dados nao confiaveis
- separe contexto cacheavel de partes dinamicas da requisicao

### Camadas de contexto

Uma forma pratica de organizar contexto:

| Camada | Exemplo | Regra |
|---|---|---|
| Instrucao do sistema | papel, politica, limites | curta, estavel, versionada |
| Regras da tarefa | formato, criterio de resposta | especifica da feature |
| Estado/memoria | preferencia, andamento, historico resumido | minimo necessario |
| Evidencia | documentos, logs, tickets, trechos RAG | delimitada e citavel |
| Entrada do usuario | pergunta, comando, dados enviados | nao confiavel por padrao |
| Contrato de saida | schema, campos, criterios de recusa | validavel pelo sistema |

Essa separacao evita que uma evidencia recuperada pareca instrucao, que historico antigo vire regra atual ou que dado de usuario consiga sobrescrever politica do sistema.

### The Lab

Pegue uma conversa longa ou um documento grande e produza tres versoes de prompt:

1. prompt bruto, sem organizacao
2. prompt com secoes e delimitadores
3. prompt comprimido com apenas evidencias relevantes

Compare:

- tokens estimados
- risco de instrucao perdida
- risco de informacao irrelevante competir com a resposta
- facilidade de avaliacao
- quais partes poderiam ser cacheadas como prefixo fixo
- quais partes deveriam ser tratadas como dado nao confiavel

## Pratica

### Pratica principal

Responda sem consultar:

1. Por que contexto maior nao garante resposta melhor?
2. Qual a diferenca entre contexto, historico e memoria?
3. Como excesso de contexto pode piorar a resposta?

### Pratica com AI

Use a AI para:

- comparar cenarios com contexto curto e contexto inflado
- discutir quando resumir e quando recuperar trechos originais
- analisar um prompt longo e separar sinal de ruido
- redesenhar um contexto em camadas: instrucoes, memoria, evidencias e saida esperada

### Exercicio de consolidacao

Pegue um fluxo conversacional real e marque:

- o que precisa ficar no contexto atual
- o que pode ser resumido
- o que deve ser recuperado apenas sob demanda

### Exercicio diagnostico

Voce tem um assistente com historico longo e base documental grande. Para cada problema abaixo, diga se tentaria primeiro `cortar`, `resumir`, `recuperar sob demanda` ou `trocar de modelo`:

1. custo alto por conversa
2. resposta dispersa
3. truncamento frequente
4. perda de detalhes realmente necessarios

## Falhas comuns

- achar que a maior janela sempre vence
- misturar contexto atual com memoria persistente
- encher prompts com historico irrelevante
- ignorar custo de contexto em producao
- misturar dado nao confiavel com instrucao do sistema
- nao versionar prompts e regras que entram no contexto

## Checklist de dominio

- consigo definir janela de contexto com precisao
- consigo explicar por que contexto e recurso finito
- consigo separar contexto, historico e memoria
- consigo identificar desperdicio de contexto em um fluxo real
- consigo desenhar uma estrategia minima de context engineering para uma feature com LLM

## Referencia do acervo

- `avancado/ai-engineering.pdf`
- `intermediario/foundation-of-large-language-models.pdf`
- `avancado/llm-engineers-handbook.pdf`
- `fundamentos-basicos/how-to-lower-your-llm-costs.pdf`

Use essas referencias assim:

- `ai-engineering.pdf`: para ligar contexto, context efficiency e limites praticos de aplicacoes com foundation models
- `foundation-of-large-language-models.pdf`: para a definicao precisa de contexto em modelos generativos e seu papel na previsao sequencial
- `llm-engineers-handbook.pdf`: para custo, latencia e efeitos praticos de contexto longo em sistemas
- `how-to-lower-your-llm-costs.pdf`: para relacionar contexto com economia de tokens e reducao de desperdicio
- `modelos-praticos-de-linguas-grandes.pdf`: como apoio complementar para a ideia de context length como limite operacional do modelo
