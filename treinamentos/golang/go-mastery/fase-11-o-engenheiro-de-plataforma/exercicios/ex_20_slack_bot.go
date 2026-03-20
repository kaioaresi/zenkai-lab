// Exercício 20 — Slack Bot
// Dificuldade: Médio
//
// OBJETIVO:
// Criar um bot de Slack que responde a comandos slash e mensagens,
// executando ações de operação e postando resultados no canal.
//
// REQUISITOS:
// 1. Implementar um command router que mapeia comandos para handlers:
//    /status [serviço] — mostra status de serviços
//    /deploy <env> <versão> — inicia deploy (simulado)
//    /rollback <env> — faz rollback (simulado)
//    /scale <serviço> <replicas> — escala um serviço
//    /incidents — lista incidentes ativos
//    /oncall — mostra quem esta de plantao
//    /help — lista todos os comandos
//
// 2. Para cada comando, a resposta deve ser formatada com Slack Blocks:
//    - Usar sections com markdown
//    - Usar botoes de confirmação para ações destrutivas (deploy, rollback)
//    - Usar campos (fields) para exibir dados em colunas
//
// 3. Implementar interatividade:
//    - Botao "Confirmar Deploy" → executa o deploy
//    - Botao "Cancelar" → cancela a operação
//    - Dropdown para selecionar ambiente
//
// 4. Implementar notificações proativas:
//    - Quando um deploy terminar, postar no canal
//    - Quando um alerta disparar, postar com severity color
//      (vermelho = critical, amarelo = warning, azul = info)
//
// 5. Implementar autorização:
//    - Apenas membros do grupo @sre podem executar deploy e rollback
//    - Qualquer pessoa pode usar status, incidents, oncall
//
// DICA:
// - Use github.com/slack-go/slack para a API do Slack
// - slack.MsgOptionBlocks() para enviar mensagens com Blocks
// - slack.NewSectionBlock(), slack.NewActionBlock() para construir UI
// - Para testar sem Slack, simule com HTTP handlers que aceitam JSON
// - O token do bot vem de variável de ambiente SLACK_BOT_TOKEN
//
// REFERENCIA:
// Veja lab_06_chatops.go (CommandRouter) para o roteamento de comandos.

package main

import "fmt"

func main() {
	fmt.Println("Exercício 20 — Implemente o Slack Bot!")
	fmt.Println("Veja os comentarios no código para instruções.")

	// TODO: Definir CommandRouter com handlers
	// TODO: Implementar formatação com Slack Blocks
	// TODO: Implementar botoes de confirmação (interatividade)
	// TODO: Implementar notificações proativas
	// TODO: Implementar autorização por grupo
	// TODO: Demonstrar com servidor HTTP simulando Slack API
}
