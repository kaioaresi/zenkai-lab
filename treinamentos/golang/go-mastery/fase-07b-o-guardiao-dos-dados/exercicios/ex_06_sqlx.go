// Exercicio 06 — Queries com sqlx (StructScan, NamedExec, Select, Get)
// Dificuldade: Medio
//
// OBJETIVO:
// Usar github.com/jmoiron/sqlx para simplificar operações de banco
// com mapeamento automático struct ↔ colunas via tags `db`.
//
// SETUP:
//   go get github.com/mattn/go-sqlite3
//   go get github.com/jmoiron/sqlx
//
// REQUISITOS:
// 1. Definir struct Product com tags `db` para cada campo:
//    - ID int64 `db:"id"`, Name string `db:"name"`,
//      Price float64 `db:"price"`, Category string `db:"category"`,
//      InStock bool `db:"in_stock"`
//
// 2. Implementar funções usando sqlx:
//    - createProduct(db *sqlx.DB, p Product) (int64, error)
//      → Usar db.NamedExec com query nomeada (:name, :price, etc.)
//    - getProductByID(db *sqlx.DB, id int64) (*Product, error)
//      → Usar db.Get para mapear uma linha diretamente na struct
//    - listProducts(db *sqlx.DB) ([]Product, error)
//      → Usar db.Select para mapear múltiplas linhas em slice
//    - listByCategory(db *sqlx.DB, category string) ([]Product, error)
//      → Usar db.Select com parâmetro de filtro
//    - updateProduct(db *sqlx.DB, p Product) error
//      → Usar db.NamedExec para update com campos nomeados
//    - searchProducts(db *sqlx.DB, minPrice, maxPrice float64) ([]Product, error)
//      → Usar sqlx.Select com múltiplos parâmetros
//
// 3. Comparar a ergonomia do sqlx com database/sql puro:
//    - Com database/sql: rows.Scan(&p.ID, &p.Name, &p.Price, ...) — manual, verboso
//    - Com sqlx: db.Select(&products, query) — automático via tags `db`
//
// 4. Demonstrar no main():
//    - Criar tabela products
//    - Inserir pelo menos 5 produtos de categorias diferentes
//    - Buscar por ID (existente e inexistente)
//    - Listar todos os produtos
//    - Filtrar por categoria
//    - Buscar por faixa de preço
//    - Atualizar um produto e confirmar a alteração
//
// SAÍDA ESPERADA (exemplo):
//   === Exercicio 06 — Queries com sqlx ===
//
//   --- Inserindo produtos ---
//   Inserido: Teclado (ID: 1)
//   Inserido: Mouse (ID: 2)
//   Inserido: Monitor (ID: 3)
//   Inserido: Cadeira (ID: 4)
//   Inserido: Mesa (ID: 5)
//
//   --- Buscar por ID ---
//   Produto ID 2: {2 Mouse 79.90 Periferico true}
//   Produto ID 99: não encontrado
//
//   --- Todos os produtos ---
//   [1] Teclado       R$ 149.90  (Periferico) Em estoque
//   [2] Mouse         R$ 79.90   (Periferico) Em estoque
//   [3] Monitor       R$ 1299.00 (Periferico) Em estoque
//   [4] Cadeira       R$ 899.00  (Movel)      Em estoque
//   [5] Mesa          R$ 599.00  (Movel)      Em estoque
//
//   --- Filtrar por categoria: Periferico ---
//   [1] Teclado       R$ 149.90
//   [2] Mouse         R$ 79.90
//   [3] Monitor       R$ 1299.00
//
//   --- Buscar por faixa de preco (100.00 a 900.00) ---
//   [1] Teclado       R$ 149.90
//   [4] Cadeira       R$ 899.00
//   [5] Mesa          R$ 599.00
//
//   --- Atualizar produto ---
//   Antes:  {2 Mouse 79.90 Periferico true}
//   Depois: {2 Mouse Gamer 129.90 Periferico true}
//
// DICA:
// - sqlx.Open funciona como sql.Open mas retorna *sqlx.DB
// - db.Get mapeia UMA linha; db.Select mapeia MÚLTIPLAS linhas
// - NamedExec usa os nomes dos campos (:name) em vez de ?
// - Tags `db:"nome_coluna"` definem o mapeamento struct ↔ coluna
// - Para erro "not found", verifique sql.ErrNoRows (sqlx repassa esse erro)

package main

import "fmt"

// Product representa um produto no estoque
type Product struct {
	ID       int64   `db:"id"`
	Name     string  `db:"name"`
	Price    float64 `db:"price"`
	Category string  `db:"category"`
	InStock  bool    `db:"in_stock"`
}

// TODO: Implemente createProduct usando db.NamedExec
// Hint: query = "INSERT INTO products (name, price, category, in_stock) VALUES (:name, :price, :category, :in_stock)"

// TODO: Implemente getProductByID usando db.Get
// Hint: db.Get(&product, "SELECT * FROM products WHERE id = ?", id)

// TODO: Implemente listProducts usando db.Select
// Hint: db.Select(&products, "SELECT * FROM products")

// TODO: Implemente listByCategory usando db.Select com filtro

// TODO: Implemente updateProduct usando db.NamedExec

// TODO: Implemente searchProducts usando db.Select com faixa de preço

func main() {
	fmt.Println("=== Exercicio 06 — Queries com sqlx ===")
	fmt.Println("Implemente as funções usando sqlx para mapeamento automático")
	// TODO: Abrir banco SQLite in-memory com sqlx.Open("sqlite3", ":memory:")
	// TODO: Criar tabela products
	// TODO: Inserir produtos com createProduct
	// TODO: Buscar por ID (existente e inexistente)
	// TODO: Listar todos
	// TODO: Filtrar por categoria
	// TODO: Buscar por faixa de preço
	// TODO: Atualizar e confirmar
}
