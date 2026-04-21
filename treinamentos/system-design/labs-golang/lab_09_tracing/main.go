package main

import (
	"fmt"
	"math/rand"
	"strings"
	"time"
)

type span struct {
	Name     string
	Service  string
	Parent   string
	Duration time.Duration
	Error    string
}

func main() {
	rand.Seed(time.Now().UnixNano())
	traceID := fmt.Sprintf("trace-%d", time.Now().UnixNano())
	fmt.Println("=== Lab 09: Distributed Tracing ===")
	fmt.Println("trace_id:", traceID)

	spans := []span{}
	spans = append(spans, call("api-gateway", "HTTP GET /checkout", "", 12*time.Millisecond, ""))
	spans = append(spans, call("auth-service", "validate token", "HTTP GET /checkout", 35*time.Millisecond, ""))
	spans = append(spans, call("catalog-service", "load cart items", "HTTP GET /checkout", 80*time.Millisecond, ""))
	spans = append(spans, call("pricing-service", "calculate total", "HTTP GET /checkout", 420*time.Millisecond, ""))
	spans = append(spans, call("payment-service", "authorize payment", "HTTP GET /checkout", 110*time.Millisecond, ""))

	total := time.Duration(0)
	for _, s := range spans {
		total += s.Duration
	}

	fmt.Printf("\nTrace tree total=%s\n", total)
	for _, s := range spans {
		marker := ""
		if s.Duration > 300*time.Millisecond {
			marker = "  <-- gargalo"
		}
		fmt.Printf("  %-16s %-22s duration=%-8s%s\n", s.Service, s.Name, s.Duration, marker)
	}

	fmt.Println("\nSem trace_id propagado, este diagnostico viraria busca manual em logs de varios servicos.")
}

func call(service, name, parent string, base time.Duration, errMsg string) span {
	jitter := time.Duration(rand.Intn(30)) * time.Millisecond
	duration := base + jitter
	time.Sleep(10 * time.Millisecond)
	parentLabel := parent
	if parentLabel == "" {
		parentLabel = "root"
	}
	fmt.Printf("span service=%s name=%q parent=%q duration=%s\n", service, name, parentLabel, duration)
	return span{Name: strings.TrimSpace(name), Service: service, Parent: parent, Duration: duration, Error: errMsg}
}
