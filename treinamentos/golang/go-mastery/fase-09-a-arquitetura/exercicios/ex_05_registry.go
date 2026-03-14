// Exercicio 05 — Plugin Registry
// Dificuldade: Dificil
//
// OBJETIVO:
// Implementar um registry de plugins (collectors) com registro
// por nome e grupo, similar ao CollectorRegistry do infra-vision-analyzer.
//
// REQUISITOS:
// 1. Definir interface Collector:
//    - Name() string
//    - Group() string
//    - Collect(ctx context.Context) ([]Resource, error)
//
// 2. Definir struct Resource:
//    - ID, Type, Name, Region string
//    - Tags map[string]string
//
// 3. Implementar CollectorRegistry:
//    - collectors map[string]Collector (por nome)
//    - groups map[string][]string (nomes agrupados)
//    - mu sync.RWMutex
//
//    Metodos:
//    - Register(c Collector) error — registra por nome e grupo
//    - Get(name string) (Collector, bool)
//    - GetByGroup(group string) []Collector
//    - List() []string — todos os nomes registrados
//    - Groups() []string — todos os grupos
//
// 4. Implementar 3 collectors simulados:
//    - EC2Collector (grupo "compute"): retorna 3 instancias EC2
//    - S3Collector (grupo "storage"): retorna 2 buckets S3
//    - RDSCollector (grupo "database"): retorna 1 instancia RDS
//
// 5. No main():
//    - Criar registry
//    - Registrar os 3 collectors
//    - Listar todos os collectors registrados
//    - Buscar por nome: "ec2"
//    - Buscar por grupo: "compute", "storage"
//    - Executar Collect() de todos e agregar resultados
//    - Imprimir total de recursos coletados
//
// 6. Thread-safety: registrar collectors de goroutines separadas
//
// DESAFIO EXTRA:
// - Adicionar Unregister(name string) error
// - Adicionar middleware: WrapCollector(c Collector, logger Logger) Collector
//   que loga antes/depois de cada Collect()

package main

import "fmt"

func main() {
	fmt.Println("Exercicio 05 — Implemente o Plugin Registry!")
	fmt.Println("Veja os comentarios no codigo para instrucoes.")
}
