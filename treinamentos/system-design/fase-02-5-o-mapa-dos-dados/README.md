# Fase 2.5: O Mapa dos Dados

> **Pergunta Gatilho:** Se o time te pede para desenhar o banco de dados de um sistema de pedidos, voce comeca pelo diagrama das tabelas ou pelas perguntas que o sistema precisa responder em producao?

---

## A Analogia Feynman: A Biblioteca e o Balcao

Imagine uma biblioteca de bairro.

Se voce organiza os livros por cor da capa, a estante fica bonita. Mas quando alguem
pergunta "onde esta o livro de arquitetura sobre caching?", a organizacao visual nao ajuda.
O que importa e como as pessoas procuram.

Agora imagine que a biblioteca tem tres tipos de pedidos:

- "Me mostre os livros mais emprestados"
- "Quero todos os livros do autor X"
- "Quero saber se este livro ainda esta disponivel"

Se voce nao desenhou o sistema pensando nessas perguntas, o balcao vira caos.

```
CATALOGO BONITO, MAS RUIM

Livros por cor -> facil de olhar, dificil de consultar
Livros por tamanho -> organizado para o armario, nao para o usuario

CATALOGO BOM

Pergunta do usuario -> indice certo -> resposta rapida
```

**Feynman diria:** *"Banco de dados nao e um museu para dados. E uma maquina de responder perguntas."*

---

## Conceito Core: Access Patterns First

O erro classico em data layer e desenhar tabelas antes de entender as consultas.
Staff-level design comeca ao contrario:

1. Quais sao as consultas principais?
2. Qual e a frequencia de cada consulta?
3. Qual e o SLA de latencia de cada uma?
4. Qual dado e critico para consistencia?
5. O que pode ser duplicado para ganhar velocidade?

### Perguntas que mandam na modelagem

Em um e-commerce, por exemplo, as perguntas reais podem ser:

- Listar produtos por categoria
- Buscar produto por nome
- Ver detalhes do produto
- Atualizar estoque ao concluir pedido
- Consultar pedidos por usuario
- Consultar pedidos por status para o painel admin
- Saber se um item ainda esta disponivel no momento do checkout

Essas perguntas determinam a modelagem. Nao o inverso.

### Regra pratica

| Se a consulta e frequente | Otimize para ela |
|---|---|
| Se a consulta e rara | Nao complique o modelo para isso |
| Se a consulta precisa ser rapida | Crie estrutura especifica para leitura |
| Se a escrita e mais importante | Simplifique o caminho de gravação |

---

## SQL vs NoSQL

Nao existe banco "melhor". Existe banco que combina com o problema.

### Como pensar na escolha

| Critério | SQL | NoSQL |
|---|---|---|
| Relacionamentos complexos | Melhor | Mais limitado |
| Transacoes fortes | Melhor | Depende do produto |
| Flexibilidade de esquema | Menor | Maior |
| Escala horizontal simples | Mais dificil | Geralmente melhor |
| Consultas ad hoc | Melhor | Piora se o modelo nao foi desenhado |
| Dados com acesso previsivel | Bom | Muito bom |

### Quando SQL costuma ganhar

- Pedidos
- Pagamentos
- Estoque
- Dominio com transacoes fortes
- Relacoes com integridade clara

### Quando NoSQL costuma ganhar

- Feeds
- Sessao
- Catalogo com leitura massiva
- Dados com chave de acesso previsivel
- Sistemas que precisam escalar por particao

### O ponto que a maioria erra

NoSQL nao e desculpa para modelagem ruim. Se a consulta nao foi pensada antes, o sistema
fica cheio de "scan", joins manuais e gambiarras.

---

## Modelagem Orientada a Consulta

Pense em termos de "screen" ou "endpoint", nao em termos de "tabela bonita".

### Exemplo: catalogo de produtos

Consultas:

| Consulta | Prioridade | Observacao |
|---|---|---|
| Listar produtos por categoria | Alta | Precisa ser rapida |
| Buscar por nome | Alta | Pode precisar de indice secundario ou busca dedicada |
| Ver detalhe do produto | Alta | Leitura intensa |
| Ver preco atual | Alta | Pode exigir consistencia maior |
| Ver estoque | Alta | Relevante no checkout |

Com isso, o modelo pode ser diferente do modelo relacional "idealizado".

### Exemplo de modelagem

#### Entidades logicas

| Entidade | Atributos principais | Observacao |
|---|---|---|
| Product | id, tenant_id, name, category, price, stock, status | Pode ser desnormalizada para leitura |
| ProductIndexByCategory | category, product_id, name, price | Otimizada para listar |
| Order | id, tenant_id, user_id, status, total, created_at | Forte e transacional |
| OrderItem | order_id, product_id, qty, unit_price | Pode ser embutido em Order para leitura |

### Quando desnormalizar

Desnormalizar e duplicar dados de forma intencional para acelerar leituras.

| Vantagem | Custo |
|---|---|
| Menos joins | Mais trabalho na escrita |
| Menor latencia | Mais chance de inconsistencia |
| Modelo mais perto da consulta | Mais cuidado na invalidacao |

**Regra:** desnormalize quando a leitura domina e o dado duplicado muda pouco ou pode ser sincronizado de forma previsivel.

---

## Indices

Indice e a diferenca entre "achar em segundos" e "procurar linha por linha".

### O que um indice resolve

- Busca por campos de filtro
- Ordenacao frequente
- Aceleracao de consultas por chave secundaria

### O que um indice custa

- Mais armazenamento
- Escritas mais lentas
- Mais complexidade de manutencao

### Tipos mais comuns

| Tipo | Para que serve | Risco |
|---|---|---|
| Primary index | Acesso por chave principal | Fraco para consultas alternativas |
| Secondary index | Busca por outro atributo | Pode aumentar custo de escrita |
| Composite index | Combina varios campos | Precisa casar com o padrao de consulta |

### Regra de Staff

Indice nao e "deixar tudo rapido". Ele e uma aposta em um padrao de consulta.
Se o padrao nao e real, voce paga custo sem ganho.

---

## Partition Key e Shard Key

Quando os dados crescem, a pergunta deixa de ser "onde esta a linha" e passa a ser
"em qual particao isso vive?"

### Partition key

Chave usada para distribuir dados entre particicoes.

### Shard key

Chave usada para dividir dados entre shards.

Na pratica, os dois conceitos costumam apontar para a mesma ideia:
**escolher uma chave que distribua carga sem concentrar tudo no mesmo lugar.**

### O que uma boa chave precisa ter

- Alta cardinalidade
- Distribuicao uniforme
- Baixa chance de hot spot
- Compatibilidade com as consultas principais

### Exemplo ruim

```
partition_key = "BRASIL"
```

Resultado:
- tudo cai na mesma particao
- um no vira gargalo
- o sistema escala mal

### Exemplo melhor

```
partition_key = tenant_id
partition_key = user_id
partition_key = order_id
```

Essas chaves espalham os dados melhor, mas precisam combinar com o acesso real.

---

## Hot Partitions

Hot partition e quando uma particao recebe carga desproporcional.

### Sinais classicos

- um tenant gigantesco domina tudo
- um usuario faz leituras demais
- todos escrevem na mesma chave de contador
- ordenacao temporal joga trafego para o mesmo intervalo

### Como reduzir

| Tecnica | Como ajuda |
|---|---|
| Adicionar sufixo aleatorio | Espalha escrita |
| Bucket por tempo | Divide carga em janelas |
| Prefixo por tenant | Isola dominios |
| Cache na frente | Reduz acesso ao dado quente |
| Pre-aggregacao | Evita contagem em tempo real toda hora |

### Erro comum

Escolher uma partition key que funciona para poucos dados e colapsa em escala.
Staff-level design considera o crescimento e os piores tenants, nao a media.

---

## Transacoes

Transacao existe para agrupar operacoes e preservar consistencia.

### Quando precisa de transacao forte

- debitar dinheiro e registrar pagamento
- reservar estoque e criar pedido
- atualizar status e registrar evento critico

### Quando nao precisa

- contador de views
- logs de auditoria nao criticos
- eventos derivados que podem ser refeitos

### Trade-off

| Forca da transacao | Beneficio | Custo |
|---|---|---|
| Forte | Consistencia garantida | Mais latencia e acoplamento |
| Fraca | Mais escala e simplicidade operacional | Mais risco de inconsistencias temporarias |

### Pensamento de Staff

Nem tudo precisa de transacao distribuida. Muitas vezes o sistema fica melhor se voce
reduzir o escopo da transacao e mover parte do fluxo para async.

---

## Optimistic Locking

Optimistic locking e a tecnica de dizer:

> "Vou ler agora e escrever depois, mas so se ninguem mexeu antes."

### Fluxo

1. Le o registro com uma versao
2. Calcula a atualizacao localmente
3. Tenta gravar exigindo a mesma versao
4. Se a versao mudou, aborta e tenta de novo

```
registro = { stock: 10, version: 7 }

Cliente A le version 7
Cliente B le version 7

Cliente A grava version 8
Cliente B tenta gravar version 8, mas falha
```

### Quando usar

- concorrencia moderada
- conflitos nao sao frequentes
- reprocessar e aceitavel

### Quando nao usar

- conflito altissimo
- reprocessamento e caro
- a escrita precisa travar o recurso de forma previsivel

---

## Normalizacao vs Desnormalizacao

Essa e uma decisao de arquitetura, nao apenas de banco.

### Normalizacao

Divide dados em estruturas menores para evitar duplicacao.

| Vantagem | Desvantagem |
|---|---|
| Menos redundancia | Mais joins |
| Integridade melhor | Leitura mais cara |
| Atualizacao centralizada | Pode degradar consulta |

### Desnormalizacao

Duplica dados para otimizar leitura.

| Vantagem | Desvantagem |
|---|---|
| Leitura mais rapida | Escrita mais complexa |
| Menos joins | Inconsistencia possivel |
| Melhor para views e dashboards | Mais custo de manutencao |

### Regra pratica

- Normalize para dominar integridade
- Desnormalize para dominar performance de leitura
- Misture os dois quando o dominio pedir

---

## CQRS Quando Faz Sentido

CQRS separa caminho de escrita e caminho de leitura.

### O que ele resolve

- leitura muito diferente da escrita
- consultas complexas demais para o modelo transacional
- necessidade de views prontas e rapidas

### O que ele custa

- mais servicos
- mais sincronizacao
- mais complexidade operacional

### Quando faz sentido

- e-commerce com catalogo pesado e checkout transacional
- sistemas com painel analitico separado
- cenarios em que leitura precisa ser muito mais otimizada que escrita

### Quando nao faz sentido

- CRUD simples
- sistema pequeno
- time sem maturidade para operar read model separado

CQRS e uma ferramenta, nao um padrao obrigatorio.

---

## SQL vs NoSQL em Decisoes Reais

### Catalogo de produtos

| Opcao | Vantagem | Risco |
|---|---|---|
| SQL | Consistencia e consultas ricas | Pode limitar escala horizontal |
| NoSQL | Escala e leitura distribuida | Modelagem precisa ser bem feita |

### Pedidos

| Opcao | Vantagem | Risco |
|---|---|---|
| SQL | ACID e transacao clara | Escala pode ser mais dificil |
| NoSQL | Flexibilidade e distribuicao | Transacao pode ficar mais complexa |

### Regra de oro

Se o dominio pede consistencia forte e relacoes claras, comece com SQL.
Se o dominio pede escala distribuida e consultas bem previsiveis, NoSQL pode ser melhor.

---

## Armadilhas Classicas

| Armadilha | Porque e ruim | O que fazer |
|---|---|---|
| Modelar por tabela sem saber consulta | Gera joins e scans desnecessarios | Comecar pelos access patterns |
| Escolher partition key pela conveniencia | Cria hot partition | Escolher chave com boa distribuicao |
| Denormalizar tudo | A escrita vira pesadelo | Duplicar apenas o que o acesso justificar |
| Usar transacao distribuida para tudo | Custo e latencia sobem | Reduzir escopo e usar async quando possivel |
| Colocar indice em tudo | Escrita e storage pioram | Indexar o que e realmente consultado |

---

## Lab Mental: Desenhe o Modelo do ZenShop

Antes de implementar, responda:

1. Quais consultas o sistema faz 80% do tempo?
2. Quais precisam de consistencia forte?
3. Quais podem ser atendidas por read model?
4. Qual chave de particionamento evita hot spot?
5. O que e melhor duplicar para leitura?

### Exemplo de resposta esperada

| Entidade | Chave | Indice | Observacao |
|---|---|---|---|
| Produto | tenant_id + product_id | category, name | Leitura alta, escrita moderada |
| Pedido | tenant_id + order_id | user_id, status | Forte no checkout |
| Carrinho | session_id | user_id | Efemero, foco em latencia |
| Inventario | sku | warehouse_id | Precisa evitar conflito |

---

## Checklist de Entrevista

Antes de desenhar tabelas, responda em voz alta:

1. Quais sao os access patterns principais?
2. Qual e a consulta mais frequente?
3. Qual consulta precisa de menor latencia?
4. O que precisa de consistencia forte?
5. Qual e a partition key e por que?
6. Ha risco de hot partition?
7. O que vai ser normalizado e o que vai ser duplicado?
8. Um indice novo ajuda mais do que custa?
9. Transacao forte e realmente necessaria?
10. CQRS resolve um problema real ou so adiciona complexidade?

Se voce nao responde essas perguntas, o modelo ainda nao esta pronto.

---

## Resumo Final

Banco de dados de Staff level nao e sobre "escolher SQL ou NoSQL".
E sobre ler o sistema pelo lado das perguntas reais, escolher a chave certa, aceitar
duplicacao quando ela compra velocidade, e parar de tratar modelo de dados como detalhe.

