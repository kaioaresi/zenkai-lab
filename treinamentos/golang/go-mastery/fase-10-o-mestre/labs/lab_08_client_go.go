// =============================================================================
// Lab 08 — Kubernetes client-go: Conectando e Interagindo com o Cluster
// =============================================================================
//
// Neste lab guiado você aprenderá a usar a biblioteca client-go para:
//   1. Conectar ao cluster Kubernetes (via kubeconfig ou in-cluster)
//   2. Listar pods usando label selectors
//   3. Assistir eventos de pods usando informers
//
// Pré-requisitos:
//   - Cluster Kubernetes acessível (minikube, kind, ou remoto)
//   - kubectl configurado (~/.kube/config)
//   - Go 1.21+
//
// Dependências:
//   go get k8s.io/client-go@latest
//   go get k8s.io/apimachinery@latest
//
// Execução:
//   go run lab_08_client_go.go [--kubeconfig=~/.kube/config] [--namespace=default]
//
// =============================================================================

package main

import (
	"context"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"time"

	// Pacote principal do client-go: fornece o clientset tipado para todos os
	// recursos nativos do Kubernetes (pods, services, deployments, etc.)
	"k8s.io/client-go/kubernetes"

	// Pacote de configuração: carrega o kubeconfig do disco ou detecta
	// automaticamente quando rodando dentro de um pod (in-cluster).
	"k8s.io/client-go/rest"
	"k8s.io/client-go/tools/clientcmd"
	"k8s.io/client-go/util/homedir"

	// Informers: mecanismo de cache + watch que mantém uma cópia local dos
	// recursos e notifica sobre mudanças via handlers.
	"k8s.io/client-go/informers"
	"k8s.io/client-go/tools/cache"

	// Pacotes do apimachinery para trabalhar com metadados e labels.
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/labels"
)

// =============================================================================
// Seção 1: Configuração e Conexão com o Cluster
// =============================================================================

// buildConfig cria a configuração REST para se conectar ao cluster.
// Existem dois modos de operação:
//   - Fora do cluster: usa o arquivo kubeconfig (~/.kube/config por padrão)
//   - Dentro do cluster: usa o service account montado automaticamente no pod
func buildConfig(kubeconfigPath string) (*rest.Config, error) {
	// Primeiro, tentamos usar o kubeconfig fornecido.
	// Isso é o cenário mais comum durante desenvolvimento local.
	if kubeconfigPath != "" {
		fmt.Println("[INFO] Usando kubeconfig:", kubeconfigPath)
		config, err := clientcmd.BuildConfigFromFlags("", kubeconfigPath)
		if err != nil {
			return nil, fmt.Errorf("erro ao carregar kubeconfig: %w", err)
		}
		return config, nil
	}

	// Se não temos kubeconfig, tentamos o modo in-cluster.
	// O Kubernetes monta automaticamente um token de service account em:
	//   /var/run/secrets/kubernetes.io/serviceaccount/token
	// E o certificado CA em:
	//   /var/run/secrets/kubernetes.io/serviceaccount/ca.crt
	fmt.Println("[INFO] Tentando configuração in-cluster...")
	config, err := rest.InClusterConfig()
	if err != nil {
		return nil, fmt.Errorf("erro ao detectar configuração in-cluster: %w", err)
	}

	return config, nil
}

// =============================================================================
// Seção 2: Listando Pods com Label Selector
// =============================================================================

// listPods lista todos os pods de um namespace que correspondem ao label selector.
// Label selectors permitem filtrar recursos por suas labels, por exemplo:
//   "app=nginx"              — pods com label app igual a nginx
//   "app=nginx,env=prod"     — pods com ambas as labels
//   "app in (nginx, redis)"  — pods com app sendo nginx OU redis
func listPods(clientset *kubernetes.Clientset, namespace, labelSelector string) error {
	fmt.Printf("\n[INFO] Listando pods no namespace '%s' com selector '%s'\n", namespace, labelSelector)
	fmt.Println("========================================")

	// O método List faz uma chamada GET à API do Kubernetes.
	// ListOptions permite configurar filtros como:
	//   - LabelSelector: filtra por labels
	//   - FieldSelector: filtra por campos do recurso (ex: status.phase=Running)
	//   - Limit: paginação — limita o número de resultados
	//   - Continue: token de continuação para paginação
	podList, err := clientset.CoreV1().Pods(namespace).List(
		context.TODO(),
		metav1.ListOptions{
			LabelSelector: labelSelector,
		},
	)
	if err != nil {
		return fmt.Errorf("erro ao listar pods: %w", err)
	}

	// Se não encontrou nenhum pod, informamos e retornamos.
	if len(podList.Items) == 0 {
		fmt.Println("[AVISO] Nenhum pod encontrado com os filtros informados.")
		return nil
	}

	// Iteramos sobre cada pod encontrado e exibimos informações relevantes.
	for i, pod := range podList.Items {
		fmt.Printf("\n--- Pod %d ---\n", i+1)
		fmt.Printf("  Nome:       %s\n", pod.Name)
		fmt.Printf("  Namespace:  %s\n", pod.Namespace)
		fmt.Printf("  Status:     %s\n", pod.Status.Phase)
		fmt.Printf("  Node:       %s\n", pod.Spec.NodeName)
		fmt.Printf("  IP:         %s\n", pod.Status.PodIP)
		fmt.Printf("  Criado em:  %s\n", pod.CreationTimestamp.Format(time.RFC3339))

		// Exibimos as labels do pod.
		fmt.Printf("  Labels:\n")
		for key, value := range pod.Labels {
			fmt.Printf("    %s = %s\n", key, value)
		}

		// Exibimos o status de cada container dentro do pod.
		fmt.Printf("  Containers:\n")
		for _, containerStatus := range pod.Status.ContainerStatuses {
			fmt.Printf("    - %s (pronto: %v, restarts: %d)\n",
				containerStatus.Name,
				containerStatus.Ready,
				containerStatus.RestartCount,
			)
		}
	}

	fmt.Printf("\n[INFO] Total de pods encontrados: %d\n", len(podList.Items))
	return nil
}

// =============================================================================
// Seção 3: Paginação — Listando Pods em Lotes
// =============================================================================

// listPodsWithPagination demonstra como paginar resultados da API.
// Isso é importante em clusters grandes onde listar todos os pods de uma vez
// pode consumir muita memória e sobrecarregar o API server.
func listPodsWithPagination(clientset *kubernetes.Clientset, namespace string, pageSize int64) error {
	fmt.Printf("\n[INFO] Listando pods com paginação (tamanho da página: %d)\n", pageSize)
	fmt.Println("========================================")

	var continueToken string
	totalPods := 0
	pageNumber := 0

	for {
		pageNumber++
		fmt.Printf("\n--- Página %d ---\n", pageNumber)

		// O campo Limit define o tamanho máximo de cada página.
		// O campo Continue recebe o token da página anterior.
		podList, err := clientset.CoreV1().Pods(namespace).List(
			context.TODO(),
			metav1.ListOptions{
				Limit:    pageSize,
				Continue: continueToken,
			},
		)
		if err != nil {
			return fmt.Errorf("erro ao listar pods (página %d): %w", pageNumber, err)
		}

		for _, pod := range podList.Items {
			totalPods++
			fmt.Printf("  [%d] %s/%s — %s\n", totalPods, pod.Namespace, pod.Name, pod.Status.Phase)
		}

		// Se o token de continuação estiver vazio, chegamos ao final.
		continueToken = podList.Continue
		if continueToken == "" {
			break
		}
	}

	fmt.Printf("\n[INFO] Total de pods (paginado): %d em %d página(s)\n", totalPods, pageNumber)
	return nil
}

// =============================================================================
// Seção 4: Watch com Informers
// =============================================================================

// watchPodsWithInformers usa o mecanismo de informers do client-go.
//
// Informers são a forma RECOMENDADA de monitorar recursos no Kubernetes.
// Eles combinam três funcionalidades:
//   1. List inicial: carrega o estado atual dos recursos em cache
//   2. Watch contínuo: recebe notificações de mudanças via streaming
//   3. Cache local: mantém uma cópia local dos recursos para consultas rápidas
//
// Vantagens sobre Watch direto:
//   - Reconexão automática em caso de falha
//   - Resincronização periódica para garantir consistência
//   - Cache local evita chamadas repetidas à API
//   - SharedInformers compartilham a conexão entre múltiplos controllers
func watchPodsWithInformers(clientset *kubernetes.Clientset, namespace string, stopCh <-chan struct{}) {
	fmt.Println("\n[INFO] Iniciando informer para monitorar pods...")
	fmt.Println("========================================")
	fmt.Println("[INFO] Pressione Ctrl+C para parar o monitoramento.\n")

	// SharedInformerFactory cria informers compartilhados.
	// O segundo parâmetro (30*time.Second) é o intervalo de resincronização:
	// mesmo sem mudanças, o informer re-lista os recursos periodicamente
	// para garantir que o cache está consistente com o cluster.
	//
	// Opções:
	//   - informers.WithNamespace(namespace): limita a um namespace
	//   - informers.WithTweakListOptions(...): customiza as opções de listagem
	factory := informers.NewSharedInformerFactoryWithOptions(
		clientset,
		30*time.Second,
		informers.WithNamespace(namespace),
	)

	// Obtemos o informer específico para pods.
	// O client-go tem informers para todos os recursos nativos do Kubernetes.
	podInformer := factory.Core().V1().Pods().Informer()

	// Registramos event handlers que serão chamados quando o informer
	// detectar mudanças nos pods.
	//
	// Existem três tipos de eventos:
	//   - AddFunc:    chamado quando um novo pod é criado
	//   - UpdateFunc: chamado quando um pod existente é modificado
	//   - DeleteFunc: chamado quando um pod é removido
	podInformer.AddEventHandler(cache.ResourceEventHandlerFuncs{
		// AddFunc é chamado para cada pod existente durante a sincronização
		// inicial e para cada novo pod criado depois disso.
		AddFunc: func(obj interface{}) {
			pod, ok := obj.(metav1.Object)
			if !ok {
				return
			}
			fmt.Printf("[EVENTO] POD ADICIONADO: %s/%s\n", pod.GetNamespace(), pod.GetName())
		},

		// UpdateFunc recebe o objeto antigo e o novo.
		// Compare-os para determinar o que mudou.
		UpdateFunc: func(oldObj, newObj interface{}) {
			oldPod, ok1 := oldObj.(metav1.Object)
			newPod, ok2 := newObj.(metav1.Object)
			if !ok1 || !ok2 {
				return
			}
			// ResourceVersion muda a cada atualização.
			// Podemos usá-lo para detectar mudanças reais.
			if oldPod.GetResourceVersion() != newPod.GetResourceVersion() {
				fmt.Printf("[EVENTO] POD ATUALIZADO: %s/%s (versão: %s → %s)\n",
					newPod.GetNamespace(),
					newPod.GetName(),
					oldPod.GetResourceVersion(),
					newPod.GetResourceVersion(),
				)
			}
		},

		// DeleteFunc é chamado quando um pod é removido do cluster.
		DeleteFunc: func(obj interface{}) {
			pod, ok := obj.(metav1.Object)
			if !ok {
				// Em caso de DeletedFinalStateUnknown, o objeto pode estar
				// encapsulado. Isso acontece quando o watch perde eventos.
				tombstone, ok := obj.(cache.DeletedFinalStateUnknown)
				if !ok {
					fmt.Println("[ERRO] Não foi possível converter objeto deletado")
					return
				}
				pod, ok = tombstone.Obj.(metav1.Object)
				if !ok {
					fmt.Println("[ERRO] Tombstone contém objeto inesperado")
					return
				}
			}
			fmt.Printf("[EVENTO] POD REMOVIDO: %s/%s\n", pod.GetNamespace(), pod.GetName())
		},
	})

	// Inicia todos os informers registrados na factory.
	// Isso dispara o List inicial + Watch contínuo em goroutines separadas.
	factory.Start(stopCh)

	// Aguarda a sincronização inicial do cache.
	// É ESSENCIAL esperar a sincronização antes de fazer consultas ao cache,
	// caso contrário você pode obter dados incompletos.
	fmt.Println("[INFO] Aguardando sincronização inicial do cache...")
	factory.WaitForCacheSync(stopCh)
	fmt.Println("[INFO] Cache sincronizado! Monitorando eventos...\n")

	// Demonstração: consultando o cache local (Lister).
	// O Lister consulta o cache local sem fazer chamadas à API.
	podLister := factory.Core().V1().Pods().Lister()

	// Listamos pods do cache usando um label selector.
	cachedPods, err := podLister.Pods(namespace).List(labels.Everything())
	if err != nil {
		fmt.Printf("[ERRO] Falha ao listar pods do cache: %v\n", err)
	} else {
		fmt.Printf("[INFO] Pods no cache local: %d\n\n", len(cachedPods))
	}

	// Mantém o informer rodando até receber sinal de parada.
	<-stopCh
	fmt.Println("\n[INFO] Informer encerrado.")
}

// =============================================================================
// Função Principal
// =============================================================================

func main() {
	// Flags de linha de comando para configuração.
	var kubeconfigPath string
	var namespace string
	var labelSelector string
	var watchMode bool

	// Detecta o caminho padrão do kubeconfig.
	if home := homedir.HomeDir(); home != "" {
		flag.StringVar(&kubeconfigPath, "kubeconfig",
			filepath.Join(home, ".kube", "config"),
			"Caminho para o arquivo kubeconfig")
	} else {
		flag.StringVar(&kubeconfigPath, "kubeconfig", "",
			"Caminho para o arquivo kubeconfig")
	}

	flag.StringVar(&namespace, "namespace", "default",
		"Namespace para listar/monitorar pods")
	flag.StringVar(&labelSelector, "selector", "",
		"Label selector para filtrar pods (ex: app=nginx)")
	flag.BoolVar(&watchMode, "watch", false,
		"Ativa modo watch com informers")
	flag.Parse()

	// Passo 1: Construir a configuração de conexão.
	config, err := buildConfig(kubeconfigPath)
	if err != nil {
		fmt.Fprintf(os.Stderr, "[FATAL] %v\n", err)
		os.Exit(1)
	}

	// Passo 2: Criar o clientset.
	// O clientset é o ponto de entrada para interagir com a API do Kubernetes.
	// Ele agrupa clientes tipados para cada grupo de recursos:
	//   - CoreV1():     pods, services, configmaps, secrets, namespaces
	//   - AppsV1():     deployments, statefulsets, daemonsets
	//   - BatchV1():    jobs, cronjobs
	//   - NetworkingV1(): ingresses, network policies
	clientset, err := kubernetes.NewForConfig(config)
	if err != nil {
		fmt.Fprintf(os.Stderr, "[FATAL] Erro ao criar clientset: %v\n", err)
		os.Exit(1)
	}

	// Verificamos a conexão obtendo a versão do servidor.
	serverVersion, err := clientset.Discovery().ServerVersion()
	if err != nil {
		fmt.Fprintf(os.Stderr, "[FATAL] Não foi possível conectar ao cluster: %v\n", err)
		os.Exit(1)
	}
	fmt.Printf("[INFO] Conectado ao cluster Kubernetes %s\n", serverVersion.GitVersion)

	// Passo 3: Executar a operação escolhida.
	if watchMode {
		// Modo watch: usa informers para monitorar eventos em tempo real.
		stopCh := make(chan struct{})

		// Em produção, você usaria signal.NotifyContext para capturar
		// SIGINT/SIGTERM e fechar graciosamente.
		go func() {
			// Simula execução por 5 minutos para demonstração.
			time.Sleep(5 * time.Minute)
			close(stopCh)
		}()

		watchPodsWithInformers(clientset, namespace, stopCh)
	} else {
		// Modo listagem: lista pods com label selector.
		if err := listPods(clientset, namespace, labelSelector); err != nil {
			fmt.Fprintf(os.Stderr, "[ERRO] %v\n", err)
			os.Exit(1)
		}

		// Demonstração de paginação.
		if err := listPodsWithPagination(clientset, namespace, 10); err != nil {
			fmt.Fprintf(os.Stderr, "[ERRO] %v\n", err)
			os.Exit(1)
		}
	}
}
