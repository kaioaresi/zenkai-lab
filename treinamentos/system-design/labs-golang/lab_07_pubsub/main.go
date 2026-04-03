package main

import (
	"context"
	"encoding/json"
	"fmt"
	"sync"
	"time"

	"github.com/redis/go-redis/v9"
)

var (
	ctxPubSub = context.Background()
	rdbPubSub = redis.NewClient(&redis.Options{Addr: "localhost:6379"})
)

func main() {
	fmt.Println("=== Redis Pub/Sub Demo (Go) ===\n")

	var wg sync.WaitGroup
	wg.Add(3)
	go assinante("Servico-Notificacoes", []string{"pedidos", "pagamentos"}, &wg)
	go assinante("Servico-Estoque", []string{"pedidos"}, &wg)
	go assinante("Servico-Analytics", []string{"pedidos", "pagamentos"}, &wg)

	mensagensPedidos := []map[string]any{
		{"tipo": "novo_pedido", "pedido_id": 1001, "valor": 59.90},
		{"tipo": "novo_pedido", "pedido_id": 1002, "valor": 149.00},
		{"tipo": "pedido_cancelado", "pedido_id": 1001},
		{"tipo": "shutdown"},
	}
	mensagensPagamentos := []map[string]any{
		{"tipo": "pagamento_confirmado", "pedido_id": 1001, "metodo": "pix"},
		{"tipo": "pagamento_recusado", "pedido_id": 1002, "motivo": "saldo"},
		{"tipo": "shutdown"},
	}

	time.Sleep(500 * time.Millisecond)
	go publicador("pedidos", mensagensPedidos, 500*time.Millisecond)
	go publicador("pagamentos", mensagensPagamentos, 800*time.Millisecond)

	wg.Wait()
	fmt.Println("\n[FIM] Demo Pub/Sub encerrada")
}

func assinante(nome string, canais []string, wg *sync.WaitGroup) {
	defer wg.Done()

	conn := redis.NewClient(&redis.Options{Addr: "localhost:6379"})
	pubsub := conn.Subscribe(ctxPubSub, canais...)
	defer pubsub.Close()

	fmt.Printf("[%s] Inscrito nos canais: %v\n", nome, canais)
	ch := pubsub.Channel()
	for msg := range ch {
		var dados map[string]any
		if err := json.Unmarshal([]byte(msg.Payload), &dados); err != nil {
			fmt.Printf("[%s] Erro ao decodificar mensagem: %v\n", nome, err)
			continue
		}
		fmt.Printf("[%s] Recebeu em '%s': %v\n", nome, msg.Channel, dados)
		if dados["tipo"] == "shutdown" {
			fmt.Printf("[%s] Desconectando...\n", nome)
			return
		}
	}
}

func publicador(canal string, mensagens []map[string]any, intervalo time.Duration) {
	for _, msg := range mensagens {
		payload, _ := json.Marshal(msg)
		if err := rdbPubSub.Publish(ctxPubSub, canal, payload).Err(); err != nil {
			fmt.Printf("[PUB] erro ao publicar em %s: %v\n", canal, err)
			continue
		}
		fmt.Printf("[PUB] Enviou para '%s': %v\n", canal, msg)
		time.Sleep(intervalo)
	}
}
