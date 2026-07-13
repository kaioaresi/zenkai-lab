package main

import "fmt"

type order struct {
	ID       string
	TenantID string
	UserID   string
	Total    int
}

type orderStore struct {
	orders []order
}

func (s orderStore) listOrdersSafe(tenantID string) []order {
	var result []order
	for _, o := range s.orders {
		if o.TenantID == tenantID {
			result = append(result, o)
		}
	}
	return result
}

func (s orderStore) getOrderSafe(tenantID, orderID string) (order, bool) {
	for _, o := range s.orders {
		if o.ID == orderID && o.TenantID == tenantID {
			return o, true
		}
	}
	return order{}, false
}

func (s orderStore) getOrderUnsafe(orderID string) (order, bool) {
	for _, o := range s.orders {
		if o.ID == orderID {
			return o, true
		}
	}
	return order{}, false
}

func main() {
	fmt.Println("=== Lab 08: Multi-Tenant Isolation ===")
	store := orderStore{orders: []order{
		{ID: "ord-001", TenantID: "tenant-a", UserID: "ana", Total: 12000},
		{ID: "ord-002", TenantID: "tenant-a", UserID: "bia", Total: 4500},
		{ID: "ord-003", TenantID: "tenant-b", UserID: "caio", Total: 9900},
	}}

	fmt.Println("\nConsulta segura por tenant-a:")
	for _, o := range store.listOrdersSafe("tenant-a") {
		fmt.Printf("  %s tenant=%s total=%d\n", o.ID, o.TenantID, o.Total)
	}

	fmt.Println("\nTentativa de tenant-a ler pedido de tenant-b:")
	if _, ok := store.getOrderSafe("tenant-a", "ord-003"); !ok {
		fmt.Println("  BLOQUEADO: filtro tenant_id impediu vazamento")
	}

	fmt.Println("\nConsulta insegura sem tenant_id:")
	if o, ok := store.getOrderUnsafe("ord-003"); ok {
		fmt.Printf("  VAZAMENTO: pedido %s de %s ficou visivel\n", o.ID, o.TenantID)
	}

	fmt.Println("\nRegra pratica: toda query deve receber tenant_id do contexto autenticado, nunca do payload livre do cliente.")
}
