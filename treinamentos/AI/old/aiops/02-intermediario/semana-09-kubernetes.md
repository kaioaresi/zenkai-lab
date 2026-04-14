# Semana 9 — AIOps em Kubernetes

> Em Kubernetes, o sintoma quase nunca mora no lugar onde voce olha primeiro. Pod reiniciando, node pressionado, deploy recente, autoscaling e noisy neighbor se misturam rapido. Sem sinais certos, RCA vira adivinhacao.

---

## Objetivo Mensuravel

Ao final desta semana, voce sera capaz de:

- Identificar causa raiz de incidente em K8s em menos de 15 minutos usando metricas e logs
- Diferenciar OOMKill, CrashLoopBackOff e Pending pod por evidencias reais
- Detectar regressao de performance em deploy canary
- Correlacionar noisy neighbor com degradacao em outros pods do node
- Criar SLOs com burn alerts para servico rodando em Kubernetes

---

## 1. Leitura Pre-Lab

| PDF | Secao | Ideias a extrair |
|-----|-------|-----------------|
| `cloud-native-devops-with-kubernetes.pdf` | Cap. 2, 3 | (1) Pods, Deployments, Services (2) Primeiro deploy local (3) Modelo operacional do cluster |
| `kubernetes-security-and-observability.pdf` | Cap. 5, 6 | (1) Observabilidade em K8s (2) Troubleshooting e alerting |
| `observability-engineering.pdf` | Cap. 11, 12, 13 | (1) SLOs (2) Burn alerts (3) Acao guiada por observabilidade |
| `scaling-the-nginx-ingress-controller-prometheus-keda.pdf` | Completo | (1) Scaling por metricas (2) Relacao entre demanda, sinal e resposta |

**Docs oficiais (consultar durante labs):**
- [kube-state-metrics](https://github.com/kubernetes/kube-state-metrics)
- [kind](https://kind.sigs.k8s.io/)
- [Kubernetes Pod Lifecycle](https://kubernetes.io/docs/concepts/workloads/pods/pod-lifecycle/)

---

## 2. Infraestrutura Base

Crie o laboratorio:

```bash
mkdir -p ~/aiops-labs/semana-09/{manifests,scripts,dashboards}
cd ~/aiops-labs/semana-09
```

Use `kind` ou `minikube`. Exemplo com `kind`:

```bash
kind create cluster --name aiops-k8s
kubectl cluster-info --context kind-aiops-k8s
```

Suba a stack minima:

- `kube-state-metrics`
- `metrics-server` ou fonte equivalente
- `Prometheus`
- `Grafana`
- `Loki` opcional para logs

Aplicacao do lab:

- `checkout-api`
- `payment-api`
- `inventory-api`

Cada uma com:

- deployment
- service
- labels consistentes
- readiness/liveness probes

---

## 3. Dia 1 — Cluster, kube-state-metrics e Baseline

### Objetivo

Subir cluster local, publicar metricas de estado e criar baseline operacional.

### BUILD (40 min)

1. Criar o cluster e instalar `kube-state-metrics`
2. Configurar scraping no Prometheus
3. Criar dashboard com:
   - pods por status
   - restarts por pod
   - deployments indisponiveis
   - pods pending

Exemplo de queries:

```promql
kube_pod_container_status_restarts_total
```

```promql
kube_deployment_status_replicas_unavailable
```

```promql
kube_pod_status_phase{phase="Pending"}
```

### BREAK (20 min)

Delete um node ou derrube workloads essenciais:

```bash
kubectl delete pod -n kube-system -l app.kubernetes.io/name=kube-state-metrics
```

Observe:

- quais metricas somem
- quais permanecem
- o que ainda e inferivel

### EXPLAIN (5 min)

- O que `kube-state-metrics` expoe que `cAdvisor` nao expoe?
- Qual a diferenca entre estado desejado e uso real de recurso?
- Por que isso importa para RCA?

### REFINE (15 min)

Documente um mapa de fontes:

- estado do cluster
- uso de recursos
- logs
- eventos do Kubernetes

---

## 4. Dia 2 — OOMKill, CrashLoopBackOff e Pending

### Objetivo

Gerar os tres incidentes classicos e criar alertas especificos.

### BUILD (40 min)

Crie manifests dedicados:

- pod com `memory limit` baixo para forcar `OOMKilled`
- pod com comando quebrado para `CrashLoopBackOff`
- pod com `resource request` impossivel para `Pending`

Exemplos de sinais:

```promql
kube_pod_container_status_last_terminated_reason{reason="OOMKilled"}
```

```promql
increase(kube_pod_container_status_restarts_total[10m]) > 3
```

```promql
kube_pod_status_phase{phase="Pending"} > 0
```

### BREAK (20 min)

Crie um alerta ruim que trate restart alto como se fosse sempre `OOMKill`. Depois compare com evidencias reais:

- `describe pod`
- restart count
- last terminated reason

### EXPLAIN (5 min)

- Como diagnosticar `OOMKill` vs. `CrashLoopBackOff` sem docs?
- O que o estado `Pending` revela sobre capacidade/agenda do cluster?
- Qual o risco de tratar restart alto como causa raiz?

### REFINE (15 min)

Crie uma tabela de diagnostico:

```md
| Sintoma | Evidencia forte | Causa comum | Acao segura |
```

---

## 5. Dia 3 — Canary e Regressao de Performance

### Objetivo

Comparar versao nova vs. versao antiga e detectar regressao pequena.

### BUILD (40 min)

Monte um deploy canary:

- 90% trafego para `v1`
- 10% para `v2`

Adicione label de versao na telemetria:

- `service.version=v1`
- `service.version=v2`

Compare:

```promql
histogram_quantile(0.95, sum by (le, service_version) (
  rate(http_request_duration_seconds_bucket[5m])
))
```

Crie um critério:

- se `v2` for > 5% mais lenta por 10 min, alertar regressao

### BREAK (20 min)

Injete degradacao leve em `v2` e teste se o sistema detecta antes de fazer rollout completo.

### EXPLAIN (5 min)

- O que e canary deploy e por que importa para AIOps?
- Por que regressao leve e mais perigosa que falha total?
- Qual o valor de labels de versao na observabilidade?

### REFINE (15 min)

Crie um checklist de decisao:

- rollback
- pausar rollout
- apenas observar

---

## 6. Dia 4 — Noisy Neighbor e Correlacao no Node

### Objetivo

Mostrar como um pod “vizinho barulhento” afeta outros pods no mesmo node.

### BUILD (40 min)

Crie um workload que consome CPU agressivamente em loop. Correlacione:

- CPU do node
- throttling do container
- latencia de pods vizinhos

Sinais uteis:

```promql
rate(container_cpu_usage_seconds_total[5m])
```

```promql
rate(container_cpu_cfs_throttled_seconds_total[5m])
```

Correlacione com labels:

- `node`
- `namespace`
- `pod`

### BREAK (20 min)

Mova o noisy neighbor para namespace diferente e veja:

- o impacto muda?
- o isolamento de namespace resolve sozinho?

### EXPLAIN (5 min)

- Como AIOps em K8s difere de AIOps em VMs?
- Namespace isola recurso por si so?
- O que faz um problema “parecer aplicacao” quando e infraestrutura?

### REFINE (15 min)

Adicione recomendacoes operacionais:

- limits/requests corretos
- affinity/anti-affinity
- HPA/VPA quando fizer sentido

---

## 7. Dia 5 — SLOs e Burn Alerts em K8s

### Objetivo

Configurar SLO e decidir quando alertar vs. observar.

### BUILD (40 min)

Crie um SLO para `checkout-api`:

- disponibilidade: 99.9%
- latencia p95: < 400ms

Crie burn alerts:

- fast burn
- slow burn

Exemplo conceitual:

```promql
job:slo_errors_per_request:ratio_rate5m
```

### BREAK (20 min)

Simule degradacao gradual, sem pico agudo. Verifique se:

- threshold simples demora demais
- burn alert percebe consumo do error budget

### EXPLAIN (5 min)

- Quando alertar vs. quando so observar com SLO?
- Qual a diferenca entre threshold de metrica e burn alert?
- Por que degradacao gradual e traiçoeira?

### REFINE (15 min)

Crie uma politica:

- `page`
- `ticket`
- `dashboard only`

Baseada em:

- severidade
- consumo do budget
- impacto no usuario

---

## Checkpoint de Validacao — Semana 09

- [ ] Cluster K8s local funcional com metricas de estado
- [ ] OOMKill, CrashLoopBackOff e Pending reproduzidos e diferenciados
- [ ] Regressao de performance em canary detectada
- [ ] Noisy neighbor correlacionado com impacto em outros pods
- [ ] SLO funcional com burn alerts
- [ ] RCA em K8s executado em < 15 min
- [ ] Explicacao Feynman sem gaps sobre kube-state-metrics, canary e burn alerts
