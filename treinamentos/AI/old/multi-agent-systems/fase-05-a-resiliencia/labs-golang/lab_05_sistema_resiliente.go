/*
LAB 5: Sistema Resiliente de Processamento de Emprestimos (Go)
==============================================================
Implementa 4 padroes de resiliencia:
1. Retry com backoff exponencial + mutacao de prompt
2. Modelos fallback (se o primario falhar, usa o secundario)
3. Checkpointing (salva estado entre etapas)
4. Watchdog timeout (mata agentes travados)

Feynman: "A natureza nao para quando algo quebra.
          Ela encontra outro caminho."
*/
package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"math/rand"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// ========================================
// SIMULACAO DE MODELOS LLM
// ========================================

var (
	ErrFalhaDeLLM  = errors.New("falha de API do LLM")
	ErrTimeoutLLM  = errors.New("timeout do LLM")
)

// LLMSimulado simula um LLM com probabilidade configuravel de falha.
// Em producao, substitua por chamadas reais (OpenAI, Anthropic, etc.)
type LLMSimulado struct {
	Nome         string
	TaxaFalha    float64
	LatenciaBase time.Duration
	Chamadas     int
	Falhas       int
}

func NovoLLMSimulado(nome string, taxaFalha float64, latenciaBaseMs int) *LLMSimulado {
	return &LLMSimulado{
		Nome:         nome,
		TaxaFalha:    taxaFalha,
		LatenciaBase: time.Duration(latenciaBaseMs) * time.Millisecond,
	}
}

func (l *LLMSimulado) Chamar(prompt string) (string, error) {
	l.Chamadas++
	time.Sleep(l.LatenciaBase)

	if rand.Float64() < l.TaxaFalha {
		l.Falhas++
		if rand.Float64() < 0.5 {
			return "", fmt.Errorf("[%s] API retornou erro 500: %w", l.Nome, ErrFalhaDeLLM)
		}
		return "", fmt.Errorf("[%s] Timeout apos %v: %w", l.Nome, l.LatenciaBase, ErrTimeoutLLM)
	}

	// Simula uma resposta baseada no conteudo do prompt
	if strings.Contains(prompt, "SIM ou NAO") || strings.Contains(prompt, "APROVADO ou NEGADO") {
		if rand.Float64() > 0.3 {
			return "APROVADO", nil
		}
		return "NEGADO", nil
	}

	lower := strings.ToLower(prompt)
	if strings.Contains(lower, "score") || strings.Contains(lower, "risco") {
		score := rand.Intn(551) + 300 // 300-850
		risco := "alto"
		if score > 700 {
			risco = "baixo"
		}
		resp, _ := json.Marshal(map[string]interface{}{"score": score, "risco": risco})
		return string(resp), nil
	}
	if strings.Contains(lower, "parecer") {
		return "Parecer: Solicitacao analisada conforme criterios regulatorios.", nil
	}
	return fmt.Sprintf("Resposta do %s: Processado com sucesso.", l.Nome), nil
}

func (l *LLMSimulado) Stats() string {
	taxaReal := 0.0
	if l.Chamadas > 0 {
		taxaReal = float64(l.Falhas) / float64(l.Chamadas) * 100
	}
	return fmt.Sprintf("%s: %d chamadas, %d falhas (%.1f%%)", l.Nome, l.Chamadas, l.Falhas, taxaReal)
}

// ========================================
// CHECKPOINT MANAGER
// ========================================

type Checkpoint struct {
	Etapa     string                 `json:"etapa"`
	Dados     map[string]interface{} `json:"dados"`
	Timestamp string                 `json:"timestamp"`
}

type GerenciadorCheckpoint struct {
	Diretorio   string
	Checkpoints []Checkpoint
}

func NovoGerenciadorCheckpoint(diretorio string) *GerenciadorCheckpoint {
	os.MkdirAll(diretorio, 0755)
	return &GerenciadorCheckpoint{
		Diretorio:   diretorio,
		Checkpoints: []Checkpoint{},
	}
}

func (g *GerenciadorCheckpoint) Salvar(etapa string, dados map[string]interface{}) {
	cp := Checkpoint{
		Etapa:     etapa,
		Dados:     dados,
		Timestamp: time.Now().Format(time.RFC3339),
	}
	g.Checkpoints = append(g.Checkpoints, cp)
	arquivo := filepath.Join(g.Diretorio, fmt.Sprintf("cp_%03d_%s.json", len(g.Checkpoints), etapa))
	data, _ := json.MarshalIndent(cp, "", "  ")
	os.WriteFile(arquivo, data, 0644)
	fmt.Printf("  [CHECKPOINT] Etapa '%s' salva -> %s\n", etapa, filepath.Base(arquivo))
}

func (g *GerenciadorCheckpoint) UltimoCheckpoint() *Checkpoint {
	if len(g.Checkpoints) == 0 {
		return nil
	}
	cp := g.Checkpoints[len(g.Checkpoints)-1]
	return &cp
}

func (g *GerenciadorCheckpoint) Restaurar(etapa string) map[string]interface{} {
	for i := len(g.Checkpoints) - 1; i >= 0; i-- {
		if g.Checkpoints[i].Etapa == etapa {
			fmt.Printf("  [CHECKPOINT] Restaurando etapa '%s'\n", etapa)
			return g.Checkpoints[i].Dados
		}
	}
	return nil
}

func (g *GerenciadorCheckpoint) Limpar() {
	g.Checkpoints = []Checkpoint{}
	matches, _ := filepath.Glob(filepath.Join(g.Diretorio, "cp_*.json"))
	for _, m := range matches {
		os.Remove(m)
	}
}

// ========================================
// RETRY COM MUTACAO DE PROMPT
// ========================================

// RetryAdaptativo implementa retry com backoff exponencial E mutacao de prompt.
// A cada falha, simplifica o prompt para aumentar chance de sucesso.
type RetryAdaptativo struct {
	MaxTentativas int
	BackoffBase   time.Duration
}

func NovoRetryAdaptativo(maxTentativas int, backoffBaseMs int) *RetryAdaptativo {
	return &RetryAdaptativo{
		MaxTentativas: maxTentativas,
		BackoffBase:   time.Duration(backoffBaseMs) * time.Millisecond,
	}
}

func (r *RetryAdaptativo) Executar(llm *LLMSimulado, promptOriginal string, mutacoes []string) (string, error) {
	prompts := append([]string{promptOriginal}, mutacoes...)

	for tentativa := 0; tentativa < r.MaxTentativas; tentativa++ {
		idx := tentativa
		if idx >= len(prompts) {
			idx = len(prompts) - 1
		}
		promptAtual := prompts[idx]

		espera := time.Duration(float64(r.BackoffBase) * math.Pow(2, float64(tentativa)))
		espera += time.Duration(rand.Float64()*500) * time.Millisecond

		fmt.Printf("  [RETRY] Tentativa %d/%d com %s\n", tentativa+1, r.MaxTentativas, llm.Nome)
		resultado, err := llm.Chamar(promptAtual)
		if err == nil {
			fmt.Printf("  [RETRY] Sucesso na tentativa %d!\n", tentativa+1)
			return resultado, nil
		}

		fmt.Printf("  [RETRY] Falha: %v\n", err)
		if tentativa < r.MaxTentativas-1 {
			fmt.Printf("  [RETRY] Aguardando %v antes de tentar novamente...\n", espera.Round(time.Millisecond*100))
			time.Sleep(espera)
		} else {
			return "", err
		}
	}
	return "", fmt.Errorf("todas as tentativas esgotadas")
}

// ========================================
// GERENCIADOR DE MODELOS FALLBACK
// ========================================

// GerenciadorFallback tenta o modelo primario. Se falhar, tenta o secundario.
// Se todos falharem, retorna erro.
type GerenciadorFallback struct {
	Modelos []*LLMSimulado
	Retry   *RetryAdaptativo
}

func NovoGerenciadorFallback(modelos []*LLMSimulado) *GerenciadorFallback {
	return &GerenciadorFallback{
		Modelos: modelos,
		Retry:   NovoRetryAdaptativo(2, 500),
	}
}

func (g *GerenciadorFallback) Chamar(prompt string, mutacoes []string) (string, error) {
	var lastErr error
	for i, modelo := range g.Modelos {
		resultado, err := g.Retry.Executar(modelo, prompt, mutacoes)
		if err == nil {
			if i > 0 {
				fmt.Printf("  [FALLBACK] Resolvido pelo modelo fallback: %s\n", modelo.Nome)
			}
			return resultado, nil
		}
		lastErr = err
		if i < len(g.Modelos)-1 {
			fmt.Printf("  [FALLBACK] %s esgotado. Tentando %s...\n", modelo.Nome, g.Modelos[i+1].Nome)
		} else {
			fmt.Println("  [FALLBACK] TODOS os modelos falharam!")
		}
	}
	return "", lastErr
}

func (g *GerenciadorFallback) Stats() string {
	var lines []string
	for _, m := range g.Modelos {
		lines = append(lines, "    "+m.Stats())
	}
	return strings.Join(lines, "\n")
}

// ========================================
// WATCHDOG TIMEOUT
// ========================================

// Watchdog mata execucoes que excedem o timeout.
type Watchdog struct {
	Timeout time.Duration
}

func NovoWatchdog(timeoutSegundos int) *Watchdog {
	return &Watchdog{Timeout: time.Duration(timeoutSegundos) * time.Second}
}

type ResultadoWatchdog struct {
	Resultado map[string]interface{}
	Err       error
}

func (w *Watchdog) ExecutarComTimeout(funcao func() (map[string]interface{}, error)) (map[string]interface{}, error) {
	inicio := time.Now()
	ch := make(chan ResultadoWatchdog, 1)

	go func() {
		resultado, err := funcao()
		ch <- ResultadoWatchdog{Resultado: resultado, Err: err}
	}()

	select {
	case res := <-ch:
		duracao := time.Since(inicio)
		if duracao > w.Timeout {
			fmt.Printf("  [WATCHDOG] AVISO: Execucao demorou %v (limite: %v)\n", duracao.Round(time.Millisecond*100), w.Timeout)
		}
		return res.Resultado, res.Err
	case <-time.After(w.Timeout):
		fmt.Printf("  [WATCHDOG] Execucao excedeu timeout de %v!\n", w.Timeout)
		return nil, fmt.Errorf("watchdog: timeout apos %v", w.Timeout)
	}
}

// ========================================
// PIPELINE RESILIENTE
// ========================================

type SolicitacaoEmprestimo struct {
	Nome            string  `json:"nome"`
	CPF             string  `json:"cpf"`
	RendaMensal     float64 `json:"renda_mensal"`
	ValorSolicitado float64 `json:"valor_solicitado"`
	PrazoMeses      int     `json:"prazo_meses"`
	ScoreCredito    int     `json:"score_credito"`
}

// PipelineResiliente processa emprestimos com 4 camadas de resiliencia:
// 1. Retry adaptativo com mutacao de prompt
// 2. Fallback entre modelos
// 3. Checkpointing entre etapas
// 4. Watchdog timeout
type PipelineResiliente struct {
	Fallback   *GerenciadorFallback
	Checkpoint *GerenciadorCheckpoint
	Watchdog   *Watchdog
}

func NovoPipelineResiliente() *PipelineResiliente {
	modeloPrimario := NovoLLMSimulado("GPT-4o", 0.4, 100)
	modeloFallback1 := NovoLLMSimulado("Claude-Sonnet", 0.2, 100)
	modeloFallback2 := NovoLLMSimulado("Gemini-Flash", 0.05, 100)

	return &PipelineResiliente{
		Fallback:   NovoGerenciadorFallback([]*LLMSimulado{modeloPrimario, modeloFallback1, modeloFallback2}),
		Checkpoint: NovoGerenciadorCheckpoint("/tmp/checkpoints_lab5_go"),
		Watchdog:   NovoWatchdog(30),
	}
}

func (p *PipelineResiliente) etapaValidacao(solicitacao SolicitacaoEmprestimo) (map[string]interface{}, error) {
	fmt.Println("\n--- ETAPA 1: Validacao ---")
	prompt := fmt.Sprintf("Valide esta solicitacao de emprestimo: %s, renda R$%.2f, valor R$%.2f",
		solicitacao.Nome, solicitacao.RendaMensal, solicitacao.ValorSolicitado)
	mutacoes := []string{
		fmt.Sprintf("Valide: renda=%.2f, valor=%.2f", solicitacao.RendaMensal, solicitacao.ValorSolicitado),
		fmt.Sprintf("SIM ou NAO: renda %.2f cobre emprestimo de %.2f?", solicitacao.RendaMensal, solicitacao.ValorSolicitado),
	}
	resultado, err := p.Fallback.Chamar(prompt, mutacoes)
	if err != nil {
		return nil, err
	}

	solJSON, _ := json.Marshal(solicitacao)
	var solMap map[string]interface{}
	json.Unmarshal(solJSON, &solMap)

	dados := map[string]interface{}{
		"validacao":   resultado,
		"solicitacao": solMap,
	}
	p.Checkpoint.Salvar("validacao", dados)
	return dados, nil
}

func (p *PipelineResiliente) etapaAnaliseRisco(dadosAnteriores map[string]interface{}) (map[string]interface{}, error) {
	fmt.Println("\n--- ETAPA 2: Analise de Risco ---")
	sol := dadosAnteriores["solicitacao"].(map[string]interface{})
	score := sol["score_credito"]
	renda := sol["renda_mensal"]
	valor := sol["valor_solicitado"]

	prompt := fmt.Sprintf("Analise o risco de credito: score %v, renda R$%v, divida R$%v", score, renda, valor)
	mutacoes := []string{
		fmt.Sprintf("Score %v: risco alto ou baixo?", score),
		fmt.Sprintf("APROVADO ou NEGADO: score=%v", score),
	}
	resultado, err := p.Fallback.Chamar(prompt, mutacoes)
	if err != nil {
		return nil, err
	}

	dados := copyMap(dadosAnteriores)
	dados["risco"] = resultado
	p.Checkpoint.Salvar("analise_risco", dados)
	return dados, nil
}

func (p *PipelineResiliente) etapaCalculo(dadosAnteriores map[string]interface{}) (map[string]interface{}, error) {
	fmt.Println("\n--- ETAPA 3: Calculo de Parcelas ---")
	sol := dadosAnteriores["solicitacao"].(map[string]interface{})
	taxa := 0.018
	valor := toFloat64(sol["valor_solicitado"])
	prazo := toFloat64(sol["prazo_meses"])

	parcela := valor * (taxa * math.Pow(1+taxa, prazo)) / (math.Pow(1+taxa, prazo) - 1)
	total := parcela * prazo

	dados := copyMap(dadosAnteriores)
	dados["calculo"] = map[string]interface{}{
		"parcela":       math.Round(parcela*100) / 100,
		"total":         math.Round(total*100) / 100,
		"juros_totais":  math.Round((total-valor)*100) / 100,
		"taxa_mensal":   fmt.Sprintf("%.1f%%", taxa*100),
	}
	p.Checkpoint.Salvar("calculo", dados)
	fmt.Printf("  Parcela: R$%.2f | Total: R$%.2f\n", parcela, total)
	return dados, nil
}

func (p *PipelineResiliente) etapaDecisao(dadosAnteriores map[string]interface{}) (map[string]interface{}, error) {
	fmt.Println("\n--- ETAPA 4: Decisao Final ---")
	sol := dadosAnteriores["solicitacao"].(map[string]interface{})
	prompt := fmt.Sprintf("Gere um parecer final para o emprestimo de %v", sol["nome"])
	mutacoes := []string{
		"Gere parecer: APROVADO ou NEGADO com justificativa curta",
		"APROVADO ou NEGADO?",
	}
	resultado, err := p.Fallback.Chamar(prompt, mutacoes)
	if err != nil {
		return nil, err
	}

	dados := copyMap(dadosAnteriores)
	dados["decisao"] = resultado
	p.Checkpoint.Salvar("decisao", dados)
	return dados, nil
}

func (p *PipelineResiliente) Processar(solicitacao SolicitacaoEmprestimo) map[string]interface{} {
	fmt.Printf("\n%s\n", strings.Repeat("=", 60))
	fmt.Printf("  PROCESSANDO: %s (%s)\n", solicitacao.Nome, solicitacao.CPF)
	fmt.Printf("  Valor: R$%.2f\n", solicitacao.ValorSolicitado)
	fmt.Println(strings.Repeat("=", 60))

	p.Checkpoint.Limpar()

	type etapa struct {
		nome   string
		funcao func(map[string]interface{}) (map[string]interface{}, error)
	}

	// Etapa de validacao precisa da solicitacao como entrada, tratada separadamente
	var dados map[string]interface{}

	// Etapa 1: Validacao
	cpDados := p.Checkpoint.Restaurar("validacao")
	if cpDados != nil {
		fmt.Println("\n--- ETAPA 'validacao' ja processada (checkpoint) ---")
		dados = cpDados
	} else {
		resultado, err := p.Watchdog.ExecutarComTimeout(func() (map[string]interface{}, error) {
			return p.etapaValidacao(solicitacao)
		})
		if err != nil {
			fmt.Printf("\n  [ERRO FATAL] Etapa 'validacao' falhou: %v\n", err)
			return map[string]interface{}{"erro": err.Error(), "etapa_falha": "validacao"}
		}
		dados = resultado
	}

	// Etapas 2-4
	etapas := []etapa{
		{"analise_risco", p.etapaAnaliseRisco},
		{"calculo", p.etapaCalculo},
		{"decisao", p.etapaDecisao},
	}

	for _, e := range etapas {
		cpDados := p.Checkpoint.Restaurar(e.nome)
		if cpDados != nil {
			fmt.Printf("\n--- ETAPA '%s' ja processada (checkpoint) ---\n", e.nome)
			dados = cpDados
			continue
		}

		dadosEntrada := dados
		resultado, err := p.Watchdog.ExecutarComTimeout(func() (map[string]interface{}, error) {
			return e.funcao(dadosEntrada)
		})
		if err != nil {
			fmt.Printf("\n  [ERRO FATAL] Etapa '%s' falhou: %v\n", e.nome, err)
			fmt.Printf("  Ultimo checkpoint: %v\n", p.Checkpoint.UltimoCheckpoint())
			return map[string]interface{}{"erro": err.Error(), "etapa_falha": e.nome}
		}
		dados = resultado
	}

	// Relatorio final
	fmt.Printf("\n%s\n", strings.Repeat("=", 60))
	fmt.Println("  PROCESSAMENTO COMPLETO")
	fmt.Println(strings.Repeat("=", 60))
	fmt.Printf("  Cliente: %s\n", solicitacao.Nome)
	decisao := "N/A"
	if d, ok := dados["decisao"]; ok {
		decisao = fmt.Sprintf("%v", d)
	}
	fmt.Printf("  Decisao: %s\n", decisao)
	fmt.Println("\n  Estatisticas dos modelos:")
	fmt.Println(p.Fallback.Stats())

	return dados
}

// ========================================
// UTILITARIOS
// ========================================

func copyMap(m map[string]interface{}) map[string]interface{} {
	novo := make(map[string]interface{})
	for k, v := range m {
		novo[k] = v
	}
	return novo
}

func toFloat64(v interface{}) float64 {
	switch val := v.(type) {
	case float64:
		return val
	case int:
		return float64(val)
	case json.Number:
		f, _ := val.Float64()
		return f
	default:
		return 0
	}
}

// ========================================
// EXECUCAO
// ========================================

func main() {
	rand.Seed(42)

	fmt.Println(strings.Repeat("=", 60))
	fmt.Println("  LAB 5: SISTEMA RESILIENTE DE EMPRESTIMOS (Go)")
	fmt.Println("  Observe como o sistema sobrevive a falhas!")
	fmt.Println(strings.Repeat("=", 60))

	pipeline := NovoPipelineResiliente()

	clientes := []SolicitacaoEmprestimo{
		{"Maria Silva", "123.456.789-00", 8000, 50000, 36, 720},
		{"Joao Santos", "987.654.321-00", 3500, 80000, 48, 580},
		{"Ana Oliveira", "456.789.123-00", 15000, 120000, 60, 810},
	}

	var resultados []map[string]interface{}
	for _, cliente := range clientes {
		resultado := pipeline.Processar(cliente)
		resultados = append(resultados, resultado)
	}

	fmt.Printf("\n%s\n", strings.Repeat("=", 60))
	fmt.Println("  RESUMO GERAL")
	fmt.Println(strings.Repeat("=", 60))
	fmt.Printf("  Solicitacoes processadas: %d\n", len(resultados))

	sucessos := 0
	falhas := 0
	for _, r := range resultados {
		if _, ok := r["erro"]; !ok {
			sucessos++
		} else {
			falhas++
		}
	}
	fmt.Printf("  Com sucesso: %d\n", sucessos)
	fmt.Printf("  Com falha: %d\n", falhas)
	fmt.Println("\n  Estatisticas finais dos modelos:")
	fmt.Println(pipeline.Fallback.Stats())
}
