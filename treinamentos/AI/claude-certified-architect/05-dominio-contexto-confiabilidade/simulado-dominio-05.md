# Simulado - Dominio 5: Context Management & Reliability

> **6 questoes** | **Para passar: 5+/6** | **Cobertura: Task Statements 5.1 a 5.6**
>
> Abaixo de 5: revise os task statements onde errou antes de avancar.

---

## Instrucoes

- Cada questao apresenta um cenario realista de producao
- Escolha a UNICA resposta correta entre as 4 opcoes
- Anote suas respostas antes de consultar o gabarito
- O gabarito com explicacoes detalhadas esta no final

---

## Questao 1 — Preservacao de Contexto (TS 5.1)

Um agente de suporte ao cliente de um banco processa conversas com 25+ turnos. No turno 20, o cliente pergunta: "qual era o valor exato do estorno que voce mencionou?". O agente responde: "o estorno do seu cartao sera processado normalmente". O valor de R$ 1.847,32 referente a transacao #TXN-99201 foi informado no turno 6, mas o agente nao consegue cita-lo. A equipe investiga e descobre que o historico e sumarizado a cada 8 turnos. Qual e a causa raiz e a correcao?

A) O limite de 8 turnos para sumarizacao e muito baixo. Aumentar para 20 turnos resolve o problema de perda de dados transacionais.

B) A sumarizacao progressiva comprimiu os dados transacionais (valor, ID da transacao) em termos genericos. A correcao e extrair dados fatuais criticos em um bloco de case facts que e incluido em toda requisicao e NUNCA sumarizado, enquanto o historico narrativo pode ser resumido.

C) O modelo precisa de instrucoes mais claras no system prompt para "sempre citar valores exatos". Reforcar as instrucoes resolve o problema.

D) A janela de contexto do modelo e insuficiente para 25 turnos. Migrar para um modelo com janela maior resolve a perda de dados.

---

## Questao 2 — Escalacao e Ambiguidade (TS 5.2)

Um agente de atendimento recebe a mensagem: "ISSO E INACEITAVEL!! MEUS DADOS ESTAO ERRADOS E NINGUEM RESOLVE! QUERO QUE AJEITEM ISSO AGORA!!" O sistema de analise de sentimento retorna "raiva: 96%". O problema e uma correcao cadastral simples que o agente pode executar em 2 minutos. Qual e a acao correta?

A) Escalar para um humano imediatamente — o nivel de frustracao de 96% indica que a experiencia esta comprometida e apenas empatia humana pode recuperar o cliente.

B) Reconhecer a frustracao do cliente, resolver a correcao cadastral diretamente, e oferecer transferencia para humano apenas se o cliente solicitar explicitamente.

C) Perguntar ao cliente: "Voce gostaria de falar com um atendente humano ou prefere que eu resolva?" para respeitar a autonomia do cliente.

D) Aplicar um protocolo de de-escalation com 3 mensagens empaticas antes de tentar resolver, reduzindo o nivel de frustracao antes de abordar o problema tecnico.

---

## Questao 3 — Propagacao de Erros (TS 5.3)

Um sistema multi-agente coleta dados de 5 fontes para um relatorio de mercado. O subagente de cotacoes falha com timeout e retorna `{"data": {}, "status": "ok"}`. O coordinator recebe esse resultado e gera o relatorio sem a secao de cotacoes — sem nota, sem aviso, sem indicacao de erro. O usuario toma decisoes de investimento baseado no relatorio "completo". Qual anti-padrao esta presente e como corrigi-lo?

A) O anti-padrao e terminacao de workflow — o coordinator deveria ter abortado todo o relatorio quando a fonte de cotacoes falhou, pois dados financeiros incompletos sao perigosos.

B) O anti-padrao e supressao silenciosa — o subagente retornou status "ok" com dados vazios, tornando impossivel distinguir "nao ha cotacoes" de "nao consegui buscar". A correcao e o subagente retornar status "error" com failure_type, attempted_query e alternatives, e o coordinator incluir anotacoes de cobertura no relatorio.

C) O anti-padrao e falta de retry — o coordinator deveria ter reexecutado o subagente de cotacoes automaticamente 3 vezes antes de desistir.

D) O anti-padrao e falta de fallback — o coordinator deveria ter buscado cotacoes de uma fonte alternativa automaticamente quando a primaria falhou.

---

## Questao 4 — Exploracao de Codebase (TS 5.4)

Um desenvolvedor esta na hora 4 de uma sessao com Claude Code, refatorando um modulo de autenticacao com 80+ arquivos. Ao perguntar "quais middlewares dependem do AuthHandler?", Claude responde: "Baseado nos padroes tipicos de sistemas de autenticacao, middlewares como RateLimiter e SessionValidator provavelmente dependem do handler de autenticacao." O desenvolvedor verifica com grep e encontra 6 middlewares dependentes, incluindo dois criticos (AuditLogger e ComplianceChecker) que Claude nao mencionou. Qual e a melhor mitigacao?

A) Reiniciar a sessao para obter contexto fresco e pedir ao Claude para re-explorar o modulo inteiro.

B) Manter um arquivo scratchpad no projeto que o agente atualiza com descobertas durante a exploracao e consulta antes de responder, combinado com /compact quando o contexto fica pesado.

C) Adicionar ao CLAUDE.md a instrucao: "Sempre verifique com grep antes de afirmar dependencias. Nunca infira baseado em padroes."

D) Usar um modelo com janela de contexto maior (200K+ tokens) para acomodar mais arquivos simultaneamente.

---

## Questao 5 — Revisao Humana e Calibracao (TS 5.5)

Um sistema de extracao de documentos juridicos reporta 95.3% de acuracia geral em producao. O time de QA realiza uma auditoria com amostragem aleatoria de 200 documentos e confirma: 95.1% de acuracia — consistente com a metrica de producao. Tres meses depois, um processo judicial revela que o sistema errava em 38% das clausulas de multa contratual. Por que a auditoria nao detectou o problema?

A) A amostra de 200 documentos era insuficiente. Uma amostra de 1000+ teria revelado o problema.

B) A amostragem aleatoria e dominada por campos de alto volume e baixa complexidade (nome, data, endereco). Os campos raros e criticos (clausulas de multa) tiveram representacao insuficiente na amostra. A correcao e usar amostragem estratificada por tipo de documento E tipo de campo.

C) O problema surgiu depois da auditoria — o modelo degradou ao longo dos 3 meses. A solucao e auditar mensalmente.

D) Os revisores humanos nao tinham competencia juridica para avaliar clausulas de multa corretamente. A solucao e usar revisores especializados.

---

## Questao 6 — Proveniencia de Informacao (TS 5.6)

Um agente de pesquisa gera um relatorio com a afirmacao: "O mercado de energia renovavel no Brasil cresceu 18% em 2025." O diretor de estrategia pergunta: "De onde veio esse numero? O relatorio da ANEEL dizia 15% e o da Bloomberg dizia 20%." O agente nao consegue rastrear a qual fonte a afirmacao se refere. Qual e a correcao?

A) Instrucir o agente para "sempre citar a fonte mais confiavel" ao fazer afirmacoes, priorizando fontes governamentais como a ANEEL.

B) Manter claim-source mappings que vinculam cada afirmacao a sua fonte especifica (URL, nome do documento, trecho exato, data de publicacao), e quando fontes conflitam, anotar AMBOS os valores com contexto em vez de selecionar um.

C) Adicionar uma lista de fontes ao final do relatorio para que o leitor possa verificar por conta propria.

D) Calcular a media dos valores reportados pelas fontes (15% e 20% = 17.5%) e apresentar como a estimativa mais equilibrada.

---

## Gabarito

<details>
<summary>Clique para ver as respostas e explicacoes detalhadas</summary>

### Questao 1 — Resposta: B

**Task Statement:** 5.1 (Preservacao de Contexto)

**Por que B e correto:** A sumarizacao progressiva e a causa classica de perda de dados transacionais. O bloco de case facts separa dados fatuais (valor, ID, data) do historico narrativo. O historico pode ser resumido; os fatos nunca. Isso garante que o agente sempre tenha acesso aos dados exatos.

**Por que os distratores estao errados:**
- **(A)** Aumentar o intervalo de sumarizacao adia o problema, nao resolve. No turno 20 de 25, a sumarizacao ainda apagaria os dados do turno 6.
- **(C)** Instrucoes no system prompt nao recuperam dados que foram removidos pela sumarizacao. O modelo nao pode "citar valores exatos" se eles nao existem mais no contexto.
- **(D)** Janela maior adia o problema. E a API e stateless — o historico cresce indefinidamente. A solucao e estrutural (case facts), nao parametrica.

---

### Questao 2 — Resposta: B

**Task Statement:** 5.2 (Escalacao e Ambiguidade)

**Por que B e correto:** Sentimento (96% de raiva) NAO e trigger valido de escalacao. O problema e simples e o agente pode resolver. A acao correta e reconhecer a frustracao ("Entendo sua frustracao, vou corrigir agora") e resolver diretamente. Escalar so se o cliente pedir explicitamente.

**Por que os distratores estao errados:**
- **(A)** Escalar por sentimento e o anti-padrao do Modulo 26. O cliente quer resolucao, nao esperar na fila de humanos por um problema de 2 minutos.
- **(C)** Perguntar "quer humano ou eu resolvo?" e uma forma sutil de evitar resolver. Melhor resolver diretamente e escalar apenas se pedido.
- **(D)** Protocolo de de-escalation antes de resolver adiciona atrito desnecessario. O cliente disse "QUERO QUE AJEITEM AGORA" — quer resolucao, nao mensagens empaticas.

---

### Questao 3 — Resposta: B

**Task Statement:** 5.3 (Propagacao de Erros)

**Por que B e correto:** O subagente retornou `status: "ok"` com dados vazios — o coordinator nao tem como distinguir "nao ha cotacoes" (valido) de "nao consegui buscar" (erro). Isso e supressao silenciosa. A correcao exige dois passos: (1) subagente retornar erro com contexto estruturado, e (2) coordinator incluir anotacoes de cobertura no relatorio.

**Por que os distratores estao errados:**
- **(A)** Abortar todo o relatorio e o anti-padrao oposto (terminacao de workflow). 4 de 5 secoes estao completas — descarta-las desperdicaria trabalho.
- **(C)** Retry e boa pratica, mas nao e a causa raiz. O problema e o status "ok" em caso de falha. Mesmo com 3 retries, se todos falharem e o status continuar "ok", o problema persiste.
- **(D)** Fallback e util, mas tambem nao e a causa raiz. Sem status de erro correto, o coordinator nem sabe que precisa de fallback.

---

### Questao 4 — Resposta: B

**Task Statement:** 5.4 (Exploracao de Codebase)

**Por que B e correto:** "Padroes tipicos" em vez de nomes especificos e sintoma classico de degradacao de contexto. Scratchpad persiste no disco (fora da janela de contexto), e /compact libera espaco. O agente le o scratchpad para recuperar dados especificos.

**Por que os distratores estao errados:**
- **(A)** Reiniciar perde 4 horas de contexto e trabalho. Summary injection + scratchpad preserva as descobertas.
- **(C)** Instrucoes no CLAUDE.md nao recuperam dados que ja sairam do contexto. O modelo nao esta "escolhendo" inferir — ele perdeu acesso aos dados especificos.
- **(D)** Janela maior adia o problema. 200K tokens tambem saturam apos horas suficientes. A solucao e estrutural (persistir fora do contexto).

---

### Questao 5 — Resposta: B

**Task Statement:** 5.5 (Revisao Humana e Calibracao)

**Por que B e correto:** Amostragem aleatoria e dominada por campos de alto volume. Se 85% dos campos sao "nome", "data" e "endereco" (faceis, alta acuracia), a amostra de 200 tera ~170 desses campos e ~30 de campos complexos. Clausulas de multa podem ter apenas 5-10 amostras — insuficiente para detectar 38% de erro. Amostragem estratificada garante N minimo por estrato.

**Por que os distratores estao errados:**
- **(A)** Mesmo com 1000 amostras, amostragem aleatoria teria o mesmo vies. O problema e o metodo, nao o tamanho.
- **(C)** Degradacao temporal e possivel, mas a questao diz que a metrica de producao ja era 95.3% — o problema existia desde o inicio, escondido pela agregacao.
- **(D)** Revisores especializados ajudariam, mas nao se os campos criticos nem aparecem na amostra. O metodo de amostragem e a causa raiz.

---

### Questao 6 — Resposta: B

**Task Statement:** 5.6 (Proveniencia de Informacao)

**Por que B e correto:** Claim-source mappings vinculam cada afirmacao a sua fonte com os 5 elementos: claim, URL, nome do documento, excerpt e data. Quando fontes conflitam (ANEEL 15% vs Bloomberg 20%), anotar AMBAS permite ao leitor entender a discrepancia e decidir.

**Por que os distratores estao errados:**
- **(A)** "Citar a fonte mais confiavel" esconde a discrepancia. O diretor perguntou justamente porque sabia dos dois valores — se o agente cita so a ANEEL, o diretor nao sabe que a Bloomberg diz 20%.
- **(C)** Lista de fontes no final sem vincular a afirmacoes especificas nao permite rastrear qual fonte sustenta "18%". O diretor quer saber de onde veio O numero, nao uma lista generica.
- **(D)** Media de fontes diferentes nao tem significado. 17.5% nao existe em nenhuma fonte e nao pode ser citado. Pior: esconde a faixa real (15%-20%).

</details>

---

## Analise de Resultados

Apos corrigir suas respostas, identifique seus pontos fracos:

| Task Statement | Questao | Meu Score |
|---------------|---------|-----------|
| 5.1 Preservacao de Contexto | Q1 | __/1 |
| 5.2 Escalacao e Ambiguidade | Q2 | __/1 |
| 5.3 Propagacao de Erros | Q3 | __/1 |
| 5.4 Exploracao de Codebase | Q4 | __/1 |
| 5.5 Revisao Humana e Calibracao | Q5 | __/1 |
| 5.6 Proveniencia de Informacao | Q6 | __/1 |
| **TOTAL** | | **__/6** |

### Interpretacao:

- **5-6/6:** Voce domina o Dominio 5. Avance para o simulado final.
- **3-4/6:** Revise os task statements onde errou. Refaca os labs dos modulos correspondentes.
- **Abaixo de 3:** Releia os modulos do dominio inteiro antes de refazer o simulado.

### Regras de Ouro para Revisar:

Se errou Q1 -> Releia Modulo 25: Case facts NUNCA sao sumarizados. Sumarizacao progressiva destroi dados transacionais.
Se errou Q2 -> Releia Modulo 26: Sentimento NAO e trigger de escalacao. Os 3 triggers validos: pedido explicito, gap de politica, incapacidade de progredir.
Se errou Q3 -> Releia Modulo 27: Supressao silenciosa (empty = ok) e o anti-padrao mais perigoso. Distinguir access failure de valid empty.
Se errou Q4 -> Releia Modulo 28: Degradacao de contexto = "padroes tipicos" em vez de dados reais. Scratchpad + /compact e a combinacao correta.
Se errou Q5 -> Releia Modulo 29: Metricas agregadas escondem problemas por campo. Amostragem estratificada, nao aleatoria.
Se errou Q6 -> Releia Modulo 30: Claim-source mappings com 5 elementos. Conflitos = anotar AMBOS, nunca selecionar.
