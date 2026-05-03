# MVP Web do Treinamento

Aplicação estática em `HTML`, `CSS` e `JS` puro para navegar pelo conteúdo do treinamento, registrar notas e responder questionamentos por módulo.

## O que já existe

- navegação lateral por módulos
- leitura do conteúdo direto dos `README.md` originais
- progresso por aluno
- notas por módulo
- questionamentos por módulo
- persistência em `localStorage`
- exportação e importação do progresso em `JSON`

## Como usar

Abra `site/index.html` em um servidor estático local. Exemplos:

```bash
python3 -m http.server 8000
```

Depois acesse `http://localhost:8000/site/`.

## Observação

O carregamento dos arquivos Markdown usa `fetch`, então abrir o HTML direto com `file://` tende a falhar no navegador. Use um servidor estático simples.
