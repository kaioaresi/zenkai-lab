// Lab 05 — //go:embed em Go
// Objetivo: Entender a diretiva //go:embed para embutir arquivos no binário
// NOTA: Este é um single-file demo. A diretiva //go:embed requer arquivos
// reais no disco, então simulamos com comentários e demonstramos embed.FS.
//
// Para executar com embed real, crie os arquivos indicados e descomente o código.
//
// Execute: go run lab_05_embed.go

package main

import (
	"embed"
	"fmt"
	"strings"
)

// ============================================================
// 1. EMBED STRING — Arquivo como string
// ============================================================
//
// Para embutir um arquivo como string, crie o arquivo e use:
//
//   //go:embed config.txt
//   var configText string
//
// O conteúdo do arquivo é atribuído à variável em tempo de compilação.
// O binário final contém o arquivo — não precisa dele em disco!

// ============================================================
// 2. EMBED []byte — Arquivo como bytes
// ============================================================
//
// Para dados binários (imagens, certificados, etc.):
//
//   //go:embed logo.png
//   var logoData []byte
//
// Funciona com qualquer tipo de arquivo.

// ============================================================
// 3. EMBED embed.FS — Diretório inteiro
// ============================================================
//
// Para múltiplos arquivos ou diretórios:
//
//   //go:embed templates/*
//   var templatesFS embed.FS
//
//   //go:embed migrations/*.sql
//   var migrationsFS embed.FS
//
//   //go:embed static
//   var staticFS embed.FS
//
// embed.FS implementa fs.FS — funciona com http.FileServer, template.ParseFS, etc.

// Embed real para demonstração:
// Criamos um pequeno filesystem embutido com este próprio arquivo como exemplo.

//go:embed lab_05_embed.go
var selfContent string

//go:embed *.go
var labFiles embed.FS

func main() {
	fmt.Println("=== //go:embed em Go ===\n")

	// ============================================================
	// 1. STRING EMBED
	// ============================================================

	fmt.Println("--- 1. Embed como String ---")
	lines := strings.Split(selfContent, "\n")
	fmt.Printf("  Este arquivo tem %d linhas\n", len(lines))
	fmt.Printf("  Primeiras 3 linhas:\n")
	for i := 0; i < 3 && i < len(lines); i++ {
		fmt.Printf("    %d: %s\n", i+1, lines[i])
	}

	// ============================================================
	// 2. embed.FS — Filesystem embutido
	// ============================================================

	fmt.Println("\n--- 2. embed.FS (filesystem embutido) ---")

	// Listar arquivos embutidos
	entries, err := labFiles.ReadDir(".")
	if err != nil {
		fmt.Printf("  Erro: %v\n", err)
	} else {
		fmt.Printf("  Arquivos .go embutidos:\n")
		for _, entry := range entries {
			info, _ := entry.Info()
			fmt.Printf("    %-30s %6d bytes\n", entry.Name(), info.Size())
		}
	}

	// Ler arquivo específico do filesystem embutido
	data, err := labFiles.ReadFile("lab_05_embed.go")
	if err != nil {
		fmt.Printf("  Erro ao ler: %v\n", err)
	} else {
		fmt.Printf("\n  Lido lab_05_embed.go do embed.FS: %d bytes\n", len(data))
	}

	// ============================================================
	// 3. EXEMPLOS DE USO PRÁTICO (comentados)
	// ============================================================

	fmt.Println("\n--- 3. Exemplos Práticos ---")

	// Exemplo: Config template
	configExample := `
  // Embutir template de configuração:
  //
  //   //go:embed config.yaml.template
  //   var configTemplate string
  //
  //   func generateConfig(values map[string]string) string {
  //       result := configTemplate
  //       for k, v := range values {
  //           result = strings.ReplaceAll(result, "{{"+k+"}}", v)
  //       }
  //       return result
  //   }`
	fmt.Println(configExample)

	// Exemplo: SQL Migrations
	migrationsExample := `
  // Embutir SQL migrations:
  //
  //   //go:embed migrations/*.sql
  //   var migrationsFS embed.FS
  //
  //   func runMigrations(db *sql.DB) error {
  //       entries, _ := migrationsFS.ReadDir("migrations")
  //       sort.Slice(entries, func(i, j int) bool {
  //           return entries[i].Name() < entries[j].Name()
  //       })
  //       for _, entry := range entries {
  //           sql, _ := migrationsFS.ReadFile("migrations/" + entry.Name())
  //           _, err := db.Exec(string(sql))
  //           if err != nil {
  //               return fmt.Errorf("migration %s: %w", entry.Name(), err)
  //           }
  //           fmt.Printf("Applied: %s\n", entry.Name())
  //       }
  //       return nil
  //   }`
	fmt.Println(migrationsExample)

	// Exemplo: Servidor de arquivos estáticos
	staticExample := `
  // Servir arquivos estáticos embutidos via HTTP:
  //
  //   //go:embed static
  //   var staticFS embed.FS
  //
  //   func main() {
  //       // fs.Sub remove o prefixo "static/" do path
  //       sub, _ := fs.Sub(staticFS, "static")
  //       http.Handle("/", http.FileServer(http.FS(sub)))
  //       http.ListenAndServe(":8080", nil)
  //   }
  //
  //   // Resultado: static/css/app.css → acessível em /css/app.css`
	fmt.Println(staticExample)

	// Exemplo: Templates HTML
	htmlExample := `
  // Carregar templates HTML embutidos:
  //
  //   //go:embed templates/*.html
  //   var templateFS embed.FS
  //
  //   func loadTemplates() *template.Template {
  //       return template.Must(
  //           template.ParseFS(templateFS, "templates/*.html"),
  //       )
  //   }`
	fmt.Println(htmlExample)

	// ============================================================
	// 4. REGRAS E RESTRIÇÕES
	// ============================================================

	fmt.Println("\n--- 4. Regras e Restrições ---")

	rules := []string{
		"A diretiva //go:embed deve estar IMEDIATAMENTE antes da variável",
		"Só funciona com var no nível do pacote (não dentro de funções)",
		"Tipos permitidos: string, []byte, embed.FS",
		"Padrões glob: *.go, templates/*, static/**/* (recursivo)",
		"Arquivos começando com . ou _ são IGNORADOS por padrão",
		"Para incluir dotfiles: usar 'all:' prefix (all:templates/*)",
		"//go:embed não pode usar .. (paths relativos acima)",
		"O import 'embed' é necessário mesmo para string/[]byte",
		"embed.FS é read-only (imutável em runtime)",
		"embed.FS implementa fs.FS, fs.ReadFileFS, fs.ReadDirFS",
	}
	for i, r := range rules {
		fmt.Printf("  %2d. %s\n", i+1, r)
	}

	// ============================================================
	// 5. QUANDO USAR
	// ============================================================

	fmt.Println("\n--- 5. Quando Usar //go:embed ---")

	useCases := []struct {
		use     string
		why     string
	}{
		{"Templates HTML/Email", "Binário único, sem arquivos externos"},
		{"SQL Migrations", "Migrations sempre disponíveis no deploy"},
		{"Config defaults", "Configuração padrão embutida"},
		{"Assets estáticos (CSS/JS)", "SPA frontend embutido no backend Go"},
		{"Certificados TLS", "Certs de dev/test embutidos"},
		{"OpenAPI/Swagger specs", "Documentação da API no binário"},
	}
	for _, uc := range useCases {
		fmt.Printf("    %-30s → %s\n", uc.use, uc.why)
	}

	fmt.Println("\n  Benefício principal: BINÁRIO ÚNICO")
	fmt.Println("  Deploy simplificado — apenas copie o executável.")
	fmt.Println("  Sem diretórios de assets, sem paths relativos quebrando.")

	fmt.Println("\n" + strings.Repeat("─", 60))
	fmt.Println("Lição: //go:embed transforma arquivos em parte do binário.")
	fmt.Println("Use para templates, SQL, assets, configs padrão.")
	fmt.Println("embed.FS implementa fs.FS — funciona com http, template, etc.")
}
