#!/usr/bin/env python3
"""
Gera PDF do treinamento System Design a partir dos arquivos markdown.
Uso: python3 generate_pdf.py
Saida: /home/aresi/projetos/zenkai-lab/pdfs/system-design-treinamento.pdf
"""

import markdown
import re
from pathlib import Path
from weasyprint import HTML, CSS

BASE_DIR = Path(__file__).parent
OUTPUT_PDF = Path("/home/aresi/projetos/zenkai-lab/pdfs/system-design-treinamento.pdf")

# Ordem exata dos arquivos no PDF
FILE_ORDER = [
    "README.md",
    "REFERENCIAS.md",
    # Fase 00
    "fase-00-fundamentos-7-pilares/README.md",
    # Fase 01
    "fase-01-comunicacao/README.md",
    # Fase 02
    "fase-02-consistencia/README.md",
    # Fase 03
    "fase-03-disponibilidade-confiabilidade-tolerancia-falhas/README.md",
    # Fase 04
    "fase-04-escalabilidade/README.md",
    # Fase 05
    "fase-05-trade-offs-manutenibilidade/README.md",
    # Fase 06
    "fase-06-performance-cache/README.md",
    # Fase 07
    "fase-07-distribuicao-global/README.md",
    # Fase 08
    "fase-08-seguranca-fronteiras-confianca/README.md",
    # Fase 09
    "fase-09-observabilidade-operacao/README.md",
    # Guia de Entrevista
    "guia-entrevista-staff/README.md",
    # Desafio Final
    "desafio-final/README.md",
]

LOCAL_PDF_PATH_RE = re.compile(
    r"(?P<path>(?:~|/home/[A-Za-z0-9_.-]+)[^`\s|)]*/(?P<filename>[^/`\s|)]+\.pdf))"
)

CSS_STYLE = """
@import url('https://fonts.googleapis.com/css2?family=Inter:wght@400;600;700&family=JetBrains+Mono:wght@400;600&display=swap');

:root {
    --primary: #0f172a;
    --accent: #10b981;
    --accent-dark: #059669;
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
        content: "System Design on AWS";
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

/* -- Cover Page ------------------------------------------- */
.cover {
    page: cover;
    height: 100vh;
    display: flex;
    flex-direction: column;
    align-items: center;
    justify-content: center;
    text-align: center;
    background: linear-gradient(135deg, #0f172a 0%, #064e3b 60%, #059669 100%);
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
    color: #6ee7b7;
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
    color: #6ee7b7;
    margin: 0 0 1.5cm 0;
}

.cover-divider {
    width: 6cm;
    height: 2px;
    background: linear-gradient(to right, transparent, #10b981, transparent);
    margin: 0.8cm auto;
}

.cover-meta {
    font-size: 10pt;
    color: #cbd5e1;
    line-height: 2;
}

.cover-tag {
    display: inline-block;
    background: rgba(16, 185, 129, 0.25);
    border: 1px solid rgba(16, 185, 129, 0.5);
    color: #6ee7b7;
    padding: 4px 14px;
    border-radius: 20px;
    font-size: 9pt;
    margin: 4px;
}

/* -- Page breaks ------------------------------------------ */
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

/* -- Typography ------------------------------------------- */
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

/* -- Code blocks ------------------------------------------ */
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

/* -- Tables ----------------------------------------------- */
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
    background: #ecfdf5;
}

td {
    padding: 0.18cm 0.3cm;
    border-bottom: 1px solid var(--border);
    vertical-align: top;
}

/* -- Lists ------------------------------------------------ */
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

/* -- Blockquotes ------------------------------------------ */
blockquote {
    border-left: 4px solid var(--accent);
    background: #ecfdf5;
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

/* -- Callout boxes ---------------------------------------- */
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

/* -- Checklist -------------------------------------------- */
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

/* -- Details/Summary -------------------------------------- */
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

/* -- Separators ------------------------------------------- */
hr {
    border: none;
    border-top: 1px solid var(--border);
    margin: 0.6cm 0;
}

/* -- Links ------------------------------------------------ */
a {
    color: var(--accent);
    text-decoration: none;
}

/* -- Images ----------------------------------------------- */
img {
    display: block;
    max-width: 100%;
    height: auto;
    margin: 0.35cm auto 0.55cm auto;
    border: 1px solid var(--border);
    border-radius: 10px;
    background: white;
    page-break-inside: avoid;
}

/* -- File section separators ------------------------------ */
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
    <div class="cover-ascii">  ____            _                     ____            _
 / ___| _   _ ___| |_ ___ _ __ ___     |  _ \\  ___  ___(_) __ _ _ __
 \\___ \\| | | / __| __/ _ \\ '_ ` _ \\    | | | |/ _ \\/ __| |/ _` | '_ \\
  ___) | |_| \\__ \\ ||  __/ | | | | |   | |_| |  __/\\__ \\ | (_| | | | |
 |____/ \\__, |___/\\__\\___|_| |_| |_|   |____/ \\___||___/_|\\__, |_| |_|
        |___/                                               |___/</div>
    <div class="cover-title">System Design on AWS</div>
    <div class="cover-subtitle">De Zero a Arquiteto de Sistemas Distribuidos</div>
    <div class="cover-divider"></div>
    <div class="cover-meta">
        <div>10 Fases &nbsp;&middot;&nbsp; 14 Labs &nbsp;&middot;&nbsp; Guia de Entrevista Staff &nbsp;&middot;&nbsp; 1 Desafio Final</div>
        <div style="margin-top: 0.4cm;">
            <span class="cover-tag">AWS</span>
            <span class="cover-tag">Docker</span>
            <span class="cover-tag">Redis</span>
            <span class="cover-tag">Nginx</span>
            <span class="cover-tag">Python</span>
            <span class="cover-tag">Go</span>
        </div>
        <div style="margin-top: 0.6cm; font-size: 9pt; color: #94a3b8;">
            Baseado em: System Design on AWS (O'Reilly, 2025) &nbsp;&middot;&nbsp; 70% pratica / 30% teoria
        </div>
    </div>
</div>
<div class="page-break"></div>
"""


def get_phase_label(filepath: str) -> tuple[str, str] | None:
    """Retorna label de fase para arquivos README de fase."""
    labels = {
        "fase-00-fundamentos-7-pilares/README.md": ("Fase 00", "Fundamentos dos 7 Pilares"),
        "fase-01-comunicacao/README.md": ("Fase 01", "Comunicacao entre Sistemas"),
        "fase-02-consistencia/README.md": ("Fase 02", "Consistencia e Modelagem de Dados"),
        "fase-03-disponibilidade-confiabilidade-tolerancia-falhas/README.md": ("Fase 03", "Disponibilidade, Confiabilidade e Tolerancia a Falhas"),
        "fase-04-escalabilidade/README.md": ("Fase 04", "Escalabilidade"),
        "fase-05-trade-offs-manutenibilidade/README.md": ("Fase 05", "Trade-offs e Manutenibilidade"),
        "fase-06-performance-cache/README.md": ("Fase 06", "Performance e Cache"),
        "fase-07-distribuicao-global/README.md": ("Fase 07", "Distribuicao Global"),
        "fase-08-seguranca-fronteiras-confianca/README.md": ("Fase 08", "Seguranca e Fronteiras de Confianca"),
        "fase-09-observabilidade-operacao/README.md": ("Fase 09", "Observabilidade e Operacao"),
        "guia-entrevista-staff/README.md": ("Bonus", "Guia de Entrevista Staff"),
        "desafio-final/README.md": ("Desafio Final", "O Arquiteto: Projete um Sistema Completo"),
    }
    return labels.get(filepath)


def md_to_html(text: str) -> str:
    """Converte markdown para HTML com extensoes uteis."""
    md = markdown.Markdown(extensions=[
        "fenced_code",
        "tables",
        "toc",
        "nl2br",
        "sane_lists",
        "md_in_html",
    ])
    return md.convert(text)


def normalize_reference_pdf_paths(text: str) -> str:
    """Mostra apenas o nome do PDF quando a referencia aponta para caminho local."""
    text = LOCAL_PDF_PATH_RE.sub(lambda match: match.group("filename"), text)
    text = text.replace(
        "`~/Documentos/livros/livros/system-design-e-arquitetura`",
        "`system-design-on-aws.pdf`",
    )
    text = text.replace("Caminho local", "PDF de referencia")
    text = text.replace("caminhos locais dos PDFs", "nomes dos PDFs")
    return text


def build_html() -> str:
    sections = []

    for i, rel_path in enumerate(FILE_ORDER):
        filepath = BASE_DIR / rel_path
        if not filepath.exists():
            print(f"  ! Arquivo nao encontrado: {rel_path}")
            continue

        content = normalize_reference_pdf_paths(filepath.read_text(encoding="utf-8"))

        # Capa de secao para READMEs de fase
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

        section_html += md_to_html(content)
        section_html += "\n</div>\n"

        sections.append(section_html)
        print(f"  + {rel_path}")

    body = "\n".join(sections)

    return f"""<!DOCTYPE html>
<html lang="pt-BR">
<head>
<meta charset="UTF-8">
<meta name="viewport" content="width=device-width, initial-scale=1">
<title>System Design on AWS - De Zero a Arquiteto de Sistemas Distribuidos</title>
</head>
<body>
{build_cover_html()}
{body}
</body>
</html>"""


def main():
    print("Gerando PDF do treinamento System Design...")
    print(f"  Fonte: {BASE_DIR}")
    print(f"  Destino: {OUTPUT_PDF}")
    print()

    OUTPUT_PDF.parent.mkdir(parents=True, exist_ok=True)

    html_content = build_html()

    # Salvar HTML intermediario para debug (opcional)
    html_path = OUTPUT_PDF.with_suffix(".html")
    html_path.write_text(html_content, encoding="utf-8")
    print(f"\n  HTML intermediario salvo em: {html_path}")

    print("\nConvertendo HTML -> PDF (pode levar alguns segundos)...")
    css = CSS(string=CSS_STYLE)
    html = HTML(string=html_content, base_url=str(BASE_DIR))
    html.write_pdf(str(OUTPUT_PDF), stylesheets=[css])

    size_mb = OUTPUT_PDF.stat().st_size / (1024 * 1024)
    print(f"\n+ PDF gerado: {OUTPUT_PDF}")
    print(f"  Tamanho: {size_mb:.1f} MB")
    print(f"  Arquivos processados: {len(FILE_ORDER)}")


if __name__ == "__main__":
    main()
