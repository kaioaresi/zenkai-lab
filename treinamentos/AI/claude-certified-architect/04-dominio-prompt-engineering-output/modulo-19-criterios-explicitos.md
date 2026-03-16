# Modulo 19 - Criterios Explicitos / Explicit Criteria (Task Statement 4.1)

> Dominio 4: Prompt Engineering & Structured Output (20% do exame)

---

## Pergunta Gatilho

Voce configurou um code reviewer com Claude que diz "Seja conservador e reporte apenas achados de alta confianca." O time reclama que o reviewer reporta muitos falsos positivos em estilo de codigo, mas ignora bugs reais. O que esta errado e como voce conserta?

---

## Analogia Feynman

Imagine que voce contrata um inspetor de obras e diz: "Seja rigoroso." Ele vai apontar tudo -- uma parede com tom de tinta levemente diferente, um rejunte imperfeito, e tambem uma viga estrutural com rachadura. O dono do imovel fica irritado com os 50 apontamentos sobre tinta e rejunte, e para de ler o relatorio. A rachadura na viga -- o problema que podia derrubar a casa -- se perde no meio do barulho.

Agora imagine que voce diz: "Aponte APENAS: (1) problemas estruturais que comprometam seguranca, (2) instalacoes eletricas fora da norma, (3) infiltracoes ativas. Ignore acabamento estetico." O inspetor entrega 3 achados, todos criticos. O dono le, confia e age.

Criterios explicitos sao a diferenca entre um inspetor que gera barulho e um que gera acao.

---

## Teoria (30%)

### O Principio Central: Criterios Categoricos > Instrucoes Vagas

O erro mais comum ao configurar Claude para tarefas de analise (code review, auditoria, extracao) e usar instrucoes baseadas em confianca ou tom:

**ERRADO -- instrucoes vagas:**
```
Seja conservador nas suas analises.
Reporte apenas achados de alta confianca.
Evite falsos positivos.
```

**CERTO -- criterios categoricos explicitos:**
```
Reporte comentarios APENAS quando:
1. O comportamento descrito no comentario contradiz o codigo real
2. Ha bugs logicos (null pointer, off-by-one, race conditions)
3. Ha vulnerabilidades de seguranca (SQL injection, XSS, path traversal)

NAO reporte:
- Preferencias de estilo (naming conventions, espacamento)
- Sugestoes de refatoracao que nao corrigem bugs
- Padroes que funcionam mas poderiam ser "mais elegantes"
```

### Por Que "Seja Conservador" Nao Funciona

Claude interpreta "conservador" de forma imprevisivel. Em uma execucao, pode significar "reporte menos coisas." Em outra, "reporte com linguagem mais suave." O modelo nao tem uma definicao ancorada de "conservador" no contexto da SUA tarefa.

Criterios categoricos eliminam essa ambiguidade porque definem CATEGORIAS (bugs, seguranca, estilo) e ACOES (reportar, ignorar) para cada uma.

### O Problema de Confianca dos Falsos Positivos

Este e um conceito critico para o exame:

> Falsos positivos em UMA categoria destroem a confianca em TODAS as categorias.

Se Claude reporta 20 "problemas" de estilo que o time ignora, o time para de ler os reports. E quando aparece um bug real de seguranca, ele tambem e ignorado. A solucao NAO e "melhorar a confianca geral" -- e **desabilitar as categorias com alto indice de falsos positivos** enquanto voce refina os prompts para elas.

### Calibracao de Severidade com Exemplos de Codigo

Definir severidade com prosa nao funciona:
```
# ERRADO
Severidade Alta: problemas serios que precisam de atencao imediata.
Severidade Media: problemas que devem ser corrigidos em breve.
```

Definir severidade com EXEMPLOS DE CODIGO funciona:
```
# CERTO
Severidade Alta (bloqueia merge):
- Exemplo: `query = "SELECT * FROM users WHERE id = " + user_input`
  -> SQL injection. Dados do usuario concatenados diretamente na query.

- Exemplo: `if (user.role = "admin")`
  -> Assignment em vez de comparacao. Todo usuario vira admin.

Severidade Media (corrigir antes do proximo sprint):
- Exemplo: `catch (Exception e) { /* silencio */ }`
  -> Excecao engolida. Erros passam despercebidos em producao.

Severidade Baixa (nice-to-have):
- Exemplo: Variavel `x` poderia se chamar `connectionTimeout`
  -> Apenas legibilidade, sem impacto funcional. NAO REPORTE.
```

### Before/After Completo

**ANTES (prompt vago):**
```
Voce e um code reviewer experiente. Revise o codigo abaixo de forma
conservadora. Foque em problemas importantes e evite apontar coisas
triviais. Seja objetivo.
```

Resultado tipico: 15 comentarios, sendo 10 sobre estilo, 3 sobre "melhorias possiveis" e 2 sobre bugs reais. O time ignora tudo.

**DEPOIS (criterios explicitos):**
```
Voce e um code reviewer. Analise o codigo abaixo seguindo estas regras:

REPORTE (com severidade):
- CRITICO: Vulnerabilidades de seguranca (injection, XSS, auth bypass)
- CRITICO: Bugs logicos (null deref, race condition, off-by-one)
- ALTO: Comportamento descrito em comentario que contradiz o codigo
- ALTO: Error handling ausente em operacoes de I/O ou rede

NAO REPORTE:
- Convencoes de naming
- Preferencias de formatacao
- Sugestoes de refatoracao sem bug associado
- Padroes funcionais que "poderiam ser melhores"

Para cada achado, inclua:
1. Arquivo e linha
2. Categoria (seguranca/bug/error-handling)
3. Codigo problematico (trecho exato)
4. Correcao sugerida (trecho corrigido)
```

Resultado: 2-3 comentarios, todos acionaveis. O time confia e age.

---

## Armadilhas do Exame

1. **"Be conservative" como resposta correta**: Se uma opcao diz "adicionar 'be conservative' ao system prompt", ela esta ERRADA. O exame testa se voce sabe que instrucoes vagas de tom nao funcionam.

2. **Confidence thresholds como solucao**: "Peca ao modelo para reportar apenas achados com confianca acima de 80%" -- ERRADO. Claude nao tem um mecanismo confiavel de auto-calibracao de confianca numerica. Use categorias, nao numeros.

3. **Falsos positivos como problema de modelo**: O exame pode apresentar um cenario onde "o modelo gera muitos falsos positivos" e perguntar a solucao. A resposta NAO e trocar de modelo ou aumentar temperatura -- e refinar os criterios do prompt ou desabilitar categorias problematicas.

4. **Severidade definida com prosa vs exemplos de codigo**: Se a questao pede como calibrar severidade, a resposta certa envolve EXEMPLOS CONCRETOS DE CODIGO, nao descricoes abstratas como "problemas serios."

---

## Lab Pratico (70%)

### Lab 1: Transformando Criterios Vagos em Explicitos

**Cenario:** Voce recebeu este system prompt de um colega para um reviewer de Pull Requests:

```
Voce e um revisor de codigo senior. Revise os PRs com cuidado.
Seja rigoroso mas justo. Foque nos problemas que realmente importam.
Nao seja muito critico com coisas pequenas.
```

**Tarefa:**
1. Identifique TODOS os termos vagos neste prompt
2. Reescreva com criterios categoricos explicitos
3. Inclua pelo menos 3 categorias para REPORTAR e 3 para IGNORAR
4. Adicione exemplos de codigo para cada nivel de severidade

**Validacao:** Execute ambas as versoes contra este codigo Python:

```python
import os
import sqlite3

def get_user(user_id):
    # Retorna dados do usuario do banco
    conn = sqlite3.connect("app.db")
    query = f"SELECT * FROM users WHERE id = {user_id}"
    result = conn.execute(query).fetchone()
    conn.close()
    return result

def process_payment(amount, user):
    if amount > 0:
        # TODO: implementar validacao
        print(f"Processando pagamento de {amount} para {user['name']}")
        return True
    return False

class UserService:
    def __init__(self):
        self.db = sqlite3.connect("app.db")

    def delete_user(self, uid):
        self.db.execute(f"DELETE FROM users WHERE id = {uid}")
        self.db.commit()

    def list_users(self):
        x = self.db.execute("SELECT * FROM users")
        return x.fetchall()
```

**Resultado esperado com criterios explicitos:**
- SQL injection em `get_user` e `delete_user` (CRITICO)
- Falta de error handling no `process_payment` (ALTO)
- Nenhum comentario sobre naming de `x` ou `uid` (IGNORADO por criterio)

---

### Lab 2: O Efeito Falso Positivo

**Cenario:** Sua equipe usa Claude para revisar 50 PRs por semana. O reviewer atual gera em media 12 comentarios por PR. O time parou de ler porque 80% sao sobre estilo de codigo.

**Tarefa:**
1. Crie um prompt que DESABILITA a categoria "estilo" completamente
2. Mantenha apenas: seguranca, bugs logicos, error handling
3. Adicione uma secao de "triagem" que conta os achados por categoria
4. Execute contra o codigo do Lab 1 e compare a saida com e sem a categoria estilo

**Prompt base para adaptar:**
```
Analise este codigo.

Categorias ATIVAS (reportar):
- [defina aqui]

Categorias DESATIVADAS (nao mencionar sob nenhuma circunstancia):
- [defina aqui]

Formato de saida:
## Triagem
- Seguranca: X achados
- Bugs: X achados
- Error Handling: X achados

## Achados Detalhados
[para cada achado: categoria, severidade, localizacao, problema, correcao]
```

---

### Lab 3: Calibracao de Severidade com Exemplos

**Cenario:** Voce precisa configurar Claude para analisar codigo de infraestrutura (Terraform/IaC). O time nao tem consenso sobre o que e "critico" vs "medio" vs "baixo."

**Tarefa:**
1. Crie um bloco de calibracao com 2 exemplos de codigo para cada nivel:
   - CRITICO (bloqueia deploy)
   - ALTO (corrigir antes do proximo deploy)
   - INFORMATIVO (log para melhoria futura, nao bloqueia)
2. Use exemplos reais de Terraform ou CloudFormation
3. Teste com um snippet de IaC que contenha pelo menos um problema de cada nivel

**Snippet de teste:**
```hcl
resource "aws_s3_bucket" "data" {
  bucket = "company-data-prod"
}

resource "aws_s3_bucket_policy" "data" {
  bucket = aws_s3_bucket.data.id
  policy = jsonencode({
    Statement = [{
      Effect    = "Allow"
      Principal = "*"
      Action    = "s3:GetObject"
      Resource  = "${aws_s3_bucket.data.arn}/*"
    }]
  })
}

resource "aws_security_group" "web" {
  ingress {
    from_port   = 0
    to_port     = 65535
    protocol    = "tcp"
    cidr_blocks = ["0.0.0.0/0"]
  }
}

resource "aws_instance" "app" {
  ami           = "ami-12345678"
  instance_type = "t2.micro"
  # Sem tags de identificacao
}
```

---

### Lab 4: Pipeline Completo -- Criterios Explicitos em Producao

**Cenario:** Voce esta configurando Claude como reviewer no CI/CD do time. Cada PR passa por analise automatica antes de ser revisada por humanos.

**Tarefa:** Construa o system prompt completo com:
1. Criterios explicitos de reporte (3-4 categorias ativas)
2. Criterios explicitos de exclusao (2-3 categorias desativadas)
3. Calibracao de severidade com exemplos de codigo
4. Formato de saida estruturado (JSON)
5. Regra: se ZERO achados, retorne `{"findings": [], "summary": "No actionable findings"}`

**Formato de saida esperado:**
```json
{
  "findings": [
    {
      "severity": "CRITICAL",
      "category": "security",
      "file": "app/models/user.py",
      "line": 42,
      "code_snippet": "query = f\"SELECT * FROM users WHERE id = {user_id}\"",
      "description": "SQL injection via string interpolation",
      "fix": "Use parameterized query: cursor.execute('SELECT * FROM users WHERE id = ?', (user_id,))"
    }
  ],
  "triage": {
    "critical": 1,
    "high": 0,
    "informational": 0
  },
  "summary": "1 critical security finding requires immediate attention before merge."
}
```

---

## Questoes de Simulado

### Questao 1

Um time de engenharia usa Claude para revisao automatica de codigo. Os desenvolvedores reclamam que 70% dos comentarios sao sobre estilo de codigo e naming conventions, fazendo com que ignorem o relatorio inteiro -- incluindo os achados de seguranca. Qual e a melhor abordagem?

A) Adicionar "Seja mais conservador e reporte apenas problemas criticos" ao system prompt.

B) Desabilitar a categoria de estilo nos criterios do prompt e manter apenas seguranca, bugs e error handling como categorias ativas.

C) Reduzir a temperatura do modelo para 0.1 para que ele seja mais preciso e gere menos comentarios.

D) Pedir ao modelo para atribuir uma pontuacao de confianca de 0-100 a cada achado e filtrar os abaixo de 85.

<details>
<summary>Resposta</summary>

**B) Desabilitar a categoria de estilo nos criterios do prompt e manter apenas seguranca, bugs e error handling como categorias ativas.**

- A) ERRADO: "Seja mais conservador" e uma instrucao vaga que Claude interpreta de forma imprevisivel. Nao resolve o problema categorico.
- B) CERTO: Falsos positivos em uma categoria destroem a confianca em todas. A solucao e desabilitar categorias com alto indice de falsos positivos enquanto refina os prompts.
- C) ERRADO: Temperatura controla aleatoriedade na geracao, nao a qualidade dos criterios de analise. Nao resolve o problema.
- D) ERRADO: Claude nao tem mecanismo confiavel de auto-calibracao de confianca numerica. Pontuacoes auto-atribuidas nao sao confiaveis para filtragem.

</details>

### Questao 2

Voce precisa configurar Claude para classificar a severidade de achados de seguranca em codigo. Qual abordagem produz a calibracao mais consistente?

A) Definir severidade com descricoes em prosa: "Alta = problemas serios que precisam de atencao imediata."

B) Usar um threshold numerico: "Alta = confianca acima de 90% de que e um problema real."

C) Fornecer exemplos concretos de codigo para cada nivel de severidade, mostrando o padrao exato do que se qualifica como Critico, Alto e Informativo.

D) Instruir Claude a usar o framework CVSS (Common Vulnerability Scoring System) sem exemplos adicionais.

<details>
<summary>Resposta</summary>

**C) Fornecer exemplos concretos de codigo para cada nivel de severidade, mostrando o padrao exato do que se qualifica como Critico, Alto e Informativo.**

- A) ERRADO: Prosa como "problemas serios" e subjetiva e ambigua. Claude interpreta de forma inconsistente entre execucoes.
- B) ERRADO: Thresholds numericos de confianca auto-reportados nao sao confiaveis. O modelo nao tem calibracao interna confiavel.
- C) CERTO: Exemplos concretos de codigo ancoram a definicao de cada nivel. Claude generaliza a partir de exemplos muito melhor do que a partir de descricoes abstratas.
- D) ERRADO: Embora CVSS seja um framework valido, sem exemplos contextualizados ao tipo de codigo sendo analisado, a aplicacao sera inconsistente.

</details>

### Questao 3

Um arquiteto configura o seguinte prompt para code review:

```
Reporte apenas achados de alta confianca.
Nao reporte falsos positivos.
Seja conservador.
```

O reviewer identifica corretamente uma SQL injection, mas NAO a reporta. Qual e a causa mais provavel?

A) O modelo tem um bug que impede a deteccao de SQL injection.

B) A instrucao "seja conservador" fez o modelo suprimir achados que ele considerou "potencialmente controversos", incluindo achados validos.

C) A temperatura do modelo estava muito alta, causando aleatoriedade na deteccao.

D) O modelo precisa de mais contexto sobre o que e SQL injection para detectar o padrao.

<details>
<summary>Resposta</summary>

**B) A instrucao "seja conservador" fez o modelo suprimir achados que ele considerou "potencialmente controversos", incluindo achados validos.**

- A) ERRADO: Claude e capaz de detectar SQL injection. O problema nao e capacidade do modelo.
- B) CERTO: Instrucoes vagas como "seja conservador" e "nao reporte falsos positivos" criam um bias de supressao. O modelo prefere nao reportar (evitar falso positivo) a reportar algo que possa ser contestado -- mesmo que seja um achado real.
- C) ERRADO: Temperatura nao e a causa. O problema e o criterio vago no prompt.
- D) ERRADO: Claude conhece SQL injection. O problema e que o prompt o instrui a ser "conservador", o que suprime o reporte.

</details>

---

## Checkpoint Feynman

Responda SEM consultar o material:

1. **Por que "seja conservador" e uma instrucao ruim para Claude?** Explique o mecanismo pelo qual instrucoes vagas de tom falham.

2. **Como falsos positivos em uma categoria afetam as outras categorias?** Descreva o ciclo de perda de confianca e a solucao.

3. **Qual a diferenca entre calibrar severidade com prosa vs com exemplos de codigo?** De um exemplo de cada.

4. **Construa de memoria** um bloco de criterios explicitos para um code reviewer com 3 categorias ativas e 2 desativadas.

Se nao conseguiu responder com confianca os 4 pontos, releia o modulo antes de prosseguir.

<details>
<summary>Gabarito Resumido</summary>

1. **"Seja conservador"** e ambiguo porque Claude nao tem uma definicao ancorada de "conservador" no contexto da sua tarefa. Pode significar "reporte menos", "use linguagem suave" ou "so reporte certezas absolutas". Criterios categoricos ("reporte bugs e seguranca, ignore estilo") eliminam a ambiguidade com definicoes binarias por categoria.

2. **Falsos positivos em estilo** fazem o time ignorar TODOS os reports, incluindo achados criticos de seguranca. E o efeito "menino que gritou lobo". Solucao: desabilitar categorias com alto FP enquanto refina os prompts, nao tentar "melhorar tudo de uma vez."

3. **Prosa**: "Alta = problemas serios" -- subjetivo, inconsistente. **Exemplo de codigo**: `query = f"SELECT * FROM users WHERE id = {user_id}"` -> SQL injection = Critico. O modelo ancora a definicao no padrao concreto.

4. Exemplo: ATIVAS: (1) seguranca - injection, XSS, auth bypass, (2) bugs logicos - null deref, race conditions, (3) error handling - excecoes engolidas, I/O sem try/catch. DESATIVADAS: (1) estilo - naming, formatacao, espacamento, (2) refatoracao - sugestoes de melhoria sem bug associado.

</details>
