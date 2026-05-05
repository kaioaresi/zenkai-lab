# Modulo 09 - Memoria em LLMs

## Contexto

Nos modulos anteriores, contexto apareceu como a informacao visivel em uma chamada. Isso ainda deixa uma pergunta importante:

> Se contexto nao e memoria permanente, o que significa dizer que um assistente "lembra"?

Este modulo existe para separar quatro coisas que costumam ser misturadas:

- conhecimento nos parametros do modelo
- janela de contexto
- historico de conversa
- memoria persistente criada pelo sistema

Sem essa separacao, o aluno tende a esperar que o LLM lembre de tudo, aprenda automaticamente com cada conversa ou use preferencias antigas sem risco. Nenhuma dessas expectativas e segura por padrao.

## Definicao curta

Memoria, em sistemas com LLM, e qualquer mecanismo que preserva, resume, recupera ou reutiliza informacao alem da chamada atual.

Essa memoria pode estar no historico enviado ao modelo, em um resumo, em um banco de dados, em um vetor recuperavel, em um perfil de usuario, em logs auditaveis ou em estado de uma tarefa.

O LLM base, sozinho, nao ganha memoria persistente apenas porque conversou com o usuario.

## Conceitos

### Zenkai Level Zero

Um LLM tem parametros treinados, mas isso nao e a mesma coisa que memoria de produto.

Pense em tres camadas:

```text
parametros do modelo -> conhecimento aprendido no treinamento
contexto atual       -> tokens visiveis nesta chamada
memoria do sistema   -> dados persistidos e recuperados por arquitetura externa
```

Quando um usuario diz:

```text
"Lembre que eu prefiro respostas curtas."
```

o modelo pode usar essa frase enquanto ela estiver no contexto. Mas para lembrar disso em uma sessao futura, o sistema precisa salvar essa preferencia em algum lugar e recupera-la depois.

### Conceito-chave 1: conhecimento parametrico

Conhecimento parametrico e aquilo que ficou codificado nos pesos do modelo durante treinamento e pos-treinamento.

Ele explica por que um modelo pode responder sobre assuntos gerais sem receber documentos na chamada.

Mas ele tem limites:

- pode estar desatualizado
- pode estar incompleto
- pode misturar padroes aprendidos
- nao muda a cada conversa comum
- nao guarda automaticamente preferencias de um usuario especifico

Conhecimento parametrico e capacidade aprendida. Nao e memoria personalizada confiavel.

### Conceito-chave 2: memoria de contexto

Memoria de contexto e o que o modelo consegue usar porque esta dentro da janela atual.

Exemplo:

```text
Usuario: Meu nome e Ana.
Usuario: Qual e meu nome?
Assistente: Ana.
```

Isso parece memoria, mas tecnicamente e contexto. A informacao "Ana" estava nos tokens anteriores visiveis ao modelo.

Se a conversa crescer, essa informacao pode:

- sair da janela
- ser resumida
- ser truncada
- perder relevancia
- ser substituida por uma memoria persistente

### Conceito-chave 3: historico de conversa

Historico e a sequencia de mensagens anteriores.

Ele pode funcionar como memoria curta se for reenviado ao modelo, mas tem custo:

- aumenta tokens
- aumenta latencia
- aumenta ruido
- pode carregar instrucoes antigas conflitantes
- pode expor dados sensiveis sem necessidade

Historico bruto e uma forma simples de continuidade, mas nao e a melhor forma de memoria em sistemas longos.

### Conceito-chave 4: memoria persistente

Memoria persistente e informacao armazenada fora da chamada atual para uso futuro.

Exemplos:

- preferencias do usuario
- resumo de uma conversa longa
- estado de uma tarefa em andamento
- fatos confirmados pelo usuario
- decisoes tomadas em um workflow
- registros auditaveis de tool calls

Ela exige arquitetura externa:

```text
interacao -> decidir o que salvar -> persistir -> recuperar quando relevante -> inserir no contexto
```

O modelo nao "lembra" sozinho. O sistema lembra, recupera e entrega ao modelo.

### Conceito-chave 5: memoria curta, longa e estado

Uma classificacao pratica:

- memoria curta: informacao temporaria da conversa atual
- memoria longa: informacao persistida entre sessoes
- estado de tarefa: progresso operacional de um fluxo
- memoria auditavel: registro para investigacao e compliance
- memoria semantica externa: documentos ou fatos recuperados por busca

Esses tipos nao devem ser tratados do mesmo jeito.

Preferencia de usuario, status de pedido, log de seguranca e documento recuperavel possuem regras diferentes de escrita, leitura, expiracao e permissao.

### Conceito-chave 6: memoria precisa de politica

Memoria nao e apenas recurso. E responsabilidade.

Antes de salvar qualquer coisa, pergunte:

1. isso precisa ser lembrado?
2. por quanto tempo?
3. quem pode acessar?
4. como o usuario pode revisar ou apagar?
5. isso pode causar dano se for usado fora de contexto?
6. isso deve entrar no prompt ou ficar apenas em log?

Sem politica, memoria vira acumulacao de dados e risco operacional.

## Por que esse conceito existe

Sistemas com LLM precisam dar continuidade a tarefas, personalizar experiencia e manter estado. A janela de contexto so resolve continuidade de curto prazo.

Memoria existe para permitir que o sistema:

- continue uma tarefa em varias etapas
- reutilize preferencias confirmadas
- mantenha estado entre chamadas
- recupere informacao antiga sob demanda
- audite decisoes e acoes

Mas essa continuidade precisa ser controlada. Memoria demais aumenta ruido, custo, risco de privacidade e comportamento inesperado.

## O que esse conceito explica em sistemas reais

- por que um chat "lembra" dentro da mesma conversa, mas nao necessariamente em outra
- por que historico longo aumenta custo e pode piorar resposta
- por que preferencias precisam ser salvas fora do modelo
- por que agentes precisam de estado para tarefas longas
- por que logs nao devem ser confundidos com memoria para resposta
- por que RAG e memoria persistente resolvem problemas diferentes

## O que esse conceito nao resolve sozinho

Memoria nao resolve sozinha:

- verdade factual
- recuperacao ruim
- autorizacao
- privacidade
- conflito entre preferencias antigas e instrucao atual
- esquecimento seletivo necessario

Memoria pode melhorar continuidade, mas tambem pode preservar erro, vies, dado sensivel ou contexto ultrapassado.

## Trade-offs do tema

- lembrar melhora personalizacao, mas aumenta risco de privacidade
- historico bruto preserva detalhes, mas custa caro e cria ruido
- resumo reduz tokens, mas pode perder detalhes importantes
- memoria vetorial recupera similaridade, mas nao garante relevancia
- memoria longa ajuda continuidade, mas precisa de expiracao e governanca

## Nao confundir com

- memoria != janela de contexto
- memoria != conhecimento parametrico
- memoria != RAG
- historico != estado bem modelado
- log auditavel != contexto que deve ser enviado ao modelo
- "o modelo lembra" != "o sistema salvou e recuperou"

## Mapa mental do fluxo

```mermaid
flowchart TD
    A[interacao do usuario] --> B{precisa persistir?}
    B -->|nao| C[usar apenas no contexto atual]
    B -->|sim| D[classificar tipo de memoria]
    D --> E[preferencia]
    D --> F[estado da tarefa]
    D --> G[registro auditavel]
    D --> H[conhecimento recuperavel]
    E --> I[armazenar com escopo e expiracao]
    F --> I
    G --> J[armazenar em log protegido]
    H --> K[indexar ou salvar em base externa]
    I --> L[recuperar quando relevante]
    L --> M[inserir no contexto da chamada]
```

## Diagnostico aplicado

Se um assistente "esqueceu" algo, investigue:

1. a informacao estava no contexto atual?
2. ela saiu da janela por truncamento ou resumo?
3. ela deveria ter sido persistida?
4. foi persistida no lugar certo?
5. foi recuperada no momento certo?
6. havia permissao para recuperar?

Sintomas comuns:

| Sintoma | Hipotese | O que verificar |
|---|---|---|
| usuario informou preferencia e o sistema nao usa depois | preferencia nao foi persistida | tabela/perfil de usuario |
| conversa longa perde detalhe importante | historico saiu da janela | politica de resumo |
| sistema usa informacao antiga errada | memoria sem validade | TTL e confirmacao |
| resposta mistura dados de usuarios | isolamento fraco | tenant, usuario e escopo |
| RAG traz documento parecido mas irrelevante | memoria vetorial confundida com estado | metadados e filtros |

## Explicacao expandida

### Memoria como arquitetura, nao como magia

Quando um produto promete memoria, ele precisa implementar pelo menos tres decisoes:

- escrita: o que deve ser salvo?
- recuperacao: quando e como isso volta?
- uso: essa informacao deve entrar no prompt, virar filtro, acionar ferramenta ou ficar apenas em log?

Exemplo:

```text
Usuario: Nas proximas respostas, use exemplos em Go.
Sistema: salva preferencia "linguagem_preferida=Go".
Nova conversa: sistema recupera preferencia e injeta no contexto.
Modelo: responde com exemplos em Go.
```

O comportamento parece memoria do modelo, mas e memoria do sistema.

### Memoria boa e seletiva

Salvar tudo e uma decisao ruim.

Uma memoria boa deve ser:

- pequena o bastante para nao virar ruido
- relevante para tarefas futuras
- explicita quando afetar a resposta
- removivel quando necessario
- protegida por permissao
- versionada ou datada quando o tempo importa

### Memoria e seguranca

Memoria aumenta superficie de risco. Um dado salvo hoje pode reaparecer em um contexto futuro em que nao deveria.

Por isso, memoria precisa considerar:

- dados sensiveis
- consentimento
- retencao
- escopo por usuario ou tenant
- direito de apagar
- auditoria de acesso

Em sistemas reais, "lembrar melhor" nem sempre e melhor. As vezes o comportamento correto e esquecer.

### The Lab: desenho de memoria de um assistente

Escolha um assistente, por exemplo:

- tutor de estudos
- suporte tecnico
- assistente de projeto
- agente de atendimento

Desenhe quatro caixas:

1. contexto atual
2. memoria curta
3. memoria longa
4. log auditavel

Para cada informacao abaixo, decida onde ela entra:

- nome do usuario
- preferencia de linguagem
- senha ou token de API
- resumo da tarefa em andamento
- documento recuperado por RAG
- decisao de abrir um chamado
- erro de ferramenta
- feedback do usuario sobre a resposta

Metricas de sucesso:

- voce separa continuidade de privacidade
- voce nao salva segredo como memoria de usuario
- voce distingue log de contexto enviado ao modelo
- voce define regra de expiracao para pelo menos um item

### Zenkai Boost

Escreva uma politica de memoria com este formato:

```text
Tipo de memoria:
O que pode salvar:
O que nunca pode salvar:
Tempo de retencao:
Quem pode acessar:
Como recuperar:
Como apagar:
Como auditar:
```

Depois teste a politica com tres casos:

- preferencia util
- dado sensivel
- informacao antiga que virou falsa

## Pratica

### Pratica principal

Responda sem consultar:

1. Qual a diferenca entre memoria, contexto, historico e conhecimento parametrico?
2. Por que um LLM nao aprende automaticamente uma preferencia em uma conversa comum?
3. Quando historico bruto e pior do que memoria estruturada?
4. Por que memoria persistente precisa de politica de retencao?
5. Como memoria pode criar risco de privacidade?

### Pratica com AI

Use a AI para:

- comparar memoria de contexto com memoria persistente
- desenhar uma arquitetura simples de memoria para um assistente
- criticar uma politica de memoria sob o ponto de vista de seguranca
- listar exemplos do que salvar, resumir, recuperar ou descartar

### Exercicio de consolidacao

Explique este caso:

```text
Usuario, segunda-feira: "Prefiro respostas curtas."
Usuario, sexta-feira: "Explique transformers."
```

Responda:

- o que aconteceria se o sistema nao tivesse memoria persistente?
- o que aconteceria se ele salvasse a preferencia?
- como o sistema deveria informar ou aplicar essa preferencia?
- quando essa preferencia deveria expirar ou ser revisada?

### Exercicio diagnostico

Um assistente de suporte usa memoria persistente e respondeu a um cliente com dados de outro cliente.

Liste tres causas possiveis e tres controles que deveriam existir.

## Falhas comuns

- achar que contexto longo e memoria permanente
- salvar historico bruto indefinidamente
- misturar memoria de usuario com log de auditoria
- recuperar memoria sem checar permissao
- usar memoria antiga sem validade
- tratar RAG como memoria pessoal do usuario
- acreditar que o modelo aprendeu algo novo sem fine-tuning ou persistencia externa

## Checklist de dominio

- consigo distinguir memoria, contexto, historico e conhecimento parametrico
- consigo explicar por que memoria persistente exige armazenamento externo
- consigo definir memoria curta, memoria longa, estado e log auditavel
- consigo apontar riscos de privacidade criados por memoria
- consigo desenhar uma politica simples de retencao e recuperacao
- consigo diagnosticar se um problema e de contexto, memoria ou retrieval

## Referencia do acervo

- `avancado/ai-engineering.pdf`
- `avancado/llm-engineers-handbook.pdf`
- `intermediario/hands-on-rag-for-production.pdf`
- `intermediario/building-applications-with-ai-agents.pdf`

Use essas referencias assim:

- `ai-engineering.pdf`: para contexto, arquitetura de aplicacoes e trade-offs de usar informacao externa
- `llm-engineers-handbook.pdf`: para memoria, logging, producao, custo e observabilidade em sistemas reais
- `hands-on-rag-for-production.pdf`: para diferenciar recuperacao documental de memoria de usuario
- `building-applications-with-ai-agents.pdf`: para aprofundar memoria e estado em agentes na fase 03
