#!/usr/bin/env python3
"""Gera PDF do treinamento de Claude Code"""

import os
import markdown
from weasyprint import HTML, CSS
from pathlib import Path

BASE = Path(__file__).parent

# Ordem dos arquivos do treinamento
FILES = [
    BASE / "README.md",
    BASE / "01-iniciante" / "README.md",
    BASE / "01-iniciante" / "01-fundamentos-instalacao.md",
    BASE / "01-iniciante" / "02-ides-integracao.md",
    BASE / "01-iniciante" / "03-tokens-contexto-modelos.md",
    BASE / "02-intermediario" / "README.md",
    BASE / "02-intermediario" / "04-claude-md.md",
    BASE / "02-intermediario" / "05-diretorio-claude-configuracoes.md",
    BASE / "02-intermediario" / "06-modos-permissao-seguranca.md",
    BASE / "02-intermediario" / "07-comandos-slash-cli-avancado.md",
    BASE / "02-intermediario" / "08-skills.md",
    BASE / "03-avancado" / "README.md",
    BASE / "03-avancado" / "09-mcp.md",
    BASE / "03-avancado" / "10-subagentes.md",
    BASE / "03-avancado" / "11-hooks.md",
    BASE / "03-avancado" / "12-worktrees.md",
    BASE / "03-avancado" / "13-agent-teams.md",
    BASE / "03-avancado" / "14-automacao-deployment.md",
    BASE / "03-avancado" / "15-prompting-avancado-boas-praticas.md",
    BASE / "04-pratico" / "README.md",
    BASE / "04-pratico" / "16-projeto-web.md",
    BASE / "04-pratico" / "17-projeto-fullstack.md",
    BASE / "04-pratico" / "18-projeto-final.md",
]

CSS_STYLE = """
@import url('https://fonts.googleapis.com/css2?family=Inter:wght@300;400;500;600;700&family=JetBrains+Mono:wght@400;600&display=swap');

:root {
    --primary: #7C3AED;
    --primary-dark: #5B21B6;
    --primary-light: #EDE9FE;
    --accent: #06B6D4;
    --text: #1E293B;
    --text-muted: #64748B;
    --bg: #FFFFFF;
    --surface: #F8FAFC;
    --border: #E2E8F0;
    --code-bg: #1E1E2E;
    --code-text: #CDD6F4;
    --success: #10B981;
    --warning: #F59E0B;
}

@page {
    size: A4;
    margin: 2cm 2.5cm;
    @bottom-right {
        content: counter(page);
        font-family: 'Inter', sans-serif;
        font-size: 9pt;
        color: var(--text-muted);
    }
    @top-left {
        content: "Claude Code - Treinamento Completo";
        font-family: 'Inter', sans-serif;
        font-size: 8pt;
        color: var(--text-muted);
    }
}

@page :first {
    @top-left { content: ""; }
    @bottom-right { content: ""; }
}

* {
    box-sizing: border-box;
    margin: 0;
    padding: 0;
}

body {
    font-family: 'Inter', -apple-system, BlinkMacSystemFont, 'Segoe UI', sans-serif;
    font-size: 10.5pt;
    line-height: 1.7;
    color: var(--text);
    background: var(--bg);
}

/* Capa */
.cover {
    page: cover;
    height: 100vh;
    display: flex;
    flex-direction: column;
    justify-content: center;
    align-items: center;
    text-align: center;
    background: linear-gradient(135deg, #4F46E5 0%, #7C3AED 50%, #A855F7 100%);
    color: white;
    page-break-after: always;
    padding: 3cm;
}

.cover-logo {
    width: 80px;
    height: 80px;
    background: rgba(255,255,255,0.2);
    border-radius: 20px;
    margin: 0 auto 2cm;
    display: flex;
    align-items: center;
    justify-content: center;
    font-size: 40pt;
}

.cover h1 {
    font-size: 34pt;
    font-weight: 700;
    color: white !important;
    margin-bottom: 0.5cm;
    letter-spacing: -0.5px;
}

.cover .subtitle {
    font-size: 14pt;
    font-weight: 300;
    opacity: 0.85;
    margin-bottom: 2cm;
    max-width: 12cm;
}

.cover-meta {
    font-size: 10pt;
    opacity: 0.85;
    border-top: 1px solid rgba(255,255,255,0.3);
    padding-top: 1cm;
    width: 100%;
    color: white;
}

.cover-meta strong {
    color: white;
    font-weight: 600;
}

.cover-badge {
    display: inline-block;
    background: rgba(255,255,255,0.2);
    border-radius: 20px;
    padding: 4px 14px;
    margin: 4px;
    font-size: 9pt;
    font-weight: 500;
}

/* Indice */
.toc-section {
    page-break-after: always;
    padding: 1cm 0;
}

.toc-section h2 {
    font-size: 20pt;
    color: var(--primary);
    margin-bottom: 1cm;
    padding-bottom: 0.3cm;
    border-bottom: 2px solid var(--primary-light);
}

.toc-group {
    margin-bottom: 0.8cm;
}

.toc-level {
    font-size: 10pt;
    font-weight: 600;
    color: var(--primary);
    text-transform: uppercase;
    letter-spacing: 1px;
    margin-bottom: 0.3cm;
}

.toc-item {
    display: flex;
    align-items: baseline;
    padding: 3px 0;
    font-size: 10pt;
}

.toc-num {
    font-weight: 600;
    color: var(--primary);
    min-width: 2cm;
}

.toc-title {
    flex: 1;
    color: var(--text);
}

.toc-dots {
    flex: 1;
    border-bottom: 1px dotted var(--border);
    margin: 0 0.3cm;
    min-width: 1cm;
}

/* Secoes */
.module-section {
    page-break-before: always;
}

.module-section:first-child {
    page-break-before: avoid;
}

/* Headings */
h1 {
    font-size: 24pt;
    font-weight: 700;
    color: var(--primary);
    margin: 0 0 0.6cm;
    line-height: 1.2;
    page-break-after: avoid;
}

h1.module-title {
    font-size: 22pt;
    border-bottom: 3px solid var(--primary);
    padding-bottom: 0.3cm;
    margin-bottom: 0.8cm;
}

h2 {
    font-size: 16pt;
    font-weight: 600;
    color: var(--primary-dark);
    margin: 0.8cm 0 0.4cm;
    page-break-after: avoid;
}

h3 {
    font-size: 12pt;
    font-weight: 600;
    color: var(--text);
    margin: 0.6cm 0 0.3cm;
    page-break-after: avoid;
}

h4 {
    font-size: 11pt;
    font-weight: 600;
    color: var(--text-muted);
    margin: 0.4cm 0 0.2cm;
}

/* Paragrafos */
p {
    margin-bottom: 0.4cm;
    orphans: 3;
    widows: 3;
}

/* Links */
a {
    color: var(--primary);
    text-decoration: none;
}

/* Listas */
ul, ol {
    margin: 0.3cm 0 0.5cm 0.8cm;
    padding: 0;
}

li {
    margin-bottom: 0.2cm;
    line-height: 1.6;
}

li > ul, li > ol {
    margin-top: 0.1cm;
    margin-bottom: 0.1cm;
}

/* Blockquote */
blockquote {
    border-left: 4px solid var(--primary);
    background: var(--primary-light);
    margin: 0.5cm 0;
    padding: 0.4cm 0.6cm;
    border-radius: 0 8px 8px 0;
    font-size: 10pt;
}

blockquote p {
    margin: 0;
    color: var(--primary-dark);
}

blockquote strong {
    color: var(--primary-dark);
}

/* Codigo inline */
code {
    font-family: 'JetBrains Mono', 'Cascadia Code', 'Fira Code', monospace;
    font-size: 9pt;
    background: var(--surface);
    border: 1px solid var(--border);
    border-radius: 4px;
    padding: 1px 5px;
    color: var(--primary-dark);
}

/* Blocos de codigo */
pre {
    background: var(--code-bg);
    border-radius: 10px;
    padding: 0.5cm 0.7cm;
    margin: 0.5cm 0;
    overflow-x: auto;
    page-break-inside: avoid;
}

pre code {
    background: none;
    border: none;
    padding: 0;
    font-size: 8.5pt;
    color: var(--code-text);
    font-family: 'JetBrains Mono', 'Cascadia Code', 'Fira Code', monospace;
    line-height: 1.6;
}

/* Tabelas */
table {
    width: 100%;
    border-collapse: collapse;
    margin: 0.5cm 0;
    font-size: 9.5pt;
    page-break-inside: avoid;
}

thead tr {
    background: var(--primary);
    color: white;
}

thead th {
    padding: 0.25cm 0.4cm;
    text-align: left;
    font-weight: 600;
    font-size: 9pt;
}

tbody tr:nth-child(even) {
    background: var(--surface);
}

tbody tr:hover {
    background: var(--primary-light);
}

td {
    padding: 0.2cm 0.4cm;
    border-bottom: 1px solid var(--border);
    vertical-align: top;
}

/* Divisores */
hr {
    border: none;
    border-top: 1px solid var(--border);
    margin: 0.7cm 0;
}

/* Strong / Em */
strong { font-weight: 600; }
em { font-style: italic; color: var(--text-muted); }

/* Callout boxes */
.callout-info {
    background: #EFF6FF;
    border-left: 4px solid #3B82F6;
    padding: 0.4cm 0.6cm;
    border-radius: 0 8px 8px 0;
    margin: 0.5cm 0;
}

.callout-warning {
    background: #FFFBEB;
    border-left: 4px solid var(--warning);
    padding: 0.4cm 0.6cm;
    border-radius: 0 8px 8px 0;
    margin: 0.5cm 0;
}

/* Nivel badge */
.nivel-badge {
    display: inline-block;
    padding: 3px 12px;
    border-radius: 20px;
    font-size: 8.5pt;
    font-weight: 600;
    text-transform: uppercase;
    letter-spacing: 0.5px;
    margin-bottom: 0.4cm;
}

.nivel-iniciante { background: #D1FAE5; color: #065F46; }
.nivel-intermediario { background: #DBEAFE; color: #1E40AF; }
.nivel-avancado { background: #FCE7F3; color: #831843; }
.nivel-pratico { background: #FEF3C7; color: #78350F; }

/* Separador de modulo */
.module-divider {
    height: 4px;
    background: linear-gradient(90deg, var(--primary), var(--accent));
    border-radius: 2px;
    margin-bottom: 0.6cm;
}
"""

def read_file(path: Path) -> str:
    if not path.exists():
        print(f"  AVISO: {path} nao encontrado, pulando...")
        return ""
    return path.read_text(encoding="utf-8")

def md_to_html(text: str) -> str:
    md = markdown.Markdown(
        extensions=[
            "extra",
            "toc",
            "tables",
            "fenced_code",
            "sane_lists",
        ],
    )
    return md.convert(text)

def build_cover() -> str:
    return """
<div class="cover">
    <div class="cover-logo" style="color:white;">&#60;/&#62;</div>
    <h1>Claude Code</h1>
    <p class="subtitle">Treinamento Completo — Do Zero à Produção</p>
    <div>
        <span class="cover-badge">18 Módulos</span>
        <span class="cover-badge">4 Níveis</span>
        <span class="cover-badge">30–50 horas</span>
        <span class="cover-badge">Labs Práticos</span>
    </div>
    <div class="cover-meta">
        <p><strong>Autor:</strong> Kaio Cesar F Santos</p>
        <p>Zenkai Lab &nbsp;·&nbsp; Março 2026 &nbsp;·&nbsp; Uso Interno</p>
    </div>
</div>
"""

def build_toc() -> str:
    modulos = [
        ("Nível 01 — Iniciante", "nivel-iniciante", [
            ("01", "Fundamentos e Instalação"),
            ("02", "IDEs e Integração"),
            ("03", "Tokens, Contexto e Modelos"),
        ]),
        ("Nível 02 — Intermediário", "nivel-intermediario", [
            ("04", "CLAUDE.md — O Cérebro do Projeto"),
            ("05", "Diretório .claude e Configurações"),
            ("06", "Modos de Permissão e Segurança"),
            ("07", "Comandos Slash e CLI Avançado"),
            ("08", "Skills — Habilidades Customizadas"),
        ]),
        ("Nível 03 — Avançado", "nivel-avancado", [
            ("09", "Model Context Protocol (MCP)"),
            ("10", "Subagentes"),
            ("11", "Hooks — Automação Determinística"),
            ("12", "Git Worktrees e Trabalho Paralelo"),
            ("13", "Agent Teams — Equipes de Agentes"),
            ("14", "Automação e Deployment"),
            ("15", "Prompting Avançado e Boas Práticas"),
        ]),
        ("Nível 04 — Projetos Práticos", "nivel-pratico", [
            ("16", "Projeto: Página Web Completa"),
            ("17", "Projeto: App Full-Stack"),
            ("18", "Projeto Final: Todos os Conceitos"),
        ]),
    ]

    html = '<div class="toc-section"><h2>Índice</h2>'
    for grupo, cls, items in modulos:
        html += f'<div class="toc-group">'
        html += f'<div class="toc-level"><span class="nivel-badge {cls}">{grupo}</span></div>'
        for num, titulo in items:
            html += f'''<div class="toc-item">
                <span class="toc-num">Módulo {num}</span>
                <span class="toc-title">{titulo}</span>
            </div>'''
        html += '</div>'
    html += '</div>'
    return html

def get_nivel_badge(filename: str) -> str:
    if "01-iniciante" in filename:
        return '<span class="nivel-badge nivel-iniciante">Iniciante</span>'
    elif "02-intermediario" in filename:
        return '<span class="nivel-badge nivel-intermediario">Intermediário</span>'
    elif "03-avancado" in filename:
        return '<span class="nivel-badge nivel-avancado">Avançado</span>'
    elif "04-pratico" in filename:
        return '<span class="nivel-badge nivel-pratico">Prático</span>'
    return ""

def main():
    print("Gerando PDF do treinamento Claude Code...")

    html_parts = []

    # Capa
    html_parts.append(build_cover())

    # Índice
    html_parts.append(build_toc())

    # Visão geral
    print("  Lendo README principal...")
    readme = read_file(BASE / "README.md")
    if readme:
        html_parts.append(f'<div class="module-section"><div class="module-divider"></div>{md_to_html(readme)}</div>')

    # Módulos
    module_files = [
        (BASE / "01-iniciante" / "01-fundamentos-instalacao.md", "01-iniciante"),
        (BASE / "01-iniciante" / "02-ides-integracao.md", "01-iniciante"),
        (BASE / "01-iniciante" / "03-tokens-contexto-modelos.md", "01-iniciante"),
        (BASE / "02-intermediario" / "04-claude-md.md", "02-intermediario"),
        (BASE / "02-intermediario" / "05-diretorio-claude-configuracoes.md", "02-intermediario"),
        (BASE / "02-intermediario" / "06-modos-permissao-seguranca.md", "02-intermediario"),
        (BASE / "02-intermediario" / "07-comandos-slash-cli-avancado.md", "02-intermediario"),
        (BASE / "02-intermediario" / "08-skills.md", "02-intermediario"),
        (BASE / "03-avancado" / "09-mcp.md", "03-avancado"),
        (BASE / "03-avancado" / "10-subagentes.md", "03-avancado"),
        (BASE / "03-avancado" / "11-hooks.md", "03-avancado"),
        (BASE / "03-avancado" / "12-worktrees.md", "03-avancado"),
        (BASE / "03-avancado" / "13-agent-teams.md", "03-avancado"),
        (BASE / "03-avancado" / "14-automacao-deployment.md", "03-avancado"),
        (BASE / "03-avancado" / "15-prompting-avancado-boas-praticas.md", "03-avancado"),
        (BASE / "04-pratico" / "16-projeto-web.md", "04-pratico"),
        (BASE / "04-pratico" / "17-projeto-fullstack.md", "04-pratico"),
        (BASE / "04-pratico" / "18-projeto-final.md", "04-pratico"),
    ]

    for path, nivel in module_files:
        print(f"  Processando {path.name}...")
        content = read_file(path)
        if content:
            badge = get_nivel_badge(nivel)
            html_parts.append(
                f'<div class="module-section">'
                f'<div class="module-divider"></div>'
                f'{badge}'
                f'{md_to_html(content)}'
                f'</div>'
            )

    # HTML completo
    full_html = f"""<!DOCTYPE html>
<html lang="pt-BR">
<head>
    <meta charset="UTF-8">
    <title>Claude Code — Treinamento Completo</title>
    <style>{CSS_STYLE}</style>
</head>
<body>
{"".join(html_parts)}
</body>
</html>"""

    # Gerar PDF
    output_dir = Path("/home/aresi/projetos/zenkai-lab/pdfs")
    output_dir.mkdir(parents=True, exist_ok=True)
    output = output_dir / "claude-code-treinamento.pdf"
    print(f"\nGerando PDF em {output}...")
    HTML(string=full_html, base_url=str(BASE)).write_pdf(
        str(output),
        stylesheets=[],
        presentational_hints=True,
    )
    size_mb = output.stat().st_size / (1024 * 1024)
    print(f"PDF gerado com sucesso! Tamanho: {size_mb:.1f} MB")
    print(f"Caminho: {output}")

if __name__ == "__main__":
    main()
