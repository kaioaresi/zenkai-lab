// Exercício 03 — Configuração com Viper
// Dificuldade: Médio
//
// OBJETIVO:
// Ler configuração de 3 fontes com prioridade correta:
//   1. Flags de linha de comando (maior prioridade)
//   2. Variáveis de ambiente (prefixo: MYAPP_)
//   3. Arquivo YAML (config.yaml)
//   4. Valores default (menor prioridade)
//
// SETUP:
//   go get github.com/spf13/viper
//   go get github.com/spf13/cobra
//
// CONFIG STRUCT:
// type AppConfig struct {
//     Server struct {
//         Port int    `mapstructure:"port"`
//         Host string `mapstructure:"host"`
//     } `mapstructure:"server"`
//     Database struct {
//         URL string `mapstructure:"url"`
//     } `mapstructure:"database"`
//     Log struct {
//         Level string `mapstructure:"level"`
//     } `mapstructure:"log"`
// }
//
// REQUISITOS:
// - Definir defaults para todas as chaves
// - Ler config.yaml se existir (não falhar se não existir)
// - Mapear env vars: MYAPP_SERVER_PORT, MYAPP_LOG_LEVEL, etc.
// - Bind flags: --port, --log-level
// - Mostrar os valores resolvidos e de onde vieram
// - Criar subcomando "show-config" que mostra tudo
//
// TESTES:
//   go run ex_03_viper.go
//   MYAPP_SERVER_PORT=9999 go run ex_03_viper.go
//   go run ex_03_viper.go --port 7777
//   MYAPP_SERVER_PORT=9999 go run ex_03_viper.go --port 7777   (flag vence!)
//
// EXEMPLO DE SAÍDA:
//   === Configuração Resolvida ===
//   server.port:    8080  (source: default)
//   server.host:    0.0.0.0  (source: default)
//   database.url:   postgres://localhost:5432/myapp  (source: default)
//   log.level:      info  (source: env MYAPP_LOG_LEVEL)
//
// DICAS:
// - viper.SetDefault("server.port", 8080)
// - viper.SetEnvPrefix("MYAPP")
// - viper.AutomaticEnv()
// - viper.SetEnvKeyReplacer(strings.NewReplacer(".", "_"))
// - viper.BindPFlag("server.port", cmd.Flags().Lookup("port"))

package main

func main() {
	// TODO: Implemente aqui
}
