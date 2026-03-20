// Lab 01 — Custom Kubernetes Operator
// Objetivo: Construir um operator simples que gerência um recurso customizado (CRD).
// Vamos criar um operator "WebApp" que gerência Deployments e Services automaticamente.
//
// Pré-requisitos:
//   - Cluster Kubernetes rodando
//   - go install sigs.k8s.io/controller-tools/cmd/controller-gen@latest
//
// Este lab demonstra os conceitos — para rodar de verdade, você precisará
// do scaffolding completo (kubebuilder init / operator-sdk init).
//
// Execute: go run lab_01_operator.go (modo demonstração)

package main

import (
	"context"
	"fmt"
	"time"

	appsv1 "k8s.io/api/apps/v1"
	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/controller/controllerutil"
	"sigs.k8s.io/controller-runtime/pkg/reconcile"
)

// ============================================================
// PASSO 1: Definir o CRD (Custom Resource Definition)
// ============================================================
// O CRD é o "contrato" do seu recurso customizado.
// Ele define spec (estado desejado) e status (estado atual).

// WebApp é o recurso customizado que nosso operator gerência
type WebApp struct {
	metav1.TypeMeta   `json:",inline"`
	metav1.ObjectMeta `json:"metadata,omitempty"`

	Spec   WebAppSpec   `json:"spec,omitempty"`
	Status WebAppStatus `json:"status,omitempty"`
}

// WebAppSpec define o estado DESEJADO
type WebAppSpec struct {
	// Imagem do container (ex: nginx:1.25, myapp:latest)
	Image string `json:"image"`

	// Numero de réplicas desejadas
	Replicas int32 `json:"replicas"`

	// Porta que a aplicação expoe
	Port int32 `json:"port"`

	// Variáveis de ambiente opcionais
	Env map[string]string `json:"env,omitempty"`
}

// WebAppStatus define o estado ATUAL (preenchido pelo operator)
type WebAppStatus struct {
	// Fase atual: Pending, Deploying, Running, Failed
	Phase string `json:"phase"`

	// Quantas réplicas estão prontas
	ReadyReplicas int32 `json:"readyReplicas"`

	// Endpoint do serviço (se existir)
	Endpoint string `json:"endpoint,omitempty"`

	// Conditions seguem a convenção do Kubernetes
	Conditions []metav1.Condition `json:"conditions,omitempty"`
}

// WebAppList é a lista de WebApps (necessário para client-go)
type WebAppList struct {
	metav1.TypeMeta `json:",inline"`
	metav1.ListMeta `json:"metadata,omitempty"`
	Items           []WebApp `json:"items"`
}

// ============================================================
// PASSO 2: O Reconciler — o coração do operator
// ============================================================
// O reconciler é chamado toda vez que algo muda no cluster
// relacionado ao nosso recurso. Ele DEVE ser idempotente.

const finalizerName = "webapp.example.com/finalizer"

// WebAppReconciler implementa a lógica de reconciliação
type WebAppReconciler struct {
	client.Client
	Scheme *runtime.Scheme
}

// Reconcile é o método principal — chamado a cada evento relevante
func (r *WebAppReconciler) Reconcile(ctx context.Context, req reconcile.Request) (reconcile.Result, error) {
	log := ctrl.LoggerFrom(ctx)
	log.Info("Reconciliando WebApp", "name", req.NamespacedName)

	// ---- PASSO 2.1: Buscar o recurso ----
	var webapp WebApp
	if err := r.Get(ctx, req.NamespacedName, &webapp); err != nil {
		// Se não encontrou, foi deletado — nada a fazer
		return reconcile.Result{}, client.IgnoreNotFound(err)
	}

	// ---- PASSO 2.2: Verificar deleção (finalizer) ----
	if !webapp.DeletionTimestamp.IsZero() {
		return r.handleDeletion(ctx, &webapp)
	}

	// ---- PASSO 2.3: Adicionar finalizer se não existe ----
	if !controllerutil.ContainsFinalizer(&webapp, finalizerName) {
		controllerutil.AddFinalizer(&webapp, finalizerName)
		if err := r.Update(ctx, &webapp); err != nil {
			return reconcile.Result{}, err
		}
	}

	// ---- PASSO 2.4: Reconciliar Deployment ----
	if err := r.reconcileDeployment(ctx, &webapp); err != nil {
		log.Error(err, "Erro ao reconciliar Deployment")
		return reconcile.Result{}, err
	}

	// ---- PASSO 2.5: Reconciliar Service ----
	if err := r.reconcileService(ctx, &webapp); err != nil {
		log.Error(err, "Erro ao reconciliar Service")
		return reconcile.Result{}, err
	}

	// ---- PASSO 2.6: Atualizar status ----
	webapp.Status.Phase = "Running"
	webapp.Status.ReadyReplicas = webapp.Spec.Replicas // Simplificado
	webapp.Status.Endpoint = fmt.Sprintf("%s.%s.svc.cluster.local:%d",
		webapp.Name, webapp.Namespace, webapp.Spec.Port)

	if err := r.Status().Update(ctx, &webapp); err != nil {
		return reconcile.Result{}, err
	}

	// Reagendar reconciliação periódica (30 segundos)
	return reconcile.Result{RequeueAfter: 30 * time.Second}, nil
}

// ============================================================
// PASSO 3: Reconciliar recursos dependentes
// ============================================================

func (r *WebAppReconciler) reconcileDeployment(ctx context.Context, webapp *WebApp) error {
	// Converter env map para []EnvVar
	var envVars []corev1.EnvVar
	for k, v := range webapp.Spec.Env {
		envVars = append(envVars, corev1.EnvVar{Name: k, Value: v})
	}

	réplicas := webapp.Spec.Replicas

	deploy := &appsv1.Deployment{
		ObjectMeta: metav1.ObjectMeta{
			Name:      webapp.Name,
			Namespace: webapp.Namespace,
			Labels: map[string]string{
				"app":                    webapp.Name,
				"app.kubernetes.io/name": webapp.Name,
				"managed-by":            "webapp-operator",
			},
		},
		Spec: appsv1.DeploymentSpec{
			Replicas: &replicas,
			Selector: &metav1.LabelSelector{
				MatchLabels: map[string]string{"app": webapp.Name},
			},
			Template: corev1.PodTemplateSpec{
				ObjectMeta: metav1.ObjectMeta{
					Labels: map[string]string{"app": webapp.Name},
				},
				Spec: corev1.PodSpec{
					Containers: []corev1.Container{
						{
							Name:  "app",
							Image: webapp.Spec.Image,
							Ports: []corev1.ContainerPort{
								{ContainerPort: webapp.Spec.Port},
							},
							Env: envVars,
						},
					},
				},
			},
		},
	}

	// Owner Reference — o Deployment é "filho" do WebApp
	// Se o WebApp for deletado, o Deployment também será (garbage collection)
	if err := ctrl.SetControllerReference(webapp, deploy, r.Scheme); err != nil {
		return fmt.Errorf("erro ao definir owner reference: %w", err)
	}

	// TODO: Criar ou atualizar o Deployment no cluster
	// Dica: use r.Create() ou r.Update()
	fmt.Printf("[Reconcile] Deployment %s/%s reconciliado (imagem: %s, replicas: %d)\n",
		deploy.Namespace, deploy.Name, webapp.Spec.Image, webapp.Spec.Replicas)

	return nil
}

func (r *WebAppReconciler) reconcileService(ctx context.Context, webapp *WebApp) error {
	svc := &corev1.Service{
		ObjectMeta: metav1.ObjectMeta{
			Name:      webapp.Name,
			Namespace: webapp.Namespace,
			Labels: map[string]string{
				"app":        webapp.Name,
				"managed-by": "webapp-operator",
			},
		},
		Spec: corev1.ServiceSpec{
			Selector: map[string]string{"app": webapp.Name},
			Ports: []corev1.ServicePort{
				{
					Port:       webapp.Spec.Port,
					TargetPort: intstr.FromInt(int(webapp.Spec.Port)),
				},
			},
			Type: corev1.ServiceTypeClusterIP,
		},
	}

	// Owner Reference
	ctrl.SetControllerReference(webapp, svc, r.Scheme)

	// TODO: Criar ou atualizar o Service no cluster
	fmt.Printf("[Reconcile] Service %s/%s reconciliado (porta: %d)\n",
		svc.Namespace, svc.Name, webapp.Spec.Port)

	return nil
}

// ============================================================
// PASSO 4: Finalizer — limpeza ao deletar
// ============================================================

func (r *WebAppReconciler) handleDeletion(ctx context.Context, webapp *WebApp) (reconcile.Result, error) {
	if controllerutil.ContainsFinalizer(webapp, finalizerName) {
		// Fazer cleanup customizado antes de permitir a deleção
		fmt.Printf("[Finalizer] Limpando recursos externos para %s/%s\n",
			webapp.Namespace, webapp.Name)

		// Exemplo: remover registro DNS, limpar cache, notificar sistema externo
		// TODO: Adicione sua lógica de cleanup aqui

		// Remover o finalizer para permitir que o K8s delete o recurso
		controllerutil.RemoveFinalizer(webapp, finalizerName)
		if err := r.Update(ctx, webapp); err != nil {
			return reconcile.Result{}, err
		}
	}
	return reconcile.Result{}, nil
}

// ============================================================
// PASSO 5: Setup do Manager
// ============================================================
// O Manager gerência o lifecycle de todos os controllers.
// Em produção, ele também gerência leader election, metrics, health probes.

func setupManager() error {
	scheme := runtime.NewScheme()
	// TODO: Registrar tipos no scheme
	// scheme.AddKnownTypes(...)

	mgr, err := ctrl.NewManager(ctrl.GetConfigOrDie(), ctrl.Options{
		Scheme: scheme,
	})
	if err != nil {
		return fmt.Errorf("erro ao criar manager: %w", err)
	}

	// Registrar o controller
	if err := ctrl.NewControllerManagedBy(mgr).
		For(&WebApp{}).               // Observar WebApp (recurso principal)
		Owns(&appsv1.Deployment{}).   // Observar Deployments criados pelo operator
		Owns(&corev1.Service{}).      // Observar Services criados pelo operator
		Complete(&WebAppReconciler{
			Client: mgr.GetClient(),
			Scheme: mgr.GetScheme(),
		}); err != nil {
		return fmt.Errorf("erro ao registrar controller: %w", err)
	}

	fmt.Println("[Manager] Iniciando...")
	return mgr.Start(ctrl.SetupSignalHandler())
}

func main() {
	fmt.Println("=== Lab 01: Custom Kubernetes Operator ===\n")

	// Demonstração dos conceitos
	fmt.Println("--- Estrutura de um WebApp CRD ---")

	webapp := WebApp{
		ObjectMeta: metav1.ObjectMeta{
			Name:      "minha-api",
			Namespace: "default",
		},
		Spec: WebAppSpec{
			Image:    "minha-api:v1.0.0",
			Replicas: 3,
			Port:     8080,
			Env: map[string]string{
				"LOG_LEVEL":    "info",
				"DATABASE_URL": "postgres://...",
			},
		},
	}

	fmt.Printf("WebApp: %s/%s\n", webapp.Namespace, webapp.Name)
	fmt.Printf("  Imagem:   %s\n", webapp.Spec.Image)
	fmt.Printf("  Replicas: %d\n", webapp.Spec.Replicas)
	fmt.Printf("  Porta:    %d\n", webapp.Spec.Port)
	fmt.Printf("  Env vars: %d\n", len(webapp.Spec.Env))

	fmt.Println("\n--- Fluxo de Reconciliação ---")
	fmt.Println("1. Evento detectado (create/update/delete)")
	fmt.Println("2. Reconciler busca o recurso")
	fmt.Println("3. Verifica finalizers")
	fmt.Println("4. Reconcilia Deployment")
	fmt.Println("5. Reconcilia Service")
	fmt.Println("6. Atualiza status")
	fmt.Println("7. Reagenda próximo check (30s)")

	// Para rodar de verdade, descomente:
	// TODO: Descomente para iniciar o operator (requer cluster K8s e CRD instalado)
	// if err := setupManager(); err != nil {
	//     log.Fatal(err)
	// }

	fmt.Println("\n=== Lab 01 concluído! ===")
	fmt.Println("Para um operator completo, use: kubebuilder init && kubebuilder create api")
}
