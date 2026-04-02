package main

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/redis/go-redis/v9"
)

const sessionTTL = 30 * time.Minute

var (
	ctxSession = context.Background()
	rdbSession = redis.NewClient(&redis.Options{Addr: "localhost:6379"})
)

func main() {
	sid, err := criarSessao("joao_123", map[string]string{"role": "admin", "tema": "dark"})
	if err != nil {
		panic(err)
	}

	sessao, err := obterSessao(sid)
	if err != nil {
		panic(err)
	}
	fmt.Printf("    Dados: %v\n", sessao)

	if err := destruirSessao(sid); err != nil {
		panic(err)
	}
	_, _ = obterSessao(sid)
}

func criarSessao(usuarioID string, dados map[string]string) (string, error) {
	sessionID := fmt.Sprintf("%d", time.Now().UnixNano())
	payload, _ := json.Marshal(dados)
	sessionKey := "sessao:" + sessionID

	if err := rdbSession.HSet(ctxSession, sessionKey, map[string]any{
		"usuario_id": usuarioID,
		"criado_em":  time.Now().Unix(),
		"dados":      string(payload),
	}).Err(); err != nil {
		return "", err
	}
	if err := rdbSession.Expire(ctxSession, sessionKey, sessionTTL).Err(); err != nil {
		return "", err
	}
	if err := rdbSession.Set(ctxSession, "usuario_sessao:"+usuarioID, sessionID, sessionTTL).Err(); err != nil {
		return "", err
	}

	fmt.Printf("[+] Sessao criada: %.8s... para usuario %s\n", sessionID, usuarioID)
	return sessionID, nil
}

func obterSessao(sessionID string) (map[string]string, error) {
	sessionKey := "sessao:" + sessionID
	sessao, err := rdbSession.HGetAll(ctxSession, sessionKey).Result()
	if err != nil {
		return nil, err
	}
	if len(sessao) == 0 {
		fmt.Printf("[-] Sessao %.8s... nao encontrada ou expirada\n", sessionID)
		return nil, nil
	}

	if err := rdbSession.Expire(ctxSession, sessionKey, sessionTTL).Err(); err != nil {
		return nil, err
	}
	fmt.Printf("[+] Sessao encontrada para usuario %s\n", sessao["usuario_id"])
	return sessao, nil
}

func destruirSessao(sessionID string) error {
	sessionKey := "sessao:" + sessionID
	sessao, err := rdbSession.HGetAll(ctxSession, sessionKey).Result()
	if err != nil {
		return err
	}
	if len(sessao) == 0 {
		return nil
	}

	if err := rdbSession.Del(ctxSession, sessionKey).Err(); err != nil {
		return err
	}
	if err := rdbSession.Del(ctxSession, "usuario_sessao:"+sessao["usuario_id"]).Err(); err != nil {
		return err
	}
	fmt.Printf("[+] Sessao %.8s... destruida\n", sessionID)
	return nil
}
