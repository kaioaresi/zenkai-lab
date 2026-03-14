// Exercício 04 — Zap Logger com 3 Níveis
// Dificuldade: Médio
//
// OBJETIVO:
// Criar um logger com zap que suporte 3 níveis de verbosidade
// e logar uma operação simulada com campos estruturados.
//
// SETUP: go get go.uber.org/zap
//
// NÍVEIS:
//   silent  → sem output (zap.NewNop)
//   normal  → Info e acima, formato JSON (produção)
//   debug   → Debug e acima, formato legível (desenvolvimento)
//
// REQUISITOS:
// - Função NewLogger(level string) (*zap.Logger, error)
// - Simular operação de "deploy" com 4 etapas:
//   1. Validando configuração (Debug)
//   2. Construindo artefato (Info)
//   3. Enviando para registry (Info + campos: size, duration)
//   4. Deploy concluído (Info + campos: version, replicas, region)
// - Se ocorrer "erro" simulado, usar logger.Error com zap.Error
// - Aceitar nível via argumento: go run ex_04_zap.go debug
//
// EXEMPLO DE SAÍDA (modo debug):
//   2025-01-15T14:30:00.000-0300  DEBUG  validando configuração  {"app":"deployer","env":"staging"}
//   2025-01-15T14:30:00.050-0300  INFO   construindo artefato    {"app":"deployer","artifact":"myapp:v1.2.3"}
//   2025-01-15T14:30:00.150-0300  INFO   enviando para registry  {"app":"deployer","size_mb":45,"duration":"100ms"}
//   2025-01-15T14:30:00.200-0300  INFO   deploy concluído        {"app":"deployer","version":"v1.2.3","replicas":3}
//
// EXEMPLO DE SAÍDA (modo normal/JSON):
//   {"level":"info","ts":"2025-01-15T14:30:00","msg":"construindo artefato","app":"deployer"}
//   {"level":"info","ts":"2025-01-15T14:30:00","msg":"deploy concluído","version":"v1.2.3"}
//
// DICAS:
// - zap.NewDevelopmentConfig() para modo debug (colorido, legível)
// - zap.NewProductionConfig() para modo normal (JSON)
// - logger.With(zap.String("app", "deployer")) para campos fixos
// - defer logger.Sync() para flush antes de sair

package main

func main() {
	// TODO: Implemente aqui
}
