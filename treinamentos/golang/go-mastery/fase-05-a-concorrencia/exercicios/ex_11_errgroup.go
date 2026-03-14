// Exercício 11 — errgroup: Refatoração e Cancelamento
// Dificuldade: Médio-Difícil
//
// OBJETIVO:
// Refatorar um sistema de validação paralela que usa WaitGroup + mutex
// para usar errgroup, adicionando cancelamento automático e tratamento
// de falhas parciais.
//
// CENÁRIO:
// Você tem um serviço que valida um pedido (Order) em paralelo:
//   - Valida estoque (verifica se todos os itens estão disponíveis)
//   - Valida pagamento (verifica se o cartão é válido)
//   - Valida endereço (verifica se o CEP existe)
//   - Valida fraude (verifica score anti-fraude)
//
// Se QUALQUER validação falhar, as outras devem ser canceladas
// imediatamente (não faz sentido verificar fraude se o cartão
// já foi recusado).
//
// PARTE 1 — Refatorar WaitGroup para errgroup:
// O código abaixo usa WaitGroup + mutex para coletar erros.
// Refatore para usar errgroup.Group com Go() e Wait().
//
// CÓDIGO ORIGINAL (WaitGroup — refatore isto):
//
// func validarPedidoWG(pedido Order) error {
//     var wg sync.WaitGroup
//     var mu sync.Mutex
//     var errs []error
//
//     validacoes := []func() error{
//         func() error { return validarEstoque(pedido) },
//         func() error { return validarPagamento(pedido) },
//         func() error { return validarEndereco(pedido) },
//         func() error { return validarFraude(pedido) },
//     }
//
//     for _, v := range validacoes {
//         wg.Add(1)
//         go func(fn func() error) {
//             defer wg.Done()
//             if err := fn(); err != nil {
//                 mu.Lock()
//                 errs = append(errs, err)
//                 mu.Unlock()
//             }
//         }(v)
//     }
//
//     wg.Wait()
//
//     if len(errs) > 0 {
//         return fmt.Errorf("validação falhou: %v", errs[0])
//     }
//     return nil
// }
//
// PARTE 2 — Usar errgroup.WithContext para cancelamento automático:
// Implemente validarPedidoComCancelamento() usando errgroup.WithContext.
// Cada função de validação deve:
//   - Receber context.Context como primeiro argumento
//   - Verificar ctx.Done() antes de iniciar trabalho pesado
//   - Retornar ctx.Err() se cancelada
//
// PARTE 3 — Lidar com falhas parciais:
// Implemente validarPedidoGraceful() que:
//   - Executa TODAS as validações mesmo se alguma falhar
//   - Coleta TODOS os erros (não apenas o primeiro)
//   - Retorna um ValidationResult com detalhes de cada validação
//   - Usa errgroup (sem WithContext, para não cancelar cedo)
//
// STRUCTS SUGERIDOS:
//
// type Order struct {
//     ID       string
//     Items    []string
//     CardNum  string
//     CEP      string
//     Total    float64
// }
//
// type ValidationResult struct {
//     Passed   []string  // Nomes das validações que passaram
//     Failed   []string  // Nomes das validações que falharam
//     Errors   []error   // Erros detalhados
//     Duration time.Duration
// }
//
// FUNÇÕES A IMPLEMENTAR:
//
// // Parte 1: Refatoração simples
// func validarPedido(pedido Order) error { ... }
//
// // Parte 2: Com cancelamento automático
// func validarPedidoComCancelamento(ctx context.Context, pedido Order) error { ... }
//
// // Parte 3: Coleta de todas as falhas
// func validarPedidoGraceful(pedido Order) ValidationResult { ... }
//
// // Funções de validação (simule com delays e erros aleatórios):
// func validarEstoque(ctx context.Context, pedido Order) error { ... }
// func validarPagamento(ctx context.Context, pedido Order) error { ... }
// func validarEndereco(ctx context.Context, pedido Order) error { ... }
// func validarFraude(ctx context.Context, pedido Order) error { ... }
//
// EXEMPLO DE SAÍDA:
// === Exercício 11: errgroup ===
//
// --- Parte 1: Refatoração WaitGroup → errgroup ---
// Pedido order-001:
//   [Estoque]    OK (120ms)
//   [Pagamento]  FALHOU: cartão recusado (89ms)
//   [Endereço]   OK (45ms)
//   [Fraude]     OK (200ms)
//   Resultado: validação falhou: cartão recusado
//
// --- Parte 2: Com cancelamento automático ---
// Pedido order-002:
//   [Pagamento]  FALHOU: cartão expirado (90ms)
//   [Estoque]    CANCELADO: context canceled (90ms)
//   [Endereço]   CANCELADO: context canceled (90ms)
//   [Fraude]     CANCELADO: context canceled (90ms)
//   Resultado: pagamento inválido (outras validações canceladas)
//
// --- Parte 3: Coleta graceful de todas as falhas ---
// Pedido order-003:
//   Passou:  [Estoque, Endereço]
//   Falhou:  [Pagamento, Fraude]
//   Erros:   [cartão recusado, score de fraude alto]
//   Duração: 215ms
//
// DICAS:
// - Parte 1: Troque WaitGroup por errgroup.Group, remova Add/Done/Mutex
// - Parte 2: Use errgroup.WithContext e passe ctx para cada validação
// - Parte 3: Use errgroup (sem WithContext) + mutex para coletar todos os erros
// - Simule validações com time.Sleep e erros condicionais
// - DEVE passar "go run -race" sem warnings
//
// Execute: go run ex_11_errgroup.go

package main

func main() {
	// TODO: Implemente aqui
	//
	// 1. Defina as structs Order e ValidationResult
	// 2. Implemente as funções de validação simuladas (com ctx)
	// 3. Implemente validarPedido() usando errgroup (Parte 1)
	// 4. Implemente validarPedidoComCancelamento() com WithContext (Parte 2)
	// 5. Implemente validarPedidoGraceful() com coleta de todos os erros (Parte 3)
	// 6. Teste com pedidos que passam e pedidos que falham
}
