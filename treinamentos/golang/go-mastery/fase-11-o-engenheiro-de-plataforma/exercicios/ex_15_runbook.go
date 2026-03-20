// Exercicio 15 — Runbook Automatizado
// Dificuldade: Dificil
//
// OBJETIVO:
// Criar um executor de runbooks que le um YAML com passos de automacao
// e executa em multiplos servidores via SSH, com rollback em caso de falha.
//
// REQUISITOS:
// 1. Definir formato YAML para runbook:
//    name: "Deploy API v2.0"
//    hosts:
//      - host: "web1.example.com"
//        user: "deploy"
//      - host: "web2.example.com"
//        user: "deploy"
//    strategy: "rolling"  # rolling, parallel, canary
//    steps:
//      - name: "Verificar espaco em disco"
//        command: "df -h / | awk 'NR==2 {print $5}' | tr -d '%'"
//        expect: "< 80"  # falhar se disco > 80%
//      - name: "Parar servico"
//        command: "systemctl stop myapp"
//        rollback: "systemctl start myapp"
//      - name: "Atualizar binario"
//        command: "cp /tmp/myapp-v2.0 /usr/local/bin/myapp"
//        rollback: "cp /usr/local/bin/myapp.bak /usr/local/bin/myapp"
//      - name: "Iniciar servico"
//        command: "systemctl start myapp"
//      - name: "Health check"
//        command: "curl -sf http://localhost:8080/health"
//        retries: 3
//        delay: "5s"
//
// 2. Implementar estrategias de execucao:
//    - rolling: um servidor por vez (se falhar, nao continua)
//    - parallel: todos os servidores ao mesmo tempo
//    - canary: primeiro 1 servidor, se OK, o resto
//
// 3. Implementar rollback automatico:
//    - Se um step falhar, executar rollback de todos os steps anteriores
//    - Rollback na ordem inversa
//
// 4. Implementar validacao de pre-condicoes (expect):
//    - Suportar comparacoes numericas: "< 80", "> 0", "== 0"
//    - Suportar match de string: "contains Running"
//
// 5. Implementar retries com delay para steps criticos
//
// 6. Gerar relatorio final com:
//    - Status de cada host e cada step
//    - Tempo de execucao de cada step
//    - Erros encontrados
//
// DICA:
// - Use gopkg.in/yaml.v3 para parsear o runbook
// - Use goroutines + WaitGroup para estrategia parallel
// - Para rolling, use um canal para coordenar hosts sequenciais
// - Mantenha um stack de "completed steps" para saber o que fazer rollback
// - Use context com timeout para cada step
//
// REFERENCIA:
// Veja lab_04_ssh.go e lab_05_chaos.go (retry com backoff).

package main

import "fmt"

func main() {
	fmt.Println("Exercicio 15 — Implemente o Runbook Automatizado!")
	fmt.Println("Veja os comentarios no codigo para instrucoes.")

	// TODO: Definir structs para Runbook, Host, Step
	// TODO: Implementar parser YAML
	// TODO: Implementar executor com estrategias (rolling, parallel, canary)
	// TODO: Implementar rollback automatico
	// TODO: Implementar validacao de expect
	// TODO: Implementar retries com delay
	// TODO: Gerar relatorio final
}
