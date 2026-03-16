# Modulo 29 - Revisao Humana e Calibracao de Confianca / Human Review & Confidence Calibration

> **Task Statement 5.5** - Dominio 5: Context Management & Reliability (15% do exame)

---

## Pergunta Gatilho

Seu sistema de extracao de documentos processa contratos juridicos e reporta 97% de acuracia geral. O VP de Compliance esta satisfeito. Tres meses depois, uma auditoria revela que o sistema errava em **40% das clausulas de penalidade** — o campo mais critico para decisoes juridicas. Como 97% de acuracia escondia 40% de erro no campo que mais importa?

---

## Analogia Feynman

Imagine um aluno que fez uma prova de 100 questoes: 80 de soma simples, 10 de multiplicacao e 10 de divisao. Ele acertou todas as 80 de soma, 9 de multiplicacao, mas apenas 6 de divisao. Nota geral: 95/100 = 95%. O professor comemora. Mas se a prova de matematica do vestibular tem 70% de divisao, esse aluno vai reprovar.

A metrica agregada (95%) escondeu uma fraqueza critica (60% em divisao). O professor deveria ter analisado **por tipo de questao**, nao apenas o total.

Seu sistema de IA e esse aluno. A metrica agregada de 97% esconde que ele erra sistematicamente em campos especificos. A solucao: avaliar **por campo e por tipo de documento**, nao apenas no geral.

---

## Teoria (30%)

### A Armadilha da Metrica Agregada

Este e o conceito central do TS 5.5 e o mais cobrado no exame. A armadilha funciona assim:

**Cenario: Extracao de dados de contratos**

| Campo | Volume | Acuracia | Contribuicao para Media |
|-------|--------|----------|------------------------|
| Nome das partes | 1000 | 99.5% | Alta (volume alto + facil) |
| Data do contrato | 1000 | 99.0% | Alta |
| Valor total | 1000 | 98.0% | Alta |
| Endereco | 1000 | 97.0% | Alta |
| Clausula de penalidade | 200 | 60.0% | Baixa (volume baixo) |
| Clausula de rescisao | 150 | 65.0% | Baixa |

**Acuracia agregada:** ~96.8% (media ponderada por volume)

**O problema:** Os campos de alto volume e baixa complexidade (nome, data, endereco) inflam a media. Os campos de baixo volume e alta complexidade (clausulas juridicas) — que sao justamente os mais criticos para decisoes — ficam escondidos.

```python
# Demonstracao matematica da armadilha
fields = [
    {"name": "nome_partes", "total": 1000, "correct": 995},
    {"name": "data_contrato", "total": 1000, "correct": 990},
    {"name": "valor_total", "total": 1000, "correct": 980},
    {"name": "endereco", "total": 1000, "correct": 970},
    {"name": "clausula_penalidade", "total": 200, "correct": 120},
    {"name": "clausula_rescisao", "total": 150, "correct": 97},
]

# Metrica agregada
total_correct = sum(f["correct"] for f in fields)
total_items = sum(f["total"] for f in fields)
aggregate_accuracy = total_correct / total_items
print(f"Acuracia agregada: {aggregate_accuracy:.1%}")  # ~96.8%

# Metrica por campo
print("\nAcuracia por campo:")
for f in fields:
    acc = f["correct"] / f["total"]
    print(f"  {f['name']}: {acc:.1%}")
    # clausula_penalidade: 60.0% <-- ESCONDIDO pela media
```

### Amostragem Estratificada

Para detectar problemas escondidos, a revisao humana deve usar **amostragem estratificada** — nao aleatoria simples:

```python
from collections import defaultdict
import random

def stratified_sample(documents: list, sample_size_per_stratum: int = 30) -> list:
    """
    Amostragem estratificada por tipo de documento E tipo de campo.

    ERRADO: random.sample(documents, 100)  # Pode pegar 90 de um tipo
    CORRETO: Amostrar N de cada combinacao tipo_documento x tipo_campo
    """
    strata = defaultdict(list)

    for doc in documents:
        # Estratificar por DUAS dimensoes:
        # 1. Tipo de documento (contrato, aditivo, distrato)
        # 2. Tipo de campo (nome, data, clausula, valor)
        for field_name, field_value in doc["extracted_fields"].items():
            stratum_key = (doc["document_type"], field_name)
            strata[stratum_key].append({
                "doc_id": doc["id"],
                "document_type": doc["document_type"],
                "field_name": field_name,
                "extracted_value": field_value,
            })

    # Amostrar de cada estrato
    sample = []
    for stratum_key, items in strata.items():
        n = min(sample_size_per_stratum, len(items))
        sample.extend(random.sample(items, n))

    return sample
```

### Versao em Go / Go Version

```go
package main

import (
	"math/rand"
)

// Document representa um documento com campos extraidos.
type Document struct {
	ID              string            `json:"id"`
	DocumentType    string            `json:"document_type"`
	ExtractedFields map[string]string `json:"extracted_fields"`
}

// SampleItem e um item de amostra estratificada.
type SampleItem struct {
	DocID          string `json:"doc_id"`
	DocumentType   string `json:"document_type"`
	FieldName      string `json:"field_name"`
	ExtractedValue string `json:"extracted_value"`
}

// StratumKey identifica um estrato por tipo de documento e campo.
type StratumKey struct {
	DocumentType string
	FieldName    string
}

// StratifiedSample realiza amostragem estratificada por tipo de documento E tipo de campo.
// ERRADO: amostra aleatoria simples que pode pegar 90 de um tipo
// CORRETO: amostrar N de cada combinacao tipo_documento x tipo_campo
func StratifiedSample(documents []Document, sampleSizePerStratum int) []SampleItem {
	strata := make(map[StratumKey][]SampleItem)

	for _, doc := range documents {
		for fieldName, fieldValue := range doc.ExtractedFields {
			key := StratumKey{DocumentType: doc.DocumentType, FieldName: fieldName}
			strata[key] = append(strata[key], SampleItem{
				DocID:          doc.ID,
				DocumentType:   doc.DocumentType,
				FieldName:      fieldName,
				ExtractedValue: fieldValue,
			})
		}
	}

	var sample []SampleItem
	for _, items := range strata {
		n := sampleSizePerStratum
		if len(items) < n {
			n = len(items)
		}
		// Embaralhar e pegar os primeiros N
		rand.Shuffle(len(items), func(i, j int) { items[i], items[j] = items[j], items[i] })
		sample = append(sample, items[:n]...)
	}

	return sample
}
```

**Por que estratificada e nao aleatoria?**

| Metodo | Risco | Exemplo |
|--------|-------|---------|
| Aleatoria simples | Subamostra campos raros | 100 amostras: 80 de "nome", 2 de "clausula" |
| Estratificada | Cobertura garantida | 30 amostras de cada: 30 de "nome", 30 de "clausula" |

Amostragem aleatoria simples e dominada pelos campos de alto volume — justamente os que ja tem boa performance. Os campos raros (onde os erros se escondem) podem nem aparecer na amostra.

### Confianca em Nivel de Campo (Field-Level Confidence)

Em vez de uma unica metrica de confianca por documento, o sistema deve reportar confianca **por campo extraido**:

```python
@dataclass
class ExtractionResult:
    """Resultado de extracao com confianca por campo."""
    document_id: str
    document_type: str
    fields: dict  # {"campo": {"value": "...", "confidence": 0.95}}

# Exemplo de resultado
result = ExtractionResult(
    document_id="DOC-001",
    document_type="contrato_servico",
    fields={
        "nome_parte_a": {"value": "Empresa X Ltda", "confidence": 0.98},
        "data_contrato": {"value": "2025-03-15", "confidence": 0.99},
        "valor_total": {"value": "R$ 150.000,00", "confidence": 0.95},
        "clausula_penalidade": {"value": "2% ao mes sobre valor inadimplido",
                                "confidence": 0.62},  # BAIXA!
        "clausula_rescisao": {"value": "30 dias de aviso previo",
                              "confidence": 0.58},  # BAIXA!
    }
)
```

### Calibracao com Conjuntos Rotulados

O score de confianca do modelo precisa ser **calibrado** — isto e, quando o modelo diz "95% de confianca", precisa acertar ~95% das vezes. Sem calibracao, o score nao e confiavel.

```python
def calibrate_confidence(predictions: list, labels: list) -> dict:
    """
    Calibra scores de confianca contra rotulos reais.

    Args:
        predictions: [{"value": "...", "confidence": 0.95}, ...]
        labels: ["valor_correto", ...] (rotulado por humano)

    Returns:
        Mapa de faixa de confianca -> acuracia real
    """
    buckets = {
        "0.9-1.0": {"total": 0, "correct": 0},
        "0.8-0.9": {"total": 0, "correct": 0},
        "0.7-0.8": {"total": 0, "correct": 0},
        "0.6-0.7": {"total": 0, "correct": 0},
        "0.0-0.6": {"total": 0, "correct": 0},
    }

    for pred, label in zip(predictions, labels):
        conf = pred["confidence"]
        correct = pred["value"] == label

        if conf >= 0.9:
            bucket = "0.9-1.0"
        elif conf >= 0.8:
            bucket = "0.8-0.9"
        elif conf >= 0.7:
            bucket = "0.7-0.8"
        elif conf >= 0.6:
            bucket = "0.6-0.7"
        else:
            bucket = "0.0-0.6"

        buckets[bucket]["total"] += 1
        if correct:
            buckets[bucket]["correct"] += 1

    # Calcular acuracia real por faixa
    calibration = {}
    for bucket, stats in buckets.items():
        if stats["total"] > 0:
            calibration[bucket] = {
                "claimed_confidence": bucket,
                "actual_accuracy": stats["correct"] / stats["total"],
                "sample_size": stats["total"]
            }

    return calibration

# Se a calibracao mostra:
# Confianca 0.9-1.0 -> Acuracia real 93% (BEM calibrado)
# Confianca 0.6-0.7 -> Acuracia real 45% (MAL calibrado - overconfident!)
# Entao scores de 0.6-0.7 NAO sao confiaveis e devem ir para revisao humana
```

### Roteamento para Revisao Humana

Baseado na confianca calibrada, rotear extracoes de baixa confianca para revisao humana:

```python
def route_for_review(extraction: ExtractionResult,
                     confidence_threshold: float = 0.80,
                     critical_fields: list = None) -> dict:
    """
    Decide quais campos precisam de revisao humana.

    Regras:
    1. Campo com confianca < threshold -> revisao humana
    2. Campo critico (independente da confianca) -> revisao humana
    3. Documento com qualquer campo abaixo do threshold -> flag
    """
    if critical_fields is None:
        critical_fields = ["clausula_penalidade", "clausula_rescisao", "valor_total"]

    review_needed = []
    auto_approved = []

    for field_name, field_data in extraction.fields.items():
        needs_review = False

        # Regra 1: Confianca baixa
        if field_data["confidence"] < confidence_threshold:
            needs_review = True
            reason = f"Confianca {field_data['confidence']:.0%} abaixo de {confidence_threshold:.0%}"

        # Regra 2: Campo critico (mesmo com confianca alta, amostra vai para revisao)
        if field_name in critical_fields:
            needs_review = True
            reason = f"Campo critico: {field_name}"

        if needs_review:
            review_needed.append({
                "field": field_name,
                "value": field_data["value"],
                "confidence": field_data["confidence"],
                "reason": reason
            })
        else:
            auto_approved.append({
                "field": field_name,
                "value": field_data["value"],
                "confidence": field_data["confidence"]
            })

    return {
        "document_id": extraction.document_id,
        "auto_approved": auto_approved,
        "needs_human_review": review_needed,
        "review_priority": "high" if any(
            r["confidence"] < 0.6 for r in review_needed
        ) else "normal"
    }
```

---

## Armadilhas do Exame

### Armadilha 1: "97% de acuracia e suficiente para producao"

Se a questao apresenta uma metrica agregada alta e pergunta se o sistema esta pronto, verifique se a opcao menciona **analise por campo/tipo de documento**. Metricas agregadas escondem problemas. A resposta correta sera "analisar por estrato antes de aprovar".

### Armadilha 2: "Amostragem aleatoria e imparcial"

Aleatoria simples parece "justa" mas favorece campos de alto volume. Se a questao pergunta sobre metodo de amostragem para revisao, a resposta e **estratificada por tipo de documento E campo**, nao aleatoria.

### Armadilha 3: "Use o score de confianca do modelo diretamente"

Se a opcao sugere "rotear para humano quando confianca do modelo < 70%", verifique se menciona **calibracao**. Sem calibrar o score contra rotulos reais, o threshold nao tem significado. O modelo pode ser overconfident (diz 90% mas acerta 60%).

### Armadilha 4: "Se a acuracia por campo e boa, a acuracia geral e irrelevante"

O inverso tambem e verdade: voce precisa das DUAS metricas. Acuracia por campo identifica problemas especificos. Acuracia geral monitora degradacao do sistema como um todo.

---

## Lab Pratico (70%)

### Lab 1: Detectando a Armadilha da Metrica Agregada

**Objetivo:** Demonstrar como metricas agregadas escondem problemas e implementar analise estratificada.

```python
import random
from collections import defaultdict
from dataclasses import dataclass
from typing import List, Dict

@dataclass
class ExtractedField:
    document_id: str
    document_type: str
    field_name: str
    extracted_value: str
    correct_value: str
    confidence: float

    @property
    def is_correct(self) -> bool:
        return self.extracted_value == self.correct_value

def generate_synthetic_data(n_documents: int = 500) -> List[ExtractedField]:
    """
    Gera dados sinteticos de extracao com diferentes taxas de erro por campo.

    A distribuicao simula o cenario real:
    - Campos simples (nome, data): alta acuracia
    - Campos complexos (clausulas): baixa acuracia
    """
    fields_config = {
        "nome_parte": {"error_rate": 0.02, "avg_confidence": 0.97},
        "data_contrato": {"error_rate": 0.03, "avg_confidence": 0.96},
        "valor_total": {"error_rate": 0.05, "avg_confidence": 0.93},
        "endereco": {"error_rate": 0.04, "avg_confidence": 0.94},
        "clausula_penalidade": {"error_rate": 0.40, "avg_confidence": 0.68},
        "clausula_rescisao": {"error_rate": 0.35, "avg_confidence": 0.70},
    }

    doc_types = ["contrato_servico", "contrato_locacao", "aditivo"]
    data = []

    for i in range(n_documents):
        doc_type = random.choice(doc_types)
        for field_name, config in fields_config.items():
            is_error = random.random() < config["error_rate"]
            conf = config["avg_confidence"] + random.gauss(0, 0.05)
            conf = max(0.1, min(1.0, conf))

            correct_val = f"valor_correto_{field_name}_{i}"
            extracted_val = f"valor_errado_{field_name}_{i}" if is_error else correct_val

            data.append(ExtractedField(
                document_id=f"DOC-{i:04d}",
                document_type=doc_type,
                field_name=field_name,
                extracted_value=extracted_val,
                correct_value=correct_val,
                confidence=round(conf, 3)
            ))

    return data


def analyze_aggregate(data: List[ExtractedField]) -> float:
    """Calcula acuracia agregada (metrica enganosa)."""
    correct = sum(1 for d in data if d.is_correct)
    return correct / len(data)


def analyze_stratified(data: List[ExtractedField]) -> Dict:
    """
    EXERCICIO: Implemente analise estratificada que revela problemas escondidos.

    Retorne acuracia por:
    1. Campo (field_name)
    2. Tipo de documento (document_type)
    3. Combinacao campo x tipo de documento
    """
    # Por campo
    by_field = defaultdict(lambda: {"total": 0, "correct": 0})
    # Por tipo de documento
    by_doctype = defaultdict(lambda: {"total": 0, "correct": 0})
    # Por combinacao
    by_combo = defaultdict(lambda: {"total": 0, "correct": 0})

    for d in data:
        by_field[d.field_name]["total"] += 1
        by_doctype[d.document_type]["total"] += 1
        by_combo[(d.document_type, d.field_name)]["total"] += 1

        if d.is_correct:
            by_field[d.field_name]["correct"] += 1
            by_doctype[d.document_type]["correct"] += 1
            by_combo[(d.document_type, d.field_name)]["correct"] += 1

    result = {
        "by_field": {},
        "by_doctype": {},
        "by_combo": {},
        "alerts": []
    }

    for name, stats in by_field.items():
        acc = stats["correct"] / stats["total"] if stats["total"] > 0 else 0
        result["by_field"][name] = {
            "accuracy": round(acc, 3),
            "total": stats["total"],
            "errors": stats["total"] - stats["correct"]
        }
        if acc < 0.80:
            result["alerts"].append(
                f"ALERTA: Campo '{name}' com acuracia {acc:.1%} "
                f"({stats['total'] - stats['correct']} erros em {stats['total']})"
            )

    for name, stats in by_doctype.items():
        acc = stats["correct"] / stats["total"] if stats["total"] > 0 else 0
        result["by_doctype"][name] = round(acc, 3)

    for (doctype, field), stats in by_combo.items():
        acc = stats["correct"] / stats["total"] if stats["total"] > 0 else 0
        key = f"{doctype}/{field}"
        result["by_combo"][key] = round(acc, 3)

    return result


# TESTE
data = generate_synthetic_data(500)

print("=== METRICA AGREGADA ===")
print(f"Acuracia geral: {analyze_aggregate(data):.1%}")

print("\n=== ANALISE ESTRATIFICADA ===")
stratified = analyze_stratified(data)

print("\nPor campo:")
for field, stats in sorted(stratified["by_field"].items(), key=lambda x: x[1]["accuracy"]):
    print(f"  {field}: {stats['accuracy']:.1%} ({stats['errors']} erros em {stats['total']})")

print("\nPor tipo de documento:")
for doctype, acc in stratified["by_doctype"].items():
    print(f"  {doctype}: {acc:.1%}")

if stratified["alerts"]:
    print("\n=== ALERTAS ===")
    for alert in stratified["alerts"]:
        print(f"  {alert}")
```

### Versao em Go / Go Version

```go
package main

import (
	"fmt"
	"math"
	"math/rand"
)

// ExtractedField representa um campo extraido com valor correto para validacao.
type ExtractedField struct {
	DocumentID     string  `json:"document_id"`
	DocumentType   string  `json:"document_type"`
	FieldName      string  `json:"field_name"`
	ExtractedValue string  `json:"extracted_value"`
	CorrectValue   string  `json:"correct_value"`
	Confidence     float64 `json:"confidence"`
}

func (ef ExtractedField) IsCorrect() bool {
	return ef.ExtractedValue == ef.CorrectValue
}

// FieldConfig configura taxa de erro e confianca media por campo.
type FieldConfig struct {
	ErrorRate     float64
	AvgConfidence float64
}

func generateSyntheticData(nDocuments int) []ExtractedField {
	fieldsConfig := map[string]FieldConfig{
		"nome_parte":           {0.02, 0.97},
		"data_contrato":        {0.03, 0.96},
		"valor_total":          {0.05, 0.93},
		"endereco":             {0.04, 0.94},
		"clausula_penalidade":  {0.40, 0.68},
		"clausula_rescisao":    {0.35, 0.70},
	}
	docTypes := []string{"contrato_servico", "contrato_locacao", "aditivo"}
	var data []ExtractedField

	for i := 0; i < nDocuments; i++ {
		docType := docTypes[rand.Intn(len(docTypes))]
		for fieldName, cfg := range fieldsConfig {
			isError := rand.Float64() < cfg.ErrorRate
			conf := cfg.AvgConfidence + rand.NormFloat64()*0.05
			conf = math.Max(0.1, math.Min(1.0, conf))

			correctVal := fmt.Sprintf("valor_correto_%s_%d", fieldName, i)
			extractedVal := correctVal
			if isError {
				extractedVal = fmt.Sprintf("valor_errado_%s_%d", fieldName, i)
			}

			data = append(data, ExtractedField{
				DocumentID:     fmt.Sprintf("DOC-%04d", i),
				DocumentType:   docType,
				FieldName:      fieldName,
				ExtractedValue: extractedVal,
				CorrectValue:   correctVal,
				Confidence:     math.Round(conf*1000) / 1000,
			})
		}
	}
	return data
}

// FieldStats estatisticas por campo.
type FieldStats struct {
	Accuracy float64
	Total    int
	Errors   int
}

func analyzeStratified(data []ExtractedField) (map[string]FieldStats, []string) {
	byField := make(map[string]*FieldStats)
	for _, d := range data {
		if _, ok := byField[d.FieldName]; !ok {
			byField[d.FieldName] = &FieldStats{}
		}
		byField[d.FieldName].Total++
		if !d.IsCorrect() {
			byField[d.FieldName].Errors++
		}
	}

	result := make(map[string]FieldStats)
	var alerts []string
	for name, stats := range byField {
		acc := float64(stats.Total-stats.Errors) / float64(stats.Total)
		result[name] = FieldStats{Accuracy: acc, Total: stats.Total, Errors: stats.Errors}
		if acc < 0.80 {
			alerts = append(alerts, fmt.Sprintf(
				"ALERTA: Campo '%s' com acuracia %.1f%% (%d erros em %d)",
				name, acc*100, stats.Errors, stats.Total))
		}
	}
	return result, alerts
}

func main() {
	data := generateSyntheticData(500)

	// Metrica agregada
	correct := 0
	for _, d := range data {
		if d.IsCorrect() { correct++ }
	}
	fmt.Printf("Acuracia agregada: %.1f%%\n", float64(correct)/float64(len(data))*100)

	// Analise estratificada
	byField, alerts := analyzeStratified(data)
	fmt.Println("\nPor campo:")
	for name, stats := range byField {
		fmt.Printf("  %s: %.1f%% (%d erros em %d)\n", name, stats.Accuracy*100, stats.Errors, stats.Total)
	}
	if len(alerts) > 0 {
		fmt.Println("\n=== ALERTAS ===")
		for _, a := range alerts { fmt.Println(" ", a) }
	}
}
```

**Passo 1:** Execute e compare a metrica agregada com a estratificada. A agregada esconde os alertas?

**Passo 2:** Ajuste os `error_rate` no `fields_config` e observe como a metrica agregada pode permanecer alta (>95%) mesmo com campos individuais abaixo de 70%.

**Passo 3:** Implemente um dashboard que mostra as duas metricas lado a lado. Qual voce apresentaria ao VP de Compliance?

---

### Lab 2: Implementando Roteamento para Revisao Humana

**Objetivo:** Construir logica de roteamento que envia campos de baixa confianca para revisao humana.

```python
from dataclasses import dataclass, field
from typing import List, Dict, Optional

@dataclass
class ReviewTask:
    """Tarefa de revisao humana."""
    document_id: str
    field_name: str
    extracted_value: str
    confidence: float
    reason: str
    priority: str  # "critical", "high", "normal"

@dataclass
class ReviewQueue:
    """Fila de revisao humana com priorizacao."""
    tasks: List[ReviewTask] = field(default_factory=list)

    def add(self, task: ReviewTask):
        self.tasks.append(task)

    def get_by_priority(self) -> Dict[str, List[ReviewTask]]:
        result = {"critical": [], "high": [], "normal": []}
        for t in self.tasks:
            result[t.priority].append(t)
        return result

    def summary(self) -> str:
        by_priority = self.get_by_priority()
        lines = [f"Total de revisoes pendentes: {len(self.tasks)}"]
        for priority in ["critical", "high", "normal"]:
            count = len(by_priority[priority])
            if count > 0:
                lines.append(f"  {priority.upper()}: {count}")
        return "\n".join(lines)


class ReviewRouter:
    """
    EXERCICIO: Configure e implemente o roteador de revisao.
    """

    def __init__(self,
                 confidence_threshold: float = 0.80,
                 critical_fields: List[str] = None,
                 critical_threshold: float = 0.60):
        self.confidence_threshold = confidence_threshold
        self.critical_fields = critical_fields or [
            "clausula_penalidade", "clausula_rescisao", "valor_total"
        ]
        self.critical_threshold = critical_threshold
        self.queue = ReviewQueue()

    def route(self, extractions: List[ExtractedField]):
        """
        EXERCICIO: Implemente o roteamento com as regras:

        1. Campo critico + confianca < critical_threshold -> CRITICAL
        2. Campo critico + confianca < confidence_threshold -> HIGH
        3. Campo nao-critico + confianca < confidence_threshold -> NORMAL
        4. Restante -> auto-aprovado (nao vai para fila)
        """
        for ext in extractions:
            is_critical = ext.field_name in self.critical_fields

            if is_critical and ext.confidence < self.critical_threshold:
                self.queue.add(ReviewTask(
                    document_id=ext.document_id,
                    field_name=ext.field_name,
                    extracted_value=ext.extracted_value,
                    confidence=ext.confidence,
                    reason=f"Campo critico com confianca muito baixa ({ext.confidence:.0%})",
                    priority="critical"
                ))
            elif is_critical and ext.confidence < self.confidence_threshold:
                self.queue.add(ReviewTask(
                    document_id=ext.document_id,
                    field_name=ext.field_name,
                    extracted_value=ext.extracted_value,
                    confidence=ext.confidence,
                    reason=f"Campo critico com confianca abaixo do limiar ({ext.confidence:.0%})",
                    priority="high"
                ))
            elif not is_critical and ext.confidence < self.confidence_threshold:
                self.queue.add(ReviewTask(
                    document_id=ext.document_id,
                    field_name=ext.field_name,
                    extracted_value=ext.extracted_value,
                    confidence=ext.confidence,
                    reason=f"Confianca abaixo do limiar ({ext.confidence:.0%})",
                    priority="normal"
                ))
            # else: auto-aprovado

    def get_review_stats(self) -> dict:
        """Estatisticas da fila de revisao."""
        by_priority = self.queue.get_by_priority()
        by_field = defaultdict(int)
        for t in self.queue.tasks:
            by_field[t.field_name] += 1

        return {
            "total_reviews": len(self.queue.tasks),
            "by_priority": {k: len(v) for k, v in by_priority.items()},
            "by_field": dict(by_field),
            "review_rate": len(self.queue.tasks) / max(1, len(data))
        }


# TESTE com dados do Lab 1
router = ReviewRouter()
router.route(data)

print("=== FILA DE REVISAO ===")
print(router.queue.summary())

print("\n=== ESTATISTICAS ===")
stats = router.get_review_stats()
print(f"Taxa de revisao: {stats['review_rate']:.1%}")
print(f"Por campo: {stats['by_field']}")
print(f"Por prioridade: {stats['by_priority']}")
```

**Passo 1:** Execute e analise quais campos dominam a fila de revisao.

**Passo 2:** Ajuste os thresholds e observe o impacto no volume de revisao vs risco de erros nao-detectados.

**Passo 3:** Implemente um mecanismo de feedback: quando o humano corrige um campo, atualize a calibracao de confianca.

---

### Lab 3: Calibracao de Confianca

**Objetivo:** Implementar e visualizar a calibracao do score de confianca do modelo.

```python
def calibrate_and_report(data: List[ExtractedField]) -> dict:
    """
    EXERCICIO: Implemente calibracao do score de confianca.

    Para cada faixa de confianca (0.9-1.0, 0.8-0.9, etc.):
    1. Agrupe as extracoes
    2. Calcule a acuracia REAL nessa faixa
    3. Compare com a confianca DECLARADA
    4. Identifique faixas mal-calibradas (overconfident ou underconfident)
    """
    buckets = {
        "0.9-1.0": {"min": 0.9, "max": 1.0, "items": []},
        "0.8-0.9": {"min": 0.8, "max": 0.9, "items": []},
        "0.7-0.8": {"min": 0.7, "max": 0.8, "items": []},
        "0.6-0.7": {"min": 0.6, "max": 0.7, "items": []},
        "0.0-0.6": {"min": 0.0, "max": 0.6, "items": []},
    }

    for d in data:
        for bucket_name, bucket in buckets.items():
            if bucket["min"] <= d.confidence < bucket["max"] or \
               (bucket["max"] == 1.0 and d.confidence == 1.0):
                bucket["items"].append(d)
                break

    report = {}
    print("=== CALIBRACAO DE CONFIANCA ===")
    print(f"{'Faixa':<12} {'Confianca Media':<18} {'Acuracia Real':<16} {'Gap':<10} {'N':<6} {'Status'}")
    print("-" * 80)

    for bucket_name, bucket in buckets.items():
        items = bucket["items"]
        if not items:
            continue

        avg_confidence = sum(d.confidence for d in items) / len(items)
        actual_accuracy = sum(1 for d in items if d.is_correct) / len(items)
        gap = avg_confidence - actual_accuracy

        if abs(gap) < 0.05:
            status = "Bem calibrado"
        elif gap > 0.05:
            status = "OVERCONFIDENT"
        else:
            status = "Underconfident"

        report[bucket_name] = {
            "avg_confidence": round(avg_confidence, 3),
            "actual_accuracy": round(actual_accuracy, 3),
            "gap": round(gap, 3),
            "n": len(items),
            "status": status
        }

        print(f"{bucket_name:<12} {avg_confidence:<18.1%} {actual_accuracy:<16.1%} "
              f"{gap:<10.1%} {len(items):<6} {status}")

    return report

# TESTE
calibration = calibrate_and_report(data)

# EXERCICIO: Baseado na calibracao, ajuste o threshold de revisao.
# Se a faixa 0.7-0.8 mostra acuracia real de 50%, o threshold de 0.8
# esta deixando passar erros? Qual deveria ser o threshold correto?
```

**Passo 1:** Execute e identifique faixas mal-calibradas.

**Passo 2:** Se a faixa 0.7-0.8 e overconfident, qual threshold voce usaria?

**Passo 3:** Implemente recalibracao: apos revisao humana corrigir 100 campos, recalcule a calibracao e ajuste thresholds automaticamente.

---

## Questoes de Simulado

### Questao 1

Um sistema de extracao de documentos reporta 96% de acuracia geral. Uma auditoria por campo revela que "clausula de penalidade" tem apenas 55% de acuracia. Qual e a causa raiz e a correcao?

A) O modelo precisa de mais dados de treinamento para clausulas de penalidade. Solucao: fine-tuning com exemplos adicionais.

B) A metrica agregada e inflada por campos de alto volume e baixa complexidade. Solucao: implementar analise estratificada por campo e tipo de documento, com thresholds individuais.

C) A acuracia geral de 96% indica que o sistema funciona bem. Os 55% sao um outlier aceitavel que sera corrigido com mais volume de dados.

D) O problema e no pipeline de pre-processamento que distorce clausulas longas. Solucao: melhorar o parser de documentos.

<details>
<summary>Resposta</summary>

**B)** Metrica agregada inflada + analise estratificada como correcao. O campo critico de baixa acuracia esta escondido pela media ponderada por volume.

**Por que as outras estao erradas:**
- **A)** Fine-tuning pode melhorar a acuracia, mas o problema imediato e **nao detectar** a baixa acuracia. Antes de melhorar, precisa monitorar por campo.
- **C)** 55% em campo critico NAO e aceitavel. Decisoes juridicas baseadas em clausulas extraidas com 55% de acuracia sao perigosas. "Outlier aceitavel" e uma racionalizacao.
- **D)** Pode ser um dos fatores, mas a causa raiz da questao e a metrica enganosa, nao o parser. Sem analise estratificada, voce nem saberia que o parser e o problema.

</details>

---

### Questao 2

Qual metodo de amostragem e mais adequado para revisao humana de extracoes de documentos com tipos variados de campos?

A) Amostragem aleatoria simples de 5% dos documentos, garantindo imparcialidade.

B) Revisao de 100% dos documentos com confianca abaixo de 90%, ignorando os demais.

C) Amostragem estratificada por tipo de documento E tipo de campo, com tamanho de amostra minimo por estrato.

D) Revisao apenas de documentos que o modelo flagou como incertos, confiando no score de confianca do modelo.

<details>
<summary>Resposta</summary>

**C)** Estratificada por duas dimensoes. Garante cobertura de todos os estratos, incluindo campos raros de alta importancia.

**Por que as outras estao erradas:**
- **A)** Aleatoria simples e dominada por campos de alto volume. Campos raros (potencialmente problematicos) podem nao ser amostrados.
- **B)** Depende do threshold de 90% ser calibrado. Se o modelo e overconfident (diz 92% mas acerta 70%), voce deixa passar erros.
- **D)** Confiar no score de confianca sem calibrar e circular — voce confia no modelo para dizer quando nao confiar nele mesmo.

</details>

---

### Questao 3

O score de confianca do modelo para o campo "valor_total" mostra 92% de confianca media, mas a acuracia real (apos revisao humana) e apenas 74%. O que isso indica?

A) O modelo precisa de mais dados de treinamento para o campo "valor_total".

B) O modelo esta mal calibrado (overconfident) para esse campo. O threshold de revisao baseado em confianca precisa ser ajustado para baixo, e a calibracao deve ser refeita com conjuntos rotulados.

C) O score de confianca esta correto — a diferenca e causada por inconsistencia dos revisores humanos.

D) O campo "valor_total" deveria ser removido da extracao automatica e processado apenas manualmente.

<details>
<summary>Resposta</summary>

**B)** Overconfidence. O modelo declara 92% mas acerta 74%. A calibracao esta quebrada e o threshold precisa compensar o gap.

**Por que as outras estao erradas:**
- **A)** Mais dados de treinamento podem melhorar a acuracia, mas o problema imediato e que o score de confianca e enganoso. Sem recalibrar, mais dados nao consertam o score.
- **C)** Inconsistencia de revisores e possivel, mas um gap de 18 pontos e significativo demais para ser atribuido apenas a variacao humana. A calibracao do modelo e a explicacao mais provavel.
- **D)** Remover da extracao automatica e extremo. Melhor: recalibrar o score e rotear extracoes de baixa confianca calibrada para revisao.

</details>

---

## Checkpoint Feynman

Antes de avancar, responda SEM consultar o material:

1. **Explique a armadilha da metrica agregada com numeros.** De um exemplo onde 96% de acuracia geral esconde 55% em um campo critico. Mostre a matematica.

2. **Por que amostragem aleatoria simples e insuficiente para revisao?** De um exemplo onde 100 amostras aleatorias produzem apenas 2 de um campo problematico.

3. **O que e calibracao de confianca e por que importa?** Explique overconfidence com um exemplo pratico.

4. **Desenhe o fluxo de roteamento para revisao humana.** Quais regras determinam se um campo vai para revisao? Quais campos tem prioridade?

5. **Use a analogia do aluno na prova** para explicar a um gestor de produto por que "97% de acuracia" nao e suficiente para aprovar o sistema.

<details>
<summary>Gabarito resumido</summary>

1. 4000 campos simples com 98% acuracia (3920 acertos) + 350 campos complexos com 57% acuracia (200 acertos). Total: 4120/4350 = 94.7%. Os 57% em campos criticos estao escondidos.

2. Se 90% dos campos sao "nome" e "data", uma amostra de 100 tera ~90 desses campos e ~10 de campos raros. Impossivel detectar padrao de erro com 10 amostras de um campo que tem 40% de erro.

3. Calibracao verifica se "90% confianca" = "90% acuracia real". Overconfidence: modelo diz 90% mas acerta 65%. Consequencia: threshold de 80% deixa passar erros porque 80%-90% tem acuracia real de 55%.

4. Campo critico + confianca < 0.6 -> CRITICAL. Campo critico + confianca < 0.8 -> HIGH. Qualquer campo + confianca < 0.8 -> NORMAL. Restante -> auto-aprovado.

5. O aluno acertou 95% da prova, mas tirou 60% em divisao. Se o vestibular cobra 70% de divisao, ele reprova. O sistema com 97% geral acerta quase tudo em campos faceis, mas falha nos campos que realmente importam para decisoes criticas.

</details>
