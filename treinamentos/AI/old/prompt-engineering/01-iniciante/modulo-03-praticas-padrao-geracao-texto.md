# Modulo 03 - Praticas Padrao para Geracao de Texto

> Analogia Feynman: Um LLM e como um chef que cozinha incrivelmente bem, mas serve a comida jogada num prato qualquer. Quando voce especifica o formato de saida (JSON, YAML, CSV), voce esta dando ao chef pratos bonitos, talheres e uma apresentacao profissional. O sabor e o mesmo, mas agora da pra servir no restaurante.

---

## Teoria (30%)

### Por que Formato Importa?

Quando voce usa um LLM em producao (dentro de um app, sistema ou pipeline), voce precisa que a saida seja **parseavel** - ou seja, que um programa consiga ler e processar automaticamente.

Texto livre e otimo para humanos, mas pessimo para maquinas. Formatos estruturados resolvem isso.

### Formatos de Saida Estruturada

| Formato | Quando Usar | Vantagem | Desvantagem |
|---------|-------------|----------|-------------|
| **Lista** | Enumeracoes simples | Facil de ler | Pouco estruturada |
| **JSON** | APIs, integracao com sistemas | Padrao universal | Verboso, precisa escapar aspas |
| **YAML** | Configuracao, dados legíveis | Legível, suporta comentarios | Sensível a indentacao |
| **CSV** | Dados tabulares, planilhas | Leve, abre no Excel | Sem hierarquia |
| **Mermaid** | Diagramas, fluxogramas | Visual, versionavel | Sintaxe especifica |

### JSON vs YAML - Quando Usar Cada Um

**JSON** (JavaScript Object Notation):
```json
{
  "produto": "Notebook",
  "preco": 4500.00,
  "tags": ["eletronico", "portatil"],
  "disponivel": true
}
```

**YAML** (YAML Ain't Markup Language):
```yaml
# Dados do produto
produto: Notebook
preco: 4500.00
tags:
  - eletronico
  - portatil
disponivel: true
```

**Vantagens do YAML sobre JSON:**
- Suporta comentarios (linhas com `#`)
- Nao precisa de aspas na maioria dos casos
- Nao precisa de virgulas ou chaves
- Mais legivel para humanos
- Ideal para configuracoes (Docker Compose, Kubernetes, GitHub Actions)

**Quando usar JSON:** integracoes com APIs, front-end, quando a maquina e o consumidor principal.
**Quando usar YAML:** arquivos de configuracao, dados que humanos vao ler e editar.

### Parsing de Saidas com Python

Quando o LLM gera dados estruturados, voce precisa fazer o parsing (extrair os dados):

```python
import json
import yaml
import csv
from io import StringIO

# Parsing JSON
resposta_json = '{"nome": "Ana", "idade": 28}'
dados = json.loads(resposta_json)
print(dados["nome"])  # Ana

# Parsing YAML
resposta_yaml = "nome: Ana\nidade: 28"
dados = yaml.safe_load(resposta_yaml)
print(dados["nome"])  # Ana

# Parsing CSV
resposta_csv = "nome,idade\nAna,28\nCarlos,35"
leitor = csv.DictReader(StringIO(resposta_csv))
for linha in leitor:
    print(linha["nome"])  # Ana, Carlos
```

### Lidando com Payloads Invalidos

LLMs podem gerar JSON/YAML invalido. Estrategias de protecao:

1. **Try/except:** Sempre envolva o parsing em tratamento de erro
2. **Validacao de schema:** Use bibliotecas como `pydantic` ou `jsonschema`
3. **Reprompting:** Se falhou, peca ao LLM para corrigir o formato
4. **Regex de limpeza:** Remova texto extra antes/depois do bloco de dados

```python
import json

def parse_seguro(resposta_llm: str) -> dict | None:
    """Tenta extrair JSON de uma resposta do LLM."""
    # Tenta parse direto
    try:
        return json.loads(resposta_llm)
    except json.JSONDecodeError:
        pass

    # Tenta extrair JSON de um bloco de codigo markdown
    import re
    match = re.search(r'```(?:json)?\s*([\s\S]*?)```', resposta_llm)
    if match:
        try:
            return json.loads(match.group(1))
        except json.JSONDecodeError:
            pass

    return None  # Falhou - precisa de reprompting
```

---

## Pratica (70%)

### Exercicio 1: Da Lista Simples a Lista Otimizada

**Objetivo:** Aprender a controlar listas geradas pelo LLM para saidas previsíveis.

**Instrucoes:**
1. Comece com um prompt generico de lista
2. Otimize progressivamente ate ter controle total

**Prompt para usar - Versao Ingenua:**
```
Liste frutas brasileiras.
/ List Brazilian fruits.
```

**Prompt para usar - Versao Otimizada:**
```
Liste exatamente 8 frutas nativas do Brasil.
Regras:
- Use bullet points (-)
- Uma fruta por linha
- Formato: - [Nome popular] ([nome cientifico])
- Ordene alfabeticamente
- Nao inclua introducao, comentarios ou conclusao
- Nao numere os itens

Exemplo:
- Acerola (Malpighia emarginata)
- Caju (Anacardium occidentale)

/ List exactly 8 fruits native to Brazil.
Rules:
- Use bullet points (-)
- One fruit per line
- Format: - [Common name] ([scientific name])
- Sort alphabetically
- Do not include introduction, comments or conclusion
- Do not number the items

Example:
- Acerola (Malpighia emarginata)
- Cashew (Anacardium occidentale)
```

**O que observar:**
- O prompt ingenuo gerou quantas frutas? Com explicacoes desnecessarias?
- O prompt otimizado seguiu todas as regras?
- Qual seria mais facil de usar em um sistema automatizado?

**Resultado esperado:** A versao otimizada gera uma lista limpa, previsível e parseavel. A versao ingenua provavelmente inclui introducoes, explicacoes e um numero variavel de itens.

---

### Exercicio 2: Outline Hierarquico com Parsing

**Objetivo:** Gerar uma estrutura hierarquica e aprender a extrair informacao dela.

**Instrucoes:**
1. Gere um outline estruturado de artigo
2. Copie a saida e pense em como faria o parsing

**Prompt para usar:**
```
Crie um outline para um artigo "Guia de Home Office Produtivo".

Formato obrigatorio (Markdown hierarquico):
# [Titulo]
## [Secao] (exatamente 4 secoes)
### [Subsecao] (exatamente 3 por secao)
- [Ponto chave] (exatamente 2 por subsecao)

Nao adicione texto fora dessa estrutura. Nenhuma introducao ou conclusao
fora do outline.

/ Create an outline for an article "Productive Home Office Guide".

Mandatory format (hierarchical Markdown):
# [Title]
## [Section] (exactly 4 sections)
### [Subsection] (exactly 3 per section)
- [Key point] (exactly 2 per subsection)

Do not add text outside this structure. No introduction or conclusion
outside the outline.
```

**O que observar:**
- O LLM respeitou a quantidade exata? (4 secoes, 3 subsecoes, 2 pontos)
- A hierarquia esta consistente?
- Se voce fosse fazer parsing com regex, seria facil?

**Resultado esperado:** Um outline limpo com exatamente 4 secoes, 12 subsecoes e 24 pontos chave. Qualquer desvio indica que o prompt precisa de ajuste.

---

### Exercicio 3: Catalogo de Produtos em JSON

**Objetivo:** Gerar JSON valido e parseable com Python.

**Instrucoes:**
1. Peca ao LLM para gerar um catalogo em JSON
2. Copie o JSON e valide com Python
3. Trate possiveis erros

**Prompt para usar:**
```
Gere um catalogo de 5 produtos de uma loja de informatica em formato JSON.

Schema obrigatorio:
{
  "catalogo": [
    {
      "id": int,
      "nome": string,
      "categoria": string (uma de: "notebook", "periferico", "componente"),
      "preco_brl": float,
      "estoque": int,
      "tags": [string]
    }
  ]
}

Regras:
- Retorne APENAS o JSON, sem texto antes ou depois
- Sem comentarios dentro do JSON
- Precos realisticos para o mercado brasileiro
- IDs sequenciais comecando em 1
- 2 a 4 tags por produto

/ Generate a catalog of 5 products from a computer store in JSON format.

Mandatory schema:
[same schema]

Rules:
- Return ONLY the JSON, no text before or after
- No comments inside the JSON
- Realistic prices for the Brazilian market
- Sequential IDs starting at 1
- 2 to 4 tags per product
```

**Codigo Python para validacao:**
```python
import json

resposta = """[COLE A RESPOSTA DO LLM AQUI]"""

try:
    dados = json.loads(resposta)
    catalogo = dados["catalogo"]
    print(f"Produtos carregados: {len(catalogo)}")
    for p in catalogo:
        print(f"  {p['id']}. {p['nome']} - R${p['preco_brl']:.2f}")
        assert isinstance(p['id'], int), f"ID invalido: {p['id']}"
        assert p['categoria'] in ['notebook', 'periferico', 'componente']
        assert len(p['tags']) >= 2
    print("Validacao OK!")
except json.JSONDecodeError as e:
    print(f"JSON invalido: {e}")
except (KeyError, AssertionError) as e:
    print(f"Schema invalido: {e}")
```

**O que observar:**
- O JSON gerado e valido? (sem virgula final, aspas corretas, etc.)
- O LLM adicionou texto fora do JSON mesmo com a instrucao?
- O schema foi respeitado?

**Resultado esperado:** JSON valido que passa na validacao Python sem erros. Se falhar, ajuste o prompt e tente novamente.

---

### Exercicio 4: Lista de Compras em YAML com Validacao

**Objetivo:** Gerar YAML baseado em linguagem natural e validar a saida.

**Instrucoes:**
1. De uma descricao em linguagem natural
2. Peca ao LLM para converter em YAML estruturado
3. Valide com Python

**Prompt para usar:**
```
Converta esta descricao em YAML estruturado:

"Preciso comprar para o churrasco de sabado: 3kg de picanha, 2kg de linguica
toscana, 1 pacote de pao de alho (400g), 2 sacos de carvao, 1 caixa de
cerveja (12 unidades), refrigerante guarana 2L (3 unidades), e gelo 5kg.
O orcamento total e de R$350."

Schema YAML:
evento: string
data: string
orcamento_brl: float
itens:
  - nome: string
    quantidade: int
    unidade: string (kg, pacote, saco, caixa, unidade)
    categoria: string (carne, acompanhamento, bebida, outros)

Retorne APENAS o YAML, sem explicacoes ou blocos de codigo markdown.

/ Convert this description to structured YAML:

"I need to buy for Saturday's barbecue: 3kg of picanha, 2kg of
toscana sausage, 1 pack of garlic bread (400g), 2 bags of charcoal,
1 case of beer (12 units), guarana soda 2L (3 units), and 5kg ice.
Total budget is R$350."

YAML schema:
[same schema]

Return ONLY the YAML, no explanations or markdown code blocks.
```

**Codigo Python para validacao:**
```python
import yaml

resposta = """[COLE A RESPOSTA DO LLM AQUI]"""

try:
    dados = yaml.safe_load(resposta)
    print(f"Evento: {dados['evento']}")
    print(f"Orcamento: R${dados['orcamento_brl']:.2f}")
    print(f"Total de itens: {len(dados['itens'])}")

    categorias_validas = {'carne', 'acompanhamento', 'bebida', 'outros'}
    for item in dados['itens']:
        assert item['categoria'] in categorias_validas, \
            f"Categoria invalida: {item['categoria']}"
        print(f"  - {item['nome']}: {item['quantidade']} {item['unidade']}")

    print("Validacao OK!")
except yaml.YAMLError as e:
    print(f"YAML invalido: {e}")
except (KeyError, AssertionError) as e:
    print(f"Schema invalido: {e}")
```

**O que observar:**
- O YAML e valido e respeita a indentacao?
- O LLM converteu as quantidades corretamente (3kg = quantidade: 3, unidade: kg)?
- As categorias foram classificadas corretamente?

**Resultado esperado:** YAML limpo e valido que passa na validacao. A conversao de linguagem natural para dados estruturados e uma das aplicacoes mais praticas de LLMs.

---

### Exercicio 5: Dados Mock em CSV

**Objetivo:** Gerar dados ficticios em CSV para testes e prototipagem.

**Instrucoes:**
1. Peca dados de estudantes em formato CSV
2. Use os dados gerados para analise basica

**Prompt para usar:**
```
Gere dados ficticios de 10 estudantes em formato CSV.

Colunas obrigatorias:
matricula,nome,curso,semestre,nota_media,status

Regras:
- matricula: 6 digitos, comecando em 202401
- nome: nomes brasileiros realistas (variados)
- curso: um de (Ciencia da Computacao, Engenharia de Software,
  Sistemas de Informacao, Analise de Dados)
- semestre: 1 a 8
- nota_media: 4.0 a 10.0 (uma casa decimal)
- status: "aprovado" se nota >= 7.0, "recuperacao" se 5.0-6.9,
  "reprovado" se < 5.0
- Inclua o header na primeira linha
- Retorne APENAS o CSV, sem explicacoes
- Use virgula como separador (nao ponto-e-virgula)

/ Generate mock data for 10 students in CSV format.

Mandatory columns:
matricula,nome,curso,semestre,nota_media,status

Rules:
[same rules in English]
```

**Codigo Python para validacao:**
```python
import csv
from io import StringIO

resposta = """[COLE A RESPOSTA DO LLM AQUI]"""

leitor = csv.DictReader(StringIO(resposta))
for linha in leitor:
    nota = float(linha['nota_media'])
    status_esperado = (
        "aprovado" if nota >= 7.0
        else "recuperacao" if nota >= 5.0
        else "reprovado"
    )
    correto = "OK" if linha['status'] == status_esperado else "ERRO"
    print(f"{linha['nome']} | {linha['curso']} | "
          f"Nota: {nota} | Status: {linha['status']} [{correto}]")
```

**O que observar:**
- O status esta coerente com a nota media?
- Os nomes sao realistas e variados?
- O CSV abre corretamente no Excel/Google Sheets?

**Resultado esperado:** CSV valido com 10 linhas de dados consistentes. A validacao de status vs nota media deve passar sem erros.

---

### Exercicio 6: Fluxograma Mermaid via Prompt

**Objetivo:** Gerar diagramas visuais usando a sintaxe Mermaid.

**Instrucoes:**
1. Descreva um processo em linguagem natural
2. Peca ao LLM para gerar o diagrama em Mermaid
3. Visualize em mermaid.live ou no preview do VS Code

**Prompt para usar:**
```
Crie um fluxograma Mermaid para o processo de fazer um pedido em
um e-commerce, desde a escolha do produto ate a entrega.

Requisitos:
- Use flowchart TD (top-down)
- Inclua pelo menos 2 pontos de decisao (losangos)
- Inclua pelo menos 8 etapas
- Use emojis nos labels dos nos
- Inclua tratamento de erro (pagamento recusado, produto esgotado)

Retorne APENAS o codigo Mermaid, sem explicacoes.
Formato:
```mermaid
flowchart TD
    ...
```

/ Create a Mermaid flowchart for the process of placing an order
on an e-commerce site, from product selection to delivery.

Requirements:
- Use flowchart TD (top-down)
- Include at least 2 decision points (diamonds)
- Include at least 8 steps
- Use emojis in node labels
- Include error handling (payment declined, out of stock)

Return ONLY the Mermaid code, no explanations.
```

**O que observar:**
- O codigo Mermaid e valido? (teste em mermaid.live)
- Os pontos de decisao fazem sentido logicamente?
- O fluxo de erro e realista?

**Resultado esperado:** Um fluxograma funcional que pode ser renderizado. Mermaid e poderoso porque e texto versionavel (pode ir pro Git) e gera diagramas profissionais.

---

### Exercicio 7: Comparacao de Formatos (JSON vs YAML vs CSV)

**Objetivo:** Gerar os mesmos dados em 3 formatos e entender as diferencas praticas.

**Instrucoes:**
1. Peca ao LLM para gerar os mesmos dados em 3 formatos
2. Compare tamanho, legibilidade e parseabilidade

**Prompt para usar:**
```
Gere dados de 3 livros de uma biblioteca com os seguintes campos:
- titulo
- autor
- ano_publicacao
- genero
- paginas
- disponivel (sim/nao)

Gere os MESMOS 3 livros em 3 formatos diferentes, separados por
linhas horizontais (---):

FORMATO 1: JSON (array de objetos)
---
FORMATO 2: YAML (lista de itens)
---
FORMATO 3: CSV (com header)

Use livros brasileiros reais. Retorne apenas os dados, sem explicacoes.

/ Generate data for 3 books from a library with the following fields:
- titulo (title)
- autor (author)
- ano_publicacao (publication_year)
- genero (genre)
- paginas (pages)
- disponivel (available) (yes/no)

Generate the SAME 3 books in 3 different formats, separated by
horizontal lines (---):

FORMAT 1: JSON (array of objects)
---
FORMAT 2: YAML (list of items)
---
FORMAT 3: CSV (with header)

Use real Brazilian books. Return only the data, no explanations.
```

**O que observar:**
- Qual formato e mais facil de ler como humano?
- Qual formato e mais compacto (menos caracteres)?
- Qual formato seria mais facil de integrar em um app web?
- Os dados sao identicos nos 3 formatos?

**Resultado esperado:** Voce percebera que YAML e mais legivel, CSV e mais compacto, e JSON e o mais universal para integracao. Os 3 tem seus usos - nao existe formato "melhor", existe formato adequado ao contexto.

---

## Checkpoint Feynman

Antes de avancar para o proximo modulo, responda SEM consultar o material:

1. **Quando voce usaria YAML em vez de JSON?** De um exemplo pratico.
2. **O que voce faz quando o LLM gera JSON invalido?** Liste pelo menos 2 estrategias.
3. **Por que especificar formato no prompt e importante para producao?** (Dica: pense na diferenca entre humano e maquina consumindo a saida)

Se nao conseguiu responder com confianca, releia o modulo antes de prosseguir.

### Gabarito Resumido

> Tente responder antes de ler.

<details>
<summary>Clique para ver as respostas de referencia</summary>

1. **YAML em vez de JSON** quando o consumidor principal e um humano que vai ler e editar o arquivo. YAML suporta comentarios, nao precisa de aspas/chaves/virgulas, e mais legivel. Exemplo pratico: arquivos de configuracao como Docker Compose, GitHub Actions, Kubernetes manifests -- todos usam YAML porque desenvolvedores precisam editar manualmente.

2. **Quando o LLM gera JSON invalido:** (1) Use **try/except** para capturar o erro e fazer **reprompting** ("O JSON gerado esta invalido. Corrija e retorne apenas o JSON valido."). (2) Use **regex para limpar** o texto antes de parsear (extrair o JSON de dentro de blocos de codigo markdown). (3) Use **validacao de schema** com bibliotecas como Pydantic para verificar se a estrutura esta correta alem de ser JSON valido.

3. **Especificar formato e importante para producao** porque em sistemas automatizados, a saida do LLM precisa ser **parseavel por maquinas**. Texto livre e otimo para humanos lerem, mas um programa nao consegue extrair dados de forma confiavel de uma resposta em prosa. Quando voce especifica JSON, YAML ou CSV com schema definido, garante que o output pode ser processado automaticamente sem quebrar o pipeline.

</details>

---

## Resumo

- **Formato estruturado** (JSON, YAML, CSV) e essencial para usar LLMs em producao - maquinas precisam de dados previsíveis.
- **Sempre especifique o schema** no prompt - diga exatamente quais campos, tipos e restricoes voce espera.
- **YAML e ideal para humanos** (legivel, com comentarios), **JSON para maquinas** (universal, tipado), **CSV para dados tabulares** (leve, abre em planilhas).
- **Sempre valide a saida** - LLMs podem gerar formatos invalidos. Use try/except e validacao de schema.
- **Mermaid** permite gerar diagramas como texto, ideal para documentacao versionavel.
