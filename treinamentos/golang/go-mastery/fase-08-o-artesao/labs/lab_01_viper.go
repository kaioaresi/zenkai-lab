// Lab 01 — Viper Configuration
// Objetivo: Demonstrar configuração com Viper: arquivo, env vars, flags, defaults
//
// Execute: go run lab_01_viper.go
// Execute: APP_SERVER_PORT=9999 go run lab_01_viper.go
// Execute: go run lab_01_viper.go --server.port 7777
//
// NOTA: Este lab requer os pacotes viper e cobra:
//   go get github.com/spf13/viper
//   go get github.com/spf13/cobra
//
// PRIORIDADE DE CONFIGURAÇÃO (do mais alto para o mais baixo):
//   1. Flags de linha de comando (--key=value)
//   2. Variáveis de ambiente (APP_KEY=value)
//   3. Arquivo de configuração (config.yaml)
//   4. Valores default

package main

import (
	"fmt"
	"os"
	"strings"

	"github.com/spf13/cobra"
	"github.com/spf13/viper"
)

// ============================================================
// 1. Config struct — tipagem forte para a configuração
// ============================================================

// Config representa toda a configuração da aplicação
type Config struct {
	Server   ServerConfig   `mapstructure:"server"`
	Database DatabaseConfig `mapstructure:"database"`
	Log      LogConfig      `mapstructure:"log"`
}

// ServerConfig configuração do servidor HTTP
type ServerConfig struct {
	Port         int    `mapstructure:"port"`
	Host         string `mapstructure:"host"`
	ReadTimeout  int    `mapstructure:"read_timeout"`
	WriteTimeout int    `mapstructure:"write_timeout"`
}

// DatabaseConfig configuração do banco de dados
type DatabaseConfig struct {
	Host     string `mapstructure:"host"`
	Port     int    `mapstructure:"port"`
	Name     string `mapstructure:"name"`
	User     string `mapstructure:"user"`
	Password string `mapstructure:"password"`
}

// LogConfig configuração de logging
type LogConfig struct {
	Level  string `mapstructure:"level"`
	Format string `mapstructure:"format"`
}

// ============================================================
// 2. Setup — configuração do Viper
// ============================================================

func setupConfig() {
	// ---- Defaults ----
	// SetDefault define valores padrão (menor prioridade)
	viper.SetDefault("server.port", 8080)
	viper.SetDefault("server.host", "0.0.0.0")
	viper.SetDefault("server.read_timeout", 15)
	viper.SetDefault("server.write_timeout", 30)

	viper.SetDefault("database.host", "localhost")
	viper.SetDefault("database.port", 5432)
	viper.SetDefault("database.name", "myapp")
	viper.SetDefault("database.user", "postgres")
	viper.SetDefault("database.password", "")

	viper.SetDefault("log.level", "info")
	viper.SetDefault("log.format", "json")

	// ---- Arquivo de configuração ----
	// Viper procura config.yaml no diretório atual e em ./configs/
	viper.SetConfigName("config")  // nome do arquivo (sem extensão)
	viper.SetConfigType("yaml")    // formato do arquivo
	viper.AddConfigPath(".")       // diretório atual
	viper.AddConfigPath("./configs")

	// Tenta ler o arquivo — não é fatal se não existir
	if err := viper.ReadInConfig(); err != nil {
		if _, ok := err.(viper.ConfigFileNotFoundError); ok {
			fmt.Println("[CONFIG] Arquivo config.yaml não encontrado, usando defaults + env")
		} else {
			fmt.Printf("[CONFIG] Erro ao ler config: %v\n", err)
		}
	} else {
		fmt.Printf("[CONFIG] Usando arquivo: %s\n", viper.ConfigFileUsed())
	}

	// ---- Variáveis de Ambiente ----
	// SetEnvPrefix define prefixo para env vars: APP_SERVER_PORT
	viper.SetEnvPrefix("APP")
	// AutomaticEnv mapeia automaticamente env vars para chaves
	viper.AutomaticEnv()
	// Substitui "." por "_" nas chaves: server.port → APP_SERVER_PORT
	viper.SetEnvKeyReplacer(strings.NewReplacer(".", "_"))
}

// ============================================================
// 3. Criar config YAML de exemplo
// ============================================================

func createSampleConfig() {
	sample := `# Arquivo de configuração de exemplo
# Salve como config.yaml no mesmo diretório

server:
  port: 8080
  host: "0.0.0.0"
  read_timeout: 15
  write_timeout: 30

database:
  host: "localhost"
  port: 5432
  name: "myapp"
  user: "postgres"
  password: "senha-segura"

log:
  level: "info"    # debug, info, warn, error
  format: "json"   # json, text
`
	fmt.Println("=== Exemplo de config.yaml ===")
	fmt.Println(sample)
}

// ============================================================
// 4. Cobra Command com flag binding
// ============================================================

var rootCmd = &cobra.Command{
	Use:   "myapp",
	Short: "Demonstração de configuração com Viper",
	Run: func(cmd *cobra.Command, args []string) {
		fmt.Println("=== Viper Configuration Demo ===")
		fmt.Println()

		// ---- Mostrando prioridade de configuração ----
		fmt.Println("Prioridade: flags > env > arquivo > defaults")
		fmt.Println()

		// ---- Acessando valores individuais ----
		fmt.Println("--- Valores Resolvidos ---")
		fmt.Printf("server.port:          %d\n", viper.GetInt("server.port"))
		fmt.Printf("server.host:          %s\n", viper.GetString("server.host"))
		fmt.Printf("server.read_timeout:  %d\n", viper.GetInt("server.read_timeout"))
		fmt.Printf("database.host:        %s\n", viper.GetString("database.host"))
		fmt.Printf("database.port:        %d\n", viper.GetInt("database.port"))
		fmt.Printf("database.name:        %s\n", viper.GetString("database.name"))
		fmt.Printf("log.level:            %s\n", viper.GetString("log.level"))
		fmt.Printf("log.format:           %s\n", viper.GetString("log.format"))
		fmt.Println()

		// ---- Unmarshal para struct tipado ----
		var cfg Config
		if err := viper.Unmarshal(&cfg); err != nil {
			fmt.Printf("Erro ao fazer unmarshal: %v\n", err)
			return
		}

		fmt.Println("--- Config Struct ---")
		fmt.Printf("Server:   %s:%d (read=%ds, write=%ds)\n",
			cfg.Server.Host, cfg.Server.Port,
			cfg.Server.ReadTimeout, cfg.Server.WriteTimeout)
		fmt.Printf("Database: %s@%s:%d/%s\n",
			cfg.Database.User, cfg.Database.Host,
			cfg.Database.Port, cfg.Database.Name)
		fmt.Printf("Log:      level=%s format=%s\n",
			cfg.Log.Level, cfg.Log.Format)
		fmt.Println()

		// ---- Demonstrar como verificar fonte ----
		fmt.Println("--- Teste de Prioridade ---")
		fmt.Println("Tente:")
		fmt.Println("  APP_SERVER_PORT=9999 go run lab_01_viper.go")
		fmt.Println("  go run lab_01_viper.go --server.port 7777")
		fmt.Println("  APP_LOG_LEVEL=debug go run lab_01_viper.go")
	},
}

var sampleCmd = &cobra.Command{
	Use:   "sample",
	Short: "Mostra exemplo de config.yaml",
	Run: func(cmd *cobra.Command, args []string) {
		createSampleConfig()
	},
}

func init() {
	// Setup viper ANTES de executar qualquer comando
	cobra.OnInitialize(func() {
		setupConfig()
	})

	// ---- Flag binding ----
	// Flags que fazem bind com viper (maior prioridade)
	rootCmd.Flags().Int("server.port", 8080, "porta do servidor")
	rootCmd.Flags().String("server.host", "0.0.0.0", "host do servidor")
	rootCmd.Flags().String("log.level", "info", "nível de log")

	// Bind flags com viper — quando a flag é fornecida, ela sobrescreve tudo
	viper.BindPFlag("server.port", rootCmd.Flags().Lookup("server.port"))
	viper.BindPFlag("server.host", rootCmd.Flags().Lookup("server.host"))
	viper.BindPFlag("log.level", rootCmd.Flags().Lookup("log.level"))

	rootCmd.AddCommand(sampleCmd)
}

func main() {
	if err := rootCmd.Execute(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
