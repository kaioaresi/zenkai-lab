package main

import (
	"fmt"
	"math/rand"
	"sync"
	"time"
)

type appServer struct {
	Name            string
	IsHealthy       bool
	IsRunning       bool
	RequestsHandled int
	RequestsFailed  int
	TotalResponse   time.Duration
	mu              sync.Mutex
}

func (s *appServer) handleRequest(requestID int) map[string]any {
	s.mu.Lock()
	defer s.mu.Unlock()

	if !s.IsRunning || !s.IsHealthy {
		s.RequestsFailed++
		return map[string]any{
			"server":     s.Name,
			"request_id": requestID,
			"status":     "ERROR",
			"message":    s.Name + " esta fora do ar!",
		}
	}

	processTime := time.Duration(10+rand.Intn(90)) * time.Millisecond
	time.Sleep(processTime)

	s.RequestsHandled++
	s.TotalResponse += processTime
	return map[string]any{
		"server":           s.Name,
		"request_id":       requestID,
		"status":           "OK",
		"response_time_ms": fmt.Sprintf("%.1fms", processTime.Seconds()*1000),
	}
}

func (s *appServer) healthCheck() bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.IsRunning && s.IsHealthy
}

func (s *appServer) kill() {
	s.mu.Lock()
	s.IsRunning = false
	s.mu.Unlock()
	fmt.Printf("\n  [FALHA] %s CAIU! (simulando crash)\n", s.Name)
}

func (s *appServer) revive() {
	s.mu.Lock()
	s.IsRunning = true
	s.IsHealthy = true
	s.mu.Unlock()
	fmt.Printf("\n  [RECOVERY] %s voltou!\n", s.Name)
}

func (s *appServer) stats() map[string]any {
	s.mu.Lock()
	defer s.mu.Unlock()
	total := s.RequestsHandled + s.RequestsFailed
	avg := 0.0
	if s.RequestsHandled > 0 {
		avg = s.TotalResponse.Seconds() * 1000 / float64(s.RequestsHandled)
	}
	status := "DOWN"
	if s.IsRunning && s.IsHealthy {
		status = "UP"
	}
	return map[string]any{
		"name":            s.Name,
		"status":          status,
		"handled":         s.RequestsHandled,
		"failed":          s.RequestsFailed,
		"avg_response_ms": fmt.Sprintf("%.1fms", avg),
		"total":           total,
	}
}

type loadBalancer struct {
	Servers             []*appServer
	HealthyServers      []*appServer
	CurrentIndex        int
	HealthCheckInterval time.Duration
	TotalRequests       int
	SuccessfulRequests  int
	FailedRequests      int
	FailoverEvents      int
	running             bool
	mu                  sync.Mutex
}

func newLoadBalancer(servers []*appServer, interval time.Duration) *loadBalancer {
	lb := &loadBalancer{
		Servers:             servers,
		HealthyServers:      append([]*appServer(nil), servers...),
		HealthCheckInterval: interval,
		running:             true,
	}
	go lb.runHealthChecks()
	return lb
}

func (lb *loadBalancer) runHealthChecks() {
	for lb.running {
		lb.mu.Lock()
		before := names(lb.HealthyServers)
		lb.HealthyServers = lb.HealthyServers[:0]
		for _, server := range lb.Servers {
			if server.healthCheck() {
				lb.HealthyServers = append(lb.HealthyServers, server)
			}
		}
		after := names(lb.HealthyServers)
		for _, removed := range diff(before, after) {
			fmt.Printf("  [HEALTH CHECK] %s removido do pool (UNHEALTHY)\n", removed)
			lb.FailoverEvents++
		}
		for _, added := range diff(after, before) {
			fmt.Printf("  [HEALTH CHECK] %s adicionado ao pool (HEALTHY)\n", added)
		}
		lb.mu.Unlock()
		time.Sleep(lb.HealthCheckInterval)
	}
}

func (lb *loadBalancer) routeRequest(requestID int) map[string]any {
	lb.mu.Lock()
	lb.TotalRequests++
	if len(lb.HealthyServers) == 0 {
		lb.FailedRequests++
		lb.mu.Unlock()
		return map[string]any{
			"status":     "ERROR",
			"message":    "TODOS os servidores estao fora do ar!",
			"request_id": requestID,
		}
	}
	server := lb.HealthyServers[lb.CurrentIndex%len(lb.HealthyServers)]
	lb.CurrentIndex++
	lb.mu.Unlock()

	result := server.handleRequest(requestID)

	lb.mu.Lock()
	if result["status"] == "OK" {
		lb.SuccessfulRequests++
	} else {
		lb.FailedRequests++
	}
	lb.mu.Unlock()
	return result
}

func (lb *loadBalancer) availability() float64 {
	lb.mu.Lock()
	defer lb.mu.Unlock()
	if lb.TotalRequests == 0 {
		return 100
	}
	return float64(lb.SuccessfulRequests) / float64(lb.TotalRequests) * 100
}

func (lb *loadBalancer) stop() {
	lb.running = false
}

func main() {
	rand.Seed(time.Now().UnixNano())

	fmt.Println("\n============================================================")
	fmt.Println("  LAB 3: DISPONIBILIDADE E FALHAS (Go)")
	fmt.Println("  Disponibilidade, Redundancia e Failover")
	fmt.Println("============================================================")

	avail1 := cenarioSemRedundancia()
	fmt.Println()
	avail2 := cenarioComRedundancia()
	fmt.Println()
	avail3 := cenarioFailoverRecovery()

	printSeparator("COMPARACAO FINAL")
	fmt.Printf(`
  +-----------------------------------+-------------------+
  | Cenario                           | Disponibilidade   |
  +-----------------------------------+-------------------+
  | 1 servidor (sem redundancia)      | %15.2f%%  |
  +-----------------------------------+-------------------+
  | 3 servidores (com failover)       | %15.2f%%  |
  +-----------------------------------+-------------------+
  | 3 servidores (failover+recovery)  | %15.2f%%  |
  +-----------------------------------+-------------------+

  Conclusao:
  - Sem redundancia, uma falha = downtime total
  - Com redundancia + failover, o sistema sobrevive a falhas
  - Com recovery, a disponibilidade fica proxima de 100%%
`, avail1, avail2, avail3)
}

func cenarioSemRedundancia() float64 {
	printSeparator("CENARIO 1: Servidor Unico (Sem Redundancia)")
	server := &appServer{Name: "Server-Solo", IsHealthy: true, IsRunning: true}
	lb := newLoadBalancer([]*appServer{server}, 500*time.Millisecond)
	generateLoad(lb, 10, 3*time.Second)
	fmt.Printf("  Disponibilidade apos fase 1: %.2f%%\n", lb.availability())

	server.kill()
	generateLoad(lb, 10, 3*time.Second)

	fmt.Printf("\n  Disponibilidade FINAL: %.2f%%\n", lb.availability())
	printServerStats([]*appServer{server})
	lb.stop()
	return lb.availability()
}

func cenarioComRedundancia() float64 {
	printSeparator("CENARIO 2: 3 Servidores (Com Redundancia + Failover)")
	servers := []*appServer{
		{Name: "Server-1", IsHealthy: true, IsRunning: true},
		{Name: "Server-2", IsHealthy: true, IsRunning: true},
		{Name: "Server-3", IsHealthy: true, IsRunning: true},
	}
	lb := newLoadBalancer(servers, 500*time.Millisecond)
	generateLoad(lb, 10, 3*time.Second)
	fmt.Printf("  Disponibilidade apos fase 1: %.2f%%\n", lb.availability())

	servers[1].kill()
	time.Sleep(time.Second)
	generateLoad(lb, 10, 3*time.Second)
	fmt.Printf("  Disponibilidade apos fase 2: %.2f%%\n", lb.availability())

	servers[2].kill()
	time.Sleep(time.Second)
	generateLoad(lb, 10, 3*time.Second)

	fmt.Printf("\n  Disponibilidade FINAL: %.2f%%\n", lb.availability())
	printServerStats(servers)
	lb.stop()
	return lb.availability()
}

func cenarioFailoverRecovery() float64 {
	printSeparator("CENARIO 3: Failover + Recovery")
	servers := []*appServer{
		{Name: "Primary", IsHealthy: true, IsRunning: true},
		{Name: "Secondary", IsHealthy: true, IsRunning: true},
		{Name: "Tertiary", IsHealthy: true, IsRunning: true},
	}
	lb := newLoadBalancer(servers, 500*time.Millisecond)
	generateLoad(lb, 10, 2*time.Second)
	servers[0].kill()
	time.Sleep(time.Second)
	generateLoad(lb, 10, 2*time.Second)
	servers[0].revive()
	time.Sleep(time.Second)
	generateLoad(lb, 10, 2*time.Second)

	fmt.Printf("\n  Disponibilidade FINAL: %.2f%%\n", lb.availability())
	fmt.Printf("  Eventos de failover: %d\n", lb.FailoverEvents)
	printServerStats(servers)
	lb.stop()
	return lb.availability()
}

func generateLoad(lb *loadBalancer, requestsPerSecond int, duration time.Duration) {
	interval := time.Second / time.Duration(requestsPerSecond)
	end := time.Now().Add(duration)
	requestID := 0
	for time.Now().Before(end) {
		requestID++
		lb.routeRequest(requestID)
		time.Sleep(interval)
	}
}

func printSeparator(title string) {
	fmt.Printf("\n============================================================\n")
	fmt.Printf("  %s\n", title)
	fmt.Printf("============================================================\n")
}

func printServerStats(servers []*appServer) {
	fmt.Printf("\n  %-12s %-8s %-10s %-10s %s\n", "Server", "Status", "Handled", "Failed", "Avg Time")
	fmt.Printf("  %-12s %-8s %-10s %-10s %-10s\n", "------------", "--------", "----------", "----------", "----------")
	for _, server := range servers {
		stats := server.stats()
		fmt.Printf("  %-12s %-8s %-10v %-10v %v\n", stats["name"], stats["status"], stats["handled"], stats["failed"], stats["avg_response_ms"])
	}
}

func names(servers []*appServer) []string {
	out := make([]string, 0, len(servers))
	for _, s := range servers {
		out = append(out, s.Name)
	}
	return out
}

func diff(a, b []string) []string {
	set := map[string]struct{}{}
	for _, item := range b {
		set[item] = struct{}{}
	}
	var out []string
	for _, item := range a {
		if _, ok := set[item]; !ok {
			out = append(out, item)
		}
	}
	return out
}
