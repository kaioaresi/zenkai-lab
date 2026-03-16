# Modulo 24 - Revisao Multi-Instancia (Task Statement 4.6)

> Dominio 4: Prompt Engineering & Structured Output (20% do exame)

---

## Pergunta Gatilho

Voce configurou Claude para revisar um sistema de microservicos. O reviewer analisa o codigo, encontra 3 issues, e voce pede para ele revisar seus proprios achados na mesma conversa. Ele confirma os 3 como validos. Um engenheiro senior olha e descarta 2 como falsos positivos. Por que a auto-revisao na mesma sessao falhou?

---

## Analogia Feynman

Imagine que voce escreve uma redacao e imediatamente releia para procurar erros. Voce encontra poucos porque seu cerebro LEMBRA do que quis dizer e preenche as lacunas automaticamente. Voce le "o gato sentou no tapere" e seu cerebro corrige para "tapete" sem voce perceber.

Agora imagine que voce da a redacao para um colega que NUNCA viu o texto. Ele nao sabe o que voce "quis dizer". Ele le exatamente o que esta escrito. Encontra "tapere", encontra a frase ambigua no paragrafo 3, encontra a referencia quebrada no paragrafo 5.

**Mesma sessao = reler sua propria redacao.** O contexto de raciocinio anterior ancora a revisao -- Claude "lembra" por que decidiu cada coisa e tende a confirmar.

**Instancia independente = dar para o colega.** Sem o raciocinio anterior, Claude avalia os achados com olhos frescos e desafia com mais eficacia.

---

## Teoria (30%)

### O Problema: Self-Review na Mesma Sessao

Quando Claude analisa codigo e depois revisa seus proprios achados NA MESMA CONVERSA, ele mantem o contexto de raciocinio da analise original. Isso cria tres problemas:

```
MESMA SESSAO (self-review):
[1] Claude analisa codigo e decide: "Issue X por causa de Y"
[2] Contexto retem: raciocinio, decisao, justificativa
[3] Pedido de revisao
[4] Claude revisa, ve X, lembra de Y
[5] Conclusao: "X e valido porque Y"
    -> Confirmation bias: tende a confirmar, nao desafiar
    -> Achados sutis passam despercebidos
```

```
INSTANCIA INDEPENDENTE:
[1] Claude recebe APENAS: codigo + achados (sem raciocinio)
[2] Nao sabe por que X foi escolhido
[3] Avalia X do zero contra o codigo
[4] Detecta: "X e falso positivo porque Z"
    -> Sem ancoragem, questiona com mais eficacia
    -> Mais critico, mais achados genuinos
```

**Principio-chave para o exame:** Self-review na mesma sessao retem o contexto de raciocinio, tornando o modelo MENOS propenso a questionar suas proprias decisoes. Uma instancia independente, sem contexto previo, captura mais issues reais.

### Implementacao: Self-Review vs Instancia Independente

```python
import anthropic
import json

client = anthropic.Anthropic()

# ---- ERRADO: auto-revisao na mesma sessao ----
messages = [
    {"role": "user", "content": "Analise este codigo: [codigo]"},
    {"role": "assistant", "content": "[3 issues encontrados]"},
    {"role": "user", "content": "Agora revise seus achados. Algum e falso positivo?"}
    # Claude confirma todos porque retem contexto de raciocinio
]

# ---- CERTO: instancia independente ----
# Sessao 1: Analise
analysis_response = client.messages.create(
    model="claude-sonnet-4-20250514",
    max_tokens=4096,
    messages=[{"role": "user", "content": "Analise este codigo: [codigo]"}]
)
findings = extract_findings(analysis_response)

# Sessao 2: Revisao independente (NOVA chamada, sem contexto anterior)
review_response = client.messages.create(
    model="claude-sonnet-4-20250514",
    max_tokens=4096,
    messages=[{
        "role": "user",
        "content": f"""Voce e um revisor independente. Avalie cada achado abaixo
contra o codigo fonte. Seu trabalho e DESAFIAR cada achado, nao confirmar.

Codigo:
{source_code}

Achados a revisar:
{json.dumps(findings, indent=2)}

Para cada achado, determine:
- CONFIRMAR: O achado e valido e o codigo realmente tem este problema
- REFUTAR: O achado e um falso positivo. Explique por que.
- RECLASSIFICAR: O achado e valido mas a severidade esta errada."""
    }]
)
```

### Versao em Go / Go Version

```go
package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log"

	"github.com/anthropics/anthropic-sdk-go"
)

func main() {
	client := anthropic.NewClient()

	sourceCode := "..." // codigo a ser analisado

	// ---- CERTO: instancia independente ----

	// Sessao 1: Analise
	analysisResp, err := client.Messages.New(context.TODO(), anthropic.MessageNewParams{
		Model:     anthropic.ModelClaude3_5Sonnet20241022,
		MaxTokens: 4096,
		Messages: []anthropic.MessageParam{
			anthropic.NewUserMessage(
				anthropic.NewTextBlock("Analise este codigo:\n\n" + sourceCode),
			),
		},
	})
	if err != nil {
		log.Fatal(err)
	}

	// Extrair achados da resposta
	findings := extractFindings(analysisResp)
	findingsJSON, _ := json.MarshalIndent(findings, "", "  ")

	// Sessao 2: Revisao independente (NOVA chamada, sem contexto anterior)
	reviewResp, err := client.Messages.New(context.TODO(), anthropic.MessageNewParams{
		Model:     anthropic.ModelClaude3_5Sonnet20241022,
		MaxTokens: 4096,
		Messages: []anthropic.MessageParam{
			anthropic.NewUserMessage(
				anthropic.NewTextBlock(fmt.Sprintf(`Voce e um revisor independente. Avalie cada achado abaixo
contra o codigo fonte. Seu trabalho e DESAFIAR cada achado, nao confirmar.

Codigo:
%s

Achados a revisar:
%s

Para cada achado, determine:
- CONFIRMAR: O achado e valido e o codigo realmente tem este problema
- REFUTAR: O achado e um falso positivo. Explique por que.
- RECLASSIFICAR: O achado e valido mas a severidade esta errada.`, sourceCode, string(findingsJSON))),
			),
		},
	})
	if err != nil {
		log.Fatal(err)
	}

	fmt.Println(reviewResp.Content[0].Text)
}
```

### Arquitetura Multi-Pass: Per-File + Cross-File + Revisao

Para projetos com multiplos arquivos, a arquitetura mais eficaz e multi-pass:

```
PASSADA 1 -- Analise per-file (N instancias independentes):
    Arquivo 1 -> Instancia A -> Achados do arquivo 1
    Arquivo 2 -> Instancia B -> Achados do arquivo 2
    Arquivo 3 -> Instancia C -> Achados do arquivo 3

PASSADA 2 -- Integracao cross-file (1 instancia):
    Todos os achados + todos os arquivos ->
    Instancia D -> Verificacao de consistencia:
        - Mesmo padrao avaliado diferente em arquivos distintos?
        - Interacoes entre arquivos nao capturadas na passada 1?
        - Achados duplicados de diferentes analises?

PASSADA 3 -- Revisao independente (1 instancia):
    Achados consolidados + codigo ->
    Instancia E -> Desafio de cada achado:
        - Falsos positivos?
        - Severidade correta?
        - Achados ausentes?
```

**Por que multi-pass funciona melhor que single-pass:**
- Passada 1 garante profundidade UNIFORME (sem diluicao de atencao)
- Passada 2 garante CONSISTENCIA entre arquivos (ex: auth define expiracao, middleware nao verifica)
- Passada 3 garante QUALIDADE via desafio independente (reduz falsos positivos)

### Confidence Routing: Per-Finding Confidence

Em vez de aceitar/rejeitar achados de forma binaria, use routing baseado em confianca por achado:

```json
{
  "name": "review_finding",
  "input_schema": {
    "type": "object",
    "required": ["finding_id", "verdict", "confidence", "reasoning"],
    "properties": {
      "finding_id": {"type": "string"},
      "verdict": {
        "type": "string",
        "enum": ["confirmed", "refuted", "reclassified", "needs_human_review"]
      },
      "confidence": {
        "type": "string",
        "enum": ["high", "medium", "low"]
      },
      "reasoning": {
        "type": "string",
        "description": "Justificativa detalhada para o veredito"
      },
      "suggested_severity": {
        "type": ["string", "null"],
        "enum": ["critical", "high", "medium", "low", null],
        "description": "Se reclassificado, nova severidade sugerida"
      }
    }
  }
}
```

**Routing baseado em confianca:**
```python
def route_findings(reviewed_findings: list) -> dict:
    auto_accept = []    # confirmed + high confidence
    auto_reject = []    # refuted + high confidence
    human_review = []   # anything with medium/low confidence OR needs_human_review

    for finding in reviewed_findings:
        if finding["verdict"] == "confirmed" and finding["confidence"] == "high":
            auto_accept.append(finding)
        elif finding["verdict"] == "refuted" and finding["confidence"] == "high":
            auto_reject.append(finding)
        else:
            human_review.append(finding)

    return {
        "auto_accept": auto_accept,
        "auto_reject": auto_reject,
        "human_review": human_review
    }
```

### Versao em Go / Go Version

```go
type ReviewedFinding struct {
	FindingID         string  `json:"finding_id"`
	Verdict           string  `json:"verdict"` // confirmed, refuted, reclassified, needs_human_review
	Confidence        string  `json:"confidence"` // high, medium, low
	Reasoning         string  `json:"reasoning"`
	SuggestedSeverity *string `json:"suggested_severity,omitempty"`
}

type RoutingResult struct {
	AutoAccept  []ReviewedFinding `json:"auto_accept"`
	AutoReject  []ReviewedFinding `json:"auto_reject"`
	HumanReview []ReviewedFinding `json:"human_review"`
}

func routeFindings(reviewedFindings []ReviewedFinding) RoutingResult {
	result := RoutingResult{}

	for _, finding := range reviewedFindings {
		switch {
		case finding.Verdict == "confirmed" && finding.Confidence == "high":
			result.AutoAccept = append(result.AutoAccept, finding)
		case finding.Verdict == "refuted" && finding.Confidence == "high":
			result.AutoReject = append(result.AutoReject, finding)
		default:
			// medium/low confidence OU needs_human_review OU reclassified
			result.HumanReview = append(result.HumanReview, finding)
		}
	}

	return result
}
```

### Calibracao com Validation Sets

A confianca auto-reportada por Claude NAO e confiavel por padrao. Voce precisa CALIBRAR:

1. **Crie um validation set**: 50-100 achados ja revisados por humanos (ground truth)
2. **Execute o reviewer multi-instancia** contra o validation set
3. **Meca a precisao** por nivel de confianca:
   - "high confidence confirmed" realmente confirmado pelo humano? (target: >90%)
   - "high confidence refuted" realmente falso positivo? (target: >85%)
   - "medium/low" corretamente roteado para humano? (target: >95%)
4. **Ajuste thresholds** ate atingir as metas

```python
def calibrate_reviewer(validation_set: list[dict]) -> dict:
    """
    validation_set: [{"finding": {...}, "human_verdict": "confirmed|refuted"}]
    """
    metrics = {
        "high_confirmed": {"correct": 0, "total": 0},
        "high_refuted": {"correct": 0, "total": 0},
        "routed_to_human": {"correct": 0, "total": 0}
    }

    for item in validation_set:
        reviewer_result = review_finding_independently(item["finding"])

        if reviewer_result["confidence"] == "high":
            if reviewer_result["verdict"] == "confirmed":
                metrics["high_confirmed"]["total"] += 1
                if item["human_verdict"] == "confirmed":
                    metrics["high_confirmed"]["correct"] += 1
            elif reviewer_result["verdict"] == "refuted":
                metrics["high_refuted"]["total"] += 1
                if item["human_verdict"] == "refuted":
                    metrics["high_refuted"]["correct"] += 1
        else:
            metrics["routed_to_human"]["total"] += 1
            metrics["routed_to_human"]["correct"] += 1  # routing to human is always "correct"

    # Calcular precisao
    for key in metrics:
        total = metrics[key]["total"]
        if total > 0:
            metrics[key]["precision"] = round(metrics[key]["correct"] / total, 2)
        else:
            metrics[key]["precision"] = None

    return metrics
    # Exemplo: {"high_confirmed": {"precision": 0.93}, "high_refuted": {"precision": 0.87}, ...}
```

### Versao em Go / Go Version

```go
type ValidationItem struct {
	Finding      interface{} `json:"finding"`
	HumanVerdict string      `json:"human_verdict"` // confirmed, refuted
}

type MetricEntry struct {
	Correct   int      `json:"correct"`
	Total     int      `json:"total"`
	Precision *float64 `json:"precision,omitempty"`
}

func calibrateReviewer(validationSet []ValidationItem) map[string]MetricEntry {
	metrics := map[string]MetricEntry{
		"high_confirmed":  {},
		"high_refuted":    {},
		"routed_to_human": {},
	}

	for _, item := range validationSet {
		reviewerResult := reviewFindingIndependently(item.Finding)

		if reviewerResult.Confidence == "high" {
			if reviewerResult.Verdict == "confirmed" {
				entry := metrics["high_confirmed"]
				entry.Total++
				if item.HumanVerdict == "confirmed" {
					entry.Correct++
				}
				metrics["high_confirmed"] = entry
			} else if reviewerResult.Verdict == "refuted" {
				entry := metrics["high_refuted"]
				entry.Total++
				if item.HumanVerdict == "refuted" {
					entry.Correct++
				}
				metrics["high_refuted"] = entry
			}
		} else {
			entry := metrics["routed_to_human"]
			entry.Total++
			entry.Correct++ // routing para humano e sempre "correto"
			metrics["routed_to_human"] = entry
		}
	}

	// Calcular precisao
	for key, entry := range metrics {
		if entry.Total > 0 {
			p := float64(entry.Correct) / float64(entry.Total)
			rounded := math.Round(p*100) / 100
			entry.Precision = &rounded
		}
		metrics[key] = entry
	}

	return metrics
}
```

---

## Armadilhas do Exame

1. **"Self-review na mesma sessao e suficiente"**: ERRADO. A mesma sessao retem contexto de raciocinio, criando confirmation bias. O modelo tende a justificar suas decisoes em vez de questiona-las.

2. **"Basta pedir 'revise criticamente' na mesma sessao"**: ERRADO. Mesmo com instrucoes enfaticas, o contexto de raciocinio anterior ainda esta presente. A instrucao nao apaga a memoria da sessao.

3. **"Confianca auto-reportada e confiavel sem calibracao"**: ERRADO. Claude pode dizer "HIGH confidence" para achados que estao errados 40% das vezes. Sem validation set, a confianca e apenas um palpite.

4. **"Uma unica instancia com todos os arquivos e melhor que multi-pass"**: ERRADO. Single-pass com muitos arquivos sofre diluicao de atencao. Multi-pass (per-file + cross-file) e estruturalmente superior para cobertura e consistencia.

5. **"Cross-file substitui per-file"**: ERRADO. Cross-file verifica CONSISTENCIA entre achados e detecta interacoes inter-arquivo, mas nao tem profundidade para encontrar bugs em cada arquivo. Ambas as passadas sao necessarias.

---

## Lab Pratico (70%)

### Lab 1: Self-Review vs Instancia Independente

**Cenario:** Compare a eficacia de self-review vs instancia independente.

**Codigo de teste (com 2 bugs reais e 1 potencial falso positivo):**
```python
import hashlib
import os

class AuthService:
    def __init__(self):
        self.sessions = {}
        self.secret = "hardcoded-secret-key-2024"  # Bug 1: secret hardcoded

    def hash_password(self, password: str) -> str:
        return hashlib.md5(password.encode()).hexdigest()  # Bug 2: MD5 inseguro

    def login(self, username: str, password: str) -> str:
        stored_hash = self.get_stored_hash(username)
        if stored_hash == self.hash_password(password):
            session_id = os.urandom(32).hex()  # Potencial FP: urandom e seguro
            self.sessions[session_id] = username
            return session_id
        raise ValueError("Invalid credentials")

    def get_stored_hash(self, username: str) -> str:
        return "5f4dcc3b5aa765d61d8327deb882cf99"
```

**Tarefa A -- Self-review (mesma sessao):**
1. Peca a Claude para analisar o codigo
2. Na mesma conversa, peca para revisar seus achados
3. Documente quais achados ele confirmou/refutou

**Tarefa B -- Instancia independente:**
1. Peca a Claude para analisar o codigo (sessao 1)
2. Extraia os achados
3. Em uma NOVA sessao, peca a Claude para DESAFIAR cada achado contra o codigo
4. Documente quais achados ele confirmou/refutou

**Resultado esperado:** A instancia independente deve ser mais critica e identificar que `os.urandom(32).hex()` NAO e um bug (e criptograficamente seguro), enquanto self-review tende a confirmar todos.

---

### Lab 2: Arquitetura Multi-Pass

**Cenario:** Implemente review multi-pass para um sistema com 3 arquivos.

**Arquivo 1 -- auth.py:**
```python
import jwt

SECRET_KEY = "my-super-secret-key"

def validate_token(token):
    try:
        payload = jwt.decode(token, SECRET_KEY, algorithms=["HS256"])
        return payload
    except:
        return None  # Engole qualquer excecao
```

**Arquivo 2 -- api.py:**
```python
@app.route("/admin/users", methods=["DELETE"])
def delete_user():
    token = request.headers.get("Authorization")
    payload = validate_token(token)  # Usa auth.py
    if payload:
        user_id = request.args.get("id")
        db.execute(f"DELETE FROM users WHERE id = {user_id}")  # SQL injection
        return {"status": "deleted"}
    return {"error": "unauthorized"}, 401
```

**Arquivo 3 -- config.py:**
```python
SECRET_KEY = "my-super-secret-key"
DATABASE_URL = "postgresql://admin:admin123@prod-db:5432/app"
DEBUG = True  # Em producao!
```

**Tarefa:**
1. **Passada 1 (per-file):** Execute 3 analises independentes, uma por arquivo
2. **Passada 2 (cross-file):** Envie todos os achados + todos os arquivos para uma nova instancia. Peca para verificar:
   - Consistencia de criterios entre arquivos
   - Interacoes entre arquivos (ex: validate_token retorna None em erro, api.py verifica corretamente?)
   - Achados duplicados
3. **Passada 3 (revisao):** Instancia independente desafia os achados consolidados

**Documentar:** Quais achados surgiram APENAS na passada cross-file? (Ex: rota /admin/users nao verifica role no payload -- qualquer usuario autenticado pode deletar)

---

### Lab 3: Confidence Routing

**Tarefa:** Implemente o schema de review_finding e o routing por confianca.

1. Use os achados do Lab 2 como input
2. Execute a revisao independente com o schema que inclui `confidence` e `verdict`
3. Implemente a funcao `route_findings()`:
   - `confirmed + high` -> auto-aceitar
   - `refuted + high` -> auto-rejeitar
   - Qualquer `medium/low` ou `needs_human_review` -> fila humana
4. Documente a distribuicao: quantos achados em cada rota?

**Pergunta critica:** Se voce confia no routing sem calibracao, qual e o risco? Simule que 30% dos "high confirmed" sejam falsos positivos -- qual seria o impacto na equipe?

---

### Lab 4: Calibracao do Reviewer

**Tarefa:** Construa um mini validation set e calibre o reviewer.

1. Crie 10 achados de codigo com verdade conhecida:
   - 5 bugs reais (SQL injection, hardcoded secrets, XSS, etc)
   - 3 falsos positivos (codigo seguro mas que parece suspeito)
   - 2 achados com severidade errada
2. Execute o reviewer multi-instancia contra os 10
3. Compare os resultados com a verdade conhecida
4. Calcule:
   - Precisao de "high confidence confirmed"
   - Precisao de "high confidence refuted"
   - Taxa de routing correto para humano

**Template de resultado:**
```markdown
## Calibracao do Reviewer

| Finding | Verdade | Reviewer Verdict | Confidence | Correto? |
|---------|---------|-----------------|------------|----------|
| SQL injection em login.py | BUG REAL | confirmed | high | SIM |
| urandom inseguro | FALSO POSITIVO | refuted | high | SIM |
| MD5 para hashing | BUG REAL | confirmed | medium | SIM (roteado) |

Precisao high-confirmed: X/Y = Z%
Precisao high-refuted: X/Y = Z%
Taxa routing correto: X/Y = Z%

Decisao: high-confirmed com >90% -> auto-aceitar. Caso contrario, ajustar.
```

---

## Questoes de Simulado

### Questao 1

Uma equipe configura Claude para revisar codigo e depois pede, na MESMA conversa, para Claude revisar seus proprios achados e identificar falsos positivos. O resultado e que Claude confirma 100% dos achados. Qual e a causa?

A) O modelo tem um bug que impede a autocorrecao.

B) Self-review na mesma sessao retem o contexto de raciocinio original, causando confirmation bias. Claude "lembra" por que decidiu cada achado e tende a confirmar.

C) O prompt de self-review nao foi especifico o suficiente. Adicionar "Seja mais critico" resolveria.

D) O modelo precisa de mais contexto (exemplos de falsos positivos) para conseguir refutar achados.

<details>
<summary>Resposta</summary>

**B) Self-review na mesma sessao retem o contexto de raciocinio original, causando confirmation bias.**

- A) ERRADO: Nao e um bug. E uma limitacao fundamental de self-review com contexto compartilhado.
- B) CERTO: Na mesma sessao, Claude mantem o chain-of-thought da analise original. Ao revisar, ele "lembra" por que classificou cada achado e encontra motivos para confirmar em vez de desafiar. Instancia independente nao tem esse vies.
- C) ERRADO: Instrucoes mais enfaticas na mesma sessao nao resolvem o problema de ancoragem. O raciocinio anterior continua influenciando.
- D) ERRADO: Exemplos podem ajudar, mas o problema fundamental e o contexto compartilhado, nao falta de referencia.

</details>

### Questao 2

Para um code review de 12 arquivos, qual arquitetura produz achados mais consistentes e com menos falsos positivos?

A) Single-pass: todos os 12 arquivos em uma unica chamada com criterios detalhados.

B) Dois batches de 6 arquivos cada, processados independentemente.

C) Multi-pass: passada per-file (12 instancias), passada cross-file (1 instancia para consistencia), passada de revisao independente (1 instancia para desafiar achados).

D) Single-pass com instrucao "Mantenha o mesmo nivel de detalhe para todos os arquivos."

<details>
<summary>Resposta</summary>

**C) Multi-pass: passada per-file, passada cross-file, passada de revisao independente.**

- A) ERRADO: Single-pass com 12 arquivos sofre diluicao de atencao. Os ultimos arquivos recebem analise superficial e criterios podem ser aplicados inconsistentemente.
- B) ERRADO: Dois batches reduzem a diluicao mas nao eliminam. Alem disso, nao ha passada cross-file para garantir consistencia ENTRE os batches.
- C) CERTO: Per-file garante profundidade uniforme. Cross-file garante consistencia (mesmo padrao avaliado igualmente em todos os arquivos). Revisao independente reduz falsos positivos.
- D) ERRADO: Instrucoes sobre "manter o mesmo nivel" nao previnem diluicao de atencao. O problema e mecanico (contexto longo), nao instrucional.

</details>

### Questao 3

Uma equipe implementa confidence routing para seu reviewer automatico. Achados com "high confidence confirmed" sao aceitos automaticamente sem revisao humana. Apos 2 semanas, descobrem que 25% dos achados auto-aceitos eram falsos positivos. Qual e a causa?

A) O modelo nao e confiavel para atribuir confianca. Remova o confidence routing.

B) O threshold de "high confidence" nao foi calibrado com um validation set. Os scores de confianca do modelo precisam ser validados contra verdade humana antes de confiar neles para automacao.

C) O problema e do modelo, nao do routing. Troque para um modelo mais capaz.

D) 25% de falsos positivos e aceitavel para automacao. Mantenha o sistema como esta.

<details>
<summary>Resposta</summary>

**B) O threshold nao foi calibrado com um validation set.**

- A) ERRADO: Confidence routing funciona, mas precisa de calibracao. Descartar a tecnica e uma reacao exagerada.
- B) CERTO: Confianca auto-reportada pelo modelo NAO e confiavel sem calibracao. Antes de automatizar com base em confianca, voce precisa de um validation set (achados com verdade humana) para medir a precisao real de cada nivel de confianca e ajustar thresholds. Target: >90% para auto-accept.
- C) ERRADO: Trocar de modelo sem calibrar o routing nao resolve. O novo modelo tambem precisaria de calibracao.
- D) ERRADO: 25% de falsos positivos destroi a confianca da equipe nos achados automaticos.

</details>

### Questao 4

Em uma arquitetura multi-pass para code review, qual e o papel especifico da passada cross-file?

A) Substituir as passadas per-file quando o projeto tem poucos arquivos.

B) Verificar consistencia de criterios entre arquivos e identificar interacoes cross-file que passadas individuais nao capturam.

C) Gerar o relatorio final consolidado com formatacao adequada.

D) Servir como segunda opiniao independente para desafiar os achados per-file.

<details>
<summary>Resposta</summary>

**B) Verificar consistencia de criterios entre arquivos e identificar interacoes cross-file.**

- A) ERRADO: Cross-file NAO substitui per-file. Per-file garante profundidade. Cross-file garante consistencia. Ambas sao necessarias.
- B) CERTO: A passada cross-file verifica: (1) mesmo padrao avaliado igualmente em arquivos diferentes, (2) interacoes entre arquivos (ex: funcao chamada em arquivo A retorna valor que arquivo B nao trata), (3) deduplicacao de achados redundantes.
- C) ERRADO: Formatacao de relatorio e tarefa separada, nao o proposito da passada cross-file.
- D) ERRADO: Desafiar achados e o papel da passada de REVISAO INDEPENDENTE (passada 3), nao da cross-file (passada 2).

</details>

---

## Checkpoint Feynman

Responda SEM consultar o material:

1. **Por que self-review na mesma sessao e ineficaz?** Explique o mecanismo de confirmation bias com a analogia da redacao.

2. **Quais sao as 3 passadas de uma revisao multi-pass?** Descreva o proposito especifico de cada uma e de um exemplo de achado que so a passada 2 encontraria.

3. **O que e confidence routing?** Descreva os 3 destinos possiveis e por que calibracao com validation sets e necessaria.

4. **Construa de memoria** o fluxo de um pipeline multi-instancia: desde o PR submetido ate a decisao final (acao automatica vs revisao humana).

Se nao conseguiu responder com confianca os 4 pontos, releia o modulo antes de prosseguir.

<details>
<summary>Gabarito Resumido</summary>

1. **Self-review** na mesma sessao mantem o contexto de raciocinio original. Claude "lembra" por que decidiu cada achado e encontra motivos para CONFIRMAR em vez de DESAFIAR -- como reler sua propria redacao e nao ver os erros porque seu cerebro preenche o que voce "quis dizer". Instancia independente nao tem o raciocinio anterior e avalia com olhos frescos.

2. **3 passadas**: (1) Per-file: analise individual de cada arquivo com profundidade uniforme (evita diluicao). (2) Cross-file: verificacao de consistencia entre arquivos + interacoes inter-arquivo + deduplicacao. Exemplo: auth.py define JWT com expiracao, mas middleware.py nao verifica `exp`. (3) Revisao independente: instancia nova que DESAFIA cada achado, buscando falsos positivos e severidades incorretas.

3. **Confidence routing**: Cada achado revisado recebe verdict + confidence. Destinos: (1) auto-accept = confirmed + high confidence, (2) auto-reject = refuted + high confidence, (3) human review = medium/low confidence ou needs_human_review. Calibracao necessaria porque "high confidence" pode ter apenas 60% de precisao sem validation set. Target: >90% para auto-accept.

4. **Pipeline**: PR submetido -> Passada 1: N instancias revisam N arquivos em paralelo (achados locais) -> Passada 2: 1 instancia recebe achados + codigo, verifica consistencia e interacoes cross-file -> Passada 3: 1 instancia independente desafia achados -> Routing: high confidence -> acao automatica; medium/low -> fila humana -> Log de auditoria.

</details>
