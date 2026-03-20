// Exercicio 06 — Reconciler Avancado
// Dificuldade: Dificil
//
// OBJETIVO:
// Implementar um reconciler completo para o CRD "ManagedService" que gerencia
// o lifecycle de um servico com deployment, service, HPA e PDB.
//
// REQUISITOS:
// 1. Definir o CRD ManagedService com:
//    Spec:
//    - Image string
//    - Replicas int32
//    - Port int32
//    - MinReplicas int32 (para HPA)
//    - MaxReplicas int32 (para HPA)
//    - TargetCPU int32 (target CPU % para HPA)
//    - MaxUnavailable int32 (para PDB)
//    - Env map[string]string
//    - Resources (CPU/Memory requests e limits)
//    Status:
//    - Phase string
//    - ReadyReplicas int32
//    - Endpoint string
//    - Conditions []metav1.Condition
//    - ObservedGeneration int64
//
// 2. No Reconcile(), gerenciar 4 recursos filhos:
//    a) Deployment — com a imagem, replicas, env e resources
//    b) Service — ClusterIP expondo a porta
//    c) HorizontalPodAutoscaler — com min/max replicas e target CPU
//    d) PodDisruptionBudget — com maxUnavailable
//
// 3. Implementar status conditions:
//    - DeploymentReady (True quando todas as replicas estao prontas)
//    - ServiceReady (True quando o Service existe)
//    - AutoscalingReady (True quando o HPA existe)
//
// 4. Implementar predicates para filtrar eventos desnecessarios:
//    - Ignorar updates onde apenas o status mudou (GenerationChangedPredicate)
//
// 5. Implementar observedGeneration para detectar mudancas na spec
//
// 6. Adicionar finalizer com cleanup real:
//    - Logar todos os recursos deletados
//    - Notificar (simular notificacao via log)
//
// DICA:
// - Use controllerutil.CreateOrUpdate para criar ou atualizar recursos
// - HPA esta em autoscalingv2 (k8s.io/api/autoscaling/v2)
// - PDB esta em policyv1 (k8s.io/api/policy/v1)
// - Conditions devem seguir o padrao: meta.SetStatusCondition()
// - ObservedGeneration compara com objeto.Generation para saber se ha mudancas pendentes
//
// REFERENCIA:
// Veja lab_01_operator.go e a documentacao do controller-runtime.

package main

import "fmt"

func main() {
	fmt.Println("Exercicio 06 — Implemente o Reconciler Avancado!")
	fmt.Println("Veja os comentarios no codigo para instrucoes.")

	// TODO: Definir CRD ManagedService completo
	// TODO: Implementar reconcileDeployment()
	// TODO: Implementar reconcileService()
	// TODO: Implementar reconcileHPA()
	// TODO: Implementar reconcilePDB()
	// TODO: Implementar updateStatusConditions()
	// TODO: Configurar predicates no controller builder
	// TODO: Implementar finalizer com cleanup
}
