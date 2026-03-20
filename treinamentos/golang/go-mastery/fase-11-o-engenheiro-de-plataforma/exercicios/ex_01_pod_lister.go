// Exercício 01 — Pod Lister
// Dificuldade: Fácil
//
// OBJETIVO:
// Criar um programa que lista todos os pods de um namespace especifico
// mostrando nome, status, IP e idade do pod.
//
// REQUISITOS:
// 1. Conectar ao cluster usando kubeconfig (~/.kube/config)
// 2. Receber o namespace como argumento da linha de comando (default: "default")
// 3. Listar todos os pods do namespace
// 4. Para cada pod, exibir:
//    - Nome
//    - Status (Running, Pending, Failed, etc.)
//    - IP do Pod
//    - Idade (tempo desde a criação)
//    - Quantidade de containers prontos (ex: 2/3)
// 5. Exibir o total de pods no final
//
// DICA:
// - Use clientcmd.BuildConfigFromFlags para ler o kubeconfig
// - Use clientset.CoreV1().Pods(namespace).List() para listar
// - O status esta em pod.Status.Phase
// - O IP esta em pod.Status.PodIP
// - A idade pode ser calculada com time.Since(pod.CreationTimestamp.Time)
//
// REFERENCIA:
// Veja lab_00_client_go.go para exemplos de conexão e listagem.

package main

import "fmt"

func main() {
	fmt.Println("Exercício 01 — Implemente o Pod Lister!")
	fmt.Println("Veja os comentarios no código para instruções.")

	// TODO: Implementar a conexão com o cluster
	// TODO: Receber namespace via os.Args ou flag
	// TODO: Listar pods e exibir informações formatadas
	// TODO: Exibir total de pods
}
