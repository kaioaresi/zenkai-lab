# Modulo 16 - Projeto Pratico: Pagina Web Completa

> Construa uma landing page profissional do zero usando Claude Code, aplicando Plan Mode, TDD, Git workflow e deploy automatizado

---

## Objetivo do Modulo

Neste modulo voce vai construir uma **landing page profissional completa** usando exclusivamente o Claude Code como seu par de programacao. Nao se trata de copiar e colar codigo -- voce vai vivenciar o workflow completo de um desenvolvedor profissional que usa Claude Code no dia a dia: planejar, implementar, testar, versionar e fazer deploy.

Ao final deste modulo, voce tera:

- Uma landing page responsiva, acessivel e funcional publicada na internet
- Dominio completo do workflow Plan -> Implement -> Test -> Commit -> Deploy
- Experiencia pratica com todos os comandos e conceitos dos modulos anteriores
- Um projeto real no seu portfolio

**Tempo estimado**: 3-4 horas

---

## Pre-requisitos

- Modulos 01 a 15 concluidos (ou pelo menos lidos)
- Node.js 18+ instalado
- Git configurado com conta GitHub
- Conta na Netlify, Vercel ou GitHub Pages (gratuita)
- Claude Code instalado e autenticado

---

## Parte 1: Setup do Projeto

### 1.1 Criar o Diretorio do Projeto

Abra seu terminal e crie a estrutura base:

```bash
mkdir -p ~/projetos/zenkai-landing
cd ~/projetos/zenkai-landing
git init
```

### 1.2 Iniciar Claude Code e Gerar CLAUDE.md

Agora inicie o Claude Code dentro do projeto:

```bash
claude
```

Seu primeiro prompt sera para gerar o CLAUDE.md usando `/init`:

```
/init
```

Claude vai analisar o diretorio (que esta vazio por enquanto) e criar um CLAUDE.md basico. Como o projeto ainda nao existe, vamos complementar. Use o seguinte prompt:

```
Crie um arquivo CLAUDE.md para este projeto com as seguintes informacoes:

# Projeto: Zenkai Landing Page

## Sobre
Landing page profissional para a empresa Zenkai Lab. Site estatico com HTML, CSS e JavaScript puros. Sem frameworks.

## Comandos
- Abrir no navegador: `npx live-server --port=3000`
- Testes: `npx jest --config jest.config.js`
- Lint HTML: `npx htmlhint "**/*.html"`
- Lint CSS: `npx stylelint "**/*.css"`
- Lint JS: `npx eslint "**/*.js"`
- Build: nao necessario (site estatico)

## Estrutura
- /index.html - pagina principal
- /css/ - estilos organizados por componente
- /js/ - scripts organizados por funcionalidade
- /assets/ - imagens, fontes, icones
- /tests/ - testes automatizados

## Estilo de Codigo
- HTML semantico (header, main, section, footer)
- CSS com BEM (Block__Element--Modifier)
- Mobile-first: estilos base para mobile, media queries para desktop
- JavaScript vanilla ES6+ com modules
- Sem dependencias de runtime (jQuery, Bootstrap, etc)
- 2 espacos de indentacao
- Acessibilidade WCAG 2.1 AA

## Git
- Commits em portugues, estilo convencional: feat:, fix:, docs:, style:, refactor:, test:
- Branches: feature/descricao, bugfix/descricao
- Sempre rodar lint antes de commit

## Design
- Cores: azul primario (#1a56db), cinza escuro (#1f2937), branco (#ffffff)
- Fonte: Inter (Google Fonts) ou system fonts
- Espacamento consistente usando rem (1rem = 16px)
- Secoes: Hero, Features, Depoimentos, Pricing, CTA, Footer
```

### 1.3 Configurar settings.json

Ainda dentro da sessao Claude Code, configure as permissoes do projeto:

```
Crie o arquivo .claude/settings.json com as seguintes configuracoes:
- Permitir automaticamente: Bash(npx live-server*), Bash(npx jest*), Bash(npx eslint*), Bash(npx stylelint*), Bash(npx htmlhint*), Bash(git add*), Bash(git commit*), Bash(git push*), Bash(npm install*), Bash(npm init*)
- Bloquear: Bash(rm -rf /*)
- Modo padrao: default
```

Claude vai criar algo como:

```json
{
  "permissions": {
    "allow": [
      "Bash(npx live-server*)",
      "Bash(npx jest*)",
      "Bash(npx eslint*)",
      "Bash(npx stylelint*)",
      "Bash(npx htmlhint*)",
      "Bash(git add*)",
      "Bash(git commit*)",
      "Bash(git push*)",
      "Bash(npm install*)",
      "Bash(npm init*)"
    ],
    "deny": [
      "Bash(rm -rf /*)"
    ]
  }
}
```

### 1.4 Inicializar npm e Dependencias de Desenvolvimento

```
Inicialize o projeto com npm init -y e instale as seguintes dependencias de desenvolvimento:
- jest e @types/jest para testes
- jest-environment-jsdom para testar DOM
- eslint para lint JS
- stylelint e stylelint-config-standard para lint CSS
- htmlhint para lint HTML
- live-server para development server

Crie as configuracoes basicas para cada ferramenta:
- jest.config.js com testEnvironment jsdom
- .eslintrc.json com regras basicas ES6
- .stylelintrc.json com extends standard
- .htmlhintrc com regras basicas

Tambem crie um .gitignore apropriado para o projeto.
```

### 1.5 Criar Estrutura de Pastas

```
Crie a estrutura de pastas do projeto:
- css/ (vazio por enquanto)
- js/ (vazio por enquanto)
- assets/images/ (vazio por enquanto)
- tests/ (vazio por enquanto)

Adicione um arquivo .gitkeep em cada pasta vazia para que o git rastreie.
```

### 1.6 Primeiro Commit

```
Faca o primeiro commit com a mensagem "feat: setup inicial do projeto com ferramentas de desenvolvimento"

Inclua: CLAUDE.md, .claude/settings.json, package.json, .gitignore, todas as configuracoes de lint/test, e as pastas com .gitkeep
```

---

## Parte 2: Planejamento com Plan Mode

### 2.1 Ativar Plan Mode

Antes de escrever qualquer codigo da landing page, vamos planejar. Mude para Plan Mode:

```
/model

Selecione o modo plan (ou use --permission-mode plan)
```

Ou simplesmente use o atalho:

```
Shift+Tab (para alternar para Plan Mode)
```

Voce vera o indicador mudar para `[PLAN]` na interface.

### 2.2 Explorar Requisitos

No Plan Mode, Claude so pode ler -- nao pode modificar arquivos. Isso e perfeito para planejamento. Use este prompt:

```
Quero construir uma landing page profissional para a Zenkai Lab, uma empresa ficticia de treinamento em IA. A pagina deve ter as seguintes secoes:

1. **Hero**: titulo impactante, subtitulo, botao CTA, imagem ou ilustracao (pode usar placeholder)
2. **Features**: 3-4 features em cards com icones (usar emojis ou SVG inline)
3. **Como Funciona**: 3 passos numerados com descricao
4. **Depoimentos**: 3 depoimentos com foto (placeholder), nome e cargo
5. **Pricing**: 3 planos (Free, Pro, Enterprise) com features e botao
6. **CTA Final**: secao de conversao com formulario de email
7. **Footer**: links, redes sociais, copyright

Requisitos tecnicos:
- HTML semantico
- CSS mobile-first com media queries
- JavaScript para: menu hamburger, scroll suave, animacoes ao scroll, validacao do form
- Acessibilidade WCAG 2.1 AA (aria-labels, contraste, keyboard navigation, skip link)
- Performance: sem frameworks pesados, imagens otimizadas, CSS/JS minimos

Analise estes requisitos e crie um plano detalhado de implementacao com a ordem das tarefas, estimativa de linhas de codigo, e dependencias entre tarefas.
```

### 2.3 Revisar o Plano

Claude vai produzir um plano detalhado. Leia com atencao. Se algo nao fizer sentido, pergunte:

```
Algumas perguntas sobre o plano:
1. Voce considerou a acessibilidade em cada componente?
2. Qual a estrategia de CSS -- um arquivo ou multiplos?
3. Como voce vai tratar as animacoes para usuarios com prefers-reduced-motion?
4. O formulario vai ter validacao client-side? Quais campos?
```

### 2.4 Aprovar o Plano

Quando estiver satisfeito:

```
O plano esta aprovado. Vamos implementar na seguinte ordem:
1. HTML estrutural completo (sem estilo)
2. CSS base (reset, variaveis, tipografia, layout)
3. CSS responsivo por secao
4. JavaScript interativo
5. Testes
6. Refinamentos de acessibilidade

Volte para o modo default para comecarmos a implementar.
```

Mude de volta para o modo default:

```
Shift+Tab (voltar para modo default)
```

---

## Parte 3: Implementacao Iterativa

### 3.1 HTML Semantico

```
Implemente o index.html completo com todas as 7 secoes que planejamos. Use HTML semantico:

- <header> com <nav> para navegacao
- <main> contendo todas as secoes
- Cada secao com <section> e id unico para ancoragem
- <footer> com links e copyright
- Skip link no topo para acessibilidade
- Meta tags completas (viewport, description, og:tags)
- Link para Google Fonts (Inter)
- Links para CSS e JS com defer/async quando apropriado
- Aria-labels em todos os elementos interativos
- Lang="pt-BR" no html

Para o conteudo, use texto realista (nao lorem ipsum) sobre treinamento em IA.
Para imagens, use placeholders de https://placehold.co/ com dimensoes apropriadas.

Nao se preocupe com CSS ainda -- queremos HTML puro e semantico primeiro.
```

Apos Claude gerar o HTML, revise:

```
Abra o index.html no navegador com npx live-server --port=3000 para verificar se a estrutura esta correta. Me diga se ha algum erro.
```

Faca um commit intermediario:

```
Faca commit com: "feat: estrutura HTML semantica completa da landing page"
```

### 3.2 CSS Base e Variaveis

```
Agora crie o arquivo css/styles.css com os estilos base. Implemente na seguinte ordem:

1. CSS Reset/Normalize minimo (box-sizing, margin, padding)
2. Variaveis CSS (:root) para:
   - Cores: primaria (#1a56db), secundaria (#1f2937), acento (#f59e0b), fundo (#ffffff), texto (#374151)
   - Tipografia: font-family, tamanhos (h1 a h6, body, small), line-height, font-weight
   - Espacamento: --space-xs (0.25rem) ate --space-3xl (4rem)
   - Bordas: radius, width
   - Sombras: sm, md, lg
   - Transicoes: duracao e easing padrao
   - Breakpoints como referencia em comentarios (nao existem variaveis CSS para media queries)
3. Estilos base de tipografia (body, headings, paragraphs, links)
4. Classes utilitarias: .container (max-width + padding), .sr-only (screen reader only), .btn, .btn--primary, .btn--secondary
5. Prefers-reduced-motion: desabilitar animacoes para quem prefere

Lembre: mobile-first. Os estilos base sao para telas pequenas (< 768px).
```

Commit:

```
Faca commit com: "feat: CSS base com variaveis, reset e utilidades mobile-first"
```

### 3.3 CSS Responsivo por Secao

```
Agora implemente os estilos especificos para cada secao do index.html, seguindo a metodologia BEM e mobile-first:

**Header/Nav:**
- Logo a esquerda, menu hamburger a direita (mobile)
- Menu horizontal na versao desktop (>= 768px)
- Sticky header com sombra ao scroll (via JS)
- Skip link visivel apenas no focus

**Hero:**
- Layout empilhado no mobile (texto acima, imagem abaixo)
- Layout lado a lado no desktop (texto esquerda, imagem direita)
- Titulo grande com gradiente de texto
- Botao CTA com hover animado

**Features:**
- Cards em coluna unica no mobile
- Grid 2x2 no tablet, 4 colunas no desktop
- Hover com elevacao (sombra)

**Como Funciona:**
- Steps verticais no mobile com linha conectora
- Horizontais no desktop
- Numeros circulares estilizados

**Depoimentos:**
- Um depoimento por vez no mobile
- 3 em linha no desktop
- Foto circular, aspas estilizadas

**Pricing:**
- Cards empilhados no mobile
- 3 em linha no desktop
- Plano "Pro" destacado (maior, borda colorida)
- Lista de features com check/x

**CTA Final:**
- Background com cor primaria
- Texto branco centralizado
- Campo de email + botao inline

**Footer:**
- Colunas empilhadas no mobile
- 4 colunas no desktop
- Separador visual, links com hover

Use media queries em 768px (tablet) e 1024px (desktop).
```

Revise o resultado no navegador:

```
Abra no navegador e verifique cada secao. Liste qualquer problema visual que voce encontrar. Teste redimensionando a janela para verificar responsividade em mobile, tablet e desktop.
```

Se houver problemas:

```
Corrija os seguintes problemas que encontrei:
1. [descreva o problema 1]
2. [descreva o problema 2]
Faca as correcoes e me mostre o diff.
```

Commit:

```
Faca commit com: "feat: CSS responsivo completo para todas as secoes (mobile-first)"
```

### 3.4 JavaScript Interativo

```
Crie o arquivo js/main.js com as seguintes funcionalidades, usando JavaScript vanilla ES6+:

1. **Menu Hamburger (Mobile):**
   - Toggle do menu ao clicar no botao hamburger
   - Fechar menu ao clicar em um link
   - Fechar menu ao clicar fora
   - Aria-expanded no botao, aria-hidden no menu
   - Trap focus dentro do menu quando aberto

2. **Scroll Suave:**
   - Interceptar cliques em links de ancoragem (#secao)
   - Scroll suave com behavior: 'smooth'
   - Offset para compensar o header sticky
   - Atualizar URL sem reload

3. **Header Sticky com Sombra:**
   - Adicionar classe 'header--scrolled' quando scroll > 50px
   - Usar IntersectionObserver ou scroll event com throttle
   - Remover sombra quando voltar ao topo

4. **Animacoes ao Scroll (Reveal):**
   - Usar IntersectionObserver para detectar elementos entrando no viewport
   - Adicionar classe 'revealed' com CSS transition
   - Threshold de 0.1 (10% visivel)
   - Respeitar prefers-reduced-motion
   - Elementos iniciam com opacity 0 e translateY(20px)

5. **Validacao do Formulario:**
   - Validar email com regex antes de submit
   - Mostrar mensagem de erro inline
   - Mostrar mensagem de sucesso ao submeter
   - Prevenir submit padrao (e um formulario fake)
   - Aria-live region para mensagens de feedback

6. **Active Section Highlight:**
   - Destacar link do menu correspondente a secao visivel
   - Usar IntersectionObserver
   - Classe 'nav__link--active' no link correspondente

Garanta que todo o JavaScript respeite acessibilidade e funcione sem JavaScript (degradacao graciosa -- o site deve ser usavel sem JS, apenas sem as features interativas).
```

Commit:

```
Faca commit com: "feat: JavaScript interativo com menu, scroll, animacoes e validacao"
```

---

## Parte 4: Workflow TDD

### 4.1 Escrever Testes Primeiro

Agora vamos praticar TDD. Limpe o contexto antes:

```
/clear
```

Inicie nova conversa focada em testes:

```
Leia o arquivo js/main.js e a estrutura do index.html. Depois, crie testes automatizados usando Jest com jsdom para as seguintes funcionalidades:

Arquivo: tests/menu.test.js
- Teste: menu hamburger abre ao clicar no botao
- Teste: menu fecha ao clicar em um link de navegacao
- Teste: menu fecha ao clicar fora dele
- Teste: aria-expanded e atualizado corretamente
- Teste: menu inicia fechado

Arquivo: tests/scroll.test.js
- Teste: header recebe classe 'header--scrolled' ao scrollar
- Teste: header perde a classe ao voltar ao topo
- Teste: links de ancoragem chamam scrollIntoView

Arquivo: tests/form.test.js
- Teste: email vazio mostra erro
- Teste: email invalido mostra erro
- Teste: email valido mostra sucesso
- Teste: mensagem de erro tem aria-live
- Teste: submit e prevenido (nao recarrega pagina)

Arquivo: tests/animations.test.js
- Teste: IntersectionObserver e criado
- Teste: elementos recebem classe 'revealed' quando visivel
- Teste: animacoes sao desabilitadas com prefers-reduced-motion

Cada teste deve ter descricao clara em portugues. Use beforeEach para setup do DOM necessario.
```

### 4.2 Rodar os Testes e Ver Falhas

```
Execute npx jest --verbose e me mostre os resultados. Quantos testes passam e quantos falham?
```

Se os testes foram escritos corretamente e o codigo ja existe, alguns podem passar. Se houver falhas:

### 4.3 Corrigir Implementacao

```
Corrija o codigo em js/main.js para que TODOS os testes passem. Para cada teste que falha:
1. Explique por que esta falhando
2. Faca a correcao necessaria
3. Execute o teste novamente para confirmar

Continue ate todos os testes passarem (100% green).
```

### 4.4 Adicionar Novos Testes e Features

Agora vamos adicionar uma feature nova com TDD puro:

```
Quero adicionar um botao "Voltar ao Topo" que aparece quando o usuario scroll mais de 500px.

PRIMEIRO: escreva os testes em tests/back-to-top.test.js:
- Teste: botao esta oculto inicialmente
- Teste: botao aparece apos scroll > 500px
- Teste: botao some quando volta ao topo
- Teste: clicar no botao faz scroll suave para o topo
- Teste: botao tem aria-label "Voltar ao topo"
- Teste: botao e acessivel por teclado

NAO implemente o feature ainda. Apenas os testes.
```

Depois que os testes estiverem escritos:

```
Agora execute os testes de back-to-top. Todos devem falhar (red).
Confirme que estao falhando pelos motivos corretos (feature nao implementada, nao erro de teste).
```

Agora implemente:

```
Implemente o botao "Voltar ao Topo" no index.html, css/styles.css e js/main.js.
Execute os testes apos cada mudanca. Continue ate todos passarem (green).
```

Commit:

```
Faca commit com: "feat: botao voltar ao topo com TDD (testes primeiro, implementacao depois)"
```

### 4.5 Verificar Cobertura

```
Execute npx jest --coverage e me mostre o relatorio. Quais funcoes nao estao cobertas? Crie testes adicionais para atingir pelo menos 80% de cobertura em js/main.js.
```

Commit:

```
Faca commit com: "test: aumentar cobertura de testes para 80%+"
```

---

## Parte 5: Acessibilidade (WCAG)

### 5.1 Auditoria de Acessibilidade

```
/clear
```

```
Faca uma auditoria completa de acessibilidade no index.html, css/styles.css e js/main.js. Verifique cada um dos seguintes criterios WCAG 2.1 AA:

1. **Percepcao:**
   - Todas as imagens tem alt text descritivo?
   - Contraste de texto (minimo 4.5:1 para texto normal, 3:1 para texto grande)?
   - Informacao nao depende apenas de cor?
   - Conteudo funciona com zoom 200%?

2. **Operabilidade:**
   - Todos os elementos interativos sao acessiveis por teclado?
   - Existe indicador visivel de foco (focus-visible)?
   - Existe skip link funcional?
   - Nao ha armadilhas de teclado (keyboard trap)?
   - Titulos seguem hierarquia correta (h1 > h2 > h3)?

3. **Compreensao:**
   - Formularios tem labels associados?
   - Mensagens de erro sao claras e associadas ao campo?
   - Navegacao e consistente?
   - Lang e definido no html?

4. **Robustez:**
   - HTML e valido (sem erros de parsing)?
   - Aria roles e properties estao corretos?
   - Nome, papel e valor acessiveis para todos componentes?

Liste TODOS os problemas encontrados com severidade (critico, alto, medio, baixo) e corrija TODOS os criticos e altos.
```

Commit:

```
Faca commit com: "fix: correcoes de acessibilidade WCAG 2.1 AA (contraste, aria, keyboard)"
```

### 5.2 Teste com Screen Reader (Simulado)

```
Simule a navegacao da pagina como um usuario de screen reader. Leia o HTML na ordem do DOM e me diga:
1. Qual seria a experiencia de navegacao por headings?
2. Qual seria a experiencia de navegacao por landmarks (header, nav, main, footer)?
3. O formulario e compreensivel apenas pelo audio?
4. As animacoes atrapalham a experiencia?
5. Sugira melhorias especificas para a experiencia de screen reader.
```

---

## Parte 6: Git Workflow Completo

### 6.1 Revisar Historico

```
/clear
```

```
Execute git log --oneline e me mostre o historico de commits. Avalie:
1. As mensagens seguem o padrao convencional (feat:, fix:, test:)?
2. Cada commit e atomico (uma mudanca logica por commit)?
3. A ordem faz sentido para alguem lendo o historico?
Sugira melhorias se necessario.
```

### 6.2 Criar Branch de Feature

Vamos adicionar uma nova feature usando branch workflow:

```
Crie uma branch chamada feature/dark-mode e implemente:
1. Botao toggle claro/escuro no header
2. CSS com prefers-color-scheme e variaveis CSS alternativas
3. Salvar preferencia no localStorage
4. Transicao suave entre temas
5. Teste automatizado para o toggle

Use git checkout -b feature/dark-mode antes de comecar.
Faca commits incrementais conforme implementa cada parte.
```

### 6.3 Claude Faz Code Review

```
Antes de fazer merge, faca uma revisao critica do codigo que voce acabou de escrever na branch feature/dark-mode.

Avalie:
1. Qualidade do codigo (legibilidade, DRY, KISS)
2. Acessibilidade do toggle (aria-label, anuncio para screen reader)
3. Edge cases (localStorage indisponivel, primeira visita sem preferencia)
4. Performance (repaints desnecessarios ao trocar tema)
5. Testes adequados

Liste problemas e corrija-os antes do merge.
```

### 6.4 Merge e Tag

```
Faca merge da branch feature/dark-mode na main:
1. git checkout main
2. git merge feature/dark-mode
3. git branch -d feature/dark-mode (deletar branch)
4. Crie uma tag v1.0.0 com: git tag -a v1.0.0 -m "v1.0.0: Landing page completa com dark mode"
```

### 6.5 Criar Pull Request (se usando GitHub)

Se voce tiver um repositorio remoto no GitHub:

```
Crie um repositorio no GitHub chamado zenkai-landing e faca push de todo o codigo.
Depois crie um Pull Request da branch feature/dark-mode para main com:
- Titulo descritivo
- Descricao com screenshots (links placeholder)
- Lista de mudancas
- Checklist de review

Use os comandos git e gh para isso.
```

---

## Parte 7: Deploy

### 7.1 Preparacao para Deploy

```
/clear
```

```
Antes do deploy, faca uma checklist final:
1. Todos os testes passam? Execute npx jest
2. Lint sem erros? Execute npx eslint js/ && npx stylelint css/ && npx htmlhint index.html
3. HTML valido?
4. Todas as imagens tem alt?
5. Meta tags de SEO estao completas (title, description, og:image)?
6. Favicon existe?
7. Robots.txt existe?
8. Sitemap.xml basico existe?

Crie os arquivos faltantes (favicon placeholder, robots.txt, sitemap.xml) e corrija qualquer erro de lint.
```

Commit:

```
Faca commit com: "chore: preparacao para deploy (SEO, favicon, robots.txt, sitemap)"
```

### 7.2 Deploy na Netlify

**Opcao A: Via CLI**

```
Me guie no deploy via Netlify CLI:
1. Instalar: npm install -g netlify-cli
2. Login: netlify login
3. Criar site: netlify init
4. Deploy de preview: netlify deploy
5. Deploy de producao: netlify deploy --prod

Me mostre os comandos exatos e o que esperar em cada etapa.
```

**Opcao B: Via Git (CI/CD automatico)**

```
Configure o deploy automatico na Netlify via Git:
1. Crie um arquivo netlify.toml na raiz com:
   - Build command: (nenhum, site estatico)
   - Publish directory: . (raiz)
   - Headers de seguranca (X-Frame-Options, CSP basico)
   - Redirects se necessario
2. Me mostre como conectar o repositorio GitHub na Netlify

Crie o arquivo netlify.toml completo.
```

Exemplo do `netlify.toml` que Claude deve gerar:

```toml
[build]
  publish = "."

[[headers]]
  for = "/*"
  [headers.values]
    X-Frame-Options = "DENY"
    X-XSS-Protection = "1; mode=block"
    X-Content-Type-Options = "nosniff"
    Referrer-Policy = "strict-origin-when-cross-origin"

[[headers]]
  for = "/css/*"
  [headers.values]
    Cache-Control = "public, max-age=31536000, immutable"

[[headers]]
  for = "/js/*"
  [headers.values]
    Cache-Control = "public, max-age=31536000, immutable"

[[headers]]
  for = "/assets/*"
  [headers.values]
    Cache-Control = "public, max-age=31536000, immutable"
```

### 7.3 Deploy na Vercel

```
Como alternativa, configure o deploy na Vercel:
1. Crie um arquivo vercel.json na raiz com:
   - Framework: null (site estatico)
   - Output directory: .
   - Headers de seguranca
   - Rewrites se necessario
2. Me mostre como fazer deploy via CLI: npx vercel
3. E como configurar deploy automatico via Git

Crie o arquivo vercel.json completo.
```

Exemplo do `vercel.json`:

```json
{
  "headers": [
    {
      "source": "/(.*)",
      "headers": [
        { "key": "X-Frame-Options", "value": "DENY" },
        { "key": "X-Content-Type-Options", "value": "nosniff" },
        { "key": "Referrer-Policy", "value": "strict-origin-when-cross-origin" }
      ]
    },
    {
      "source": "/css/(.*)",
      "headers": [
        { "key": "Cache-Control", "value": "public, max-age=31536000, immutable" }
      ]
    }
  ]
}
```

### 7.4 Deploy no GitHub Pages

```
Como terceira alternativa, configure GitHub Pages:
1. Crie um arquivo .github/workflows/deploy.yml com GitHub Actions
2. Configure para fazer deploy automatico no push para main
3. Me mostre como habilitar Pages nas configuracoes do repositorio

Crie o workflow completo.
```

Exemplo do workflow:

```yaml
name: Deploy to GitHub Pages

on:
  push:
    branches: [main]

permissions:
  contents: read
  pages: write
  id-token: write

concurrency:
  group: "pages"
  cancel-in-progress: false

jobs:
  deploy:
    environment:
      name: github-pages
      url: ${{ steps.deployment.outputs.page_url }}
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@v4
      - name: Setup Pages
        uses: actions/configure-pages@v4
      - name: Upload artifact
        uses: actions/upload-pages-artifact@v3
        with:
          path: '.'
      - name: Deploy to GitHub Pages
        id: deployment
        uses: actions/deploy-pages@v4
```

Commit:

```
Faca commit com: "chore: configuracoes de deploy (Netlify, Vercel, GitHub Pages)"
```

---

## Parte 8: Refinamentos Finais

### 8.1 Performance

```
Analise a performance da landing page e sugira otimizacoes:
1. CSS critico inline no <head>?
2. Lazy loading de imagens abaixo do fold?
3. Preload de fontes?
4. Minificacao de CSS e JS para producao?
5. Compressao de imagens?

Implemente as otimizacoes que fazem sentido para um site estatico simples.
```

### 8.2 SEO Final

```
Revise o SEO da pagina:
1. Title tag otimizado (50-60 chars)?
2. Meta description otimizada (150-160 chars)?
3. Open Graph tags completas?
4. Twitter Card tags?
5. Structured data (JSON-LD) para Organization?
6. Canonical URL?
7. Heading hierarchy correta?

Adicione o que estiver faltando.
```

Commit final:

```
Faca commit com: "feat: otimizacoes de performance e SEO"
Depois crie a tag v1.1.0 com: git tag -a v1.1.0 -m "v1.1.0: Otimizacoes de performance e SEO"
Faca push de tudo: git push origin main --tags
```

---

## Lab Pratico Completo

### Checklist de Conclusao

Ao final deste modulo, verifique que voce completou todos os itens:

- [ ] Projeto criado do zero com Claude Code
- [ ] CLAUDE.md configurado com comandos, estilo e arquitetura
- [ ] settings.json com permissoes apropriadas
- [ ] Plan Mode usado para planejar antes de implementar
- [ ] HTML semantico com todas as 7 secoes
- [ ] CSS mobile-first responsivo com BEM
- [ ] JavaScript interativo com 6+ funcionalidades
- [ ] TDD praticado: testes escritos antes da implementacao
- [ ] 80%+ de cobertura de testes
- [ ] Acessibilidade WCAG 2.1 AA auditada e corrigida
- [ ] Git workflow com commits convencionais
- [ ] Branch workflow com feature branch e merge
- [ ] Code review feito pelo Claude
- [ ] Deploy configurado em pelo menos uma plataforma
- [ ] SEO e performance otimizados
- [ ] Projeto publicado na internet

### Desafios Extras

1. **Internacionalizacao**: adicione suporte a ingles com toggle de idioma
2. **Blog Section**: adicione uma secao de blog com posts em markdown
3. **Contact Form Real**: integre com Formspree ou Netlify Forms
4. **Analytics**: adicione Google Analytics ou Plausible
5. **PWA**: transforme em Progressive Web App com service worker
6. **Lighthouse 100**: atinja score 100 em todas as categorias do Lighthouse

### Reflexao

Ao concluir, responda:

1. Em que momentos o Claude Code foi mais util?
2. Onde voce precisou corrigir ou guiar o Claude?
3. Qual o custo total da sessao (`/cost`)?
4. Quanto tempo levaria sem o Claude Code?
5. O que voce faria diferente na proxima vez?

---

## Resumo dos Prompts Usados

| Etapa | Prompt (resumido) |
|-------|-------------------|
| Setup | "Crie CLAUDE.md para este projeto..." |
| Settings | "Crie .claude/settings.json com permissoes..." |
| Deps | "Inicialize npm e instale dependencias de dev..." |
| Plan | "Analise requisitos e crie plano de implementacao..." |
| HTML | "Implemente index.html com 7 secoes semanticas..." |
| CSS Base | "Crie css/styles.css com variaveis e reset..." |
| CSS Secoes | "Implemente estilos por secao com BEM e media queries..." |
| JS | "Crie js/main.js com menu, scroll, animacoes, form..." |
| Testes | "Crie testes Jest para menu, scroll, form, animacoes..." |
| TDD | "Escreva testes para [feature], depois implemente..." |
| A11y | "Auditoria completa WCAG 2.1 AA..." |
| Git | "Faca commit com: [mensagem convencional]" |
| Review | "Revise criticamente o codigo da branch..." |
| Deploy | "Configure deploy na [plataforma]..." |
| SEO | "Revise SEO e adicione o que falta..." |

---

> "Construir um projeto completo do zero e a melhor forma de consolidar todos os conceitos. Nao tenha pressa -- o processo e tao importante quanto o resultado."

[Proximo: Modulo 17 - Projeto Pratico: App Full-Stack](./17-projeto-fullstack.md)
