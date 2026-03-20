// Lab 00 — Kubernetes client-go
// Objetivo: Aprender a interagir com o Kubernetes programaticamente usando client-go.
// Vamos conectar ao cluster, listar recursos e observar eventos em tempo real.
//
// Pré-requisitos:
//   - Cluster Kubernetes rodando (minikube start / kind create cluster)
//   - kubectl configurado (~/.kube/config)
//
// Execute: go run lab_00_client_go.go

package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"time"

	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/client-go/informers"
	"k8s.io/client-go/kubernetes"
	"k8s.io/client-go/rest"
	"k8s.io/client-go/tools/cache"
	"k8s.io/client-go/tools/clientcmd"
)

// ============================================================
// PASSO 1: Configuração — detectar ambiente automaticamente
// ============================================================
// Se estamos dentro de um Pod, usamos InClusterConfig.
// Se estamos na máquina local, usamos kubeconfig.
func buildConfig() (*rest.Config, error) {
	// Tenta in-cluster primeiro (quando roda como Pod no K8s)
	config, err := rest.InClusterConfig()
	if err == nil {
		fmt.Println("[Config] Usando autenticação in-cluster (ServiceAccount)")
		return config, nil
	}

	// Fallback: kubeconfig local (~/.kube/config)
	home, err := os.UserHomeDir()
	if err != nil {
		return nil, fmt.Errorf("erro ao obter home dir: %w", err)
	}

	kubeconfig := filepath.Join(home, ".kube", "config")
	fmt.Printf("[Config] Usando kubeconfig: %s\n", kubeconfig)

	return clientcmd.BuildConfigFromFlags("", kubeconfig)
}

// ============================================================
// PASSO 2: Criar o clientset
// ============================================================
// O clientset é o ponto de entrada para TODAS as APIs do Kubernetes.
// Ele contem typed clients para cada grupo de API.
func createClientset(config *rest.Config) (*kubernetes.Clientset, error) {
	clientset, err := kubernetes.NewForConfig(config)
	if err != nil {
		return nil, fmt.Errorf("erro ao criar clientset: %w", err)
	}
	return clientset, nil
}

// ============================================================
// PASSO 3: Listar Pods
// ============================================================
// Equivalente a: kubectl get pods --all-namespaces
func listAllPods(ctx context.Context, clientset *kubernetes.Clientset) {
	fmt.Println("\n=== Listando todos os Pods ===")

	pods, err := clientset.CoreV1().Pods("").List(ctx, metav1.ListOptions{})
	if err != nil {
		log.Printf("Erro ao listar pods: %v\n", err)
		return
	}

	fmt.Printf("Total de pods no cluster: %d\n\n", len(pods.Items))

	for _, pod := range pods.Items {
		fmt.Printf("  Namespace: %-20s Nome: %-40s Status: %s\n",
			pod.Namespace,
			pod.Name,
			pod.Status.Phase,
		)
	}
}

// ============================================================
// PASSO 4: Listar Pods com Label Selector
// ============================================================
// Equivalente a: kubectl get pods -l app=minha-app
func listPodsWithSelector(ctx context.Context, clientset *kubernetes.Clientset) {
	fmt.Println("\n=== Listando Pods com Label Selector ===")

	// TODO: Altere o label selector para filtrar pods do seu cluster
	opts := metav1.ListOptions{
		LabelSelector: "component=kube-apiserver",
	}

	pods, err := clientset.CoreV1().Pods("").List(ctx, opts)
	if err != nil {
		log.Printf("Erro ao listar pods filtrados: %v\n", err)
		return
	}

	fmt.Printf("Pods com label 'component=kube-apiserver': %d\n", len(pods.Items))
	for _, pod := range pods.Items {
		fmt.Printf("  %s/%s — Labels: %v\n", pod.Namespace, pod.Name, pod.Labels)
	}
}

// ============================================================
// PASSO 5: Listar Namespaces e Deployments
// ============================================================
func listNamespacesAndDeployments(ctx context.Context, clientset *kubernetes.Clientset) {
	fmt.Println("\n=== Namespaces ===")

	namespaces, err := clientset.CoreV1().Namespaces().List(ctx, metav1.ListOptions{})
	if err != nil {
		log.Printf("Erro ao listar namespaces: %v\n", err)
		return
	}

	for _, ns := range namespaces.Items {
		fmt.Printf("  Namespace: %s (Status: %s)\n", ns.Name, ns.Status.Phase)

		// Listar deployments neste namespace
		deploys, err := clientset.AppsV1().Deployments(ns.Name).List(ctx, metav1.ListOptions{})
		if err != nil {
			continue
		}
		for _, deploy := range deploys.Items {
			fmt.Printf("    Deployment: %-30s Replicas: %d/%d\n",
				deploy.Name,
				deploy.Status.ReadyReplicas,
				*deploy.Spec.Replicas,
			)
		}
	}
}

// ============================================================
// PASSO 6: Informers — observar eventos em tempo real
// ============================================================
// Informers mantem um cache local sincronizado com o cluster.
// Muito mais eficiente que fazer polling constante.
func watchWithInformers(clientset *kubernetes.Clientset) {
	fmt.Println("\n=== Iniciando Informer para Pods ===")
	fmt.Println("(Pressione Ctrl+C para parar)")
	fmt.Println("Dica: em outro terminal, crie/delete pods para ver eventos")
	fmt.Println("  kubectl run teste --image=nginx")
	fmt.Println("  kubectl delete pod teste")

	// SharedInformerFactory cria informers com cache compartilhado
	// O resync period (30s) define com que frequência o cache e revalidado
	factory := informers.NewSharedInformerFactory(clientset, 30*time.Second)

	// Criar informer para Pods no namespace default
	podInformer := factory.Core().V1().Pods().Informer()

	// Registrar handlers para eventos
	podInformer.AddEventHandler(cache.ResourceEventHandlerFuncs{
		AddFunc: func(obj interface{}) {
			key, err := cache.MetaNamespaceKeyFunc(obj)
			if err == nil {
				fmt.Printf("[ADD]    Pod: %s\n", key)
			}
		},
		UpdateFunc: func(oldObj, newObj interface{}) {
			key, err := cache.MetaNamespaceKeyFunc(newObj)
			if err == nil {
				fmt.Printf("[UPDATE] Pod: %s\n", key)
			}
		},
		DeleteFunc: func(obj interface{}) {
			key, err := cache.MetaNamespaceKeyFunc(obj)
			if err == nil {
				fmt.Printf("[DELETE] Pod: %s\n", key)
			}
		},
	})

	// Canal de parada
	stopCh := make(chan struct{})
	defer close(stopCh)

	// Iniciar o informer (non-blocking)
	factory.Start(stopCh)

	// Esperar o cache sincronizar
	fmt.Println("Aguardando sincronização do cache...")
	factory.WaitForCacheSync(stopCh)
	fmt.Println("Cache sincronizado! Observando eventos...")

	// Bloquear até Ctrl+C
	select {}
}

func main() {
	fmt.Println("=== Lab 00: Kubernetes client-go ===\n")

	// Passo 1: Configuracao
	config, err := buildConfig()
	if err != nil {
		log.Fatalf("Erro na configuração: %v", err)
	}

	// Passo 2: Clientset
	clientset, err := createClientset(config)
	if err != nil {
		log.Fatalf("Erro ao criar clientset: %v", err)
	}
	fmt.Println("[OK] Clientset criado com sucesso!")

	ctx := context.Background()

	// Passo 3: Listar todos os pods
	listAllPods(ctx, clientset)

	// Passo 4: Listar com selector
	listPodsWithSelector(ctx, clientset)

	// Passo 5: Namespaces e Deployments
	listNamespacesAndDeployments(ctx, clientset)

	// Passo 6: Informers (descomente para testar — bloqueia o programa)
	// TODO: Descomente a linha abaixo para observar eventos em tempo real
	// watchWithInformers(clientset)

	fmt.Println("\n=== Lab 00 concluído! ===")
	fmt.Println("Próximo: descomente watchWithInformers() para ver eventos em tempo real")
}
