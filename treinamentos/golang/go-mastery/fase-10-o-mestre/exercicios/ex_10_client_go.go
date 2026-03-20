// =============================================================================
// Exercício 10 — CLI para Listar Pods no Kubernetes com client-go
// =============================================================================
//
// Dificuldade: Difícil ⭐⭐⭐
//
// Objetivo:
//   Construir uma ferramenta CLI que lista pods do Kubernetes com filtros
//   avançados e saída formatada (tabela ou JSON).
//
// Comportamento esperado:
//   $ go run ex_10_client_go.go --namespace=default --selector=app=nginx --status=Running
//   NOME                    NAMESPACE   STATUS    NODE          IP            IDADE
//   nginx-7c5b4f5d5-abc12   default     Running   node-1        10.0.0.15     2h30m
//   nginx-7c5b4f5d5-def34   default     Running   node-2        10.0.0.16     2h30m
//   Total: 2 pod(s)
//
//   $ go run ex_10_client_go.go --namespace=kube-system --output=json
//   [{"name":"coredns-abc","namespace":"kube-system","status":"Running",...},...]
//
// Flags:
//   --kubeconfig   Caminho do kubeconfig (padrão: ~/.kube/config)
//   --namespace    Namespace para filtrar (padrão: "default", use "" para todos)
//   --selector     Label selector (ex: "app=nginx,env=prod")
//   --status       Filtrar por status do pod (Running, Pending, Succeeded, Failed)
//   --output       Formato de saída: "table" (padrão) ou "json"
//   --all-ns       Listar pods de todos os namespaces
//
// Dicas:
//   1. Use clientcmd.BuildConfigFromFlags para carregar o kubeconfig
//   2. Use clientset.CoreV1().Pods(namespace).List() para listar pods
//   3. O campo pod.Status.Phase contém o status (Running, Pending, etc.)
//   4. Para formatar tabela, use text/tabwriter da stdlib
//   5. Para calcular a idade, subtraia CreationTimestamp de time.Now()
//   6. Para output JSON, use encoding/json com MarshalIndent
//
// Dependências:
//   go get k8s.io/client-go@latest
//   go get k8s.io/apimachinery@latest
//
// =============================================================================

package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"text/tabwriter"
	"time"

	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/client-go/kubernetes"
	"k8s.io/client-go/tools/clientcmd"
	"k8s.io/client-go/util/homedir"
)

// PodInfo representa as informações de um pod para exibição.
type PodInfo struct {
	Name      string `json:"name"`
	Namespace string `json:"namespace"`
	Status    string `json:"status"`
	Node      string `json:"node"`
	IP        string `json:"ip"`
	Age       string `json:"age"`
	Restarts  int32  `json:"restarts"`
}

// TODO: Implemente a função buildKubeConfig que cria a configuração
// REST a partir do caminho do kubeconfig.
// Retorne (*rest.Config, error).
// Dica: use clientcmd.BuildConfigFromFlags("", kubeconfigPath)
func buildKubeConfig(kubeconfigPath string) {
	// TODO: Implementar
}

// TODO: Implemente a função listPods que:
// 1. Cria o clientset a partir da config
// 2. Lista pods no namespace com o label selector
// 3. Filtra por status se especificado
// 4. Retorna []PodInfo com os dados formatados
//
// Assinatura sugerida:
// func listPods(clientset *kubernetes.Clientset, namespace, selector, statusFilter string) ([]PodInfo, error)
func listPods() {
	// TODO: Implementar
	//
	// Passos:
	// 1. Definir ListOptions com LabelSelector
	//    opts := metav1.ListOptions{LabelSelector: selector}
	//
	// 2. Chamar clientset.CoreV1().Pods(namespace).List(ctx, opts)
	//
	// 3. Iterar sobre podList.Items e construir []PodInfo
	//    Para cada pod:
	//    - Nome: pod.Name
	//    - Namespace: pod.Namespace
	//    - Status: string(pod.Status.Phase)
	//    - Node: pod.Spec.NodeName
	//    - IP: pod.Status.PodIP
	//    - Age: calcular com formatAge(time.Since(pod.CreationTimestamp.Time))
	//    - Restarts: somar pod.Status.ContainerStatuses[i].RestartCount
	//
	// 4. Filtrar por statusFilter se não estiver vazio
	//
	// 5. Retornar a lista
}

// TODO: Implemente a função formatAge que converte uma duration para
// formato legível (ex: "2h30m", "5d12h", "45s").
// Dica: use hours/minutes/seconds e formate de acordo.
func formatAge(d time.Duration) string {
	// TODO: Implementar
	return ""
}

// TODO: Implemente a função printTable que exibe os pods em formato tabela.
// Use text/tabwriter para alinhar as colunas.
//
// Exemplo de saída:
// NOME                    NAMESPACE   STATUS    NODE       IP           IDADE
// nginx-abc123            default     Running   node-1     10.0.0.15    2h30m
// Total: 1 pod(s)
func printTable(pods []PodInfo) {
	// TODO: Implementar
	//
	// Passos:
	// 1. Criar tabwriter: tabwriter.NewWriter(os.Stdout, 0, 0, 3, ' ', 0)
	// 2. Escrever header: fmt.Fprintln(w, "NOME\tNAMESPACE\tSTATUS\t...")
	// 3. Iterar sobre pods e escrever cada linha
	// 4. Chamar w.Flush()
	// 5. Imprimir total
	_ = tabwriter.NewWriter(os.Stdout, 0, 0, 3, ' ', 0)
}

// TODO: Implemente a função printJSON que exibe os pods em formato JSON.
// Use json.MarshalIndent para formatação legível.
func printJSON(pods []PodInfo) {
	// TODO: Implementar
	//
	// Passos:
	// 1. json.MarshalIndent(pods, "", "  ")
	// 2. fmt.Println(string(data))
}

func main() {
	// Definição das flags de linha de comando.
	var kubeconfigPath string
	var namespace string
	var selector string
	var statusFilter string
	var outputFormat string
	var allNamespaces bool

	if home := homedir.HomeDir(); home != "" {
		flag.StringVar(&kubeconfigPath, "kubeconfig",
			filepath.Join(home, ".kube", "config"),
			"Caminho para o arquivo kubeconfig")
	} else {
		flag.StringVar(&kubeconfigPath, "kubeconfig", "",
			"Caminho para o arquivo kubeconfig")
	}

	flag.StringVar(&namespace, "namespace", "default", "Namespace para filtrar")
	flag.StringVar(&selector, "selector", "", "Label selector (ex: app=nginx)")
	flag.StringVar(&statusFilter, "status", "", "Filtrar por status (Running, Pending, etc.)")
	flag.StringVar(&outputFormat, "output", "table", "Formato de saída: table ou json")
	flag.BoolVar(&allNamespaces, "all-ns", false, "Listar pods de todos os namespaces")
	flag.Parse()

	// Se --all-ns, usar namespace vazio (todos os namespaces).
	if allNamespaces {
		namespace = ""
	}

	// TODO: Implemente o fluxo principal:
	//
	// 1. Construir a configuração Kubernetes:
	//    config, err := buildKubeConfig(kubeconfigPath)
	//
	// 2. Criar o clientset:
	//    clientset, err := kubernetes.NewForConfig(config)
	//
	// 3. Listar os pods:
	//    pods, err := listPods(clientset, namespace, selector, statusFilter)
	//
	// 4. Exibir conforme o formato escolhido:
	//    if outputFormat == "json" {
	//        printJSON(pods)
	//    } else {
	//        printTable(pods)
	//    }

	// Placeholder para evitar erros de compilação das variáveis não usadas.
	_ = kubeconfigPath
	_ = namespace
	_ = selector
	_ = statusFilter
	_ = outputFormat
	_ = context.TODO()
	_ = metav1.ListOptions{}
	_ = kubernetes.Clientset{}
	_ = clientcmd.BuildConfigFromFlags
	_ = json.MarshalIndent
	_ = fmt.Println
}
