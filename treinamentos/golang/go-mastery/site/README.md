# Go Mastery UI

Interface estatica para navegar pelo treinamento Go Mastery, ler os arquivos `.md`, acompanhar progresso local, responder perguntas de revisao e exportar/importar esse progresso em JSON.

O site usa diretamente os arquivos Markdown do treinamento. O indice em `site/content-index.json` aponta para os diretorios originais, como `../fase-00-o-despertar-do-gopher/`, `../fase-05-a-concorrencia/` e `../desafio-final/`. Nao mantenha copias de conteudo em `site/`.

## Como executar

Sirva a raiz deste treinamento por HTTP e acesse a interface em `/site/`.

```bash
cd /home/aresi/projetos/zenkai-lab/treinamentos/golang/go-mastery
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

- faixas oficiais do `README.md`
- leitura direta dos READMEs originais em Markdown
- checklist por fase
- perguntas de revisao por fase
- anotacoes locais
- progresso por faixa e progresso geral
