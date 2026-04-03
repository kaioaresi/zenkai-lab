package main

import (
	"context"
	"crypto/md5"
	"encoding/hex"
	"fmt"
	"math/rand"
	"time"

	"github.com/redis/go-redis/v9"
)

type originServer struct {
	requestCount int
	conteudos    map[string]string
}

type edgeStats struct {
	hits   int
	misses int
}

type edgeServer struct {
	nome   string
	regiao string
	origin *originServer
	ttl    time.Duration
	prefix string
	stats  edgeStats
}

type dnsRouter struct {
	edges     map[string]*edgeServer
	regiaoMap map[string]string
}

var (
	ctxCDN = context.Background()
	rdbCDN = redis.NewClient(&redis.Options{Addr: "localhost:6379"})
)

func main() {
	rand.Seed(time.Now().UnixNano())
	fmt.Println("============================================================")
	fmt.Println(" SIMULADOR DE MINI-CDN (Go)")
	fmt.Println("============================================================")

	limparCacheEdges()

	origin := &originServer{
		conteudos: map[string]string{
			"/index.html":      "Pagina inicial do site - versao 1.0",
			"/produto/1":       "Produto: Teclado Mecanico RGB - R$ 299,90",
			"/produto/2":       "Produto: Mouse Gamer 16000 DPI - R$ 189,90",
			"/produto/3":       "Produto: Monitor 27 4K IPS - R$ 2.499,00",
			"/api/precos":      "JSON com precos atualizados em tempo real",
			"/video/intro.mp4": "DADOS_BINARIOS_VIDEO_" + stringsRepeat("X", 500),
			"/css/style.css":   "body { font-family: sans-serif; color: #333; }",
			"/js/app.js":       "console.log('App carregado'); // bundle 500KB",
		},
	}

	edgeSP := &edgeServer{nome: "SP", regiao: "sudeste", origin: origin, ttl: 30 * time.Second, prefix: "edge:SP"}
	edgeUS := &edgeServer{nome: "US-East", regiao: "eua", origin: origin, ttl: 30 * time.Second, prefix: "edge:US-East"}
	edgeEU := &edgeServer{nome: "EU-West", regiao: "europa", origin: origin, ttl: 30 * time.Second, prefix: "edge:EU-West"}

	dns := &dnsRouter{edges: map[string]*edgeServer{}, regiaoMap: map[string]string{}}
	dns.registrarEdge(edgeSP, []string{"sao_paulo", "rio", "belo_horizonte", "brasilia"})
	dns.registrarEdge(edgeUS, []string{"new_york", "miami", "chicago"})
	dns.registrarEdge(edgeEU, []string{"london", "paris", "berlin"})

	fmt.Println("\n--- Simulacao 1: Primeiro acesso (MISS em todos os edges) ---\n")
	for _, regiao := range []string{"sao_paulo", "new_york", "london"} {
		edge := dns.resolver(regiao)
		fmt.Printf("Usuario em %s -> Edge %s:\n", regiao, edge.nome)
		edge.get("/index.html")
		fmt.Println()
	}

	fmt.Println("\n--- Simulacao 2: Acesso repetido (HITs!) ---\n")
	for _, regiao := range []string{"sao_paulo", "rio", "belo_horizonte"} {
		edge := dns.resolver(regiao)
		fmt.Printf("Usuario em %s -> Edge %s:\n", regiao, edge.nome)
		edge.get("/index.html")
		fmt.Println()
	}

	fmt.Println("\n--- Simulacao 3: Acessos variados (mix de HITs e MISSes) ---\n")
	cenarios := [][2]string{
		{"sao_paulo", "/produto/1"},
		{"sao_paulo", "/produto/2"},
		{"rio", "/produto/1"},
		{"new_york", "/produto/1"},
		{"new_york", "/produto/1"},
		{"london", "/css/style.css"},
		{"paris", "/css/style.css"},
		{"sao_paulo", "/produto/1"},
	}
	for _, cenario := range cenarios {
		edge := dns.resolver(cenario[0])
		fmt.Printf("Usuario em %s -> %s:\n", cenario[0], cenario[1])
		edge.get(cenario[1])
		fmt.Println()
	}

	fmt.Println("\n--- Simulacao 4: Invalidacao de cache ---\n")
	fmt.Println("Produto 1 mudou de preco! Invalidando em todos os edges...\n")
	for _, edge := range []*edgeServer{edgeSP, edgeUS, edgeEU} {
		edge.invalidar("/produto/1")
	}
	fmt.Println("\nProximo acesso vai buscar na origem (MISS):\n")
	dns.resolver("sao_paulo").get("/produto/1")

	fmt.Println("\n============================================================")
	fmt.Println(" ESTATISTICAS FINAIS")
	fmt.Println("============================================================")
	fmt.Printf("\n%-15s %6s %8s %7s %10s\n", "Edge", "Hits", "Misses", "Total", "Hit Ratio")
	fmt.Println("--------------------------------------------------")

	totalHits := 0
	totalMisses := 0
	for _, edge := range []*edgeServer{edgeSP, edgeUS, edgeEU} {
		totalHits += edge.stats.hits
		totalMisses += edge.stats.misses
		total := edge.stats.hits + edge.stats.misses
		ratio := 0.0
		if total > 0 {
			ratio = float64(edge.stats.hits) / float64(total) * 100
		}
		fmt.Printf("%-15s %6d %8d %7d %9.1f%%\n", edge.nome, edge.stats.hits, edge.stats.misses, total, ratio)
	}

	total := totalHits + totalMisses
	globalRatio := 0.0
	if total > 0 {
		globalRatio = float64(totalHits) / float64(total) * 100
	}
	fmt.Println("--------------------------------------------------")
	fmt.Printf("%-15s %6d %8d %7d %9.1f%%\n", "GLOBAL", totalHits, totalMisses, total, globalRatio)
	fmt.Printf("\nRequests que chegaram na origem: %d\n", origin.requestCount)
	fmt.Printf("Requests que o edge resolveu sozinho: %d\n", totalHits)
	if total > 0 {
		fmt.Printf("\nSem CDN: %d requests na origem\n", total)
		fmt.Printf("Com CDN: %d requests na origem\n", origin.requestCount)
		fmt.Printf("Reducao de carga: %.1f%%\n", float64(total-origin.requestCount)/float64(total)*100)
	}
}

func (o *originServer) getConteudo(path string) map[string]any {
	o.requestCount++
	latencia := time.Duration(50+rand.Intn(150)) * time.Millisecond
	time.Sleep(latencia)

	conteudo, ok := o.conteudos[path]
	if !ok {
		return nil
	}
	sum := md5.Sum([]byte(conteudo))
	etag := hex.EncodeToString(sum[:])[:8]
	fmt.Printf("  [ORIGEM] Servindo %s (latencia: %.0fms, requests totais: %d)\n", path, latencia.Seconds()*1000, o.requestCount)
	return map[string]any{
		"conteudo":  conteudo,
		"etag":      etag,
		"gerado_em": time.Now().Unix(),
	}
}

func (e *edgeServer) get(path string) map[string]any {
	chave := fmt.Sprintf("%s:%s", e.prefix, path)
	start := time.Now()
	cached, err := rdbCDN.HGetAll(ctxCDN, chave).Result()
	if err == nil && len(cached) > 0 {
		e.stats.hits++
		lat := time.Since(start).Seconds() * 1000
		fmt.Printf("  [EDGE %s] HIT  %s (latencia: %.1fms)\n", e.nome, path, lat)
		return map[string]any{"conteudo": cached["conteudo"], "fonte": "edge-" + e.nome, "cache": "HIT", "latencia_ms": lat}
	}

	e.stats.misses++
	fmt.Printf("  [EDGE %s] MISS %s -- buscando na origem...\n", e.nome, path)
	resultado := e.origin.getConteudo(path)
	if resultado == nil {
		return map[string]any{"erro": "404", "cache": "MISS"}
	}

	if err := rdbCDN.HSet(ctxCDN, chave, map[string]any{
		"conteudo":  resultado["conteudo"],
		"etag":      resultado["etag"],
		"cached_em": resultado["gerado_em"],
	}).Err(); err == nil {
		_ = rdbCDN.Expire(ctxCDN, chave, e.ttl).Err()
	}

	lat := time.Since(start).Seconds() * 1000
	fmt.Printf("  [EDGE %s] Cacheado %s (TTL: %.0fs, latencia total: %.1fms)\n", e.nome, path, e.ttl.Seconds(), lat)
	return map[string]any{"conteudo": resultado["conteudo"], "fonte": "origin-via-edge-" + e.nome, "cache": "MISS", "latencia_ms": lat}
}

func (e *edgeServer) invalidar(path string) {
	chave := fmt.Sprintf("%s:%s", e.prefix, path)
	removido, _ := rdbCDN.Del(ctxCDN, chave).Result()
	status := "nao estava no cache"
	if removido > 0 {
		status = "removido"
	}
	fmt.Printf("  [EDGE %s] PURGE %s (%s)\n", e.nome, path, status)
}

func (d *dnsRouter) registrarEdge(edge *edgeServer, regioes []string) {
	d.edges[edge.nome] = edge
	for _, regiao := range regioes {
		d.regiaoMap[regiao] = edge.nome
	}
}

func (d *dnsRouter) resolver(regiao string) *edgeServer {
	if edgeNome, ok := d.regiaoMap[regiao]; ok {
		return d.edges[edgeNome]
	}
	for _, edge := range d.edges {
		return edge
	}
	return nil
}

func limparCacheEdges() {
	iter := rdbCDN.Scan(ctxCDN, 0, "edge:*", 0).Iterator()
	for iter.Next(ctxCDN) {
		_ = rdbCDN.Del(ctxCDN, iter.Val()).Err()
	}
}

func stringsRepeat(value string, times int) string {
	out := ""
	for i := 0; i < times; i++ {
		out += value
	}
	return out
}
