# Fase 08 — O Artesão de CLIs

> **Pergunta Gatilho:** "Por que as melhores ferramentas DevOps (Docker, Kubernetes, Terraform) são todas escritas em Go?"

## Analogia Feynman

Uma CLI é como um canivete suíço: cada lâmina (subcomando) tem uma função específica, e todas compartilham o mesmo cabo (configuração global). **Cobra** é a fábrica que produz esse canivete — define as lâminas, os botões (flags) e o manual. **Viper** é o sistema nervoso que conecta tudo: lê configuração de arquivo, variáveis de ambiente e flags, e entrega para qualquer lâmina que precisar. **Zap** é o sistema de registro de voo — grava tudo que acontece para análise posterior.

> **Para DevOps/SRE/Platform Engineers:**
> kubectl plugins, CLIs de plataforma (terraform, helm, argocd) — todas usam Cobra. Output inteligente (JSON para máquinas, tabela para humanos) é essencial para ferramentas que vivem em pipelines e terminais.

## Conceitos Fundamentais

### Cobra — CLI Framework

```go
// cmd/root.go
package cmd

import (
    "github.com/spf13/cobra"
    "github.com/spf13/viper"
)

var cfgFile string

var rootCmd = &cobra.Command{
    Use:   "mytool",
    Short: "Uma ferramenta profissional de análise",
    Long:  `MyTool analisa sistemas e gera relatórios detalhados.`,
    PersistentPreRun: func(cmd *cobra.Command, args []string) {
        // Executado ANTES de qualquer subcomando
        initLogger()
    },
}

func init() {
    cobra.OnInitialize(initConfig)

    // Flags globais (persistentes)
    rootCmd.PersistentFlags().StringVar(&cfgFile, "config", "", "config file")
    rootCmd.PersistentFlags().BoolP("verbose", "v", false, "verbose output")
    rootCmd.PersistentFlags().Bool("debug", false, "debug mode")
    rootCmd.PersistentFlags().StringP("output", "o", "", "output format: json, yaml, table")

    // Bind flags ao Viper
    viper.BindPFlag("verbose", rootCmd.PersistentFlags().Lookup("verbose"))
    viper.BindPFlag("debug", rootCmd.PersistentFlags().Lookup("debug"))
    viper.BindPFlag("output", rootCmd.PersistentFlags().Lookup("output"))
}

func Execute() error {
    return rootCmd.Execute()
}
```

```go
// cmd/scan.go
var scanCmd = &cobra.Command{
    Use:   "scan [target]",
    Short: "Escanear um alvo",
    Args:  cobra.ExactArgs(1),  // Exige exatamente 1 argumento
    RunE: func(cmd *cobra.Command, args []string) error {
        target := args[0]
        format, _ := cmd.Flags().GetString("format")
        timeout, _ := cmd.Flags().GetDuration("timeout")

        return executeScan(target, format, timeout)
    },
}

func init() {
    // Flags locais (só para este comando)
    scanCmd.Flags().StringP("format", "f", "json", "output format")
    scanCmd.Flags().Duration("timeout", 30*time.Second, "scan timeout")
    scanCmd.Flags().StringSlice("regions", []string{"us-east-1"}, "AWS regions")

    rootCmd.AddCommand(scanCmd)
}
```

```go
// cmd/version.go
var versionCmd = &cobra.Command{
    Use:   "version",
    Short: "Mostrar versão",
    Run: func(cmd *cobra.Command, args []string) {
        fmt.Printf("mytool %s (commit: %s, built: %s)\n",
            Version, GitCommit, BuildDate)
    },
}

func init() {
    rootCmd.AddCommand(versionCmd)
}
```

### Viper — Configuração Multi-Source

```go
func initConfig() {
    if cfgFile != "" {
        viper.SetConfigFile(cfgFile)
    } else {
        home, _ := os.UserHomeDir()
        viper.AddConfigPath(home + "/.mytool")
        viper.AddConfigPath(".")
        viper.SetConfigName("config")
        viper.SetConfigType("yaml")
    }

    // Variáveis de ambiente
    viper.SetEnvPrefix("MYTOOL")                              // MYTOOL_PORT, MYTOOL_DEBUG
    viper.SetEnvKeyReplacer(strings.NewReplacer(".", "_", "-", "_"))
    viper.AutomaticEnv()

    // Defaults
    viper.SetDefault("port", 8080)
    viper.SetDefault("log.level", "info")
    viper.SetDefault("scan.timeout", "30s")

    // Ler arquivo de config (não é erro se não existir)
    if err := viper.ReadInConfig(); err == nil {
        fmt.Println("Usando config:", viper.ConfigFileUsed())
    }
}

// Prioridade: flags > env vars > config file > defaults
// Uso:
port := viper.GetInt("port")
debug := viper.GetBool("debug")
timeout := viper.GetDuration("scan.timeout")
```

### Zap — Structured Logging

```go
// Configuração baseada em nível (como infra-vision-analyzer)
func NewLogger(debug, verbose bool) (*zap.Logger, error) {
    var config zap.Config

    if debug {
        config = zap.NewDevelopmentConfig()
        config.EncoderConfig.EncodeLevel = zapcore.CapitalColorLevelEncoder
        config.Level = zap.NewAtomicLevelAt(zapcore.DebugLevel)
    } else if verbose {
        config = zap.NewProductionConfig()
        config.Level = zap.NewAtomicLevelAt(zapcore.InfoLevel)
        config.DisableStacktrace = true
    } else {
        config = zap.NewProductionConfig()
        config.Level = zap.NewAtomicLevelAt(zapcore.WarnLevel)
    }

    return config.Build()
}

// Uso — structured fields (não interpolação de strings!)
logger.Info("scan iniciado",
    zap.String("target", target),
    zap.Strings("regions", regions),
    zap.Duration("timeout", timeout),
)

logger.Error("falha no scan",
    zap.String("target", target),
    zap.Error(err),
)
```

### log/slog — Structured Logging na Stdlib (Go 1.21+)

```go
// Alternativa ao Zap que NÃO requer dependência externa
import "log/slog"

// Logger padrão
slog.Info("servidor iniciado", "port", 8080)
slog.Error("falha no banco", "err", err, "query", sql)

// Logger customizado com JSON handler
logger := slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{
    Level: slog.LevelInfo,
}))

// Logger com campos fixos (como Zap's With)
logger = logger.With("service", "api", "version", "1.0")
logger.Info("request", "method", "GET", "path", "/health")

// Grupos
logger.WithGroup("request").Info("handled",
    "method", "GET",
    "path", "/api/v1/items",
    "status", 200,
    "duration_ms", 42,
)

// Context-aware logging
slog.InfoContext(ctx, "processando request", "request_id", reqID)

// Quando usar slog vs Zap?
// slog: projetos novos, stdlib pura, simplicidade
// Zap: alta performance (milhões de logs/s), features avançadas
```

### Configuração 12-Factor

```go
// internal/config/constants.go (como infra-vision-analyzer)
const (
    EnvPort       = "MYTOOL_PORT"
    EnvLogLevel   = "MYTOOL_LOG_LEVEL"
    EnvScanTimeout = "MYTOOL_SCAN_TIMEOUT"
)

func GetEnvString(key, defaultValue string) string {
    if v := os.Getenv(key); v != "" {
        return v
    }
    return defaultValue
}

func GetEnvInt(key string, defaultValue int) int {
    if v := os.Getenv(key); v != "" {
        if i, err := strconv.Atoi(v); err == nil {
            return i
        }
    }
    return defaultValue
}

func GetEnvDuration(key string, defaultValue time.Duration) time.Duration {
    if v := os.Getenv(key); v != "" {
        if d, err := time.ParseDuration(v); err == nil {
            return d
        }
    }
    return defaultValue
}
```

### Smart Output Detection

```go
// Detectar se stdout é terminal ou pipe (como infra-vision-analyzer)
import "golang.org/x/term"

func GetOutputFormat() string {
    // Se flag explícita, usar
    if format := viper.GetString("output"); format != "" {
        return format
    }

    // Smart: terminal → table, pipe → json
    if term.IsTerminal(int(os.Stdout.Fd())) {
        return "table"
    }
    return "json"
}

// Output multi-formato
func PrintOutput(data any, format string) error {
    switch format {
    case "json":
        enc := json.NewEncoder(os.Stdout)
        enc.SetIndent("", "  ")
        return enc.Encode(data)
    case "yaml":
        out, err := yaml.Marshal(data)
        if err != nil {
            return err
        }
        fmt.Print(string(out))
        return nil
    case "table":
        return printTable(data)
    default:
        return fmt.Errorf("formato desconhecido: %s", format)
    }
}
```

## Conexão com infra-vision-analyzer

- **Cobra** — `rootCmd` com `PersistentPreRun/PostRun`, subcomandos scan/serve/version
- **Viper** — `SetEnvPrefix("INFRA_VISION")`, config YAML, bind com flags
- **Zap** — `NewLoggerWithVerbose(debug, verbose)` com 3 níveis
- **12-Factor** — `EnvScanTimeout`, `EnvAPIPort` com helpers
- **Smart output** — `GetSmartOutputFormat()` + `IsTerminal()`
- **Múltiplos formatters** — JSON, YAML, Table, Markdown, Themed (com temas: dracula, nord, etc.)
- **Profiles** — salvar configurações de scan em `~/.infra-vision/profiles/`

## Labs

| # | Lab | Arquivo | Conceito |
|---|-----|---------|----------|
| 00 | Cobra Básico | [lab_00_cobra.go](labs/lab_00_cobra.go) | Commands, flags |
| 01 | Viper Config | [lab_01_viper.go](labs/lab_01_viper.go) | Multi-source config |
| 02 | Zap Logger | [lab_02_zap.go](labs/lab_02_zap.go) | Structured logging |
| 03 | Multi-Output | [lab_03_output.go](labs/lab_03_output.go) | JSON, YAML, Table |
| 04 | Slog Logger | [lab_04_slog.go](labs/lab_04_slog.go) | Structured logging stdlib |

## Exercícios

| # | Exercício | Arquivo | Dificuldade |
|---|-----------|---------|-------------|
| 01 | CLI Básica | [ex_01_cli_basica.go](exercicios/ex_01_cli_basica.go) | Fácil |
| 02 | Subcomandos | [ex_02_subcomandos.go](exercicios/ex_02_subcomandos.go) | Médio |
| 03 | Viper Config | [ex_03_viper.go](exercicios/ex_03_viper.go) | Médio |
| 04 | Zap Logger | [ex_04_zap.go](exercicios/ex_04_zap.go) | Médio |
| 05 | Multi-Output | [ex_05_output.go](exercicios/ex_05_output.go) | Médio |
| 06 | Smart Terminal | [ex_06_smart.go](exercicios/ex_06_smart.go) | Difícil |
| 07 | **Projeto: CLI Tool** | [ex_07_cli_tool.go](exercicios/ex_07_cli_tool.go) | Desafio |

## Critérios de Conclusão

- [ ] Criar CLI com Cobra: root + 3 subcomandos
- [ ] Configurar Viper com arquivo + env + flags
- [ ] Usar Zap com 3 níveis de log
- [ ] Output em pelo menos 3 formatos (JSON, YAML, table)
- [ ] Detectar terminal vs pipe para output inteligente
- [ ] Completar todos os 7 exercícios

## Próximo Passo

[Fase 09 — A Arquitetura Limpa](../fase-09-a-arquitetura/)

---

*Referência: https://cobra.dev/, https://github.com/spf13/viper*
