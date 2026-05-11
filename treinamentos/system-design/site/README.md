# MVP Web do Treinamento

Aplicação estática em `HTML`, `CSS` e `JS` puro para navegar pelo conteúdo do treinamento, registrar notas e responder questionamentos por módulo.

## O que já existe

- navegação lateral por módulos
- leitura do conteúdo direto dos `README.md` originais
- renderização de diagramas Mermaid
- progresso por aluno, carregado pelo nome informado
- notas por módulo
- questionamentos por módulo
- persistência em `localStorage`, com perfis separados por nome de aluno
- recuperação leve por cookie local para fase atual e status dos módulos
- exportação e importação do progresso em `JSON`

## Como usar

Abra `site/index.html` em um servidor estático local. Exemplos:

```bash
make site
```

Depois acesse `http://localhost:8765/site/`.

Se a porta estiver em uso:

```bash
make site PORT=8766
```

Depois acesse `http://localhost:8766/site/`.

Alternativa:

```bash
python3 -m http.server 8000
```

Depois acesse `http://localhost:8000/site/`.

## Observação

O carregamento dos arquivos Markdown usa `fetch`, então abrir o HTML direto com `file://` tende a falhar no navegador. Use um servidor estático simples.

O progresso completo, incluindo notas e respostas, fica no `localStorage` do navegador e é organizado pelo nome do aluno. Ao informar o mesmo nome, o site carrega o perfil correspondente naquela origem.

Por regra de segurança do navegador, `localStorage` continua separado por origem. `localhost`, `127.0.0.1`, `0.0.0.0`, IPs de rede e domínios publicados podem ter armazenamentos diferentes, mesmo usando o mesmo nome. Para mover progresso completo entre origens, use exportação/importação JSON ou adicione uma camada de backend. O site também salva um snapshot leve em cookie para recuperar fase atual e status dos módulos quando o cookie estiver disponível, mas notas longas continuam dependendo do `localStorage` ou da importação JSON.

Os diagramas Mermaid usam a biblioteca carregada via CDN no navegador. Se a CDN estiver indisponível, o site mantém um fallback em bloco de código para o diagrama não desaparecer.
