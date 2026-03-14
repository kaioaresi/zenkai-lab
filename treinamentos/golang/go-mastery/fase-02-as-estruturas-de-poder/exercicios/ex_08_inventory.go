// Exercício 08 (Projeto) — Sistema de Inventário
//
// Objetivo:
//   Construir um sistema de inventário de recursos cloud usando interfaces,
//   embedding, builder e registry pattern. Consolida tudo da fase 02.
//
// Requisitos:
//   1. Interface Resource:
//      - ID() string
//      - Type() string
//      - Tags() map[string]string
//      - String() string (fmt.Stringer)
//
//   2. BaseResource (embedding):
//      - Campos comuns: id, resourceType, provider, region, tags
//      - Implementa ID(), Type(), Tags()
//
//   3. Tipos concretos (embedding BaseResource):
//      - Server: instanceType, cpu, memoryGB, state
//      - Database: engine, version, multiAZ, storageGB
//      - LoadBalancer: protocol, listeners, healthCheck
//
//   4. ResourceBuilder:
//      - Builder genérico para criar qualquer Resource
//      - WithID, WithType, WithProvider, WithRegion, WithTag
//      - BuildServer(...), BuildDatabase(...), BuildLoadBalancer(...)
//
//   5. Registry:
//      - Registrar(Resource) — adicionar recurso
//      - Buscar(id string) (Resource, bool) — buscar por ID
//      - PorTipo(tipo string) []Resource — filtrar por tipo
//      - PorTag(chave, valor string) []Resource — filtrar por tag
//      - Listar() — imprimir todos os recursos
//
// Saída esperada:
//   Inventário: 5 recursos
//   Servers: 2, Databases: 2, LoadBalancers: 1
//   Recursos com tag env=prod: [server-01, db-master, lb-main]
//
// Dicas:
//   - BaseResource implementa métodos comuns (ID, Type, Tags)
//   - Tipos concretos embarcam BaseResource e adicionam campos/métodos
//   - Registry usa map[string]Resource para busca O(1)
//   - Builder armazena BaseResource e campos específicos
//
// Execute: go run ex_08_inventory.go

package main

import "fmt"

// ============================================================
// Interface Resource
// ============================================================

type Resource interface {
	ID() string
	Type() string
	Tags() map[string]string
	fmt.Stringer
}

// ============================================================
// BaseResource (embedding base)
// ============================================================

type BaseResource struct {
	id           string
	resourceType string
	provider     string
	region       string
	tags         map[string]string
}

// TODO: Implementar ID() string
// TODO: Implementar Type() string
// TODO: Implementar Tags() map[string]string

// ============================================================
// Server
// ============================================================

type Server struct {
	// TODO: Embarcar BaseResource
	InstanceType string
	CPU          int
	MemoryGB     int
	State        string
}

// TODO: Implementar String() string para Server
// Formato: "Server[id](instanceType, CPUxMem, state)"

// ============================================================
// Database
// ============================================================

type Database struct {
	// TODO: Embarcar BaseResource
	Engine    string
	Version   string
	MultiAZ   bool
	StorageGB int
}

// TODO: Implementar String() string para Database

// ============================================================
// LoadBalancer
// ============================================================

type LoadBalancer struct {
	// TODO: Embarcar BaseResource
	Protocol    string
	Listeners   int
	HealthCheck string
}

// TODO: Implementar String() string para LoadBalancer

// ============================================================
// Registry
// ============================================================

type Registry struct {
	// TODO: Adicionar map[string]Resource para armazenamento
	// TODO: Adicionar slice []Resource para manter ordem
}

// NewRegistry cria um registry vazio
func NewRegistry() *Registry {
	// TODO: Inicializar map e slice
	return &Registry{}
}

// Registrar adiciona um recurso ao registry
func (r *Registry) Registrar(res Resource) {
	// TODO: Adicionar ao map (por ID) e ao slice
}

// Buscar encontra recurso por ID
func (r *Registry) Buscar(id string) (Resource, bool) {
	// TODO: Buscar no map
	return nil, false
}

// PorTipo filtra recursos por tipo
func (r *Registry) PorTipo(tipo string) []Resource {
	// TODO: Iterar e filtrar por Type()
	return nil
}

// PorTag filtra recursos que possuem uma tag específica
func (r *Registry) PorTag(chave, valor string) []Resource {
	// TODO: Iterar, verificar se tag existe e tem o valor esperado
	return nil
}

// Listar imprime todos os recursos
func (r *Registry) Listar() {
	// TODO: Imprimir contagem e listar cada recurso
	fmt.Println("  (não implementado)")
}

func main() {
	fmt.Println("=== Exercício: Sistema de Inventário ===\n")

	registry := NewRegistry()

	// TODO: Criar recursos (Server, Database, LoadBalancer)
	//       com BaseResource embarcado e tags
	// TODO: Registrar no registry
	// TODO: Listar todos
	// TODO: Buscar por ID
	// TODO: Filtrar por tipo
	// TODO: Filtrar por tag

	_ = registry
	fmt.Println("  Implementar inventário aqui")
	fmt.Println("  Use embedding, interfaces e o registry pattern")
}
