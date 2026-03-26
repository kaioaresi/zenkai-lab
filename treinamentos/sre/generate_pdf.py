#!/usr/bin/env python3
"""
Gera PDF do treinamento SRE a partir dos arquivos markdown.
Uso: python3 generate_pdf.py
Saída: /home/aresi/projetos/zenkai-lab/sre-mastery-treinamento.pdf
"""

import os
import markdown
from pathlib import Path
from weasyprint import HTML, CSS

BASE_DIR = Path(__file__).parent / "sre-mastery"
OUTPUT_PDF = Path("/home/aresi/projetos/zenkai-lab/sre-mastery-treinamento.pdf")

# Ordem exata dos arquivos no PDF
FILE_ORDER = [
    "README.md",
    "PLANO-TREINAMENTO.md",
    # Fase 01
    "fase-01-fundacao-sli-slo/README.md",
    "fase-01-fundacao-sli-slo/labs/lab_01_ambiente.md",
    "fase-01-fundacao-sli-slo/labs/lab_02_sli_promql.md",
    "fase-01-fundacao-sli-slo/labs/lab_03_error_budget_alert.md",
    "fase-01-fundacao-sli-slo/exercicios/ex_01_definir_slo.md",
    "fase-01-fundacao-sli-slo/exercicios/ex_02_multi_burn_rate.md",
    "fase-01-fundacao-sli-slo/exercicios/ex_03_projeto_fase.md",
    # Fase 02
    "fase-02-monitoring-alerting/README.md",
    "fase-02-monitoring-alerting/labs/lab_01_four_signals.md",
    "fase-02-monitoring-alerting/labs/lab_02_alertas_acionaveis.md",
    "fase-02-monitoring-alerting/exercicios/ex_01_dashboard_signals.md",
    "fase-02-monitoring-alerting/exercicios/ex_02_debug_alertas_broken.md",
    "fase-02-monitoring-alerting/exercicios/ex_03_projeto_fase.md",
    # Fase 03
    "fase-03-incident-postmortem/README.md",
    "fase-03-incident-postmortem/labs/lab_01_incident_simulation.md",
    "fase-03-incident-postmortem/labs/lab_02_postmortem_template.md",
    "fase-03-incident-postmortem/exercicios/ex_01_runbook.md",
    "fase-03-incident-postmortem/exercicios/ex_02_postmortem_review.md",
    "fase-03-incident-postmortem/exercicios/ex_03_projeto_fase.md",
    # Fase 04
    "fase-04-toil-chaos/README.md",
    "fase-04-toil-chaos/labs/lab_01_toil_automation.md",
    "fase-04-toil-chaos/labs/lab_02_chaos_engineering.md",
    "fase-04-toil-chaos/exercicios/ex_01_automacao_toil.md",
    "fase-04-toil-chaos/exercicios/ex_02_load_test.md",
    "fase-04-toil-chaos/exercicios/ex_03_projeto_final.md",
]

CSS_STYLE = """
@import url('https://fonts.googleapis.com/css2?family=Inter:wght@400;600;700&family=JetBrains+Mono:wght@400;600&display=swap');

:root {
    --primary: #0f172a;
    --accent: #3b82f6;
    --accent-dark: #1d4ed8;
    --success: #10b981;
    --warning: #f59e0b;
    --danger: #ef4444;
    --surface: #f8fafc;
    --border: #e2e8f0;
    --text: #1e293b;
    --text-muted: #64748b;
    --code-bg: #1e293b;
    --code-text: #e2e8f0;
}

@page {
    size: A4;
    margin: 2cm 2.2cm 2.5cm 2.2cm;
    @bottom-center {
        content: counter(page) " / " counter(pages);
        font-family: 'Inter', sans-serif;
        font-size: 9pt;
        color: var(--text-muted);
    }
    @top-right {
        content: "SRE Mastery";
        font-family: 'Inter', sans-serif;
        font-size: 9pt;
        color: var(--text-muted);
    }
}

@page :first {
    @top-right { content: ""; }
    @bottom-center { content: ""; }
}

* {
    box-sizing: border-box;
}

body {
    font-family: 'Inter', -apple-system, BlinkMacSystemFont, 'Segoe UI', sans-serif;
    font-size: 10.5pt;
    line-height: 1.65;
    color: var(--text);
    background: white;
}

/* ── Cover Page ────────────────────────────────────────────── */
.cover {
    page: cover;
    height: 100vh;
    display: flex;
    flex-direction: column;
    align-items: center;
    justify-content: center;
    text-align: center;
    background: linear-gradient(135deg, #0f172a 0%, #1e3a5f 60%, #1d4ed8 100%);
    color: white;
    margin: -2cm -2.2cm;
    padding: 4cm 3cm;
}

@page cover {
    margin: 0;
    @bottom-center { content: ""; }
    @top-right { content: ""; }
}

.cover-ascii {
    font-family: 'JetBrains Mono', 'Courier New', monospace;
    font-size: 7pt;
    line-height: 1.2;
    color: #93c5fd;
    margin-bottom: 2.5cm;
    white-space: pre;
}

.cover-title {
    font-size: 32pt;
    font-weight: 700;
    letter-spacing: -0.5px;
    margin: 0 0 0.3cm 0;
    color: white;
}

.cover-subtitle {
    font-size: 14pt;
    font-weight: 400;
    color: #93c5fd;
    margin: 0 0 1.5cm 0;
}

.cover-divider {
    width: 6cm;
    height: 2px;
    background: linear-gradient(to right, transparent, #3b82f6, transparent);
    margin: 0.8cm auto;
}

.cover-meta {
    font-size: 10pt;
    color: #cbd5e1;
    line-height: 2;
}

.cover-tag {
    display: inline-block;
    background: rgba(59, 130, 246, 0.25);
    border: 1px solid rgba(59, 130, 246, 0.5);
    color: #93c5fd;
    padding: 4px 14px;
    border-radius: 20px;
    font-size: 9pt;
    margin: 4px;
}

/* ── Page breaks ───────────────────────────────────────────── */
.page-break {
    page-break-after: always;
}

.section-cover {
    page-break-before: always;
    page-break-after: always;
    padding: 3cm 0;
    border-left: 6px solid var(--accent);
    padding-left: 1cm;
    margin: 2cm 0;
}

.section-cover h2 {
    font-size: 24pt;
    color: var(--primary);
    margin: 0 0 0.3cm 0;
    font-weight: 700;
}

.section-cover .phase-num {
    font-size: 11pt;
    color: var(--accent);
    font-weight: 600;
    text-transform: uppercase;
    letter-spacing: 1px;
    margin-bottom: 0.2cm;
}

.section-cover .phase-desc {
    font-size: 11pt;
    color: var(--text-muted);
}

/* ── Typography ────────────────────────────────────────────── */
h1 {
    font-size: 20pt;
    font-weight: 700;
    color: var(--primary);
    margin: 0 0 0.4cm 0;
    padding-bottom: 0.2cm;
    border-bottom: 2px solid var(--accent);
    page-break-after: avoid;
    line-height: 1.3;
}

h2 {
    font-size: 15pt;
    font-weight: 600;
    color: var(--primary);
    margin: 0.8cm 0 0.3cm 0;
    padding-bottom: 0.15cm;
    border-bottom: 1px solid var(--border);
    page-break-after: avoid;
}

h3 {
    font-size: 12pt;
    font-weight: 600;
    color: var(--accent-dark);
    margin: 0.6cm 0 0.2cm 0;
    page-break-after: avoid;
}

h4 {
    font-size: 10.5pt;
    font-weight: 600;
    color: var(--text);
    margin: 0.4cm 0 0.15cm 0;
    page-break-after: avoid;
}

p {
    margin: 0 0 0.4cm 0;
    orphans: 3;
    widows: 3;
}

/* ── Code blocks ───────────────────────────────────────────── */
pre {
    background: var(--code-bg);
    color: var(--code-text);
    border-radius: 6px;
    padding: 0.4cm 0.5cm;
    margin: 0.3cm 0 0.5cm 0;
    overflow-x: auto;
    page-break-inside: avoid;
    font-family: 'JetBrains Mono', 'Courier New', monospace;
    font-size: 8.5pt;
    line-height: 1.5;
    border-left: 3px solid var(--accent);
}

code {
    font-family: 'JetBrains Mono', 'Courier New', monospace;
    font-size: 8.5pt;
    background: #f1f5f9;
    color: #be185d;
    padding: 1px 5px;
    border-radius: 3px;
}

pre code {
    background: transparent;
    color: var(--code-text);
    padding: 0;
    border-radius: 0;
    font-size: inherit;
}

/* ── Tables ────────────────────────────────────────────────── */
table {
    width: 100%;
    border-collapse: collapse;
    margin: 0.3cm 0 0.5cm 0;
    font-size: 9.5pt;
    page-break-inside: avoid;
}

thead tr {
    background: var(--primary);
    color: white;
}

thead th {
    padding: 0.2cm 0.3cm;
    text-align: left;
    font-weight: 600;
    font-size: 9pt;
    letter-spacing: 0.3px;
}

tbody tr:nth-child(even) {
    background: var(--surface);
}

tbody tr:hover {
    background: #eff6ff;
}

td {
    padding: 0.18cm 0.3cm;
    border-bottom: 1px solid var(--border);
    vertical-align: top;
}

/* ── Lists ─────────────────────────────────────────────────── */
ul, ol {
    margin: 0 0 0.4cm 0;
    padding-left: 1.2cm;
}

li {
    margin-bottom: 0.1cm;
    line-height: 1.6;
}

li > ul, li > ol {
    margin-top: 0.1cm;
    margin-bottom: 0;
}

/* ── Blockquotes ───────────────────────────────────────────── */
blockquote {
    border-left: 4px solid var(--accent);
    background: #eff6ff;
    margin: 0.3cm 0 0.5cm 0;
    padding: 0.3cm 0.5cm;
    border-radius: 0 6px 6px 0;
    color: var(--text);
    font-style: italic;
    page-break-inside: avoid;
}

blockquote p {
    margin: 0;
}

/* ── Callout boxes ─────────────────────────────────────────── */
.callout-tip {
    background: #f0fdf4;
    border-left: 4px solid var(--success);
    padding: 0.3cm 0.5cm;
    border-radius: 0 6px 6px 0;
    margin: 0.3cm 0;
    page-break-inside: avoid;
}

.callout-warning {
    background: #fffbeb;
    border-left: 4px solid var(--warning);
    padding: 0.3cm 0.5cm;
    border-radius: 0 6px 6px 0;
    margin: 0.3cm 0;
    page-break-inside: avoid;
}

/* ── Checklist ─────────────────────────────────────────────── */
input[type="checkbox"] {
    appearance: none;
    -webkit-appearance: none;
    width: 12px;
    height: 12px;
    border: 2px solid var(--border);
    border-radius: 3px;
    display: inline-block;
    margin-right: 6px;
    vertical-align: middle;
    position: relative;
    top: -1px;
}

input[type="checkbox"]:checked {
    background: var(--accent);
    border-color: var(--accent);
}

/* ── Details/Summary ───────────────────────────────────────── */
details {
    background: var(--surface);
    border: 1px solid var(--border);
    border-radius: 6px;
    padding: 0.3cm 0.5cm;
    margin: 0.3cm 0;
}

summary {
    font-weight: 600;
    cursor: pointer;
    color: var(--accent-dark);
}

/* ── Separators ────────────────────────────────────────────── */
hr {
    border: none;
    border-top: 1px solid var(--border);
    margin: 0.6cm 0;
}

/* ── Links ─────────────────────────────────────────────────── */
a {
    color: var(--accent);
    text-decoration: none;
}

/* ── File section separators ───────────────────────────────── */
.file-separator {
    page-break-before: always;
    margin-bottom: 0.5cm;
}

.file-separator:first-child {
    page-break-before: avoid;
}

.file-label {
    font-family: 'JetBrains Mono', monospace;
    font-size: 8pt;
    color: var(--text-muted);
    background: var(--surface);
    border: 1px solid var(--border);
    padding: 2px 8px;
    border-radius: 4px;
    display: inline-block;
    margin-bottom: 0.4cm;
}
"""


def build_cover_html() -> str:
    return """
<div class="cover">
    <div class="cover-ascii">  ____  ____  _____   __  __           _
 / ___||  _ \\| ____| |  \\/  | __ _ ___| |_ ___ _ __ _   _
 \\___ \\| |_) |  _|   | |\\/| |/ _` / __| __/ _ \\ '__| | | |
  ___) |  _ &lt;| |___  | |  | | (_| \\__ \\ ||  __/ |  | |_| |
 |____/|_| \\_\\_____| |_|  |_|\\__,_|___/\\__\\___|_|   \\__, |
                                                      |___/</div>
    <div class="cover-title">SRE Mastery</div>
    <div class="cover-subtitle">Engenharia de Confiabilidade em Produção</div>
    <div class="cover-divider"></div>
    <div class="cover-meta">
        <div>4 Fases &nbsp;·&nbsp; 9 Labs &nbsp;·&nbsp; 12 Exercícios &nbsp;·&nbsp; 2 Projetos de Fase &nbsp;·&nbsp; 1 Projeto Final</div>
        <div style="margin-top: 0.4cm;">
            <span class="cover-tag">Prometheus</span>
            <span class="cover-tag">Grafana</span>
            <span class="cover-tag">Alertmanager</span>
            <span class="cover-tag">k6</span>
            <span class="cover-tag">Toxiproxy</span>
        </div>
        <div style="margin-top: 0.6cm; font-size: 9pt; color: #94a3b8;">
            Fontes primárias: Google SRE Book &amp; SRE Workbook &nbsp;·&nbsp; 70% prática / 30% teoria
        </div>
    </div>
</div>
<div class="page-break"></div>
"""


def get_phase_label(filepath: str) -> str | None:
    """Retorna label de fase para arquivos README de fase."""
    labels = {
        "fase-01-fundacao-sli-slo/README.md": ("Fase 01", "Fundação: SLI / SLO / Error Budget"),
        "fase-02-monitoring-alerting/README.md": ("Fase 02", "Monitoring & Alerting"),
        "fase-03-incident-postmortem/README.md": ("Fase 03", "Incident Management & Postmortem"),
        "fase-04-toil-chaos/README.md": ("Fase 04", "Toil, Automação & Chaos Engineering"),
    }
    return labels.get(filepath)


def md_to_html(text: str) -> str:
    """Converte markdown para HTML com extensões úteis."""
    md = markdown.Markdown(extensions=[
        "fenced_code",
        "tables",
        "toc",
        "nl2br",
        "sane_lists",
        "md_in_html",
    ])
    return md.convert(text)


def build_html() -> str:
    sections = []

    for i, rel_path in enumerate(FILE_ORDER):
        filepath = BASE_DIR / rel_path
        if not filepath.exists():
            print(f"  ⚠ Arquivo não encontrado: {rel_path}")
            continue

        content = filepath.read_text(encoding="utf-8")

        # Capa de seção para READMEs de fase
        phase_info = get_phase_label(rel_path)
        separator_class = "file-separator" if i > 0 else ""

        section_html = f'<div class="{separator_class}">\n'

        if phase_info:
            phase_num, phase_title = phase_info
            section_html += f"""
<div class="section-cover">
    <div class="phase-num">{phase_num}</div>
    <h2>{phase_title}</h2>
</div>
"""

        # Label do arquivo (exceto README principal)
        if rel_path not in ("README.md", "PLANO-TREINAMENTO.md") and not rel_path.endswith("/README.md"):
            label = rel_path.split("/")[-1].replace(".md", "")
            section_html += f'<div class="file-label">📄 {label}</div>\n'

        section_html += md_to_html(content)
        section_html += "\n</div>\n"

        sections.append(section_html)
        print(f"  ✓ {rel_path}")

    body = "\n".join(sections)

    return f"""<!DOCTYPE html>
<html lang="pt-BR">
<head>
<meta charset="UTF-8">
<meta name="viewport" content="width=device-width, initial-scale=1">
<title>SRE Mastery — Engenharia de Confiabilidade em Produção</title>
</head>
<body>
{build_cover_html()}
{body}
</body>
</html>"""


def main():
    print("Gerando PDF do treinamento SRE...")
    print(f"  Fonte: {BASE_DIR}")
    print(f"  Destino: {OUTPUT_PDF}")
    print()

    html_content = build_html()

    # Salvar HTML intermediário para debug (opcional)
    html_path = OUTPUT_PDF.with_suffix(".html")
    html_path.write_text(html_content, encoding="utf-8")
    print(f"\n  HTML intermediário salvo em: {html_path}")

    print("\nConvertendo HTML → PDF (pode levar alguns segundos)...")
    css = CSS(string=CSS_STYLE)
    html = HTML(string=html_content, base_url=str(BASE_DIR))
    html.write_pdf(str(OUTPUT_PDF), stylesheets=[css])

    size_mb = OUTPUT_PDF.stat().st_size / (1024 * 1024)
    print(f"\n✅ PDF gerado: {OUTPUT_PDF}")
    print(f"   Tamanho: {size_mb:.1f} MB")
    print(f"   Arquivos processados: {len(FILE_ORDER)}")


if __name__ == "__main__":
    main()
