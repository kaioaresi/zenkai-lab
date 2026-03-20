// Exercicio 20 — Slack Bot
// Dificuldade: Medio
//
// OBJETIVO:
// Criar um bot de Slack que responde a comandos slash e mensagens,
// executando acoes de operacao e postando resultados no canal.
//
// REQUISITOS:
// 1. Implementar um command router que mapeia comandos para handlers:
//    /status [servico] — mostra status de servicos
//    /deploy <env> <versao> — inicia deploy (simulado)
//    /rollback <env> — faz rollback (simulado)
//    /scale <servico> <replicas> — escala um servico
//    /incidents — lista incidentes ativos
//    /oncall — mostra quem esta de plantao
//    /help — lista todos os comandos
//
// 2. Para cada comando, a resposta deve ser formatada com Slack Blocks:
//    - Usar sections com markdown
//    - Usar botoes de confirmacao para acoes destrutivas (deploy, rollback)
//    - Usar campos (fields) para exibir dados em colunas
//
// 3. Implementar interatividade:
//    - Botao "Confirmar Deploy" → executa o deploy
//    - Botao "Cancelar" → cancela a operacao
//    - Dropdown para selecionar ambiente
//
// 4. Implementar notificacoes proativas:
//    - Quando um deploy terminar, postar no canal
//    - Quando um alerta disparar, postar com severity color
//      (vermelho = critical, amarelo = warning, azul = info)
//
// 5. Implementar autorizacao:
//    - Apenas membros do grupo @sre podem executar deploy e rollback
//    - Qualquer pessoa pode usar status, incidents, oncall
//
// DICA:
// - Use github.com/slack-go/slack para a API do Slack
// - slack.MsgOptionBlocks() para enviar mensagens com Blocks
// - slack.NewSectionBlock(), slack.NewActionBlock() para construir UI
// - Para testar sem Slack, simule com HTTP handlers que aceitam JSON
// - O token do bot vem de variavel de ambiente SLACK_BOT_TOKEN
//
// REFERENCIA:
// Veja lab_06_chatops.go (CommandRouter) para o roteamento de comandos.

package main

import "fmt"

func main() {
	fmt.Println("Exercicio 20 — Implemente o Slack Bot!")
	fmt.Println("Veja os comentarios no codigo para instrucoes.")

	// TODO: Definir CommandRouter com handlers
	// TODO: Implementar formatacao com Slack Blocks
	// TODO: Implementar botoes de confirmacao (interatividade)
	// TODO: Implementar notificacoes proativas
	// TODO: Implementar autorizacao por grupo
	// TODO: Demonstrar com servidor HTTP simulando Slack API
}
