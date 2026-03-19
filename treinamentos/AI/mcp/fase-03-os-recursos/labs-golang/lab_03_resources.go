/*
LAB 3: Resources e ResourceTemplates (Go)
==========================================
Objetivo: Expor dados via MCP Resources — estáticos e com URI parametrizada.

Setup:
  go mod init mcp-lab-03
  go get github.com/mark3labs/mcp-go@latest

Rodar:
  go run lab_03_resources.go

O que este lab demonstra:
  1. Resource estático (conteúdo fixo)
  2. Resource dinâmico (gerado no momento da leitura)
  3. ResourceTemplate (URI parametrizada: notes:///{id})
  4. Como o Claude lista e lê resources

Feynman: "Qual a diferença entre fazer read_file como Tool vs expor o arquivo
          como Resource? Quando um é melhor que o outro?"
*/
package main

import (
	"context"
	"fmt"
	"log"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/mark3labs/mcp-go/mcp"
	"github.com/mark3labs/mcp-go/server"
)

// ========================================
// STORE: simula um banco de dados em memória
// ========================================

type Note struct {
	ID        string
	Title     string
	Content   string
	CreatedAt time.Time
	Tags      []string
}

type NoteStore struct {
	mu    sync.RWMutex
	notes map[string]Note
}

func NewNoteStore() *NoteStore {
	s := &NoteStore{notes: make(map[string]Note)}
	// Dados iniciais para o lab ter algo a mostrar
	s.Add(Note{
		ID: "001", Title: "Protocolo MCP", CreatedAt: time.Now(),
		Content: "MCP usa JSON-RPC 2.0 sobre stdio ou HTTP+SSE.\nO handshake initialize é obrigatório.",
		Tags:    []string{"mcp", "protocolo"},
	})
	s.Add(Note{
		ID: "002", Title: "Golang channels", CreatedAt: time.Now(),
		Content: "Channels são goroutine-safe por design.\nUse select para multiplexar.",
		Tags:    []string{"golang", "concorrência"},
	})
	return s
}

func (ns *NoteStore) Get(id string) (Note, bool) {
	ns.mu.RLock()
	defer ns.mu.RUnlock()
	n, ok := ns.notes[id]
	return n, ok
}

func (ns *NoteStore) List() []Note {
	ns.mu.RLock()
	defer ns.mu.RUnlock()
	result := make([]Note, 0, len(ns.notes))
	for _, n := range ns.notes {
		result = append(result, n)
	}
	sort.Slice(result, func(i, j int) bool { return result[i].ID < result[j].ID })
	return result
}

func (ns *NoteStore) Add(note Note) {
	ns.mu.Lock()
	defer ns.mu.Unlock()
	ns.notes[note.ID] = note
}

func main() {
	store := NewNoteStore()

	s := server.NewMCPServer(
		"lab03-resources",
		"1.0.0",
		server.WithToolCapabilities(false),
		server.WithResourceCapabilities(false, false), // subscribe=false, listChanged=false — correto para lab simples
	)

	// =============================================
	// RESOURCE 1: Estático — índice de todas as notas
	// =============================================
	// URI fixa: o cliente lê o mesmo endpoint sempre
	s.AddResource(
		mcp.NewResource(
			"notes:///index",
			"Índice de todas as notas",
			mcp.WithMIMEType("text/plain"),
			mcp.WithResourceDescription("Lista todas as notas disponíveis com ID, título e tags"),
		),
		func(ctx context.Context, req mcp.ReadResourceRequest) ([]mcp.ResourceContents, error) {
			notas := store.List()
			var sb strings.Builder
			sb.WriteString(fmt.Sprintf("Total de notas: %d\n\n", len(notas)))
			for _, n := range notas {
				sb.WriteString(fmt.Sprintf("ID: %s\n", n.ID))
				sb.WriteString(fmt.Sprintf("  Título: %s\n", n.Title))
				sb.WriteString(fmt.Sprintf("  Tags: %s\n", strings.Join(n.Tags, ", ")))
				sb.WriteString(fmt.Sprintf("  Criado: %s\n\n", n.CreatedAt.Format("2006-01-02 15:04")))
			}
			return []mcp.ResourceContents{
				mcp.TextResourceContents{
					URI:      req.Params.URI,
					MIMEType: "text/plain",
					Text:     sb.String(),
				},
			}, nil
		},
	)

	// =============================================
	// RESOURCE 2: Template — nota por ID
	// =============================================
	// URI parametrizada: notes:///{id}
	// O cliente passa o ID na URI: notes:///001, notes:///002
	s.AddResourceTemplate(
		mcp.NewResourceTemplate(
			"notes:///{id}",
			"Nota por ID",
			mcp.WithTemplateDescription("Retorna o conteúdo completo de uma nota pelo seu ID"),
			mcp.WithTemplateMIMEType("text/markdown"),
		),
		func(ctx context.Context, req mcp.ReadResourceRequest) ([]mcp.ResourceContents, error) {
			// Extrai o ID da URI: notes:///001 → 001
			id := strings.TrimPrefix(req.Params.URI, "notes:///")

			nota, ok := store.Get(id)
			if !ok {
				return nil, fmt.Errorf("nota '%s' não encontrada", id)
			}

			conteudo := fmt.Sprintf("# %s\n\n**ID:** %s  \n**Tags:** %s  \n**Criado:** %s\n\n---\n\n%s",
				nota.Title,
				nota.ID,
				strings.Join(nota.Tags, ", "),
				nota.CreatedAt.Format("02/01/2006 15:04"),
				nota.Content,
			)

			return []mcp.ResourceContents{
				mcp.TextResourceContents{
					URI:      req.Params.URI,
					MIMEType: "text/markdown",
					Text:     conteudo,
				},
			}, nil
		},
	)

	// =============================================
	// TOOL: criar nota (demonstra Tool vs Resource)
	// =============================================
	// Tool para ESCREVER (side effect), Resource para LER
	s.AddTool(
		mcp.NewTool("criar_nota",
			mcp.WithDescription("Cria uma nova nota no sistema"),
			mcp.WithString("id", mcp.Required(), mcp.Description("ID único da nota (ex: 003)")),
			mcp.WithString("titulo", mcp.Required(), mcp.Description("Título da nota")),
			mcp.WithString("conteudo", mcp.Required(), mcp.Description("Conteúdo em markdown")),
			mcp.WithString("tags", mcp.Description("Tags separadas por vírgula")),
		),
		func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			id, _ := req.Params.Arguments.GetString("id")
			titulo, _ := req.Params.Arguments.GetString("titulo")
			conteudo, _ := req.Params.Arguments.GetString("conteudo")
			tagsStr, _ := req.Params.Arguments.GetString("tags")

			if id == "" || titulo == "" || conteudo == "" {
				return mcp.NewToolResultError("id, titulo e conteudo são obrigatórios"), nil
			}

			tags := []string{}
			if tagsStr != "" {
				for _, t := range strings.Split(tagsStr, ",") {
					tags = append(tags, strings.TrimSpace(t))
				}
			}

			store.Add(Note{
				ID: id, Title: titulo, Content: conteudo,
				Tags: tags, CreatedAt: time.Now(),
			})

			return mcp.NewToolResultText(
				fmt.Sprintf("Nota '%s' criada com sucesso. Leia em: notes:///%s", titulo, id),
			), nil
		},
	)

	log.Println("Servidor lab03-resources iniciado...")
	if err := server.ServeStdio(s); err != nil {
		log.Fatalf("Erro: %v", err)
	}
}
