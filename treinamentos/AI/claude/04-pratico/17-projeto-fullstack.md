# Modulo 17 - Projeto Pratico: App Full-Stack

> Construa um gerador de propostas comerciais completo com autenticacao, pagamentos e deploy, usando Claude Code como seu engenheiro par

---

## Objetivo do Modulo

Neste modulo voce vai construir um **aplicativo full-stack de producao**: um gerador de propostas comerciais com autenticacao de usuarios, CRUD completo, integracoes com Stripe para pagamentos e deploy na Vercel. Tudo usando Claude Code como parceiro de desenvolvimento.

Este projeto simula um cenario real de trabalho: um SaaS que precisa de autenticacao, banco de dados, pagamentos e deploy profissional. Voce vai usar Claude Code nao apenas para escrever codigo, mas para configurar infraestrutura, criar testes, revisar codigo e automatizar deploy.

Ao final deste modulo, voce tera:

- Um app Next.js full-stack funcionando em producao
- Autenticacao completa com Supabase (email, OAuth)
- CRUD de propostas comerciais com TDD
- Integracao com Stripe para planos pagos
- MCP servers e skills customizadas para o projeto
- Pipeline de deploy automatizado na Vercel

**Tempo estimado**: 6-8 horas (pode dividir em varias sessoes)

---

## Pre-requisitos

- Modulos 01 a 16 concluidos
- Node.js 18+ e npm/pnpm instalados
- Conta GitHub
- Conta Supabase (gratuita): https://supabase.com
- Conta Stripe (modo teste gratuito): https://stripe.com
- Conta Vercel (gratuita): https://vercel.com
- Claude Code instalado e autenticado

---

## Stack Tecnologica

| Camada | Tecnologia | Funcao |
|--------|-----------|--------|
| Frontend | Next.js 14+ (App Router) | Interface de usuario |
| Linguagem | TypeScript | Tipagem estatica |
| Estilo | Tailwind CSS | Estilizacao utilitaria |
| Auth | Supabase Auth | Autenticacao e autorizacao |
| Database | Supabase (PostgreSQL) | Banco de dados |
| Pagamentos | Stripe | Checkout, subscriptions |
| ORM | Supabase Client | Queries tipadas |
| Testes | Vitest + Testing Library | Testes unitarios e integracao |
| Deploy | Vercel | Hosting e CI/CD |

---

## Parte 1: Setup Completo do Projeto

### 1.1 Criar Projeto Next.js com Claude Code

```bash
mkdir -p ~/projetos/proposta-ai
cd ~/projetos/proposta-ai
claude
```

Primeiro prompt:

```
Crie um projeto Next.js com as seguintes especificacoes:
- Next.js 14+ com App Router
- TypeScript strict mode
- Tailwind CSS
- ESLint + Prettier configurados
- Vitest + Testing Library para testes
- Estrutura de pastas organizada

Use o comando: npx create-next-app@latest . --typescript --tailwind --eslint --app --src-dir --import-alias "@/*"

Apos criar, instale dependencias adicionais:
- @supabase/supabase-js @supabase/ssr (Supabase)
- stripe @stripe/stripe-js (Stripe)
- vitest @testing-library/react @testing-library/jest-dom jsdom (Testes)
- prettier prettier-plugin-tailwindcss (Formatacao)
- zod (Validacao de schemas)
- lucide-react (Icones)
- react-hook-form @hookform/resolvers (Formularios)
- date-fns (Datas)

Configure vitest.config.ts com jsdom environment e setup file.
Configure prettier com tailwind plugin.
```

### 1.2 Criar CLAUDE.md Detalhado

```
Crie o CLAUDE.md do projeto com as seguintes informacoes:

# Projeto: Proposta AI - Gerador de Propostas Comerciais

## Sobre
SaaS para criacao e gerenciamento de propostas comerciais. Next.js 14 App Router + TypeScript + Supabase + Stripe.

## Comandos
- Dev: `npm run dev` (porta 3000)
- Build: `npm run build`
- Test: `npx vitest run`
- Test watch: `npx vitest`
- Test coverage: `npx vitest run --coverage`
- Lint: `npm run lint`
- Format: `npx prettier --write .`
- Type check: `npx tsc --noEmit`
- Supabase types: `npx supabase gen types typescript --project-id $SUPABASE_PROJECT_ID > src/types/database.ts`

## Arquitetura
- src/app/ - App Router (pages, layouts, API routes)
- src/components/ - Componentes React reutilizaveis
- src/components/ui/ - Componentes de UI base (Button, Input, Card, etc)
- src/lib/ - Utilitarios e configuracoes (supabase client, stripe client)
- src/services/ - Logica de negocio (propostas, usuarios, pagamentos)
- src/types/ - TypeScript types e database types
- src/hooks/ - Custom React hooks
- src/tests/ - Testes

## Estilo de Codigo
- TypeScript strict: sem any, sem ts-ignore
- Componentes como funcoes (nao classes)
- Server Components por padrao, 'use client' apenas quando necessario
- Tailwind para estilizacao, sem CSS modules
- Zod para validacao de dados do usuario
- react-hook-form para formularios
- Erros tratados com try/catch e mensagens amigaveis
- Nomes em ingles para codigo, portugues para UI e comentarios

## Padroes
- API routes em src/app/api/ seguindo REST
- Supabase client: createClient em src/lib/supabase/server.ts (server) e client.ts (client)
- Middleware de auth em middleware.ts
- Protecao de rotas: redirecionar para /login se nao autenticado
- Componentes de UI na pasta ui/ seguindo padrao shadcn-like

## Git
- Commits em portugues, convencional: feat:, fix:, docs:, test:, refactor:, chore:
- Branches: feature/descricao, bugfix/descricao
- Rodar testes e lint antes de commits

## Variaveis de Ambiente
- NEXT_PUBLIC_SUPABASE_URL - URL do projeto Supabase
- NEXT_PUBLIC_SUPABASE_ANON_KEY - Chave anonima do Supabase
- SUPABASE_SERVICE_ROLE_KEY - Chave de servico (server-side only)
- STRIPE_SECRET_KEY - Chave secreta do Stripe
- STRIPE_WEBHOOK_SECRET - Secret do webhook Stripe
- NEXT_PUBLIC_STRIPE_PUBLISHABLE_KEY - Chave publica do Stripe
- NEXT_PUBLIC_APP_URL - URL da aplicacao
```

### 1.3 Configurar .claude/ Completo

```
Configure o diretorio .claude/ completo para este projeto:

1. .claude/settings.json com permissoes:
   - Allow: Bash(npm run *), Bash(npx vitest*), Bash(npx tsc*), Bash(npx prettier*), Bash(npx supabase*), Bash(git *), Bash(npm install*)
   - Deny: Bash(rm -rf /*)

2. .claude/rules/typescript.md:
   - Sempre usar tipos explicitos em funcoes publicas
   - Preferir interfaces para objetos, types para unions
   - Nunca usar 'any' -- usar 'unknown' e fazer type narrowing
   - Export types ao lado das funcoes que os usam

3. .claude/rules/testing.md:
   - Todo service deve ter testes
   - Todo API route deve ter testes de integracao
   - Testes seguem padrao AAA (Arrange, Act, Assert)
   - Nomear testes em portugues: "deve retornar erro quando..."
   - Minimo 70% de cobertura

4. .claude/rules/api-design.md:
   - API routes retornam NextResponse.json()
   - Erros seguem formato: { error: string, code: string }
   - Sucesso segue formato: { data: T }
   - Validar input com Zod em todo endpoint
   - Rate limiting em endpoints publicos

Crie todos esses arquivos.
```

### 1.4 Criar .env.local Template

```
Crie um arquivo .env.example com todas as variaveis de ambiente necessarias (com valores placeholder) e adicione .env.local ao .gitignore. As variaveis sao:

NEXT_PUBLIC_SUPABASE_URL=https://seu-projeto.supabase.co
NEXT_PUBLIC_SUPABASE_ANON_KEY=sua-anon-key
SUPABASE_SERVICE_ROLE_KEY=sua-service-role-key
STRIPE_SECRET_KEY=sk_test_xxx
STRIPE_WEBHOOK_SECRET=whsec_xxx
NEXT_PUBLIC_STRIPE_PUBLISHABLE_KEY=pk_test_xxx
NEXT_PUBLIC_APP_URL=http://localhost:3000
```

### 1.5 Commit Inicial

```
Faca o commit inicial com a mensagem: "feat: setup do projeto Next.js com TypeScript, Supabase, Stripe e ferramentas de dev"

Inclua todos os arquivos exceto .env.local e node_modules.
```

---

## Parte 2: Autenticacao com Supabase

### 2.1 Setup do Projeto Supabase

Antes de codar, configure o Supabase:

1. Acesse https://supabase.com e crie um novo projeto
2. Anote a **Project URL** e **anon key** (Settings > API)
3. Copie a **service_role key** (Settings > API, cuidado: nao expor no cliente)
4. Habilite os providers de auth desejados (Settings > Authentication > Providers):
   - Email/Password (ja habilitado por padrao)
   - Google OAuth (opcional, requer Google Cloud Console)
   - GitHub OAuth (opcional, requer GitHub OAuth App)

Copie as credenciais para seu `.env.local`:

```
Crie o arquivo .env.local com os valores reais do Supabase (eu vou fornecer):

NEXT_PUBLIC_SUPABASE_URL=https://xxxxx.supabase.co
NEXT_PUBLIC_SUPABASE_ANON_KEY=eyJhbGc...
SUPABASE_SERVICE_ROLE_KEY=eyJhbGc...
NEXT_PUBLIC_APP_URL=http://localhost:3000

(Os valores do Stripe serao adicionados depois)
```

### 2.2 Configurar Supabase Client

```
Crie os clientes Supabase seguindo as best practices para Next.js App Router:

1. src/lib/supabase/client.ts - Cliente para componentes client-side ('use client')
   - Usar createBrowserClient do @supabase/ssr
   - Singleton pattern

2. src/lib/supabase/server.ts - Cliente para server components e API routes
   - Usar createServerClient do @supabase/ssr
   - Configurar cookies corretamente para App Router
   - Funcao async que recebe cookies()

3. src/lib/supabase/middleware.ts - Cliente para middleware
   - Usar createServerClient com configuracao de middleware
   - Refresh de tokens automatico

4. src/types/database.ts - Placeholder para tipos do banco (vamos gerar depois)

Siga a documentacao oficial do Supabase para SSR com Next.js.
```

### 2.3 Middleware de Autenticacao

```
Crie o arquivo middleware.ts na raiz do src/ com as seguintes regras:

1. Refresh automatico do token em toda requisicao
2. Rotas publicas (nao requer auth): /, /login, /signup, /auth/callback, /api/webhooks/*
3. Rotas protegidas (requer auth): /dashboard/*, /api/* (exceto webhooks)
4. Se usuario nao autenticado acessar rota protegida: redirecionar para /login
5. Se usuario autenticado acessar /login ou /signup: redirecionar para /dashboard
6. Configurar matcher para ignorar _next/static, _next/image, favicon.ico
```

### 2.4 Paginas de Auth

```
Crie as seguintes paginas de autenticacao:

1. src/app/(auth)/login/page.tsx:
   - Formulario com email e senha
   - Botao de login
   - Link para cadastro
   - Botoes de OAuth (Google, GitHub) se configurados
   - Mensagens de erro inline
   - Loading state no botao
   - Validacao com zod + react-hook-form

2. src/app/(auth)/signup/page.tsx:
   - Formulario com nome, email e senha
   - Confirmacao de senha
   - Checkbox de termos de uso
   - Link para login
   - Validacao completa
   - Mensagem de "verifique seu email" apos cadastro

3. src/app/(auth)/layout.tsx:
   - Layout centrado na tela
   - Logo no topo
   - Card contendo o formulario
   - Estilo clean e profissional com Tailwind

4. src/app/auth/callback/route.ts:
   - Handler para callback de OAuth
   - Trocar code por session
   - Redirecionar para /dashboard

Todos os componentes devem ser client components ('use client') pois usam formularios interativos.
Use Server Actions para as funcoes de login/signup.
```

### 2.5 Server Actions para Auth

```
Crie src/app/(auth)/actions.ts com Server Actions para autenticacao:

1. signInWithEmail(formData: FormData):
   - Extrair email e password
   - Validar com Zod
   - Chamar supabase.auth.signInWithPassword()
   - Retornar erro ou redirecionar para /dashboard

2. signUpWithEmail(formData: FormData):
   - Extrair nome, email, password
   - Validar com Zod (email valido, senha minimo 8 chars, etc)
   - Chamar supabase.auth.signUp() com metadata (nome)
   - Retornar mensagem de verificacao de email

3. signOut():
   - Chamar supabase.auth.signOut()
   - Redirecionar para /login

4. signInWithOAuth(provider: 'google' | 'github'):
   - Chamar supabase.auth.signInWithOAuth()
   - Redirecionar para URL do provider
```

### 2.6 Testar Autenticacao

```
Execute npm run dev e teste manualmente:
1. Acesse http://localhost:3000/signup e crie uma conta
2. Verifique se recebeu email de confirmacao (ou desabilite confirmacao no Supabase para dev)
3. Faca login com as credenciais
4. Verifique que /dashboard esta acessivel
5. Verifique que /login redireciona para /dashboard quando logado
6. Teste logout

Me diga se encontrou algum erro e corrija.
```

Commit:

```
Faca commit com: "feat: autenticacao completa com Supabase (login, signup, OAuth, middleware)"
```

---

## Parte 3: Schema do Banco de Dados

### 3.1 Criar Tabelas no Supabase

```
Crie um arquivo supabase/migrations/001_initial_schema.sql com o schema do banco de dados:

-- Tabela de perfis de usuario (complementa auth.users)
CREATE TABLE profiles (
  id UUID PRIMARY KEY REFERENCES auth.users(id) ON DELETE CASCADE,
  full_name TEXT NOT NULL,
  company_name TEXT,
  company_logo_url TEXT,
  phone TEXT,
  plan TEXT NOT NULL DEFAULT 'free' CHECK (plan IN ('free', 'pro', 'enterprise')),
  stripe_customer_id TEXT UNIQUE,
  stripe_subscription_id TEXT UNIQUE,
  proposals_count INTEGER NOT NULL DEFAULT 0,
  proposals_limit INTEGER NOT NULL DEFAULT 5,
  created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- Tabela de propostas
CREATE TABLE proposals (
  id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  user_id UUID NOT NULL REFERENCES profiles(id) ON DELETE CASCADE,
  title TEXT NOT NULL,
  client_name TEXT NOT NULL,
  client_email TEXT,
  client_company TEXT,
  status TEXT NOT NULL DEFAULT 'draft' CHECK (status IN ('draft', 'sent', 'viewed', 'accepted', 'rejected', 'expired')),
  content JSONB NOT NULL DEFAULT '{}',
  total_value DECIMAL(10,2),
  valid_until DATE,
  sent_at TIMESTAMPTZ,
  viewed_at TIMESTAMPTZ,
  responded_at TIMESTAMPTZ,
  created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- Tabela de itens da proposta
CREATE TABLE proposal_items (
  id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  proposal_id UUID NOT NULL REFERENCES proposals(id) ON DELETE CASCADE,
  description TEXT NOT NULL,
  quantity INTEGER NOT NULL DEFAULT 1,
  unit_price DECIMAL(10,2) NOT NULL,
  sort_order INTEGER NOT NULL DEFAULT 0,
  created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- Tabela de templates
CREATE TABLE templates (
  id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  user_id UUID NOT NULL REFERENCES profiles(id) ON DELETE CASCADE,
  name TEXT NOT NULL,
  description TEXT,
  content JSONB NOT NULL DEFAULT '{}',
  is_default BOOLEAN NOT NULL DEFAULT FALSE,
  created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- Indices
CREATE INDEX idx_proposals_user_id ON proposals(user_id);
CREATE INDEX idx_proposals_status ON proposals(status);
CREATE INDEX idx_proposal_items_proposal_id ON proposal_items(proposal_id);
CREATE INDEX idx_templates_user_id ON templates(user_id);

-- RLS (Row Level Security)
ALTER TABLE profiles ENABLE ROW LEVEL SECURITY;
ALTER TABLE proposals ENABLE ROW LEVEL SECURITY;
ALTER TABLE proposal_items ENABLE ROW LEVEL SECURITY;
ALTER TABLE templates ENABLE ROW LEVEL SECURITY;

-- Policies: usuarios so acessam seus proprios dados
CREATE POLICY "Users can view own profile" ON profiles FOR SELECT USING (auth.uid() = id);
CREATE POLICY "Users can update own profile" ON profiles FOR UPDATE USING (auth.uid() = id);

CREATE POLICY "Users can view own proposals" ON proposals FOR SELECT USING (auth.uid() = user_id);
CREATE POLICY "Users can create own proposals" ON proposals FOR INSERT WITH CHECK (auth.uid() = user_id);
CREATE POLICY "Users can update own proposals" ON proposals FOR UPDATE USING (auth.uid() = user_id);
CREATE POLICY "Users can delete own proposals" ON proposals FOR DELETE USING (auth.uid() = user_id);

CREATE POLICY "Users can view own proposal items" ON proposal_items FOR SELECT USING (
  EXISTS (SELECT 1 FROM proposals WHERE proposals.id = proposal_items.proposal_id AND proposals.user_id = auth.uid())
);
CREATE POLICY "Users can manage own proposal items" ON proposal_items FOR ALL USING (
  EXISTS (SELECT 1 FROM proposals WHERE proposals.id = proposal_items.proposal_id AND proposals.user_id = auth.uid())
);

CREATE POLICY "Users can view own templates" ON templates FOR SELECT USING (auth.uid() = user_id);
CREATE POLICY "Users can manage own templates" ON templates FOR ALL USING (auth.uid() = user_id);

-- Trigger para atualizar updated_at
CREATE OR REPLACE FUNCTION update_updated_at()
RETURNS TRIGGER AS $$
BEGIN
  NEW.updated_at = NOW();
  RETURN NEW;
END;
$$ LANGUAGE plpgsql;

CREATE TRIGGER profiles_updated_at BEFORE UPDATE ON profiles FOR EACH ROW EXECUTE FUNCTION update_updated_at();
CREATE TRIGGER proposals_updated_at BEFORE UPDATE ON proposals FOR EACH ROW EXECUTE FUNCTION update_updated_at();
CREATE TRIGGER templates_updated_at BEFORE UPDATE ON templates FOR EACH ROW EXECUTE FUNCTION update_updated_at();

-- Trigger para criar profile apos signup
CREATE OR REPLACE FUNCTION handle_new_user()
RETURNS TRIGGER AS $$
BEGIN
  INSERT INTO profiles (id, full_name)
  VALUES (NEW.id, COALESCE(NEW.raw_user_meta_data->>'full_name', NEW.email));
  RETURN NEW;
END;
$$ LANGUAGE plpgsql SECURITY DEFINER;

CREATE TRIGGER on_auth_user_created AFTER INSERT ON auth.users FOR EACH ROW EXECUTE FUNCTION handle_new_user();

Me mostre o SQL completo e instrucoes de como executar no Supabase SQL Editor.
```

### 3.2 Gerar Tipos TypeScript

```
Crie o arquivo src/types/database.ts com os tipos TypeScript que representam o schema do banco.

Para cada tabela, crie:
- Type Row (dados como retornados do banco)
- Type Insert (dados para inserir, campos opcionais com defaults)
- Type Update (dados para atualizar, todos opcionais)

Exemplo de formato:
export type Profile = {
  id: string
  full_name: string
  company_name: string | null
  // ...
}

export type ProfileInsert = Omit<Profile, 'created_at' | 'updated_at'>
export type ProfileUpdate = Partial<Omit<Profile, 'id' | 'created_at'>>

Faca o mesmo para Proposal, ProposalItem e Template.

Tambem crie um type Database que mapeia tabela -> Row/Insert/Update (compativel com supabase-js).
```

Commit:

```
Faca commit com: "feat: schema do banco com RLS, tipos TypeScript e migration"
```

---

## Parte 4: CRUD de Propostas com TDD

### 4.1 Escrever Testes do Service Primeiro

Limpe contexto:

```
/clear
```

```
Leia o schema do banco em src/types/database.ts e o CLAUDE.md. Depois, crie testes para o service de propostas ANTES de implementar o service.

Arquivo: src/services/__tests__/proposals.test.ts

Testes a criar (usando Vitest + mocks do Supabase):

describe('ProposalService', () => {
  describe('list', () => {
    - deve retornar lista de propostas do usuario
    - deve retornar lista vazia quando nao ha propostas
    - deve filtrar por status quando fornecido
    - deve paginar resultados (limit/offset)
    - deve ordenar por created_at decrescente por padrao
  })

  describe('getById', () => {
    - deve retornar proposta com itens quando existe
    - deve retornar null quando nao existe
    - deve retornar null quando proposta e de outro usuario
  })

  describe('create', () => {
    - deve criar proposta com dados validos
    - deve retornar erro quando titulo esta vazio
    - deve retornar erro quando client_name esta vazio
    - deve retornar erro quando usuario atingiu limite de propostas
    - deve incrementar proposals_count no profile
  })

  describe('update', () => {
    - deve atualizar proposta existente
    - deve retornar erro quando proposta nao existe
    - deve retornar erro quando proposta nao pertence ao usuario
    - nao deve permitir atualizar proposta com status 'accepted'
  })

  describe('delete', () => {
    - deve deletar proposta e seus itens
    - deve retornar erro quando proposta nao existe
    - deve decrementar proposals_count no profile
  })

  describe('addItem', () => {
    - deve adicionar item a proposta
    - deve calcular total_value da proposta apos adicionar
  })

  describe('removeItem', () => {
    - deve remover item da proposta
    - deve recalcular total_value apos remover
  })

  describe('updateStatus', () => {
    - deve atualizar status de draft para sent (e setar sent_at)
    - deve atualizar status de sent para viewed (e setar viewed_at)
    - nao deve permitir transicao invalida (ex: draft -> accepted)
  })
})

Mock o Supabase client com vi.mock(). Cada teste deve ser independente.
NAO implemente o service ainda -- apenas os testes.
```

### 4.2 Executar Testes (Todos Devem Falhar)

```
Execute npx vitest run src/services/__tests__/proposals.test.ts e confirme que TODOS os testes falham porque o service nao existe. Me mostre a saida.
```

### 4.3 Implementar o Service

```
Agora implemente src/services/proposals.ts para fazer TODOS os testes passarem.

O service deve:
1. Receber o Supabase client como parametro (dependency injection para facilitar testes)
2. Implementar cada metodo (list, getById, create, update, delete, addItem, removeItem, updateStatus)
3. Validar inputs com Zod
4. Retornar tipos consistentes: { data: T } ou { error: string, code: string }
5. Tratar erros do Supabase graciosamente
6. Validar transicoes de status com state machine simples

Execute os testes apos implementar cada metodo. Continue ate 100% green.
```

### 4.4 Testes e Implementacao das API Routes

```
/clear
```

```
Agora crie as API routes e seus testes. Para CADA route, escreva o teste PRIMEIRO, depois implemente.

Arquivo: src/app/api/proposals/route.ts
- GET /api/proposals - Listar propostas (com query params: status, page, limit)
- POST /api/proposals - Criar proposta

Arquivo: src/app/api/proposals/[id]/route.ts
- GET /api/proposals/:id - Buscar proposta por ID com itens
- PUT /api/proposals/:id - Atualizar proposta
- DELETE /api/proposals/:id - Deletar proposta

Arquivo: src/app/api/proposals/[id]/items/route.ts
- POST /api/proposals/:id/items - Adicionar item
- DELETE /api/proposals/:id/items/:itemId - Remover item

Arquivo: src/app/api/proposals/[id]/status/route.ts
- PATCH /api/proposals/:id/status - Atualizar status

Para os testes, crie:
- src/app/api/proposals/__tests__/route.test.ts
- Testar respostas 200, 201, 400, 401, 404
- Testar validacao de input
- Testar autorizacao (sem token = 401)

Cada route deve:
- Validar auth via Supabase
- Validar input com Zod
- Chamar o ProposalService
- Retornar NextResponse.json() com status correto
```

Execute testes:

```
Execute npx vitest run e me mostre resultados completos. Corrija qualquer falha.
```

Commit:

```
Faca commit com: "feat: CRUD completo de propostas com TDD (service + API routes + testes)"
```

---

## Parte 5: Interface do Dashboard

### 5.1 Layout do Dashboard

```
/clear
```

```
Crie o layout e paginas do dashboard:

1. src/app/(dashboard)/layout.tsx:
   - Sidebar com navegacao (Dashboard, Propostas, Templates, Configuracoes)
   - Header com nome do usuario, avatar, dropdown com logout
   - Area de conteudo principal
   - Sidebar colapsavel no mobile (hamburger)
   - Server Component que busca o profile do usuario

2. src/app/(dashboard)/dashboard/page.tsx:
   - Cards com metricas: total de propostas, propostas enviadas, taxa de aceitacao, valor total
   - Lista das 5 propostas mais recentes
   - Botao "Nova Proposta"
   - Grafico simples de propostas por mes (pode ser um chart CSS ou SVG)

3. src/components/ui/Button.tsx - Componente Button reutilizavel com variantes
4. src/components/ui/Card.tsx - Componente Card reutilizavel
5. src/components/ui/Input.tsx - Componente Input com label e erro
6. src/components/ui/Badge.tsx - Badge para status (draft=cinza, sent=azul, accepted=verde, etc)
7. src/components/ui/Table.tsx - Tabela responsiva
8. src/components/ui/Modal.tsx - Modal com overlay

Todos os componentes de UI devem ser acessiveis (aria-labels, keyboard navigation, focus management no modal).
Use Tailwind para estilizacao. Componentes de UI sao client components.
```

### 5.2 Pagina de Listagem de Propostas

```
Crie src/app/(dashboard)/propostas/page.tsx:

- Tabela com colunas: Titulo, Cliente, Status (badge colorido), Valor, Data, Acoes
- Filtro por status (tabs: Todas, Rascunho, Enviadas, Aceitas, Rejeitadas)
- Busca por titulo ou cliente
- Paginacao
- Botao "Nova Proposta" no topo
- Acoes por linha: Editar, Duplicar, Deletar (com confirmacao)
- Loading skeleton enquanto carrega
- Estado vazio quando nao ha propostas ("Crie sua primeira proposta!")

Buscar dados via fetch no Server Component. Filtros e paginacao via search params na URL.
```

### 5.3 Formulario de Proposta (Criar/Editar)

```
Crie src/app/(dashboard)/propostas/nova/page.tsx e src/app/(dashboard)/propostas/[id]/editar/page.tsx:

Formulario com as seguintes secoes:

1. **Informacoes Basicas:**
   - Titulo da proposta
   - Nome do cliente
   - Email do cliente
   - Empresa do cliente
   - Data de validade

2. **Itens da Proposta:**
   - Lista dinamica de itens (adicionar/remover)
   - Cada item: descricao, quantidade, preco unitario, subtotal (calculado)
   - Total geral calculado em tempo real
   - Drag & drop para reordenar (opcional)

3. **Conteudo:**
   - Textarea rico para descricao/escopo do trabalho
   - Termos e condicoes
   - Selecionar template (optional)

4. **Acoes:**
   - Salvar como rascunho
   - Enviar para cliente (muda status para 'sent')
   - Cancelar

Use react-hook-form com resolvers/zod para validacao.
Salvar automaticamente (autosave) a cada 30 segundos no rascunho.
```

### 5.4 Pagina de Visualizacao da Proposta

```
Crie src/app/(dashboard)/propostas/[id]/page.tsx:

Visualizacao da proposta em formato profissional:
- Header com logo da empresa, dados do remetente
- Dados do cliente
- Tabela de itens com precos
- Total
- Termos e condicoes
- Status atual com timeline (criada -> enviada -> visualizada -> aceita/rejeitada)
- Acoes: Editar (se rascunho), Enviar (se rascunho), Duplicar, Exportar PDF (placeholder), Deletar

E crie uma versao publica (sem auth):
src/app/proposta/[id]/page.tsx
- Mesma visualizacao mas sem sidebar/header do dashboard
- Botao "Aceitar Proposta" e "Rejeitar Proposta"
- Ao abrir, atualiza status para 'viewed'
```

Commit:

```
Faca commit com: "feat: interface completa do dashboard (listagem, formulario, visualizacao)"
```

---

## Parte 6: Integracao Stripe

### 6.1 Configurar Stripe

Antes de codar, configure o Stripe:

1. Acesse https://dashboard.stripe.com (modo teste)
2. Copie a **Publishable key** e **Secret key** (Developers > API keys)
3. Crie 2 produtos com precos:
   - **Pro** ($29/mes): crie produto, adicione preco recorrente mensal
   - **Enterprise** ($99/mes): crie produto, adicione preco recorrente mensal
4. Anote os **Price IDs** (price_xxx)

Atualize o `.env.local`:

```
Adicione ao .env.local:

STRIPE_SECRET_KEY=sk_test_xxx
NEXT_PUBLIC_STRIPE_PUBLISHABLE_KEY=pk_test_xxx
STRIPE_WEBHOOK_SECRET=whsec_xxx (sera gerado depois)
STRIPE_PRICE_PRO=price_xxx
STRIPE_PRICE_ENTERPRISE=price_xxx
```

### 6.2 Stripe Client e Helpers

```
Crie os seguintes arquivos para integracao Stripe:

1. src/lib/stripe/server.ts:
   - Inicializar Stripe com chave secreta
   - Helper: createCheckoutSession(userId, priceId)
   - Helper: createCustomerPortalSession(customerId)
   - Helper: getSubscription(subscriptionId)
   - Helper: cancelSubscription(subscriptionId)

2. src/lib/stripe/client.ts:
   - Inicializar loadStripe com chave publica
   - Export do stripe promise

3. src/lib/stripe/config.ts:
   - Mapeamento de planos: { pro: { priceId, name, features, limit }, enterprise: { ... } }
   - Plano free com features e limite
```

### 6.3 API Routes do Stripe

```
Crie as API routes para Stripe:

1. src/app/api/stripe/checkout/route.ts (POST):
   - Receber priceId no body
   - Verificar usuario autenticado
   - Criar ou buscar Stripe customer (vincular ao profile)
   - Criar Checkout Session com success_url e cancel_url
   - Retornar URL da session

2. src/app/api/stripe/portal/route.ts (POST):
   - Verificar usuario autenticado
   - Buscar stripe_customer_id do profile
   - Criar Customer Portal Session
   - Retornar URL

3. src/app/api/webhooks/stripe/route.ts (POST):
   - Verificar assinatura do webhook (STRIPE_WEBHOOK_SECRET)
   - Tratar eventos:
     - checkout.session.completed: atualizar plano do usuario
     - customer.subscription.updated: atualizar plano
     - customer.subscription.deleted: reverter para free
     - invoice.payment_failed: marcar como inadimplente
   - Retornar 200 para o Stripe

IMPORTANTE: A rota de webhook NAO deve verificar auth (e chamada pelo Stripe, nao pelo usuario).
Adicione /api/webhooks/* na lista de rotas publicas do middleware.
```

### 6.4 Pagina de Pricing

```
Crie src/app/(dashboard)/configuracoes/plano/page.tsx:

- Cards com os 3 planos (Free, Pro, Enterprise)
- Plano atual destacado
- Features de cada plano em lista com check/x
- Limites: Free (5 propostas), Pro (50 propostas), Enterprise (ilimitado)
- Botao "Assinar" nos planos pagos (abre Stripe Checkout)
- Botao "Gerenciar Assinatura" se ja e assinante (abre Customer Portal)
- Badge "Atual" no plano ativo
- Comparativo de features em tabela

Tambem crie um componente src/components/UpgradePrompt.tsx:
- Exibido quando usuario atinge limite de propostas
- "Voce atingiu o limite de X propostas. Faca upgrade para criar mais."
- Botoes para cada plano pago
```

### 6.5 Testar Stripe em Modo Teste

```
Me guie nos testes do Stripe:

1. Como configurar Stripe CLI para webhooks locais:
   stripe listen --forward-to localhost:3000/api/webhooks/stripe

2. Cartoes de teste:
   - Sucesso: 4242 4242 4242 4242
   - Falha: 4000 0000 0000 0002
   - Requer autenticacao: 4000 0025 0000 3155

3. Fluxo de teste:
   - Criar conta no app
   - Ir para pagina de planos
   - Clicar em "Assinar Pro"
   - Completar checkout com cartao de teste
   - Verificar que plano atualizou no profile
   - Verificar que limite de propostas aumentou
   - Testar portal para cancelar
   - Verificar que voltou para free

Me diga como verificar cada passo.
```

Commit:

```
Faca commit com: "feat: integracao Stripe completa (checkout, webhooks, portal, planos)"
```

---

## Parte 7: MCP Servers e Skills Customizadas

### 7.1 MCP Server do Supabase

```
/clear
```

```
Configure um MCP server para acessar o banco Supabase diretamente via Claude Code.

Instale o MCP server de PostgreSQL:
claude mcp add --transport stdio supabase-db -- npx -y @bytebase/dbhub --dsn "postgresql://postgres:[PASSWORD]@db.[PROJECT_ID].supabase.co:5432/postgres"

Substitua PASSWORD e PROJECT_ID pelos valores reais (encontrados em Supabase > Settings > Database).

Depois teste:
- Pergunte ao Claude: "Quantas propostas existem no banco?"
- Pergunte: "Me mostre os ultimos 5 usuarios cadastrados"
- Pergunte: "Qual o valor total de propostas aceitas?"
```

### 7.2 MCP Server do GitHub

```
Configure o MCP server do GitHub para gerenciar PRs e issues:

claude mcp add --transport http github https://api.githubcopilot.com/mcp/

Autentique via:
/mcp -> github -> Authenticate

Teste:
- Pergunte: "Crie uma issue no repositorio proposta-ai com titulo 'Adicionar exportacao PDF'"
- Pergunte: "Liste as issues abertas do projeto"
```

### 7.3 Configurar .mcp.json do Projeto

```
Crie o arquivo .claude/.mcp.json para compartilhar a configuracao de MCP com o time:

{
  "mcpServers": {
    "supabase-db": {
      "command": "npx",
      "args": ["-y", "@bytebase/dbhub", "--dsn", "postgresql://postgres:$SUPABASE_DB_PASSWORD@db.$SUPABASE_PROJECT_ID.supabase.co:5432/postgres"],
      "env": {
        "SUPABASE_DB_PASSWORD": "",
        "SUPABASE_PROJECT_ID": ""
      }
    }
  }
}

E crie .claude/.mcp.local.json (gitignored) com os valores reais das variaveis.
```

### 7.4 Skill de Deploy

```
Crie a skill .claude/skills/deploy/SKILL.md:

---
name: deploy
description: Faz deploy da aplicacao na Vercel com verificacoes pre-deploy
argument-hint: "[ambiente: preview|production]"
allowed-tools: Bash, Read, Grep
---

## Deploy da Aplicacao

Antes de fazer deploy, execute as seguintes verificacoes:

1. **Type check**: `npx tsc --noEmit` - deve passar sem erros
2. **Lint**: `npm run lint` - deve passar sem erros
3. **Testes**: `npx vitest run` - todos devem passar
4. **Build**: `npm run build` - deve compilar sem erros

Se QUALQUER verificacao falhar, PARE e reporte o erro. NAO faca deploy com erros.

Se todas passarem:
- Para preview: `npx vercel`
- Para production: `npx vercel --prod`

Reporte:
- URL do deploy
- Resultado de cada verificacao
- Tempo total
```

### 7.5 Skill de Database Migration

```
Crie a skill .claude/skills/db-migrate/SKILL.md:

---
name: db-migrate
description: Cria e executa migrations no Supabase
argument-hint: "[descricao da mudanca]"
allowed-tools: Bash, Read, Write, Grep
---

## Database Migration

Para criar uma nova migration:

1. Liste migrations existentes em supabase/migrations/
2. Determine o proximo numero sequencial (ex: 002, 003, etc)
3. Crie o arquivo: supabase/migrations/[numero]_[descricao].sql
4. Escreva o SQL da migration incluindo:
   - CREATE/ALTER TABLE
   - Indices necessarios
   - RLS policies para novas tabelas
   - Triggers se necessario
   - Comentarios explicando cada mudanca
5. Mostre o SQL para aprovacao antes de executar
6. Apos aprovacao, instrua o usuario a executar no Supabase SQL Editor

Apos executar, atualize src/types/database.ts com os novos tipos.
```

### 7.6 Skill de Geracao de Proposta

```
Crie a skill .claude/skills/gerar-proposta/SKILL.md:

---
name: gerar-proposta
description: Gera conteudo para uma proposta comercial usando IA
argument-hint: "[descricao do servico/projeto]"
allowed-tools: Read, Grep
model: sonnet
context: fork
---

## Gerador de Conteudo de Proposta

Com base na descricao fornecida ($ARGUMENTS), gere o conteudo de uma proposta comercial profissional:

1. **Escopo do Trabalho**: descricao detalhada do que sera entregue
2. **Metodologia**: como o trabalho sera executado
3. **Cronograma**: fases com estimativa de tempo
4. **Entregaveis**: lista de itens entregues ao final
5. **Itens e Precos**: sugestao de itens com valores estimados
6. **Termos e Condicoes**: termos padrao (pagamento, revisoes, propriedade intelectual)

Use linguagem profissional e persuasiva em portugues.
Formate como JSON compativel com o campo 'content' da tabela proposals.
```

Commit:

```
Faca commit com: "feat: MCP servers, skills customizadas (deploy, migration, geracao de proposta)"
```

---

## Parte 8: Deploy na Vercel

### 8.1 Preparar para Deploy

```
/clear
```

```
Prepare o projeto para deploy na Vercel:

1. Verifique que o build funciona: npm run build
2. Verifique que nao ha erros de TypeScript: npx tsc --noEmit
3. Verifique que todos os testes passam: npx vitest run
4. Verifique que nao ha segredos hardcoded no codigo (grep por sk_test, password, secret)
5. Crie um arquivo vercel.json com:
   - Build settings
   - Environment variable validation
   - Headers de seguranca
   - Rewrites se necessario
6. Atualize o README.md com instrucoes de setup
```

### 8.2 Configurar Vercel

```
Me guie no deploy na Vercel:

1. Login: npx vercel login
2. Link do projeto: npx vercel link
3. Configurar variaveis de ambiente:
   npx vercel env add NEXT_PUBLIC_SUPABASE_URL
   npx vercel env add NEXT_PUBLIC_SUPABASE_ANON_KEY
   npx vercel env add SUPABASE_SERVICE_ROLE_KEY
   npx vercel env add STRIPE_SECRET_KEY
   npx vercel env add STRIPE_WEBHOOK_SECRET
   npx vercel env add NEXT_PUBLIC_STRIPE_PUBLISHABLE_KEY
   npx vercel env add STRIPE_PRICE_PRO
   npx vercel env add STRIPE_PRICE_ENTERPRISE

4. Deploy preview: npx vercel
5. Testar no preview URL
6. Deploy producao: npx vercel --prod

Me diga como configurar cada variavel e o que testar apos o deploy.
```

### 8.3 Configurar Webhook do Stripe em Producao

```
Apos ter a URL de producao da Vercel, configure o webhook do Stripe:

1. Acessar Stripe Dashboard > Developers > Webhooks
2. Adicionar endpoint: https://seu-app.vercel.app/api/webhooks/stripe
3. Selecionar eventos:
   - checkout.session.completed
   - customer.subscription.updated
   - customer.subscription.deleted
   - invoice.payment_failed
4. Copiar o webhook signing secret
5. Adicionar como variavel de ambiente na Vercel:
   npx vercel env add STRIPE_WEBHOOK_SECRET

Me mostre o passo a passo detalhado.
```

### 8.4 CI/CD com GitHub + Vercel

```
Configure o deploy automatico:

1. Conecte o repositorio GitHub na Vercel (vercel.com > Import Project)
2. Configure:
   - Production branch: main
   - Preview branches: todas as outras
   - Build command: npm run build
   - Output directory: .next
3. Crie um GitHub Action que roda antes do deploy (testes e lint):

.github/workflows/ci.yml:
- Trigger: push e pull_request para main
- Jobs: lint, type-check, test, build
- Falhar o PR se qualquer job falhar

Crie o workflow completo.
```

Exemplo do workflow:

```yaml
name: CI

on:
  push:
    branches: [main]
  pull_request:
    branches: [main]

jobs:
  quality:
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@v4
      - uses: actions/setup-node@v4
        with:
          node-version: '20'
          cache: 'npm'
      - run: npm ci
      - name: Type Check
        run: npx tsc --noEmit
      - name: Lint
        run: npm run lint
      - name: Test
        run: npx vitest run --coverage
      - name: Build
        run: npm run build
```

Commit:

```
Faca commit com: "chore: configuracao de deploy Vercel e CI/CD com GitHub Actions"
```

---

## Parte 9: Finalizacao e Polish

### 9.1 Error Handling Global

```
Implemente tratamento de erro global:

1. src/app/error.tsx - Error boundary para erros de runtime
2. src/app/not-found.tsx - Pagina 404 customizada
3. src/app/loading.tsx - Loading global com skeleton
4. src/components/ErrorBoundary.tsx - Error boundary reutilizavel

Cada pagina deve ter design consistente com o resto do app.
Inclua botao "Tentar novamente" e "Voltar ao inicio".
```

### 9.2 Loading States e Otimizacoes

```
Adicione loading states e otimizacoes:

1. Suspense boundaries em cada pagina com skeletons
2. Optimistic updates na listagem de propostas (ao deletar, remover da UI antes da confirmacao do servidor)
3. Revalidacao de dados com revalidatePath apos mutations
4. Cache de dados estaticos com force-static onde possivel
5. Lazy loading de componentes pesados (modal, formulario rico)
```

### 9.3 Testes Finais

```
Execute a suite completa de testes e me mostre a cobertura:

npx vitest run --coverage

Me diga:
1. Quantos testes no total?
2. Quantos passam/falham?
3. Cobertura por arquivo
4. Quais arquivos criticos tem menos de 70%?

Crie testes adicionais para atingir 70% minimo nos services e API routes.
```

Commit final:

```
Faca commit com: "feat: error handling, loading states e cobertura de testes"
Crie tag v1.0.0: git tag -a v1.0.0 -m "v1.0.0: MVP do Proposta AI"
Push: git push origin main --tags
```

---

## Lab Pratico Completo

### Checklist de Conclusao

- [ ] Projeto Next.js criado e configurado com TypeScript
- [ ] CLAUDE.md detalhado e efetivo
- [ ] .claude/ configurado (settings, rules, skills)
- [ ] Autenticacao Supabase completa (email, middleware, rotas protegidas)
- [ ] Schema do banco com RLS e tipos TypeScript
- [ ] CRUD de propostas com TDD (testes primeiro)
- [ ] Service layer com validacao Zod
- [ ] API routes RESTful com tratamento de erros
- [ ] Dashboard com listagem, formulario e visualizacao
- [ ] Integracao Stripe (checkout, webhooks, portal)
- [ ] MCP server do Supabase configurado
- [ ] Skills customizadas (deploy, migration, geracao de proposta)
- [ ] Deploy na Vercel com variaveis de ambiente
- [ ] CI/CD com GitHub Actions
- [ ] 70%+ de cobertura de testes

### Desafios Extras

1. **Exportar PDF**: gerar PDF da proposta com @react-pdf/renderer
2. **Email**: enviar proposta por email com Resend ou SendGrid
3. **Dashboard Analytics**: graficos reais com Recharts ou Chart.js
4. **Templates**: sistema completo de templates reutilizaveis
5. **Multi-tenancy**: suporte a times/organizacoes
6. **Notificacoes**: notificar quando proposta e visualizada (WebSocket ou Supabase Realtime)
7. **i18n**: internacionalizacao com next-intl
8. **Rate Limiting**: implementar rate limiting nos API routes com upstash/ratelimit

### Reflexao

1. Qual a diferenca de produtividade usando TDD com Claude Code vs sem TDD?
2. Como o MCP server do banco de dados mudou seu workflow de debug?
3. As skills customizadas economizaram tempo? Em quais tarefas?
4. Qual o custo total das sessoes Claude Code para este projeto (`/cost`)?
5. Quais partes voce refaria diferente?

---

## Resumo dos Prompts Usados

| Etapa | Prompt (resumido) |
|-------|-------------------|
| Setup | "Crie projeto Next.js com TypeScript, Tailwind, Supabase, Stripe..." |
| CLAUDE.md | "Crie CLAUDE.md com comandos, arquitetura, padroes..." |
| .claude/ | "Configure settings.json, rules de TS, testing, API..." |
| Auth | "Crie clientes Supabase para server, client, middleware..." |
| Auth UI | "Crie paginas de login e signup com validacao..." |
| Schema | "Crie migration SQL com tabelas, RLS, triggers..." |
| TDD | "Crie testes do ProposalService ANTES de implementar..." |
| Service | "Implemente o service para fazer todos testes passarem..." |
| API | "Crie API routes REST com validacao Zod..." |
| Dashboard | "Crie layout do dashboard com sidebar, header..." |
| Stripe | "Configure checkout, webhooks, portal..." |
| MCP | "Configure MCP server de PostgreSQL e GitHub..." |
| Skills | "Crie skill de deploy com verificacoes pre-deploy..." |
| Deploy | "Configure Vercel com variaveis de ambiente..." |
| CI/CD | "Crie GitHub Action com lint, test, build..." |

---

> "Um projeto full-stack e a prova de fogo para qualquer ferramenta de desenvolvimento. Se Claude Code sobrevive a este projeto, ele sobrevive a qualquer coisa."

[Anterior: Modulo 16 - Projeto Web](./16-projeto-web.md) | [Proximo: Modulo 18 - Projeto Final](./18-projeto-final.md)
