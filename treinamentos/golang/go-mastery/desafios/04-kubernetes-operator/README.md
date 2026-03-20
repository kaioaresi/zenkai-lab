# Desafio 04 — Kubernetes Operator

> **Dificuldade:** ★★★★☆ | **Tipo:** Operator / Controller | **Fases aplicadas:** 02, 05, 09, 11

> **"Automatize o que humanos nao deveriam repetir."**

---

## Contexto

Sua plataforma interna exige que cada microservico tenha um Deployment, Service, HPA e Ingress configurados corretamente. Hoje os times criam esses recursos manualmente via Helm charts que frequentemente divergem entre si, gerando inconsistencias e incidentes. Voce foi designado para construir um **Kubernetes Operator** que gerencia um CRD chamado `ManagedApp`. Quando um desenvolvedor cria um `ManagedApp`, o operator automaticamente provisiona todos os recursos necessarios com padroes da empresa, garantindo conformidade e reduzindo toil operacional.

---

## Requisitos Funcionais

### 1. CRD ManagedApp
```yaml
apiVersion: platform.example.com/v1alpha1
kind: ManagedApp
metadata:
  name: payment-api
  namespace: production
spec:
  image: registry.example.com/payment-api:v1.2.3
  replicas: 3
  port: 8080
  host: payment.example.com
  resources:
    requests:
      cpu: "100m"
      memory: "128Mi"
    limits:
      cpu: "500m"
      memory: "512Mi"
  autoscaling:
    minReplicas: 2
    maxReplicas: 10
    targetCPU: 70
```

### 2. Reconciler
O reconciler deve gerenciar o ciclo de vida completo:

- **Create** — ao detectar um novo `ManagedApp`, criar:
  - `Deployment` com a imagem, replicas, resources e probes
  - `Service` do tipo ClusterIP na porta especificada
  - `HPA` com os parametros de autoscaling
  - `Ingress` com o host e TLS configurados
- **Update** — ao detectar alteracao no spec, atualizar os recursos filhos correspondentes
- **Delete** — ao remover o `ManagedApp`, limpar todos os recursos filhos via owner references e finalizers

Cada operacao deve ser **idempotente** — rodar o reconciler N vezes com o mesmo input produz o mesmo resultado.

### 3. Owner References
- Todos os recursos filhos devem ter `ownerReference` apontando para o `ManagedApp`
- Garbage collection automatica pelo Kubernetes ao deletar o pai

### 4. Finalizers
- Registrar finalizer `platform.example.com/cleanup` no `ManagedApp`
- No momento da delecao, executar cleanup customizado (ex: remover DNS externo, notificar webhook)
- Remover finalizer apos cleanup bem-sucedido

### 5. Status Conditions
```go
type ManagedAppStatus struct {
    Conditions []metav1.Condition `json:"conditions,omitempty"`
    // Conditions: Available, Progressing, Degraded
    ReadyReplicas int32  `json:"readyReplicas"`
    CurrentImage  string `json:"currentImage"`
}
```

- **Available** — todos os pods ready
- **Progressing** — rollout em andamento
- **Degraded** — menos pods ready do que o desejado

### 6. Testes com envtest
- **Unit tests** — reconciler com objetos fake
- **Integration tests** — `envtest` com API server real
- **Table-driven** — cenarios de create, update, delete, idempotencia e erro
- **80%+ coverage** no reconciler

---

## Requisitos Bonus

- **Validating Webhook** — rejeitar `ManagedApp` com `replicas < 1`, imagem sem tag, host duplicado
- **Metricas do operator** — `managedapps_total`, `reconcile_duration_seconds`, `reconcile_errors_total`
- **Leader election** — suportar multiplas replicas do operator com eleicao de lider
- **Multi-namespace watch** — observar `ManagedApps` em todos os namespaces ou em lista configuravel
- **Canary deployment** — ao atualizar imagem, criar deployment canary com 10% do trafego antes de full rollout
- **Events** — emitir Kubernetes Events no `ManagedApp` (ex: `SuccessfulCreate`, `FailedReconcile`)

---

## Arquitetura Sugerida

```
managed-app-operator/
├── main.go
├── cmd/
│   └── manager.go            # Entrypoint do controller-manager
├── api/
│   └── v1alpha1/
│       ├── managedapp_types.go    # CRD types
│       ├── groupversion_info.go   # GV registration
│       └── zz_generated.deepcopy.go
├── internal/
│   ├── controller/
│   │   ├── managedapp_controller.go  # Reconciler principal
│   │   └── managedapp_controller_test.go
│   ├── resources/
│   │   ├── deployment.go      # Builder de Deployment
│   │   ├── service.go         # Builder de Service
│   │   ├── hpa.go             # Builder de HPA
│   │   ├── ingress.go         # Builder de Ingress
│   │   └── builder.go         # Interface ResourceBuilder
│   ├── webhook/
│   │   └── managedapp_webhook.go  # Validating webhook
│   └── util/
│       ├── conditions.go      # Helpers para status conditions
│       └── labels.go          # Labels e selectors padrao
├── config/
│   ├── crd/
│   │   └── bases/             # CRD YAML gerado
│   ├── rbac/                  # ClusterRole, ServiceAccount
│   ├── manager/               # Deployment do operator
│   └── samples/
│       └── managedapp_sample.yaml
├── Makefile
├── Dockerfile
├── .golangci.yml
└── go.mod
```

**Decisoes-chave de design:**
- **Resource builders** — cada recurso filho tem seu builder isolado; o reconciler orquestra
- **Reconciler fino** — o reconciler nao constroi YAML; ele chama builders e compara estado desejado vs atual
- **Status como reflexo** — status conditions sao atualizados no final de cada reconcile, nunca usados como input
- **Predicates** — filtrar eventos irrelevantes (ex: updates em campos nao-spec) para reduzir reconciliacoes desnecessarias

---

## Stack Tecnica

| Componente | Biblioteca / Ferramenta |
|---|---|
| Framework | `sigs.k8s.io/controller-runtime` v0.17+ |
| CRD Generation | `controller-gen` |
| Testing | `sigs.k8s.io/controller-runtime/pkg/envtest` |
| Logging | `sigs.k8s.io/controller-runtime/pkg/log` (logr) |
| Metricas | `github.com/prometheus/client_golang` |
| K8s Client | `k8s.io/client-go` |
| Scaffolding | `kubebuilder` v3+ (opcional para bootstrap) |
| Lint | `golangci-lint` v1.55+ |

---

## Criterios de Avaliacao

| # | Criterio | Peso | Nota 8+ | Nota 5- |
|---|----------|------|---------|---------|
| 1 | **Reconciliacao** | 20% | Loop correto, idempotente, trata create/update/delete | Reconciler quebra em re-run ou perde recursos |
| 2 | **CRD Design** | 10% | Spec claro, status com conditions, validacoes | CRD minimo sem status |
| 3 | **Owner References** | 10% | Todos os filhos com ownerRef, GC funcional | Recursos orfaos apos delete |
| 4 | **Finalizers** | 10% | Cleanup correto, finalizer removido, nao bloqueia delete | Sem finalizer ou bloqueia delete eternamente |
| 5 | **Testes** | 15% | envtest, table-driven, cenarios de erro, 80%+ coverage | Sem testes ou so happy path |
| 6 | **Error Handling** | 10% | Requeue com backoff, erros logados, status Degraded | Panic ou erro silencioso |
| 7 | **Codigo Idiomatico** | 5% | Naming Go, controller-runtime patterns seguidos | Codigo Go nao-idiomatico |
| 8 | **Recursos Filhos** | 10% | Deployment, Service, HPA e Ingress corretos | Faltam recursos ou config incorreta |
| 9 | **Docker & Deploy** | 5% | Multi-stage, RBAC correto, CRD gerado | Sem Dockerfile ou RBAC |
| 10 | **Documentacao** | 5% | README com setup, sample CR, explicacao do loop | Sem documentacao |

### Classificacao

| Nota Final | Nivel |
|-----------|-------|
| 90-100 | Gopher Mestre — Pronto para liderar projetos Go |
| 75-89 | Gopher Avancado — Contribui em projetos complexos |
| 60-74 | Gopher Intermediario — Bom fundamento, precisa praticar mais |
| 40-59 | Gopher Iniciante — Revisar fases anteriores |
| 0-39 | Precisa recomecar do Fase 00 |

---

## Dicas

1. **Comece pelo CRD** — defina os types e gere o CRD antes de escrever o reconciler
2. **Idempotencia e a regra** — use `CreateOrUpdate` (controllerutil) para garantir que o reconciler pode rodar N vezes
3. **Teste com envtest** — nao tente testar com cluster real inicialmente; `envtest` roda API server local
4. **Builders isolados** — se o reconciler tem mais de 100 linhas, extraia builders para cada recurso filho
5. **Status no final** — sempre atualize status conditions como ultimo passo do reconcile
6. **Predicates salvam CPU** — filtre updates que nao alteram `.spec` para evitar reconciliacoes inuteis

---

## Referencias

- [Kubebuilder Book](https://book.kubebuilder.io/)
- [controller-runtime](https://github.com/kubernetes-sigs/controller-runtime)
- [API Conventions — Status](https://github.com/kubernetes/community/blob/master/contributors/devel/sig-architecture/api-conventions.md#spec-and-status)
- [Owner References](https://kubernetes.io/docs/concepts/overview/working-with-objects/owners-dependents/)
- [Finalizers](https://kubernetes.io/docs/concepts/overview/working-with-objects/finalizers/)
- [envtest](https://pkg.go.dev/sigs.k8s.io/controller-runtime/pkg/envtest)

---

*"Um bom operator faz em segundos o que um humano faria em horas — e nunca esquece um passo."*
