# Treinamento UI

Interface estatica para navegar pelos modulos do treinamento, ler os arquivos `.md`, acompanhar progresso local e exportar/importar esse progresso em JSON.

O site usa diretamente os arquivos Markdown do treinamento. O indice em `site/content-index.json` aponta para os diretorios originais, como `../01-fundamentos/`, `../02-integracoes/` e assim por diante. Nao mantenha copias em `site/content/`.

## Como executar

Sirva a raiz deste treinamento por HTTP e acesse a interface em `/site/`. Isso permite que o navegador carregue tanto os assets do site quanto os Markdown originais.

Exemplo:

```bash
cd /home/aresi/projetos/zenkai-lab/treinamentos/AI/Fundamentos
python3 -m http.server 8765
```

Depois abra:

`http://127.0.0.1:8765/site/`

## Como o progresso funciona

- identificacao opcional do aluno por nome
- salvamento automatico em `localStorage`
- exportacao para `progresso-treinamento.json`
- importacao manual de um JSON exportado anteriormente

## Escopo atual

- fases oficiais do `README.md`
- leitura direta dos modulos originais em Markdown
- checklist por modulo
- anotacoes locais
- progresso por fase e progresso geral
