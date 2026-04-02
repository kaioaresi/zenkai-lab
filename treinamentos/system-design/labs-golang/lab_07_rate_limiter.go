package main

import (
	"context"
	"fmt"
	"time"

	"github.com/redis/go-redis/v9"
)

var (
	ctxRate = context.Background()
	rdbRate = redis.NewClient(&redis.Options{Addr: "localhost:6379"})
)

func main() {
	fmt.Println("=== Fixed Window Rate Limiter (Go) ===\n")
	for i := 0; i < 15; i++ {
		if _, err := verificarRateLimit("192.168.1.100", 10, 60); err != nil {
			panic(err)
		}
		time.Sleep(100 * time.Millisecond)
	}

	fmt.Println("\n=== Sliding Window Rate Limiter (Go) ===\n")
	for i := 0; i < 15; i++ {
		if _, err := rateLimitSlidingWindow("192.168.1.200", 10, 60); err != nil {
			panic(err)
		}
		time.Sleep(100 * time.Millisecond)
	}
}

func verificarRateLimit(identificador string, limite, janelaSegundos int) (map[string]any, error) {
	chave := fmt.Sprintf("rate_limit:%s:%d", identificador, time.Now().Unix()/int64(janelaSegundos))
	contagem, err := rdbRate.Incr(ctxRate, chave).Result()
	if err != nil {
		return nil, err
	}
	if contagem == 1 {
		if err := rdbRate.Expire(ctxRate, chave, time.Duration(janelaSegundos)*time.Second).Err(); err != nil {
			return nil, err
		}
	}
	ttl, err := rdbRate.TTL(ctxRate, chave).Result()
	if err != nil {
		return nil, err
	}

	restante := limite - int(contagem)
	if restante < 0 {
		restante = 0
	}
	permitido := int(contagem) <= limite
	status := "PERMITIDO"
	if !permitido {
		status = "BLOQUEADO"
	}

	fmt.Printf("[%s] %s: %d/%d requests (restante: %d, reset em: %ds)\n", status, identificador, contagem, limite, restante, int(ttl.Seconds()))
	return map[string]any{
		"permitido": permitido,
		"restante":  restante,
		"reset_em":  int(ttl.Seconds()),
	}, nil
}

func rateLimitSlidingWindow(identificador string, limite, janelaSegundos int) (bool, error) {
	agora := float64(time.Now().UnixNano()) / float64(time.Second)
	chave := "rate_limit_sw:" + identificador

	pipe := rdbRate.TxPipeline()
	pipe.ZRemRangeByScore(ctxRate, chave, "0", fmt.Sprintf("%f", agora-float64(janelaSegundos)))
	countCmd := pipe.ZCard(ctxRate, chave)
	pipe.ZAdd(ctxRate, chave, redis.Z{Score: agora, Member: fmt.Sprintf("%f", agora)})
	pipe.Expire(ctxRate, chave, time.Duration(janelaSegundos)*time.Second)
	if _, err := pipe.Exec(ctxRate); err != nil {
		return false, err
	}

	contagem := int(countCmd.Val())
	permitido := contagem < limite
	status := "PERMITIDO"
	if !permitido {
		status = "BLOQUEADO"
	}
	fmt.Printf("[%s] (sliding) %s: %d/%d requests na janela\n", status, identificador, contagem, limite)
	return permitido, nil
}
