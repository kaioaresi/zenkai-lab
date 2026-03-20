// Exercicio 02 — Event Watcher
// Dificuldade: Medio
//
// OBJETIVO:
// Criar um watcher que monitora eventos do Kubernetes em tempo real,
// filtrando por tipo (Normal/Warning) e exibindo com cores diferentes.
//
// REQUISITOS:
// 1. Usar SharedInformerFactory para observar Events (corev1.Event)
// 2. Implementar handlers para Add e Update
// 3. Filtrar eventos por tipo:
//    - Normal → exibir em verde (ou prefixo [OK])
//    - Warning → exibir em amarelo (ou prefixo [WARN])
// 4. Para cada evento, exibir:
//    - Timestamp
//    - Tipo (Normal/Warning)
//    - Reason (ex: Scheduled, Pulled, Started, Unhealthy)
//    - Objeto envolvido (tipo + nome)
//    - Mensagem
// 5. Suportar filtro por namespace (flag --namespace)
// 6. Rodar indefinidamente ate Ctrl+C
//
// DICA:
// - Events estao em clientset.CoreV1().Events(namespace)
// - Use informers.NewFilteredSharedInformerFactory para filtrar por namespace
// - O evento tem campos: Type, Reason, InvolvedObject, Message, LastTimestamp
// - Para cores no terminal, use codigos ANSI: \033[32m (verde) \033[33m (amarelo)
//
// REFERENCIA:
// Veja lab_00_client_go.go (secao de Informers) para o padrao de watch.

package main

import "fmt"

func main() {
	fmt.Println("Exercicio 02 — Implemente o Event Watcher!")
	fmt.Println("Veja os comentarios no codigo para instrucoes.")

	// TODO: Configurar conexao com o cluster
	// TODO: Criar SharedInformerFactory (filtrado por namespace se fornecido)
	// TODO: Registrar event handlers para Add e Update
	// TODO: Formatar output com tipo, reason, objeto e mensagem
	// TODO: Rodar ate receber sinal de interrupcao
}
