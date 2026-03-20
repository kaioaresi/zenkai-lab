// Lab 06 — ChatOps & Webhooks
// Objetivo: Implementar um servidor de webhooks e um bot de ChatOps.
// Vamos receber webhooks do GitHub, Alertmanager e comandos do Slack.
//
// Pre-requisitos:
//   - go get github.com/slack-go/slack
//
// Execute: go run lab_06_chatops.go
// O servidor vai escutar na porta 8080.

package main

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"strings"
	"time"
)

// ============================================================
// PASSO 1: Verificacao HMAC de Webhooks
// ============================================================
// Webhooks DEVEM ser verificados! Sem verificacao, qualquer pessoa
// pode enviar requests falsos para seu endpoint.

// webhookSecret deve vir de uma variavel de ambiente
// NUNCA coloque o secret diretamente no codigo
var webhookSecret = "meu-secret-super-seguro" // Em producao: os.Getenv("WEBHOOK_SECRET")

// verifyGitHubSignature verifica a assinatura HMAC-SHA256 de webhooks GitHub
func verifyGitHubSignature(payload []byte, signatureHeader string) bool {
	if signatureHeader == "" {
		return false
	}

	// GitHub envia: sha256=abc123...
	mac := hmac.New(sha256.New, []byte(webhookSecret))
	mac.Write(payload)
	expectedSignature := "sha256=" + hex.EncodeToString(mac.Sum(nil))

	// Comparacao segura contra timing attacks
	return hmac.Equal([]byte(expectedSignature), []byte(signatureHeader))
}

// ============================================================
// PASSO 2: Webhook Handlers
// ============================================================

// --- GitHub Webhook ---

type GitHubPushEvent struct {
	Ref        string `json:"ref"`
	Repository struct {
		FullName string `json:"full_name"`
	} `json:"repository"`
	Pusher struct {
		Name string `json:"name"`
	} `json:"pusher"`
	Commits []struct {
		Message string `json:"message"`
		Author  struct {
			Name string `json:"name"`
		} `json:"author"`
	} `json:"commits"`
}

type GitHubPREvent struct {
	Action      string `json:"action"` // opened, closed, merged
	Number      int    `json:"number"`
	PullRequest struct {
		Title string `json:"title"`
		User  struct {
			Login string `json:"login"`
		} `json:"user"`
		Merged bool `json:"merged"`
	} `json:"pull_request"`
}

func githubWebhookHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Metodo nao permitido", http.StatusMethodNotAllowed)
		return
	}

	// Ler o body
	body, err := io.ReadAll(r.Body)
	if err != nil {
		http.Error(w, "Erro ao ler body", http.StatusBadRequest)
		return
	}

	// Verificar assinatura HMAC
	signature := r.Header.Get("X-Hub-Signature-256")
	if !verifyGitHubSignature(body, signature) {
		fmt.Println("[GitHub] Assinatura HMAC invalida! Request rejeitado.")
		http.Error(w, "Assinatura invalida", http.StatusUnauthorized)
		return
	}

	// Processar evento
	event := r.Header.Get("X-GitHub-Event")
	fmt.Printf("[GitHub] Evento recebido: %s\n", event)

	switch event {
	case "push":
		var pushEvent GitHubPushEvent
		json.Unmarshal(body, &pushEvent)
		fmt.Printf("[GitHub] Push em %s por %s\n",
			pushEvent.Repository.FullName, pushEvent.Pusher.Name)
		for _, commit := range pushEvent.Commits {
			fmt.Printf("  Commit: %s (%s)\n", commit.Message, commit.Author.Name)
		}
		// TODO: Triggerar build/deploy

	case "pull_request":
		var prEvent GitHubPREvent
		json.Unmarshal(body, &prEvent)
		fmt.Printf("[GitHub] PR #%d '%s' — acao: %s\n",
			prEvent.Number, prEvent.PullRequest.Title, prEvent.Action)
		// TODO: Notificar no Slack

	case "ping":
		fmt.Println("[GitHub] Ping recebido — webhook configurado corretamente!")

	default:
		fmt.Printf("[GitHub] Evento desconhecido: %s\n", event)
	}

	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]string{"status": "ok"})
}

// --- Alertmanager Webhook ---

type AlertManagerWebhook struct {
	Status string  `json:"status"` // firing, resolved
	Alerts []Alert `json:"alerts"`
}

type Alert struct {
	Status      string            `json:"status"`
	Labels      map[string]string `json:"labels"`
	Annotations map[string]string `json:"annotations"`
	StartsAt    time.Time         `json:"startsAt"`
	EndsAt      time.Time         `json:"endsAt"`
}

func alertmanagerWebhookHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Metodo nao permitido", http.StatusMethodNotAllowed)
		return
	}

	var webhook AlertManagerWebhook
	if err := json.NewDecoder(r.Body).Decode(&webhook); err != nil {
		http.Error(w, "JSON invalido", http.StatusBadRequest)
		return
	}

	fmt.Printf("[Alertmanager] Recebido: status=%s, alertas=%d\n",
		webhook.Status, len(webhook.Alerts))

	for _, alert := range webhook.Alerts {
		alertName := alert.Labels["alertname"]
		severity := alert.Labels["severity"]
		description := alert.Annotations["description"]

		fmt.Printf("  Alerta: %s (severity: %s, status: %s)\n",
			alertName, severity, alert.Status)
		fmt.Printf("  Descricao: %s\n", description)

		// Auto-remediacao baseada no tipo de alerta
		switch alertName {
		case "HighMemoryUsage":
			fmt.Println("  Acao: Reiniciando pod com alto consumo de memoria")
			// TODO: Chamar Kubernetes API para restart
		case "DiskSpaceLow":
			fmt.Println("  Acao: Limpando logs antigos")
			// TODO: SSH para o servidor e limpar logs
		case "CertificateExpiring":
			fmt.Println("  Acao: Renovando certificado")
			// TODO: Chamar certbot ou cert-manager
		default:
			fmt.Println("  Acao: Enviando notificacao para o Slack")
		}
	}

	w.WriteHeader(http.StatusOK)
}

// ============================================================
// PASSO 3: Command Router para ChatOps
// ============================================================

type CommandHandler struct {
	Description string
	Usage       string
	Handler     func(args []string) (string, error)
}

type CommandRouter struct {
	commands map[string]CommandHandler
}

func NewCommandRouter() *CommandRouter {
	r := &CommandRouter{
		commands: make(map[string]CommandHandler),
	}

	// Registrar comandos
	r.Register("status", CommandHandler{
		Description: "Mostra o status dos servicos",
		Usage:       "status [servico]",
		Handler:     handleStatusCommand,
	})
	r.Register("deploy", CommandHandler{
		Description: "Faz deploy de uma versao",
		Usage:       "deploy <ambiente> <versao>",
		Handler:     handleDeployCommand,
	})
	r.Register("rollback", CommandHandler{
		Description: "Faz rollback para a versao anterior",
		Usage:       "rollback <ambiente>",
		Handler:     handleRollbackCommand,
	})
	r.Register("scale", CommandHandler{
		Description: "Escala um servico",
		Usage:       "scale <servico> <replicas>",
		Handler:     handleScaleCommand,
	})
	r.Register("logs", CommandHandler{
		Description: "Mostra logs recentes de um servico",
		Usage:       "logs <servico> [linhas]",
		Handler:     handleLogsCommand,
	})
	r.Register("help", CommandHandler{
		Description: "Mostra comandos disponiveis",
		Usage:       "help",
		Handler:     r.handleHelp,
	})

	return r
}

func (r *CommandRouter) Register(name string, handler CommandHandler) {
	r.commands[name] = handler
}

func (r *CommandRouter) Route(input string) (string, error) {
	parts := strings.Fields(input)
	if len(parts) == 0 {
		return "", fmt.Errorf("comando vazio. Use 'help' para ver opcoes")
	}

	cmdName := strings.ToLower(parts[0])
	cmd, ok := r.commands[cmdName]
	if !ok {
		return "", fmt.Errorf("comando desconhecido: '%s'. Use 'help' para ver opcoes", cmdName)
	}

	return cmd.Handler(parts[1:])
}

func (r *CommandRouter) handleHelp(args []string) (string, error) {
	var sb strings.Builder
	sb.WriteString("Comandos disponiveis:\n")
	for name, cmd := range r.commands {
		sb.WriteString(fmt.Sprintf("  %-12s — %s (uso: %s)\n", name, cmd.Description, cmd.Usage))
	}
	return sb.String(), nil
}

// Handlers de comandos (simulados)

func handleStatusCommand(args []string) (string, error) {
	return `Servicos:
  api-gateway   — RUNNING (3/3 replicas, CPU: 45%, MEM: 512MB)
  auth-service  — RUNNING (2/2 replicas, CPU: 20%, MEM: 256MB)
  user-service  — DEGRADED (1/3 replicas, CPU: 90%, MEM: 1.2GB)
  payment-svc   — RUNNING (2/2 replicas, CPU: 15%, MEM: 384MB)`, nil
}

func handleDeployCommand(args []string) (string, error) {
	if len(args) < 2 {
		return "", fmt.Errorf("uso: deploy <ambiente> <versao>")
	}
	env, version := args[0], args[1]
	return fmt.Sprintf("Deploy iniciado!\n  Ambiente: %s\n  Versao: %s\n  Status: em progresso...", env, version), nil
}

func handleRollbackCommand(args []string) (string, error) {
	if len(args) < 1 {
		return "", fmt.Errorf("uso: rollback <ambiente>")
	}
	return fmt.Sprintf("Rollback iniciado para %s\n  Versao anterior: v1.2.2\n  Status: em progresso...", args[0]), nil
}

func handleScaleCommand(args []string) (string, error) {
	if len(args) < 2 {
		return "", fmt.Errorf("uso: scale <servico> <replicas>")
	}
	return fmt.Sprintf("Escalando %s para %s replicas...", args[0], args[1]), nil
}

func handleLogsCommand(args []string) (string, error) {
	if len(args) < 1 {
		return "", fmt.Errorf("uso: logs <servico> [linhas]")
	}
	return fmt.Sprintf("Ultimas 10 linhas de %s:\n  [INFO] Request processed in 45ms\n  [INFO] Health check OK\n  [WARN] Connection pool near limit (18/20)", args[0]), nil
}

// ============================================================
// PASSO 4: Endpoint de ChatOps (simula Slack)
// ============================================================

func chatopsHandler(router *CommandRouter) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "Use POST", http.StatusMethodNotAllowed)
			return
		}

		// Simular formato de slash command do Slack
		command := r.FormValue("text")
		if command == "" {
			// Tentar JSON
			var req struct {
				Command string `json:"command"`
			}
			json.NewDecoder(r.Body).Decode(&req)
			command = req.Command
		}

		fmt.Printf("[ChatOps] Comando recebido: %s\n", command)

		result, err := router.Route(command)
		if err != nil {
			w.WriteHeader(http.StatusBadRequest)
			json.NewEncoder(w).Encode(map[string]string{"error": err.Error()})
			return
		}

		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]string{
			"response_type": "in_channel",
			"text":          result,
		})
	}
}

// ============================================================
// PASSO 5: Servidor principal
// ============================================================

func main() {
	fmt.Println("=== Lab 06: ChatOps & Webhooks ===\n")

	// Inicializar o command router
	router := NewCommandRouter()

	// Demonstrar o command router
	fmt.Println("--- Testando Command Router ---")
	commands := []string{"help", "status", "deploy production v1.3.0", "rollback staging", "scale api-gateway 5", "logs user-service"}
	for _, cmd := range commands {
		fmt.Printf("\n> %s\n", cmd)
		result, err := router.Route(cmd)
		if err != nil {
			fmt.Printf("ERRO: %v\n", err)
		} else {
			fmt.Println(result)
		}
	}

	// Configurar HTTP handlers
	fmt.Println("\n--- Iniciando servidor de webhooks ---")

	http.HandleFunc("/webhooks/github", githubWebhookHandler)
	http.HandleFunc("/webhooks/alertmanager", alertmanagerWebhookHandler)
	http.HandleFunc("/chatops", chatopsHandler(router))
	http.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		json.NewEncoder(w).Encode(map[string]string{"status": "ok"})
	})

	fmt.Println("\nEndpoints disponiveis:")
	fmt.Println("  POST /webhooks/github       — Receber eventos do GitHub")
	fmt.Println("  POST /webhooks/alertmanager  — Receber alertas do Alertmanager")
	fmt.Println("  POST /chatops               — Executar comandos (ChatOps)")
	fmt.Println("  GET  /health                — Health check")
	fmt.Println()
	fmt.Println("Exemplos de teste com curl:")
	fmt.Println(`  curl -X POST http://localhost:8080/chatops -d '{"command": "status"}'`)
	fmt.Println(`  curl -X POST http://localhost:8080/chatops -d '{"command": "deploy production v2.0"}'`)
	fmt.Println(`  curl -X POST http://localhost:8080/chatops -d '{"command": "help"}'`)
	fmt.Println()

	fmt.Println("Servidor escutando na porta 8080...")
	log.Fatal(http.ListenAndServe(":8080", nil))
}
