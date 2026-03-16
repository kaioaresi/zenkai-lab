# Simulado - Dominio 4: Prompt Engineering & Structured Output

> **8 questoes** | Tempo sugerido: 20 minutos | Para passar: **7+/8**
> Cobertura: Task Statements 4.1 - 4.6

---

## Instrucoes

- Cada questao tem 4 alternativas com APENAS UMA correta
- Leia o cenario completo antes de escolher
- As questoes simulam o formato e dificuldade do exame real
- O gabarito com explicacoes esta no final

---

## Questao 1 (TS 4.1 - Criterios Explicitos)

Um time de engenharia usa Claude para revisao automatica de codigo em PRs. O system prompt atual diz: "Seja conservador e reporte apenas achados de alta confianca. Evite falsos positivos." Os desenvolvedores reclamam que o reviewer reporta muitos comentarios sobre estilo de codigo (naming, formatacao), mas numa PR recente perdeu uma SQL injection critica. Qual e a melhor correcao?

- A) Adicionar "Foque em seguranca" ao system prompt existente, mantendo "seja conservador"
- B) Substituir instrucoes vagas por criterios categoricos explicitos: definir categorias ATIVAS (seguranca, bugs, error handling) com exemplos de codigo, e categorias DESATIVADAS (estilo, refatoracao)
- C) Reduzir a temperatura do modelo para 0.0 para eliminar a aleatoriedade nos achados
- D) Pedir ao modelo para atribuir uma pontuacao de confianca numerica (0-100) a cada achado e filtrar abaixo de 80

<details>
<summary>Resposta</summary>

**B) Substituir instrucoes vagas por criterios categoricos explicitos: definir categorias ATIVAS (seguranca, bugs, error handling) com exemplos de codigo, e categorias DESATIVADAS (estilo, refatoracao)**

- A) ERRADO: Adicionar "foque em seguranca" a um prompt vago nao resolve. "Seja conservador" continua ativo e pode suprimir achados validos de seguranca, como aconteceu com a SQL injection. Instrucoes vagas de tom geram bias de supressao imprevisivel.
- B) CERTO: Criterios categoricos eliminam ambiguidade. Claude sabe EXATAMENTE o que reportar (seguranca, bugs, error handling com exemplos de codigo) e o que ignorar (estilo, refatoracao). Isso resolve tanto o excesso de falsos positivos em estilo quanto a supressao de achados criticos.
- C) ERRADO: Temperatura controla aleatoriedade na geracao de texto, nao a qualidade dos criterios de analise. Temperatura 0.0 nao resolve um prompt mal estruturado.
- D) ERRADO: Claude nao tem mecanismo confiavel de auto-calibracao de confianca numerica. Pontuacoes auto-atribuidas nao sao confiaveis para filtragem.

</details>

---

## Questao 2 (TS 4.1 - Criterios Explicitos)

Um arquiteto configura Claude para classificar a severidade de achados de seguranca em codigo de infraestrutura (Terraform). O prompt define: "Severidade Alta = problemas serios que precisam de atencao imediata. Severidade Media = problemas que devem ser corrigidos em breve." O time reclama que a classificacao e inconsistente -- o mesmo tipo de problema aparece como Alta em uma PR e Media em outra. Qual e a solucao?

- A) Usar um modelo mais recente com melhor capacidade de classificacao
- B) Adicionar "Seja consistente na classificacao" ao prompt
- C) Fornecer exemplos concretos de codigo para cada nivel de severidade (ex: `Principal = "*"` em bucket policy = CRITICO, bucket sem tags = INFORMATIVO)
- D) Criar um sistema de votacao com 3 instancias de Claude e usar a severidade que aparece mais vezes

<details>
<summary>Resposta</summary>

**C) Fornecer exemplos concretos de codigo para cada nivel de severidade**

- A) ERRADO: O problema nao e capacidade do modelo, e ambiguidade no prompt. Um modelo mais recente com o mesmo prompt vago tera o mesmo problema.
- B) ERRADO: "Seja consistente" e tao vago quanto "seja conservador". Claude nao tem uma definicao ancorada de "consistente" sem exemplos concretos.
- C) CERTO: Exemplos concretos de codigo ancoram cada nivel de severidade em padroes especificos. Claude generaliza a partir de exemplos muito melhor do que a partir de descricoes abstratas como "problemas serios".
- D) ERRADO: Votacao com 3 instancias que usam o mesmo prompt vago produz 3 classificacoes inconsistentes. A solucao e corrigir o prompt, nao compensar com volume.

</details>

---

## Questao 3 (TS 4.2 - Few-Shot Prompting)

Um pipeline de transformacao de dados converte campos de uma API legada para formato padrao. O prompt diz: "Converta os campos para camelCase." Na primeira execucao, `user_name` vira `userName` (correto), mas `api_key_v2` vira `apiKeyV2` em uma execucao e `apiKeyv2` em outra. Qual abordagem garante consistencia nos edge cases?

- A) Adicionar "Siga rigorosamente a convencao camelCase, incluindo edge cases com numeros e versoes" ao prompt
- B) Fornecer 3-4 exemplos de input/output que incluam edge cases: `user_name -> userName`, `api_key_v2 -> apiKeyV2`, `created_at_utc -> createdAtUtc`
- C) Usar temperatura 0.0 para garantir determinismo na transformacao
- D) Implementar um validador regex que rejeita outputs fora do padrao camelCase

<details>
<summary>Resposta</summary>

**B) Fornecer 3-4 exemplos de input/output que incluam edge cases**

- A) ERRADO: Mais descricao em prosa nao resolve edge cases. "Incluindo edge cases com numeros e versoes" e vago -- Claude nao sabe se `v2` deve ser `V2` ou `v2` em camelCase sem ver um exemplo concreto.
- B) CERTO: Exemplos concretos de input/output, especialmente cobrindo edge cases (numeros, versoes, multiplos underscores), eliminam ambiguidade. Claude extrai a regra dos exemplos com maior precisao do que de descricoes em prosa.
- C) ERRADO: Temperatura 0.0 torna a saida deterministica para o MESMO input, mas nao resolve ambiguidade de regras. Se o prompt e ambiguo, temperatura 0 apenas garante que o MESMO erro se repita consistentemente.
- D) ERRADO: Validador regex detecta erros DEPOIS, mas nao previne. O objetivo e que Claude gere corretamente na primeira vez. Validacao e complementar, nao substituto de um bom prompt.

</details>

---

## Questao 4 (TS 4.3 - Structured Output / Tool Use)

Um pipeline de extracao de faturas usa `tool_use` com `tool_choice: {"type": "tool", "name": "extract_invoice"}`. Em 8% das faturas, o campo `vendor_cnpj` contem um CNPJ que NAO aparece no documento original. A analise revela que o campo esta definido como `"type": "string", "required": true` no schema. Qual e a causa raiz e a correcao?

- A) O modelo esta alucinando CNPJs. Solucao: adicionar "Nao invente dados" ao system prompt.
- B) O campo e `required` + `type: "string"`, forcando Claude a sempre retornar um valor. Quando o CNPJ nao existe no documento, ele fabrica. Solucao: tornar o campo nullable (`type: ["string", "null"]`) e nao-required.
- C) O modelo confunde CNPJ do fornecedor com CNPJ do cliente. Solucao: adicionar exemplos de CNPJ no prompt.
- D) O max_tokens esta muito baixo, causando truncamento que corrompe o CNPJ. Solucao: aumentar max_tokens.

<details>
<summary>Resposta</summary>

**B) O campo e `required` + `type: "string"`, forcando Claude a sempre retornar um valor. Quando o CNPJ nao existe no documento, ele fabrica. Solucao: tornar o campo nullable (`type: ["string", "null"]`) e nao-required.**

- A) ERRADO: "Nao invente dados" e uma instrucao vaga que compete com a restricao estrutural do schema. Se o schema EXIGE uma string, Claude vai fornecer uma string -- mesmo que precise fabricar. O problema e estrutural, nao de instrucao.
- B) CERTO: Campos `required` + `type: "string"` nao permitem null. Claude e obrigado a retornar uma string, e quando o dado nao existe no documento, fabrica para cumprir a restricao. A correcao e permitir null no schema e tornar o campo opcional.
- C) ERRADO: A confusao de CNPJ seria um erro diferente (valor errado mas presente no documento). Aqui o CNPJ nao existe no documento -- e fabricacao, nao confusao.
- D) ERRADO: Truncamento cortaria a resposta inteira, nao corromperia um campo especifico. O padrao e consistente (8% das faturas), nao aleatorio.

</details>

---

## Questao 5 (TS 4.3 - Structured Output / Tool Use)

Ao configurar o schema para extracao de faturas com `tool_use`, voce quer que Claude detecte inconsistencias no documento (ex: soma dos itens diferente do total declarado) e auto-reporte. Qual abordagem e mais eficaz?

- A) Adicionar "Se encontrar inconsistencias, mencione no campo description" ao prompt
- B) Adicionar campos estruturados ao schema: `calculated_total` (soma calculada), `stated_total` (total do documento), `total_conflict_detected` (boolean), e `conflict_resolution` (explicacao)
- C) Fazer uma segunda chamada a API para validar a extracao da primeira chamada
- D) Usar `temperature: 0.0` para que Claude calcule somas com mais precisao

<details>
<summary>Resposta</summary>

**B) Adicionar campos estruturados ao schema: `calculated_total`, `stated_total`, `total_conflict_detected`, e `conflict_resolution`**

- A) ERRADO: Mencionar inconsistencias em texto livre no campo description dificulta automacao. O pipeline downstream nao consegue parsear prosa de forma confiavel para tomar decisoes automaticas.
- B) CERTO: Campos estruturados forcam Claude a (1) calcular a soma, (2) comparar com o total declarado, (3) sinalizar conflito com boolean, (4) explicar a resolucao. O pipeline pode aceitar automaticamente quando `conflict_detected: false` e routear para humano quando `true`.
- C) ERRADO: Uma segunda chamada para validar adiciona custo e latencia. O schema pode forcar a auto-deteccao na MESMA chamada com campos estruturados.
- D) ERRADO: Temperatura nao afeta calculo matematico. O problema nao e precisao de calculo, e falta de estrutura para reportar conflitos.

</details>

---

## Questao 6 (TS 4.4 - Validation-Retry Loops)

Um pipeline de extracao falha na validacao porque a soma dos line_items (R$15.000) nao bate com o total extraido (R$13.500). O documento original mostra um desconto contratual de 10% (-R$1.500). O pipeline faz retry enviando APENAS o documento original novamente (sem feedback). O resultado e identico. Qual e o problema e a correcao?

- A) O modelo precisa de mais tentativas (aumentar max_retries de 3 para 10)
- B) O retry e "cego" -- sem feedback do erro especifico, Claude repete o mesmo raciocinio. A correcao e enviar: documento original + extracao falha + erro especifico ("soma dos itens R$15.000 != total R$13.500, verifique desconto")
- C) O modelo nao e capaz de lidar com descontos. Solucao: pre-processar o documento removendo linhas de desconto
- D) O max_tokens esta insuficiente para uma analise mais detalhada do documento

<details>
<summary>Resposta</summary>

**B) O retry e "cego" -- sem feedback do erro especifico, Claude repete o mesmo raciocinio. A correcao e enviar: documento original + extracao falha + erro especifico.**

- A) ERRADO: Mais retries sem feedback = mais repeticoes do mesmo erro. Retry nao cria informacao nova se o input nao muda. 10 tentativas identicas sao tao inuteis quanto 3.
- B) CERTO: O padrao retry-with-error-feedback requer 3 componentes: (1) documento original, (2) extracao que falhou, (3) erro ESPECIFICO da validacao. O feedback "soma R$15.000 != total R$13.500, verifique desconto" guia Claude a procurar o desconto no documento e corrigir.
- C) ERRADO: Pre-processar removendo descontos altera o documento e pode causar outros problemas. Claude e capaz de lidar com descontos -- precisa apenas do feedback correto.
- D) ERRADO: max_tokens controla o tamanho da RESPOSTA, nao a profundidade da analise. O documento ja esta no input.

</details>

---

## Questao 7 (TS 4.5 - Batch Processing)

Um gerente propoe migrar TODAS as chamadas a API do Claude para a Message Batches API para obter 50% de economia. O sistema processa: (1) code reviews automaticos que bloqueiam merge de PRs, (2) extracao de dados de 500 faturas para relatorio noturno, e (3) chatbot de atendimento respondendo clientes em tempo real. Qual e a recomendacao correta?

- A) Migrar tudo para Batches API -- a economia de 50% compensa ajustes nos workflows
- B) Manter tudo sincrono -- Batches API nao suporta tool_use
- C) Migrar apenas a extracao de faturas (tolerante a latencia) para batch. Manter code reviews e chatbot sincrono (workflows bloqueantes onde alguem esta esperando)
- D) Migrar code reviews para batch (mais tempo = analise mais profunda) e manter faturas sincrono (precisa de tool_use multi-turn)

<details>
<summary>Resposta</summary>

**C) Migrar apenas a extracao de faturas (tolerante a latencia) para batch. Manter code reviews e chatbot sincrono.**

- A) ERRADO: Code reviews bloqueiam merge (desenvolvedor esperando) e chatbot exige resposta imediata (cliente esperando). Batch pode levar ate 24h sem SLA de latencia -- inaceitavel para esses casos. A economia de 50% nao compensa a perda de produtividade e experiencia do usuario.
- B) ERRADO: Batches API SUPORTA tool_use (single-turn). O que nao suporta e multi-turn tool calling. Extracao de faturas com tool_use funciona em batch.
- C) CERTO: Regra de decisao: se alguem (humano ou sistema) esta ESPERANDO o resultado -> sincrono. Se o resultado sera consumido DEPOIS -> batch. Code reviews e chatbot = sincrono. Faturas para relatorio noturno = batch (consumido na manha seguinte, 50% de economia).
- D) ERRADO: Batch NAO significa analise mais profunda. E sobre custo e escala, nao qualidade. E a justificativa sobre tool_use multi-turn esta invertida.

</details>

---

## Questao 8 (TS 4.6 - Multi-Instance Review)

Uma equipe faz code review de PRs grandes (12+ arquivos) com uma unica chamada a Claude. Os achados sao sempre sobre problemas locais (null checks, tipos errados), mas nunca detectam problemas de integracao (ex: servico de auth define expiracao no token mas middleware nao verifica). Qual abordagem resolve esse gap?

- A) Aumentar o context window usando um modelo com 200K tokens para que Claude processe todos os arquivos de uma vez
- B) Adicionar "Analise tambem problemas de integracao entre arquivos" ao prompt da instancia unica
- C) Implementar arquitetura multi-pass: Pass 1 analisa cada arquivo localmente (instancias paralelas), Pass 2 recebe os achados resumidos e analisa integracao cross-file com instancia independente
- D) Limitar PRs a no maximo 3 arquivos para que Claude consiga analisar tudo em uma passada

<details>
<summary>Resposta</summary>

**C) Implementar arquitetura multi-pass: Pass 1 analisa cada arquivo localmente (instancias paralelas), Pass 2 recebe os achados resumidos e analisa integracao cross-file com instancia independente.**

- A) ERRADO: Context window maior nao resolve distribuicao de atencao. Claude pode ter espaco para 200K tokens mas diluir atencao entre 12 arquivos, focando nos problemas locais mais obvios.
- B) ERRADO: Melhor que nada, mas uma unica instancia com 12 arquivos ainda sofre de diluicao de atencao. Adicionar instrucao nao muda a limitacao estrutural de processar muitos arquivos de uma vez.
- C) CERTO: Multi-pass separa responsabilidades. Pass 1 (local) foca em bugs dentro de cada arquivo. Pass 2 (integracao) foca EXCLUSIVAMENTE em relacoes entre arquivos (como auth definindo expiracao mas middleware nao verificando). Cada pass tem foco claro, maximizando a cobertura.
- D) ERRADO: Limitar tamanho de PRs e boa pratica de engenharia, mas nao resolve o problema tecnico. Multi-pass escala para PRs de qualquer tamanho.

</details>

---

## Tabela de Respostas Rapidas

| Questao | Resposta | Task Statement |
|---------|----------|----------------|
| 1 | B | 4.1 |
| 2 | C | 4.1 |
| 3 | B | 4.2 |
| 4 | B | 4.3 |
| 5 | B | 4.3 |
| 6 | B | 4.4 |
| 7 | C | 4.5 |
| 8 | C | 4.6 |

---

## Analise de Desempenho

| Resultado | Interpretacao | Acao |
|-----------|---------------|------|
| **8/8** | Dominio 4 dominado | Prossiga para o Dominio 5 |
| **7/8** | Pronto para o exame neste dominio | Revise o modulo da questao errada |
| **5-6/8** | Precisa de reforco | Refaca os labs dos modulos com erro |
| **< 5/8** | Fundamentos incompletos | Releia a teoria de todos os modulos |

---

## Mapa de Revisao por Erro

Se errou a questao, revise:

| Questao | Modulo para Revisar | Conceito-Chave |
|---------|---------------------|----------------|
| 1 | Modulo 19 | Criterios categoricos > instrucoes vagas de tom |
| 2 | Modulo 19 | Calibracao de severidade com exemplos de codigo |
| 3 | Modulo 20 | Few-shot examples para edge cases |
| 4 | Modulo 21 | Schema nullable para campos opcionais (fabricacao) |
| 5 | Modulo 21 | Campos de auto-deteccao de conflito no schema |
| 6 | Modulo 22 | Retry-with-error-feedback (3 componentes) |
| 7 | Modulo 23 | Sincrono vs Batch: regra de decisao |
| 8 | Modulo 24 | Multi-pass: analise local + integracao cross-file |

---

> **Proximo dominio**: Dominio 5 - Contexto & Confiabilidade (Modulos 25-30)
