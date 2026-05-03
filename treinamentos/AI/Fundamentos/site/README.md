# Treinamento UI

Interface estatica para navegar pelos modulos do treinamento, ler os arquivos `.md`, acompanhar progresso local e exportar/importar esse progresso em JSON.

O diretorio `site/` agora e autocontido: os modulos usados pela interface ficam espelhados em `site/content/`.

## Como executar

Voce pode servir apenas a pasta `site/` por HTTP.

Exemplo:

```bash
cd /home/aresi/projetos/zenkai-lab/treinamentos/AI/Fundamentos
python3 -m http.server 8765 --directory site
```

Depois abra:

`http://127.0.0.1:8765/`

## Como o progresso funciona

- identificacao opcional do aluno por nome
- salvamento automatico em `localStorage`
- exportacao para `progresso-treinamento.json`
- importacao manual de um JSON exportado anteriormente

## Escopo atual

- fases oficiais do `README.md`
- leitura dos modulos originais em Markdown
- checklist por modulo
- anotacoes locais
- progresso por fase e progresso geral
