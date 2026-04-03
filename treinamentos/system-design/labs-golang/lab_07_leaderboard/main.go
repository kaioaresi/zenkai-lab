package main

import (
	"context"
	"fmt"
	"math/rand"
	"time"

	"github.com/redis/go-redis/v9"
)

var (
	ctxLeaderboard = context.Background()
	rdbLeaderboard = redis.NewClient(&redis.Options{Addr: "localhost:6379"})
)

const leaderboardKey = "game:leaderboard"

func main() {
	rand.Seed(time.Now().UnixNano())
	if err := rdbLeaderboard.Del(ctxLeaderboard, leaderboardKey).Err(); err != nil {
		panic(err)
	}

	jogadores := []string{"alice", "bob", "carlos", "diana", "eduardo", "fernanda", "gabriel", "helena", "igor", "julia"}
	fmt.Println("Simulando 50 partidas...\n")
	for i := 0; i < 50; i++ {
		jogador := jogadores[rand.Intn(len(jogadores))]
		pontos := rand.Intn(91) + 10
		if err := adicionarPontuacao(jogador, pontos); err != nil {
			panic(err)
		}
	}
	if err := topJogadores(10); err != nil {
		panic(err)
	}
	if err := posicaoJogador("alice"); err != nil {
		panic(err)
	}
}

func adicionarPontuacao(jogador string, pontos int) error {
	novoScore, err := rdbLeaderboard.ZIncrBy(ctxLeaderboard, leaderboardKey, float64(pontos), jogador).Result()
	if err != nil {
		return err
	}
	posicao, err := rdbLeaderboard.ZRevRank(ctxLeaderboard, leaderboardKey, jogador).Result()
	if err != nil {
		return err
	}
	fmt.Printf("[+] %s: +%d pts (total: %d, posicao: #%d)\n", jogador, pontos, int(novoScore), posicao+1)
	return nil
}

func topJogadores(n int64) error {
	resultado, err := rdbLeaderboard.ZRevRangeWithScores(ctxLeaderboard, leaderboardKey, 0, n-1).Result()
	if err != nil {
		return err
	}
	fmt.Printf("\n========================================\n")
	fmt.Printf(" TOP %d JOGADORES\n", n)
	fmt.Printf("========================================\n")
	for i, item := range resultado {
		jogador, _ := item.Member.(string)
		barra := ""
		for j := 0; j < int(item.Score)/10; j++ {
			barra += "#"
		}
		fmt.Printf(" %2d. %-15s %6d pts  %s\n", i+1, jogador, int(item.Score), barra)
	}
	fmt.Printf("========================================\n\n")
	return nil
}

func posicaoJogador(jogador string) error {
	pos, err := rdbLeaderboard.ZRevRank(ctxLeaderboard, leaderboardKey, jogador).Result()
	if err != nil {
		return err
	}
	score, err := rdbLeaderboard.ZScore(ctxLeaderboard, leaderboardKey, jogador).Result()
	if err != nil {
		return err
	}
	total, err := rdbLeaderboard.ZCard(ctxLeaderboard, leaderboardKey).Result()
	if err != nil {
		return err
	}
	fmt.Printf("[i] %s esta em #%d de %d (%d pts)\n", jogador, pos+1, total, int(score))
	return nil
}
