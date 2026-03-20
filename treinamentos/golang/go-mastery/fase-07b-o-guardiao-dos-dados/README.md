# Fase 07b — O Guardião dos Dados

> **Pergunta Gatilho:** "Por que Go usa database/sql com drivers separados em vez de um ORM gigante como Hibernate?"

## Analogia Feynman

`database/sql` é como um controle remoto universal — os mesmos botões (interface) funcionam com qualquer marca de TV (banco de dados). O driver é a frequência infravermelha específica para cada marca. Você aprende UMA interface e ela funciona com PostgreSQL, MySQL, SQLite, etc.

> **Para DevOps/SRE/Platform Engineers:**
> etcd como state store de operators, estado de reconciliation, migrations em produção com zero-downtime, connection pooling para serviços de alta disponibilidade.

## Conceitos Fundamentais

### database/sql — A Interface Universal

```go
import (
    "database/sql"
    _ "github.com/mattn/go-sqlite3"  // Driver registra via init()
)

// Abrir conexão (NÃO conecta ainda — é lazy!)
db, err := sql.Open("sqlite3", ":memory:")
if err != nil {
    log.Fatal(err)
}
defer db.Close()

// AGORA sim, verifica se conecta
if err := db.Ping(); err != nil {
    log.Fatal(err)
}
```

### Operações Básicas

```go
// Exec — INSERT, UPDATE, DELETE (sem retorno de linhas)
result, err := db.Exec("INSERT INTO users (name, email) VALUES (?, ?)", name, email)
id, _ := result.LastInsertId()
affected, _ := result.RowsAffected()

// QueryRow — SELECT que retorna UMA linha
var user User
err := db.QueryRow("SELECT id, name FROM users WHERE id = ?", id).
    Scan(&user.ID, &user.Name)
if err == sql.ErrNoRows {
    // Não encontrou — não é um erro fatal!
}

// Query — SELECT que retorna MÚLTIPLAS linhas
rows, err := db.Query("SELECT id, name FROM users WHERE active = ?", true)
if err != nil {
    return err
}
defer rows.Close()  // SEMPRE defer Close!

for rows.Next() {
    var u User
    if err := rows.Scan(&u.ID, &u.Name); err != nil {
        return err
    }
    users = append(users, u)
}
// Verificar erro APÓS o loop
if err := rows.Err(); err != nil {
    return err
}
```

### Connection Pooling (built-in!)

```go
// Go gerencia o pool automaticamente!
db.SetMaxOpenConns(25)              // Máximo de conexões abertas
db.SetMaxIdleConns(5)               // Máximo de conexões ociosas
db.SetConnMaxLifetime(5 * time.Minute)  // Tempo máximo de vida
db.SetConnMaxIdleTime(1 * time.Minute)  // Tempo máximo ocioso

// Monitorar o pool
stats := db.Stats()
fmt.Printf("Open: %d, InUse: %d, Idle: %d\n",
    stats.OpenConnections, stats.InUse, stats.Idle)
```

### Prepared Statements

```go
// Prepared statement — reutilizável e seguro contra SQL injection
stmt, err := db.Prepare("SELECT id, name FROM users WHERE age > ?")
if err != nil {
    return err
}
defer stmt.Close()

rows, err := stmt.Query(18)
// ... usar rows
```

### Transações

```go
// Iniciar transação
tx, err := db.BeginTx(ctx, nil)
if err != nil {
    return err
}
// Defer rollback — se Commit() for chamado antes, Rollback é no-op
defer tx.Rollback()

// Executar operações NA TRANSAÇÃO
_, err = tx.ExecContext(ctx, "UPDATE accounts SET balance = balance - ? WHERE id = ?", amount, fromID)
if err != nil {
    return err  // Rollback via defer
}

_, err = tx.ExecContext(ctx, "UPDATE accounts SET balance = balance + ? WHERE id = ?", amount, toID)
if err != nil {
    return err  // Rollback via defer
}

// Commit — se chegar aqui, tudo deu certo
return tx.Commit()
```

### Context-Aware Queries

```go
// Todas as operações têm versão com Context
ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
defer cancel()

rows, err := db.QueryContext(ctx, "SELECT * FROM users")
result, err := db.ExecContext(ctx, "DELETE FROM old_logs WHERE date < ?", cutoff)
row := db.QueryRowContext(ctx, "SELECT name FROM users WHERE id = ?", id)
```

### sqlx — Extensão Prática

```go
import "github.com/jmoiron/sqlx"

// StructScan — mapeia colunas para campos da struct automaticamente
type User struct {
    ID    int    `db:"id"`
    Name  string `db:"name"`
    Email string `db:"email"`
}

var users []User
err := sqlx.Select(db, &users, "SELECT * FROM users WHERE active = ?", true)

// NamedExec — usa nomes dos campos
_, err = db.NamedExec(
    "INSERT INTO users (name, email) VALUES (:name, :email)",
    user,
)
```

### Migration Patterns

```go
// Migrações simples: versão + SQL
type Migration struct {
    Version int
    Name    string
    Up      string
    Down    string
}

var migrations = []Migration{
    {1, "create_users", "CREATE TABLE users ...", "DROP TABLE users"},
    {2, "add_email", "ALTER TABLE users ADD COLUMN email TEXT", "ALTER TABLE users DROP COLUMN email"},
}

// Executar migrações pendentes em transação
func Migrate(db *sql.DB, migrations []Migration) error {
    for _, m := range migrations {
        tx, _ := db.Begin()
        _, err := tx.Exec(m.Up)
        if err != nil {
            tx.Rollback()
            return err
        }
        tx.Commit()
    }
    return nil
}
```

### Repository Pattern com Banco Real

```go
// Interface (port)
type UserRepository interface {
    Create(ctx context.Context, user *User) error
    FindByID(ctx context.Context, id int) (*User, error)
    FindAll(ctx context.Context) ([]*User, error)
    Update(ctx context.Context, user *User) error
    Delete(ctx context.Context, id int) error
}

// Implementação com database/sql (adapter)
type sqlUserRepository struct {
    db *sql.DB
}

func NewSQLUserRepository(db *sql.DB) UserRepository {
    return &sqlUserRepository{db: db}
}

func (r *sqlUserRepository) FindByID(ctx context.Context, id int) (*User, error) {
    var u User
    err := r.db.QueryRowContext(ctx,
        "SELECT id, name, email FROM users WHERE id = ?", id,
    ).Scan(&u.ID, &u.Name, &u.Email)
    if err == sql.ErrNoRows {
        return nil, ErrUserNotFound
    }
    return &u, err
}
```

## Conexão com infra-vision-analyzer

- **Repository pattern** — mesma separação de interface + implementação
- **Context propagation** — todas as queries recebem `ctx`
- **Connection pooling** — configuração para produção
- **Transactions** — operações atômicas com rollback automático

## Labs

| # | Lab | Arquivo | Conceito |
|---|-----|---------|----------|
| 00 | Database Básico | [lab_00_database.go](labs/lab_00_database.go) | CRUD com database/sql |
| 01 | Transações | [lab_01_transactions.go](labs/lab_01_transactions.go) | Begin, Commit, Rollback |
| 02 | Repository Pattern | [lab_02_repository.go](labs/lab_02_repository.go) | Interface + implementação SQL |
| 03 | Connection Pool | [lab_03_pool.go](labs/lab_03_pool.go) | Pool config e monitoramento |

## Exercícios

| # | Exercício | Arquivo | Dificuldade |
|---|-----------|---------|-------------|
| 01 | CRUD Completo | [ex_01_crud.go](exercicios/ex_01_crud.go) | Fácil |
| 02 | Transferência Bancária | [ex_02_transactions.go](exercicios/ex_02_transactions.go) | Médio |
| 03 | TaskRepository | [ex_03_repository.go](exercicios/ex_03_repository.go) | Médio |
| 04 | Migration Runner | [ex_04_migration.go](exercicios/ex_04_migration.go) | Difícil |
| 05 | **Projeto: API + Database** | [ex_05_api_database.go](exercicios/ex_05_api_database.go) | Desafio |
| 06 | Queries com sqlx | [ex_06_sqlx.go](exercicios/ex_06_sqlx.go) | Médio |
| 07 | Connection Pool Config | [ex_07_pool_config.go](exercicios/ex_07_pool_config.go) | Médio |
| 08 | Bulk Insert Otimizado | [ex_08_bulk_insert.go](exercicios/ex_08_bulk_insert.go) | Difícil |

## Critérios de Conclusão

- [ ] Usar `sql.Open` com driver SQLite
- [ ] Executar CRUD completo (Insert, Query, QueryRow, Update, Delete)
- [ ] Tratar `sql.ErrNoRows` corretamente
- [ ] Usar `defer rows.Close()` em todos os queries
- [ ] Implementar transações com defer Rollback pattern
- [ ] Configurar connection pool (MaxOpen, MaxIdle, MaxLifetime)
- [ ] Monitorar pool com `db.Stats()` e comparar configurações
- [ ] Implementar Repository pattern com database/sql
- [ ] Usar `sqlx` para mapeamento automático struct ↔ colunas
- [ ] Otimizar bulk inserts com transações e prepared statements
- [ ] Usar Context em todas as operações de banco
- [ ] Completar todos os 8 exercícios

## Próximo Passo

[Fase 08 — O Artesão de CLIs](../fase-08-o-artesao/)

---

*Referência oficial: https://pkg.go.dev/database/sql*
