// Exercicio 08 — Bulk Insert Otimizado
// Dificuldade: Dificil
//
// OBJETIVO:
// Comparar diferentes estratégias de inserção em massa e entender
// como transações e prepared statements melhoram a performance.
//
// SETUP: go get github.com/mattn/go-sqlite3
//
// REQUISITOS:
// 1. Definir struct LogEntry com campos:
//    - ID int64, Timestamp string, Level string,
//      Service string, Message string
//
// 2. Implementar função generateEntries(n int) []LogEntry
//    → Gerar N entradas de log com dados variados
//
// 3. Implementar 4 estratégias de inserção:
//    a) insertOneByOne(db, entries) (time.Duration, error)
//       → Exec individual para cada registro (mais lento)
//    b) insertWithTransaction(db, entries) (time.Duration, error)
//       → Agrupar todos os inserts dentro de UMA transação
//       → Usar tx.Exec para cada registro
//    c) insertWithPreparedStmt(db, entries) (time.Duration, error)
//       → Usar transação + prepared statement (tx.Prepare)
//       → Reusar o statement para cada registro
//    d) insertBatchMultiRow(db, entries, batchSize) (time.Duration, error)
//       → Construir query com múltiplos VALUES por INSERT
//       → Ex: INSERT INTO logs (...) VALUES (?,?,?,?),(?,?,?,?),(?,?,?,?)
//       → Processar em lotes de batchSize registros
//       → Cada lote dentro de uma transação
//
// 4. Implementar função benchmarkAll(db, entries)
//    → Executar cada estratégia com os mesmos dados
//    → Limpar tabela entre cada execução (DELETE FROM logs)
//    → Imprimir comparação com tempo e registros/segundo
//
// 5. Demonstrar no main():
//    - Gerar 10.000 entradas de log
//    - Executar benchmark com as 4 estratégias
//    - Mostrar tabela comparativa de performance
//    - Verificar que todas as estratégias inserem a quantidade correta
//
// SAÍDA ESPERADA (exemplo, tempos variam):
//   === Exercicio 08 — Bulk Insert Otimizado ===
//
//   Gerando 10000 entradas de log...
//
//   --- Benchmark de Inserção (10000 registros) ---
//
//   Estrategia 1: Insert individual (sem transação)
//   Tempo: 12.350s | 809 registros/s
//   Verificação: 10000 registros inseridos ✓
//
//   Estrategia 2: Insert com transação
//   Tempo: 0.180s | 55555 registros/s
//   Verificação: 10000 registros inseridos ✓
//
//   Estrategia 3: Transação + Prepared Statement
//   Tempo: 0.120s | 83333 registros/s
//   Verificação: 10000 registros inseridos ✓
//
//   Estrategia 4: Multi-row INSERT (batch=500)
//   Tempo: 0.050s | 200000 registros/s
//   Verificação: 10000 registros inseridos ✓
//
//   --- Comparação ---
//   | Estrategia              | Tempo     | Registros/s | Speedup |
//   |-------------------------|-----------|-------------|---------|
//   | Individual              | 12.350s   | 809         | 1.0x    |
//   | Com Transação           | 0.180s    | 55555       | 68.6x   |
//   | Transação + Prepared    | 0.120s    | 83333       | 102.9x  |
//   | Multi-row Batch (500)   | 0.050s    | 200000      | 247.0x  |
//
//   CONCLUSÃO:
//   - Sem transação, CADA insert é uma transação implícita (fsync no disco!)
//   - Transação agrupa commits = enorme ganho de performance
//   - Prepared statement evita re-parse da query = ganho adicional
//   - Multi-row INSERT reduz roundtrips = máxima performance
//
// DICA:
// - SQLite sem transação explícita: cada Exec é auto-commit (muito lento!)
// - Transações agrupam operações em um único commit (enorme diferença)
// - Prepared statements (db.Prepare) evitam parsing repetido
// - Para multi-row: construa a query com strings.Builder
// - Cuidado com o limite de variáveis do SQLite (default ~999)
//   → Use batchSize que respeite: batchSize * numColunas < 999
// - time.Since(start) para medir duração

package main

import "fmt"

// LogEntry representa uma entrada de log para inserção em massa
type LogEntry struct {
	ID        int64
	Timestamp string
	Level     string
	Service   string
	Message   string
}

// TODO: Implemente generateEntries(n int) []LogEntry
// Gere N entradas com dados variados (use fmt.Sprintf para variar mensagens)

// TODO: Implemente insertOneByOne(db, entries) (time.Duration, error)
// Insert individual sem transação explícita (cada Exec é auto-commit)

// TODO: Implemente insertWithTransaction(db, entries) (time.Duration, error)
// Uma transação, múltiplos tx.Exec

// TODO: Implemente insertWithPreparedStmt(db, entries) (time.Duration, error)
// Transação + tx.Prepare + stmt.Exec para cada entrada

// TODO: Implemente insertBatchMultiRow(db, entries, batchSize) (time.Duration, error)
// Construa query: INSERT INTO logs (...) VALUES (?,?,?,?),(?,?,?,?),...
// Processe em lotes de batchSize, cada lote em uma transação
// Hint: use strings.Builder para construir a query dinamicamente

// TODO: Implemente benchmarkAll(db, entries)
// Execute cada estratégia, limpe a tabela entre elas, compare resultados

func main() {
	fmt.Println("=== Exercicio 08 — Bulk Insert Otimizado ===")
	fmt.Println("Implemente e compare estratégias de inserção em massa")
	// TODO: Abrir banco SQLite in-memory
	// TODO: Criar tabela logs (timestamp, level, service, message)
	// TODO: Gerar 10000 entradas
	// TODO: Executar benchmarkAll
	// TODO: Mostrar conclusões
}
