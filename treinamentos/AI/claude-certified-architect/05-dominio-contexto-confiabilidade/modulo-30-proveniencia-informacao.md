# Modulo 30 - Proveniencia de Informacao / Information Provenance

> **Task Statement 5.6** - Dominio 5: Context Management & Reliability (15% do exame)

---

## Pergunta Gatilho

Seu agente de pesquisa financeira produz o relatorio: "A receita da Empresa X cresceu 23% no Q3 2025." O CFO pergunta: "De onde veio esse numero?" O agente responde: "Das fontes consultadas." O CFO insiste: "Qual fonte? O 10-K? O press release? A Bloomberg? O numero da Bloomberg era 21%, nao 23%." Silencio. O agente nao sabe de qual fonte veio o 23%, porque nao manteve o mapeamento entre afirmacoes e fontes. Como voce corrige isso?

---

## Analogia Feynman

Imagine um jornalista escrevendo uma materia sobre saude publica. Ele consulta 4 fontes:

- OMS: "taxa de vacinacao e 78%"
- Ministerio da Saude: "taxa de vacinacao e 82%"
- Pesquisa universitaria: "taxa de vacinacao e 75%"
- Portal de noticias: "taxa de vacinacao e 80%"

O jornalista preguicoso escreve: "A taxa de vacinacao e de aproximadamente 80%." Ninguem sabe de onde veio, e as diferencas entre as fontes desapareceram.

O jornalista competente escreve: "A taxa de vacinacao varia entre 75% e 82% conforme a fonte: a OMS reporta 78% (relatorio global, jan/2025), o Ministerio da Saude registra 82% (dados do SUS, dez/2024), e uma pesquisa da USP estima 75% (amostragem de 5.000 municipios, nov/2024). A diferenca se explica pela metodologia: a OMS usa dados reportados pelos paises, o Ministerio usa registros do sistema, e a pesquisa usa amostragem direta."

O segundo jornalista pratica **proveniencia de informacao**: cada afirmacao mapeia para uma fonte especifica com contexto temporal e metodologico.

---

## Teoria (30%)

### Claim-Source Mappings

O conceito central do TS 5.6: cada afirmacao no output do agente deve estar vinculada a uma fonte rastreavel.

```python
@dataclass
class ClaimSourceMapping:
    """Mapeamento entre uma afirmacao e sua fonte."""
    claim: str              # A afirmacao feita no relatorio
    source_url: str         # URL ou identificador da fonte
    document_name: str      # Nome do documento/relatorio
    excerpt: str            # Trecho exato da fonte que sustenta a afirmacao
    publication_date: str   # Data de publicacao da fonte
    access_date: str        # Data em que a fonte foi acessada
    confidence_note: str    # Notas sobre confiabilidade (opcional)

# Exemplo de mapeamento correto
mapping = ClaimSourceMapping(
    claim="A receita da Empresa X cresceu 23% no Q3 2025",
    source_url="https://sec.gov/filing/empresax/10-Q-2025-Q3",
    document_name="Empresa X - 10-Q Filing Q3 2025",
    excerpt="Revenue increased 23% year-over-year to $4.2B in Q3 2025, "
            "driven primarily by enterprise segment growth.",
    publication_date="2025-10-15",
    access_date="2025-10-20",
    confidence_note="Fonte primaria (filing regulatorio). Dado auditado."
)
```

### Versao em Go / Go Version

```go
package main

// ClaimSourceMapping mapeia uma afirmacao a sua fonte.
type ClaimSourceMapping struct {
	Claim           string `json:"claim"`
	SourceURL       string `json:"source_url"`
	DocumentName    string `json:"document_name"`
	Excerpt         string `json:"excerpt"`
	PublicationDate string `json:"publication_date"`
	AccessDate      string `json:"access_date"`
	ConfidenceNote  string `json:"confidence_note,omitempty"`
}

// Exemplo de mapeamento correto
var exampleMapping = ClaimSourceMapping{
	Claim:           "A receita da Empresa X cresceu 23% no Q3 2025",
	SourceURL:       "https://sec.gov/filing/empresax/10-Q-2025-Q3",
	DocumentName:    "Empresa X - 10-Q Filing Q3 2025",
	Excerpt:         "Revenue increased 23% year-over-year to $4.2B in Q3 2025, driven primarily by enterprise segment growth.",
	PublicationDate: "2025-10-15",
	AccessDate:      "2025-10-20",
	ConfidenceNote:  "Fonte primaria (filing regulatorio). Dado auditado.",
}
```

**Formato minimo para o exame:**

| Elemento | Obrigatorio | Por que |
|----------|-------------|---------|
| Afirmacao (claim) | Sim | Sem ela, nao se sabe o que esta sendo sustentado |
| URL/identificador da fonte | Sim | Para verificacao independente |
| Nome do documento | Sim | URLs podem quebrar; nome identifica permanentemente |
| Trecho/excerpt | Sim | Prova que a afirmacao e sustentada pela fonte |
| Data de publicacao | Sim | Contexto temporal (critico para dados financeiros) |

### Conflito de Fontes: Anotar Ambas, Nao Selecionar

Quando duas fontes apresentam dados conflitantes, o agente **NAO deve selecionar** uma e descartar a outra. Deve apresentar ambas com contexto:

```python
# ERRADO: Selecionar uma fonte e ignorar a outra
def resolve_conflict_wrong(source_a, source_b):
    """Escolhe a fonte mais recente — ANTI-PADRAO."""
    if source_a.date > source_b.date:
        return source_a.value
    return source_b.value

# CORRETO: Anotar ambas com contexto
def annotate_conflict(source_a, source_b) -> dict:
    """Apresenta ambas as fontes com contexto para o usuario decidir."""
    return {
        "claim": "Receita Q3 2025 da Empresa X",
        "sources": [
            {
                "source": source_a.name,
                "value": "23%",
                "date": "2025-10-15",
                "type": "10-Q Filing (SEC)",
                "note": "Dado auditado, fonte primaria"
            },
            {
                "source": source_b.name,
                "value": "21%",
                "date": "2025-10-12",
                "type": "Bloomberg Estimate",
                "note": "Estimativa pre-filing, pode usar metodologia diferente"
            }
        ],
        "discrepancy": "Diferenca de 2 pontos percentuais. "
                       "Provavel causa: Bloomberg usou estimativa antes do "
                       "filing oficial. O 10-Q e a fonte mais confiavel "
                       "para dados financeiros auditados.",
        "recommendation": "Usar valor do 10-Q (23%) como referencia primaria. "
                          "Citar Bloomberg como estimativa alternativa."
    }
```

### Versao em Go / Go Version

```go
// SourceData representa dados de uma fonte.
type SourceData struct {
	Name  string
	Value string
	Date  string
	Type  string
	Note  string
}

// ConflictAnnotation apresenta ambas as fontes com contexto.
type ConflictAnnotation struct {
	Claim          string       `json:"claim"`
	Sources        []SourceData `json:"sources"`
	Discrepancy    string       `json:"discrepancy"`
	Recommendation string       `json:"recommendation"`
}

// ERRADO: Selecionar uma fonte e ignorar a outra
func resolveConflictWrong(a, b SourceData) string {
	if a.Date > b.Date {
		return a.Value
	}
	return b.Value
}

// CORRETO: Anotar ambas com contexto
func annotateConflict(a, b SourceData) ConflictAnnotation {
	return ConflictAnnotation{
		Claim: "Receita Q3 2025 da Empresa X",
		Sources: []SourceData{
			{Name: a.Name, Value: "23%", Date: "2025-10-15", Type: "10-Q Filing (SEC)", Note: "Dado auditado, fonte primaria"},
			{Name: b.Name, Value: "21%", Date: "2025-10-12", Type: "Bloomberg Estimate", Note: "Estimativa pre-filing, pode usar metodologia diferente"},
		},
		Discrepancy: "Diferenca de 2 pontos percentuais. " +
			"Provavel causa: Bloomberg usou estimativa antes do filing oficial. " +
			"O 10-Q e a fonte mais confiavel para dados financeiros auditados.",
		Recommendation: "Usar valor do 10-Q (23%) como referencia primaria. " +
			"Citar Bloomberg como estimativa alternativa.",
	}
}
```

**Regra do exame:** Qualquer opcao que diga "selecione a fonte mais recente/confiavel/oficial" esta **ERRADA** se nao incluir tambem a anotacao da fonte descartada. O usuario precisa saber que havia discrepancia.

### Temporal Awareness: Datas Explicam Diferencas

Muitos conflitos entre fontes sao explicados pela diferenca temporal:

```
Fonte A (janeiro 2025): "Inflacao acumulada: 4.2%"
Fonte B (marco 2025): "Inflacao acumulada: 4.8%"

Sem data: "As fontes discordam sobre a inflacao" (CONFUSO)
Com data: "A inflacao subiu de 4.2% (jan/25) para 4.8% (mar/25),
           indicando aceleracao no primeiro trimestre." (INFORMATIVO)
```

O agente deve sempre incluir datas nas citacoes. Sem elas, diferencas temporais parecem contradicoes.

```python
def format_with_temporal_context(claims: list) -> str:
    """
    Formata afirmacoes com contexto temporal explicito.
    Ordena cronologicamente para que evolucoes fiquem claras.
    """
    sorted_claims = sorted(claims, key=lambda c: c["date"])

    output_parts = []
    for claim in sorted_claims:
        output_parts.append(
            f"- {claim['value']} ({claim['source']}, {claim['date']})"
        )

    if len(sorted_claims) > 1:
        first = sorted_claims[0]
        last = sorted_claims[-1]
        if first["value"] != last["value"]:
            output_parts.append(
                f"\nNota: Diferenca entre {first['date']} e {last['date']} "
                f"pode refletir evolucao temporal, nao discordancia entre fontes."
            )

    return "\n".join(output_parts)
```

### Rendering por Tipo de Conteudo

Diferentes tipos de informacao devem ser apresentados em formatos que facilitam a verificacao pelo usuario:

| Tipo de Conteudo | Formato de Rendering | Por que |
|-----------------|---------------------|---------|
| Financeiro | Tabelas com valores, fontes e datas | Facilita comparacao numerica |
| Noticias | Prosa com citacoes inline | Narrativa com atribuicao |
| Tecnico | Listas com links para documentacao | Referencia rapida |
| Juridico | Texto com citacoes formais (artigo, paragrafo) | Precisao legal |

```python
def render_financial(claims: list) -> str:
    """Renderiza dados financeiros em formato tabular com proveniencia."""
    lines = ["| Metrica | Valor | Fonte | Data | Tipo |",
             "|---------|-------|-------|------|------|"]
    for claim in claims:
        lines.append(
            f"| {claim['metric']} | {claim['value']} | "
            f"{claim['source']} | {claim['date']} | {claim['source_type']} |"
        )

    # Notas de discrepancia ao final da tabela
    conflicts = [c for c in claims if c.get("conflict")]
    if conflicts:
        lines.append("\n**Notas:**")
        for c in conflicts:
            lines.append(f"- {c['metric']}: {c['conflict']}")

    return "\n".join(lines)


def render_news(claims: list) -> str:
    """Renderiza noticias em formato de prosa com atribuicao inline."""
    paragraphs = []
    for claim in claims:
        paragraphs.append(
            f"{claim['summary']}, segundo {claim['source']} "
            f"({claim['date']}). {claim.get('excerpt', '')}"
        )
    return "\n\n".join(paragraphs)


def render_technical(claims: list) -> str:
    """Renderiza informacoes tecnicas em formato de lista com links."""
    lines = []
    for claim in claims:
        line = f"- **{claim['topic']}**: {claim['summary']}"
        if claim.get("url"):
            line += f" ([fonte]({claim['url']}))"
        if claim.get("version"):
            line += f" — versao {claim['version']}"
        lines.append(line)
    return "\n".join(lines)
```

### Implementacao Completa de Proveniencia

```python
from dataclasses import dataclass, field
from typing import List, Dict, Optional
from datetime import datetime

@dataclass
class SourceRecord:
    """Registro de uma fonte consultada."""
    source_id: str
    name: str
    url: str
    document_type: str    # "filing", "news", "research", "api", "database"
    publication_date: str
    access_date: str = field(default_factory=lambda: datetime.now().strftime("%Y-%m-%d"))
    reliability: str = "unverified"  # "primary", "secondary", "unverified"

@dataclass
class ProvenancedClaim:
    """Afirmacao com proveniencia completa."""
    claim_text: str
    sources: List[SourceRecord]
    excerpts: Dict[str, str]  # source_id -> excerpt
    confidence: str           # "confirmed", "estimated", "conflicting"
    conflict_notes: Optional[str] = None

class ProvenanceTracker:
    """
    Rastreia proveniencia de todas as afirmacoes em um relatorio.
    """

    def __init__(self):
        self.sources: Dict[str, SourceRecord] = {}
        self.claims: List[ProvenancedClaim] = []

    def register_source(self, source: SourceRecord):
        """Registra uma fonte consultada."""
        self.sources[source.source_id] = source

    def add_claim(self, claim_text: str, source_ids: List[str],
                  excerpts: Dict[str, str],
                  confidence: str = "confirmed",
                  conflict_notes: str = None):
        """Adiciona uma afirmacao com suas fontes."""
        sources = [self.sources[sid] for sid in source_ids if sid in self.sources]
        self.claims.append(ProvenancedClaim(
            claim_text=claim_text,
            sources=sources,
            excerpts=excerpts,
            confidence=confidence,
            conflict_notes=conflict_notes
        ))

    def generate_appendix(self) -> str:
        """
        Gera apendice de fontes para o relatorio.
        Inclui todas as fontes, afirmacoes mapeadas, e notas de conflito.
        """
        lines = ["# Apendice: Fontes e Proveniencia\n"]

        # Lista de fontes
        lines.append("## Fontes Consultadas\n")
        for sid, source in self.sources.items():
            lines.append(
                f"- **[{sid}]** {source.name} — {source.document_type} "
                f"({source.publication_date}). "
                f"Confiabilidade: {source.reliability}. "
                f"Acessado em: {source.access_date}."
            )
            if source.url:
                lines.append(f"  URL: {source.url}")

        # Mapeamentos
        lines.append("\n## Mapeamento Afirmacao-Fonte\n")
        for i, claim in enumerate(self.claims, 1):
            source_refs = ", ".join(f"[{s.source_id}]" for s in claim.sources)
            lines.append(f"{i}. \"{claim.claim_text}\"")
            lines.append(f"   Fontes: {source_refs} | Confianca: {claim.confidence}")
            for sid, excerpt in claim.excerpts.items():
                lines.append(f"   Trecho [{sid}]: \"{excerpt}\"")
            if claim.conflict_notes:
                lines.append(f"   **CONFLITO:** {claim.conflict_notes}")
            lines.append("")

        return "\n".join(lines)
```

---

## Armadilhas do Exame

### Armadilha 1: "Selecione a fonte mais confiavel"

Se a questao descreve duas fontes com valores diferentes e uma opcao e "usar a fonte primaria/oficial e descartar a outra", essa opcao esta **ERRADA**. A resposta correta e **anotar ambas com contexto**, mesmo que uma seja mais confiavel. O usuario precisa saber da discrepancia.

### Armadilha 2: "Cite a fonte no final do relatorio"

Se a opcao sugere "incluir uma lista de fontes no final", sem vincular cada afirmacao especifica a sua fonte, esta **INCOMPLETA**. Proveniencia exige mapeamento claim-source, nao apenas uma lista generica. O usuario precisa saber qual fonte sustenta qual afirmacao.

### Armadilha 3: "As datas nao sao importantes se os dados sao recentes"

Dados "recentes" sem data de publicacao nao permitem ao usuario avaliar contemporaneidade. Se a questao omite datas como irrelevantes, a opcao que inclui datas e a correta.

### Armadilha 4: "Use o mesmo formato para todos os tipos de dados"

Se a questao pede o melhor formato de apresentacao e uma opcao e "padronizar tudo em tabelas" ou "padronizar tudo em prosa", essas opcoes estao **ERRADAS**. Dados financeiros = tabelas, noticias = prosa, tecnico = listas. O formato deve servir o conteudo.

---

## Lab Pratico (70%)

### Lab 1: Implementando Proveniencia em um Agente de Pesquisa

**Objetivo:** Construir um agente que mantem proveniencia completa para cada afirmacao no relatorio.

```python
import json
from dataclasses import dataclass, field
from typing import List, Dict, Optional
from datetime import datetime

@dataclass
class ResearchSource:
    id: str
    name: str
    url: str
    doc_type: str
    pub_date: str
    reliability: str

@dataclass
class ResearchClaim:
    text: str
    value: Optional[str]
    source_id: str
    excerpt: str

class ResearchAgent:
    """
    Agente de pesquisa com rastreamento de proveniencia.

    EXERCICIO: Implemente os metodos marcados com TODO.
    """

    def __init__(self):
        self.sources: Dict[str, ResearchSource] = {}
        self.claims: List[ResearchClaim] = []
        self.conflicts: List[dict] = []

    def register_source(self, source: ResearchSource):
        self.sources[source.id] = source

    def add_claim(self, text: str, value: str, source_id: str, excerpt: str):
        """Adiciona afirmacao com proveniencia."""
        self.claims.append(ResearchClaim(text, value, source_id, excerpt))

    def detect_conflicts(self) -> List[dict]:
        """
        TODO: Detecta afirmacoes conflitantes.

        Duas afirmacoes conflitam quando:
        1. Referem-se ao mesmo topico/metrica
        2. Tem valores diferentes
        3. Vem de fontes diferentes

        Retorne lista de conflitos com contexto.
        """
        # Agrupar claims por "text" similar (simplificado: mesmo text)
        from collections import defaultdict
        by_topic = defaultdict(list)
        for claim in self.claims:
            by_topic[claim.text].append(claim)

        conflicts = []
        for topic, topic_claims in by_topic.items():
            values = set(c.value for c in topic_claims)
            if len(values) > 1:
                conflicts.append({
                    "topic": topic,
                    "values": [
                        {
                            "value": c.value,
                            "source": self.sources[c.source_id].name,
                            "source_type": self.sources[c.source_id].doc_type,
                            "pub_date": self.sources[c.source_id].pub_date,
                            "excerpt": c.excerpt
                        }
                        for c in topic_claims
                    ],
                    "possible_explanation": self._explain_conflict(topic_claims)
                })

        self.conflicts = conflicts
        return conflicts

    def _explain_conflict(self, claims: List[ResearchClaim]) -> str:
        """
        TODO: Tenta explicar o conflito.

        Verifica:
        1. Diferenca temporal (datas diferentes = evolucao, nao contradicao)
        2. Diferenca metodologica (tipos de fonte diferentes)
        3. Diferenca inexplicada (requer atencao do usuario)
        """
        dates = [self.sources[c.source_id].pub_date for c in claims]
        types = [self.sources[c.source_id].doc_type for c in claims]

        if len(set(dates)) > 1:
            return (f"Diferenca temporal: fontes de datas diferentes "
                    f"({', '.join(dates)}). Valores podem refletir "
                    f"evolucao ao longo do tempo.")
        if len(set(types)) > 1:
            return (f"Diferenca metodologica: tipos de fonte distintos "
                    f"({', '.join(types)}). Metodologias diferentes "
                    f"podem gerar valores diferentes.")
        return "Conflito inexplicado entre fontes do mesmo tipo e periodo. Requer verificacao."

    def generate_report(self, render_type: str = "financial") -> str:
        """
        TODO: Gera relatorio com proveniencia baseado no tipo de conteudo.

        render_type:
        - "financial": tabelas com valores e fontes
        - "news": prosa com citacoes inline
        - "technical": listas com links
        """
        if render_type == "financial":
            return self._render_financial()
        elif render_type == "news":
            return self._render_news()
        elif render_type == "technical":
            return self._render_technical()
        return ""

    def _render_financial(self) -> str:
        """Renderiza em formato tabular financeiro."""
        lines = ["# Relatorio Financeiro\n"]
        lines.append("| Metrica | Valor | Fonte | Data | Tipo |")
        lines.append("|---------|-------|-------|------|------|")

        for claim in self.claims:
            src = self.sources[claim.source_id]
            lines.append(
                f"| {claim.text} | {claim.value} | {src.name} | "
                f"{src.pub_date} | {src.doc_type} |"
            )

        # Conflitos
        if self.conflicts:
            lines.append("\n## Discrepancias Detectadas\n")
            for conflict in self.conflicts:
                lines.append(f"**{conflict['topic']}:**")
                for v in conflict["values"]:
                    lines.append(
                        f"- {v['value']} — {v['source']} "
                        f"({v['source_type']}, {v['pub_date']})"
                    )
                lines.append(f"- *Explicacao provavel:* {conflict['possible_explanation']}")
                lines.append("")

        # Apendice de fontes
        lines.append("\n## Fontes Consultadas\n")
        for sid, src in self.sources.items():
            lines.append(
                f"- [{sid}] {src.name} ({src.doc_type}, {src.pub_date}). "
                f"Confiabilidade: {src.reliability}. URL: {src.url}"
            )

        return "\n".join(lines)

    def _render_news(self) -> str:
        """Renderiza em formato de prosa jornalistica."""
        paragraphs = []
        for claim in self.claims:
            src = self.sources[claim.source_id]
            paragraphs.append(
                f"{claim.text}: {claim.value}, segundo {src.name} "
                f"({src.pub_date}). \"{claim.excerpt}\""
            )

        if self.conflicts:
            paragraphs.append("\n**Nota editorial:** As fontes consultadas "
                            "apresentam divergencias nos seguintes pontos:")
            for conflict in self.conflicts:
                values_str = "; ".join(
                    f"{v['value']} ({v['source']})" for v in conflict["values"]
                )
                paragraphs.append(f"- {conflict['topic']}: {values_str}")

        return "\n\n".join(paragraphs)

    def _render_technical(self) -> str:
        """Renderiza em formato de lista tecnica."""
        lines = ["# Referencia Tecnica\n"]
        for claim in self.claims:
            src = self.sources[claim.source_id]
            lines.append(
                f"- **{claim.text}**: {claim.value} "
                f"([fonte]({src.url}), {src.pub_date})"
            )
        return "\n".join(lines)


# TESTE
agent = ResearchAgent()

# Registrar fontes
agent.register_source(ResearchSource(
    "sec-10q", "Empresa X 10-Q Q3 2025",
    "https://sec.gov/filing/empresax/10q-2025-q3",
    "filing_regulatorio", "2025-10-15", "primary"
))
agent.register_source(ResearchSource(
    "bloomberg", "Bloomberg Terminal",
    "https://bloomberg.com/quote/EMPX",
    "estimativa_mercado", "2025-10-12", "secondary"
))
agent.register_source(ResearchSource(
    "reuters", "Reuters News Wire",
    "https://reuters.com/article/empx-q3-2025",
    "noticia", "2025-10-16", "secondary"
))

# Adicionar claims
agent.add_claim(
    "Receita Q3 2025", "US$ 4.2B (+23% YoY)", "sec-10q",
    "Revenue increased 23% year-over-year to $4.2B in Q3 2025"
)
agent.add_claim(
    "Receita Q3 2025", "US$ 4.1B (+21% YoY)", "bloomberg",
    "Consensus estimate: $4.1B revenue, 21% growth"
)
agent.add_claim(
    "Lucro liquido Q3 2025", "US$ 890M", "sec-10q",
    "Net income of $890M for the quarter"
)
agent.add_claim(
    "Perspectiva Q4 2025", "Guidance positivo", "reuters",
    "Company raised Q4 guidance citing strong enterprise demand"
)

# Detectar conflitos
conflicts = agent.detect_conflicts()
print(f"Conflitos detectados: {len(conflicts)}")

# Gerar relatorio financeiro
print("\n=== RELATORIO FINANCEIRO ===")
print(agent.generate_report("financial"))

# Gerar como noticia
print("\n=== FORMATO NOTICIA ===")
print(agent.generate_report("news"))
```

### Versao em Go / Go Version

```go
package main

import (
	"fmt"
	"strings"
	"time"
)

// SourceRecord registro de uma fonte consultada.
type SourceRecord struct {
	SourceID        string `json:"source_id"`
	Name            string `json:"name"`
	URL             string `json:"url"`
	DocumentType    string `json:"document_type"`
	PublicationDate string `json:"publication_date"`
	AccessDate      string `json:"access_date"`
	Reliability     string `json:"reliability"`
}

// ProvenancedClaim afirmacao com proveniencia completa.
type ProvenancedClaim struct {
	ClaimText     string            `json:"claim_text"`
	Sources       []SourceRecord    `json:"sources"`
	Excerpts      map[string]string `json:"excerpts"`
	Confidence    string            `json:"confidence"`
	ConflictNotes string            `json:"conflict_notes,omitempty"`
}

// ProvenanceTracker rastreia proveniencia de todas as afirmacoes.
type ProvenanceTracker struct {
	Sources map[string]SourceRecord
	Claims  []ProvenancedClaim
}

func NewProvenanceTracker() *ProvenanceTracker {
	return &ProvenanceTracker{Sources: make(map[string]SourceRecord)}
}

func (pt *ProvenanceTracker) RegisterSource(src SourceRecord) {
	if src.AccessDate == "" {
		src.AccessDate = time.Now().Format("2006-01-02")
	}
	pt.Sources[src.SourceID] = src
}

func (pt *ProvenanceTracker) AddClaim(claimText string, sourceIDs []string, excerpts map[string]string, confidence, conflictNotes string) {
	var sources []SourceRecord
	for _, sid := range sourceIDs {
		if src, ok := pt.Sources[sid]; ok {
			sources = append(sources, src)
		}
	}
	pt.Claims = append(pt.Claims, ProvenancedClaim{
		ClaimText:     claimText,
		Sources:       sources,
		Excerpts:      excerpts,
		Confidence:    confidence,
		ConflictNotes: conflictNotes,
	})
}

// GenerateAppendix gera apendice de fontes para o relatorio.
func (pt *ProvenanceTracker) GenerateAppendix() string {
	var lines []string
	lines = append(lines, "# Apendice: Fontes e Proveniencia\n")
	lines = append(lines, "## Fontes Consultadas\n")

	for sid, src := range pt.Sources {
		lines = append(lines, fmt.Sprintf(
			"- **[%s]** %s — %s (%s). Confiabilidade: %s. Acessado em: %s.",
			sid, src.Name, src.DocumentType, src.PublicationDate, src.Reliability, src.AccessDate,
		))
		if src.URL != "" {
			lines = append(lines, fmt.Sprintf("  URL: %s", src.URL))
		}
	}

	lines = append(lines, "\n## Mapeamento Afirmacao-Fonte\n")
	for i, claim := range pt.Claims {
		var refs []string
		for _, s := range claim.Sources {
			refs = append(refs, fmt.Sprintf("[%s]", s.SourceID))
		}
		lines = append(lines, fmt.Sprintf("%d. \"%s\"", i+1, claim.ClaimText))
		lines = append(lines, fmt.Sprintf("   Fontes: %s | Confianca: %s",
			strings.Join(refs, ", "), claim.Confidence))
		for sid, excerpt := range claim.Excerpts {
			lines = append(lines, fmt.Sprintf("   Trecho [%s]: \"%s\"", sid, excerpt))
		}
		if claim.ConflictNotes != "" {
			lines = append(lines, fmt.Sprintf("   **CONFLITO:** %s", claim.ConflictNotes))
		}
		lines = append(lines, "")
	}

	return strings.Join(lines, "\n")
}

func main() {
	tracker := NewProvenanceTracker()

	tracker.RegisterSource(SourceRecord{
		SourceID: "sec-10q", Name: "Empresa X 10-Q Q3 2025",
		URL: "https://sec.gov/filing/empresax/10q-2025-q3",
		DocumentType: "filing_regulatorio", PublicationDate: "2025-10-15", Reliability: "primary",
	})
	tracker.RegisterSource(SourceRecord{
		SourceID: "bloomberg", Name: "Bloomberg Terminal",
		URL: "https://bloomberg.com/quote/EMPX",
		DocumentType: "estimativa_mercado", PublicationDate: "2025-10-12", Reliability: "secondary",
	})

	tracker.AddClaim("Receita Q3 2025", []string{"sec-10q"},
		map[string]string{"sec-10q": "Revenue increased 23% year-over-year to $4.2B"},
		"confirmed", "")
	tracker.AddClaim("Receita Q3 2025 (estimativa)", []string{"bloomberg"},
		map[string]string{"bloomberg": "Consensus estimate: $4.1B revenue, 21% growth"},
		"conflicting", "Diferenca de 2pp entre filing oficial e estimativa Bloomberg")

	fmt.Println(tracker.GenerateAppendix())
}
```

**Passo 1:** Execute e verifique que o conflito de receita (23% vs 21%) e detectado e anotado.

**Passo 2:** Adicione mais fontes com valores conflitantes e verifique que a explicacao temporal funciona.

**Passo 3:** Compare os formatos de rendering (financial vs news vs technical). Qual e mais adequado para cada stakeholder?

---

### Lab 2: Temporal Awareness em Fontes Conflitantes

**Objetivo:** Implementar logica que distingue conflitos reais de evolucoes temporais.

```python
from datetime import datetime, timedelta

def classify_discrepancy(claims_with_dates: List[dict]) -> dict:
    """
    EXERCICIO: Classifique discrepancias entre fontes.

    Categorias:
    1. EVOLUCAO_TEMPORAL: Datas diferentes explicam a diferenca
    2. METODOLOGIA_DIFERENTE: Mesma data, fontes de tipos diferentes
    3. CONFLITO_REAL: Mesma data, mesmo tipo de fonte, valores diferentes
    4. DESATUALIZADO: Uma fonte e significativamente mais antiga

    Regras:
    - Diferenca > 90 dias entre fontes = possivel desatualizacao
    - Mesma semana + mesmo tipo = conflito real
    - Mesma semana + tipos diferentes = metodologia
    - Semanas diferentes = evolucao temporal
    """
    # Ordenar por data
    sorted_claims = sorted(claims_with_dates, key=lambda c: c["date"])

    first_date = datetime.strptime(sorted_claims[0]["date"], "%Y-%m-%d")
    last_date = datetime.strptime(sorted_claims[-1]["date"], "%Y-%m-%d")
    date_diff = (last_date - first_date).days

    types = set(c["source_type"] for c in sorted_claims)

    if date_diff > 90:
        return {
            "classification": "DESATUALIZADO",
            "explanation": f"Diferenca de {date_diff} dias entre fontes. "
                          f"A fonte mais antiga pode estar desatualizada.",
            "recommendation": "Priorizar fonte mais recente, mas manter ambas com datas."
        }
    elif date_diff > 7:
        return {
            "classification": "EVOLUCAO_TEMPORAL",
            "explanation": f"Diferenca de {date_diff} dias entre fontes. "
                          f"Valores podem refletir mudancas reais no periodo.",
            "recommendation": "Apresentar ambos valores com datas para mostrar evolucao."
        }
    elif len(types) > 1:
        return {
            "classification": "METODOLOGIA_DIFERENTE",
            "explanation": f"Fontes de tipos diferentes ({', '.join(types)}) "
                          f"na mesma semana. Metodologias distintas.",
            "recommendation": "Apresentar ambos com tipo de fonte para contexto."
        }
    else:
        return {
            "classification": "CONFLITO_REAL",
            "explanation": f"Fontes do mesmo tipo e periodo com valores divergentes.",
            "recommendation": "Destacar conflito. Requer verificacao adicional."
        }


# TESTE
test_cases = [
    {
        "name": "Evolucao temporal",
        "claims": [
            {"value": "4.2%", "date": "2025-01-15", "source_type": "government"},
            {"value": "4.8%", "date": "2025-03-15", "source_type": "government"},
        ]
    },
    {
        "name": "Metodologia diferente",
        "claims": [
            {"value": "78%", "date": "2025-03-10", "source_type": "government"},
            {"value": "75%", "date": "2025-03-12", "source_type": "research"},
        ]
    },
    {
        "name": "Conflito real",
        "claims": [
            {"value": "$4.2B", "date": "2025-10-15", "source_type": "filing"},
            {"value": "$3.9B", "date": "2025-10-16", "source_type": "filing"},
        ]
    },
    {
        "name": "Fonte desatualizada",
        "claims": [
            {"value": "120k", "date": "2024-06-01", "source_type": "report"},
            {"value": "145k", "date": "2025-03-15", "source_type": "report"},
        ]
    },
]

for tc in test_cases:
    result = classify_discrepancy(tc["claims"])
    print(f"\n=== {tc['name']} ===")
    print(f"Classificacao: {result['classification']}")
    print(f"Explicacao: {result['explanation']}")
    print(f"Recomendacao: {result['recommendation']}")
```

### Versao em Go / Go Version

```go
package main

import (
	"fmt"
	"sort"
	"strings"
	"time"
)

// ClaimWithDate representa uma afirmacao com data e tipo de fonte.
type ClaimWithDate struct {
	Value      string `json:"value"`
	Date       string `json:"date"`
	SourceType string `json:"source_type"`
}

// DiscrepancyResult resultado da classificacao de discrepancia.
type DiscrepancyResult struct {
	Classification string `json:"classification"`
	Explanation    string `json:"explanation"`
	Recommendation string `json:"recommendation"`
}

// ClassifyDiscrepancy classifica discrepancias entre fontes.
func ClassifyDiscrepancy(claims []ClaimWithDate) DiscrepancyResult {
	sort.Slice(claims, func(i, j int) bool { return claims[i].Date < claims[j].Date })

	firstDate, _ := time.Parse("2006-01-02", claims[0].Date)
	lastDate, _ := time.Parse("2006-01-02", claims[len(claims)-1].Date)
	dateDiff := int(lastDate.Sub(firstDate).Hours() / 24)

	types := make(map[string]bool)
	for _, c := range claims {
		types[c.SourceType] = true
	}

	switch {
	case dateDiff > 90:
		return DiscrepancyResult{
			Classification: "DESATUALIZADO",
			Explanation:    fmt.Sprintf("Diferenca de %d dias entre fontes. A fonte mais antiga pode estar desatualizada.", dateDiff),
			Recommendation: "Priorizar fonte mais recente, mas manter ambas com datas.",
		}
	case dateDiff > 7:
		return DiscrepancyResult{
			Classification: "EVOLUCAO_TEMPORAL",
			Explanation:    fmt.Sprintf("Diferenca de %d dias entre fontes. Valores podem refletir mudancas reais.", dateDiff),
			Recommendation: "Apresentar ambos valores com datas para mostrar evolucao.",
		}
	case len(types) > 1:
		var typeNames []string
		for t := range types { typeNames = append(typeNames, t) }
		return DiscrepancyResult{
			Classification: "METODOLOGIA_DIFERENTE",
			Explanation:    fmt.Sprintf("Fontes de tipos diferentes (%s) na mesma semana.", strings.Join(typeNames, ", ")),
			Recommendation: "Apresentar ambos com tipo de fonte para contexto.",
		}
	default:
		return DiscrepancyResult{
			Classification: "CONFLITO_REAL",
			Explanation:    "Fontes do mesmo tipo e periodo com valores divergentes.",
			Recommendation: "Destacar conflito. Requer verificacao adicional.",
		}
	}
}

func main() {
	testCases := []struct {
		Name   string
		Claims []ClaimWithDate
	}{
		{"Evolucao temporal", []ClaimWithDate{
			{"4.2%", "2025-01-15", "government"},
			{"4.8%", "2025-03-15", "government"},
		}},
		{"Metodologia diferente", []ClaimWithDate{
			{"78%", "2025-03-10", "government"},
			{"75%", "2025-03-12", "research"},
		}},
		{"Conflito real", []ClaimWithDate{
			{"$4.2B", "2025-10-15", "filing"},
			{"$3.9B", "2025-10-16", "filing"},
		}},
		{"Fonte desatualizada", []ClaimWithDate{
			{"120k", "2024-06-01", "report"},
			{"145k", "2025-03-15", "report"},
		}},
	}

	for _, tc := range testCases {
		result := ClassifyDiscrepancy(tc.Claims)
		fmt.Printf("\n=== %s ===\n", tc.Name)
		fmt.Printf("Classificacao: %s\nExplicacao: %s\nRecomendacao: %s\n",
			result.Classification, result.Explanation, result.Recommendation)
	}
}
```

**Passo 1:** Execute e valide que cada cenario e classificado corretamente.

**Passo 2:** Adicione cenarios edge: fontes do mesmo dia com tipos diferentes. Como classificar?

**Passo 3:** Integre com o Lab 1 — quando `detect_conflicts()` encontra um conflito, classifique-o automaticamente.

---

### Lab 3: Rendering por Tipo de Conteudo

**Objetivo:** Implementar formatacao adaptativa baseada no tipo de conteudo e audiencia.

```python
def render_for_audience(claims: list, audience: str, content_type: str) -> str:
    """
    EXERCICIO: Renderize os claims para diferentes audiencias e tipos de conteudo.

    Audiencias:
    - "executive": Resumo com pontos-chave, tabelas financeiras
    - "analyst": Detalhes completos, todas as fontes, conflitos
    - "journalist": Prosa com citacoes, narrativa
    - "developer": Lista tecnica com links e versoes

    Content types:
    - "financial": Tabelas com numeros e fontes
    - "news": Prosa com atribuicao
    - "technical": Listas com referencia
    """
    # TODO: Implemente rendering adaptativo
    # Dica: A combinacao audience + content_type define o formato

    if audience == "executive" and content_type == "financial":
        # Tabela resumida, apenas metricas-chave
        # Conflitos em nota de rodape
        pass

    elif audience == "analyst" and content_type == "financial":
        # Tabela completa com TODAS as fontes
        # Conflitos detalhados com excerpts
        # Apendice de metodologia
        pass

    elif audience == "journalist" and content_type == "news":
        # Prosa com citacoes inline
        # "Segundo a Reuters (16/10), ..."
        pass

    elif audience == "developer" and content_type == "technical":
        # Lista com links
        # - **API Rate Limit**: 1000 req/min ([docs](url), v2.3)
        pass

    return "TODO: Implementar"


# TESTE
sample_claims = [
    {"metric": "Receita Q3", "value": "$4.2B", "source": "SEC Filing",
     "date": "2025-10-15", "url": "https://sec.gov/...", "excerpt": "Revenue $4.2B"},
    {"metric": "Receita Q3", "value": "$4.1B", "source": "Bloomberg",
     "date": "2025-10-12", "url": "https://bloomberg.com/...",
     "excerpt": "Consensus $4.1B", "conflict": True},
    {"metric": "Lucro Liquido", "value": "$890M", "source": "SEC Filing",
     "date": "2025-10-15", "url": "https://sec.gov/...", "excerpt": "Net income $890M"},
]

for audience in ["executive", "analyst", "journalist"]:
    print(f"\n=== Para {audience.upper()} ===")
    print(render_for_audience(sample_claims, audience, "financial"))
```

---

## Questoes de Simulado

### Questao 1

Um agente de pesquisa encontra duas fontes com dados conflitantes: o 10-Q da SEC reporta receita de $4.2B e a Bloomberg estima $4.1B. Qual e a abordagem correta?

A) Usar o valor do 10-Q porque filings regulatorios sao mais confiaveis que estimativas de mercado.

B) Calcular a media dos dois valores ($4.15B) como melhor estimativa.

C) Anotar ambos os valores com suas respectivas fontes, datas e tipos, explicando a discrepancia provavel (estimativa vs filing oficial).

D) Omitir o dado de receita do relatorio ate que as fontes concordem.

<details>
<summary>Resposta</summary>

**C)** Anotar ambos. O usuario precisa saber que ha discrepancia E entender por que (estimativa pre-filing vs dado auditado). O usuario decide qual usar baseado no contexto.

**Por que as outras estao erradas:**
- **A)** Usar apenas o 10-Q sem mencionar a Bloomberg esconde a discrepancia. O usuario nao sabe que existia uma estimativa diferente. Se a Bloomberg estiver correta em outro cenario, o usuario nao tera contexto.
- **B)** Media de fontes diferentes nao tem significado. $4.15B nao existe em nenhuma fonte e nao pode ser citado.
- **D)** Omitir dados porque fontes discordam e supressao. O usuario recebe menos informacao, nao mais.

</details>

---

### Questao 2

Qual e o formato minimo de proveniencia que um agente deve manter para cada afirmacao em um relatorio?

A) Nome da fonte e URL.

B) Afirmacao, URL da fonte, nome do documento, trecho/excerpt que sustenta a afirmacao, e data de publicacao.

C) Afirmacao e score de confianca do modelo.

D) Lista de todas as fontes consultadas, sem vinculacao especifica a cada afirmacao.

<details>
<summary>Resposta</summary>

**B)** Os 5 elementos minimos: claim, URL, nome do documento, excerpt, e data. Juntos permitem verificacao independente, rastreabilidade e contexto temporal.

**Por que as outras estao erradas:**
- **A)** Nome e URL sem excerpt e data nao permitem verificar QUAL parte da fonte sustenta a afirmacao, nem avaliar se os dados sao recentes.
- **C)** Score de confianca do modelo nao e proveniencia — e auto-avaliacao (Modulo 29: nao confiavel sem calibracao).
- **D)** Lista generica de fontes sem vincular a afirmacoes especificas e inutil — o usuario nao sabe qual fonte sustenta qual claim.

</details>

---

### Questao 3

Um relatorio contém dados financeiros, noticias de mercado e especificacoes tecnicas de API. Qual e a melhor estrategia de apresentacao?

A) Padronizar tudo em formato de tabela para consistencia visual.

B) Padronizar tudo em formato de prosa para fluidez de leitura.

C) Adaptar o formato por tipo de conteudo: tabelas para financeiro, prosa com citacoes para noticias, listas com links para tecnico.

D) Apresentar tudo em JSON estruturado para que o usuario faca sua propria formatacao.

<details>
<summary>Resposta</summary>

**C)** Formato adaptado por tipo de conteudo. Dados financeiros sao melhor comparados em tabelas. Noticias fluem melhor em prosa com atribuicao. Referencia tecnica e mais util em listas com links.

**Por que as outras estao erradas:**
- **A)** Noticias em tabela perdem narrativa e contexto. Formato unico nao serve todos os tipos.
- **B)** Dados financeiros em prosa dificultam comparacao numerica. Tabelas sao superiores para numeros.
- **D)** JSON bruto nao e legivel para a maioria dos stakeholders. O agente deve formatar para o usuario, nao delegar a formatacao.

</details>

---

## Checkpoint Feynman

Antes de avancar, responda SEM consultar o material:

1. **O que e um claim-source mapping e quais sao seus 5 elementos minimos?** De um exemplo completo para a afirmacao "PIB cresceu 3.2% em 2025".

2. **Por que o agente nao deve selecionar UMA fonte quando ha conflito?** O que ele deve fazer em vez disso?

3. **Explique como temporal awareness resolve conflitos aparentes.** De um exemplo onde "discordancia" entre fontes e na verdade evolucao temporal.

4. **Por que dados financeiros devem ser apresentados em tabelas e noticias em prosa?** De um exemplo onde o formato errado prejudica a compreensao.

5. **Use a analogia do jornalista** para explicar proveniencia de informacao a um gerente que acha que "citar fontes e perda de tempo".

<details>
<summary>Gabarito resumido</summary>

1. Mapeamento entre afirmacao e fonte. Elementos: (1) claim: "PIB cresceu 3.2%", (2) URL: ibge.gov.br/pib-2025, (3) nome do doc: "Contas Nacionais Trimestrais Q4 2025", (4) excerpt: "O PIB real cresceu 3.2% em relacao ao ano anterior", (5) data: 2026-02-15.

2. Selecionar uma fonte descarta informacao. O usuario nao sabe que havia discrepancia. O agente deve anotar AMBAS com contexto (tipo de fonte, data, metodologia) para que o usuario decida.

3. Fonte A (jan/25): inflacao 4.2%. Fonte B (mar/25): inflacao 4.8%. Sem datas parece contradicao. Com datas: a inflacao subiu 0.6pp em 2 meses — evolucao, nao erro.

4. Tabelas facilitam comparacao numerica (receita lado a lado com fonte e data). Prosa facilita narrativa (contexto de porque a acao subiu). Receita em prosa: "a receita de 4.2 bilhoes segundo a SEC compara com 4.1 bilhoes da Bloomberg" — dificil comparar. Em tabela: imediato.

5. O jornalista que nao cita fontes publica "a taxa de vacinacao e 80%". Quando o leitor questiona, ele nao sabe de onde veio. Se a fonte era um estudo de 2020, o dado e irrelevante. Proveniencia permite que o leitor (e o editor, e o advogado) verifique e confie.

</details>
