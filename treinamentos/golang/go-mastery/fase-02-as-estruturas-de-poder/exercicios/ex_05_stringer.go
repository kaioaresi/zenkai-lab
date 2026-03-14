// Exercício 05 — Implementar fmt.Stringer
//
// Objetivo:
//   Implementar a interface fmt.Stringer para tipos customizados,
//   fornecendo representação textual legível.
//
// Requisitos:
//   - IPAddress: armazenar como [4]byte, exibir como "192.168.1.1"
//   - Duration: armazenar em segundos, exibir como "2h 30m 15s"
//   - FileSize: armazenar em bytes, exibir como "1.5 GB"
//
// Saída esperada:
//   IP: 192.168.1.1
//   IP: 10.0.0.1
//   Duração: 2h 30m 15s
//   Duração: 45s
//   Duração: 1h 0m 0s
//   Tamanho: 1.50 GB
//   Tamanho: 512.00 MB
//   Tamanho: 100 B
//
// Dicas:
//   - fmt.Stringer: interface { String() string }
//   - IPAddress: fmt.Sprintf("%d.%d.%d.%d", ...)
//   - Duration: divida por 3600, 60 para horas e minutos
//   - FileSize: use constantes KB=1024, MB=1024*1024, etc.
//
// Execute: go run ex_05_stringer.go

package main

import "fmt"

// ============================================================
// IPAddress
// ============================================================

type IPAddress [4]byte

// String implementa fmt.Stringer para IPAddress
func (ip IPAddress) String() string {
	// TODO: Retornar "X.X.X.X"
	// fmt.Sprintf("%d.%d.%d.%d", ip[0], ip[1], ip[2], ip[3])
	return ""
}

// ============================================================
// Duration (em segundos)
// ============================================================

type Duration int

// String implementa fmt.Stringer para Duration
func (d Duration) String() string {
	// TODO: Converter segundos para "Xh Ym Zs"
	// horas := int(d) / 3600
	// minutos := (int(d) % 3600) / 60
	// segundos := int(d) % 60
	// Se horas > 0: "Xh Ym Zs"
	// Se minutos > 0: "Ym Zs"
	// Senão: "Zs"
	return ""
}

// ============================================================
// FileSize (em bytes)
// ============================================================

const (
	_  = iota
	KB = 1 << (10 * iota) // 1024
	MB                     // 1048576
	GB                     // 1073741824
	TB                     // 1099511627776
)

type FileSize int64

// String implementa fmt.Stringer para FileSize
func (fs FileSize) String() string {
	// TODO: Formatar com unidade apropriada
	// Se >= TB: "X.XX TB"
	// Se >= GB: "X.XX GB"
	// Se >= MB: "X.XX MB"
	// Se >= KB: "X.XX KB"
	// Senão: "X B"
	return ""
}

func main() {
	fmt.Println("=== Exercício: fmt.Stringer ===\n")

	// IPs
	fmt.Println("--- IPAddress ---")
	ips := []IPAddress{
		{192, 168, 1, 1},
		{10, 0, 0, 1},
		{127, 0, 0, 1},
		{255, 255, 255, 0},
	}
	for _, ip := range ips {
		fmt.Printf("  IP: %s\n", ip)
	}

	// Durações
	fmt.Println("\n--- Duration ---")
	duracoes := []Duration{
		9015,  // 2h 30m 15s
		45,    // 45s
		3600,  // 1h 0m 0s
		90,    // 1m 30s
		86400, // 24h 0m 0s
	}
	for _, d := range duracoes {
		fmt.Printf("  %5d seg → %s\n", int(d), d)
	}

	// Tamanhos de arquivo
	fmt.Println("\n--- FileSize ---")
	tamanhos := []FileSize{
		FileSize(1.5 * float64(GB)),
		512 * FileSize(MB),
		100,
		FileSize(2.3 * float64(TB)),
		4096,
	}
	for _, t := range tamanhos {
		fmt.Printf("  %12d bytes → %s\n", int64(t), t)
	}
}
