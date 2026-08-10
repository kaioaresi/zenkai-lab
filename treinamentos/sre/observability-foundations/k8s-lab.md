# The Lab Kubernetes com Helm — caminho principal

[Lab Specification]: este é o lab principal. Ele usa **kind** para obter um cluster real e **Helm** para instalar uma release única, com DNS, Service, Deployment, DaemonSet, RBAC, probes e Kubernetes service discovery.

## Pré-lab — Kubernetes Level Zero (8–10 min, fora das 2h)

**Namespace** isola recursos; **Pod** executa containers; **Deployment** mantém a quantidade desejada de Pods; **Service** dá DNS/IP estável; **manifest** é YAML declarativo; **context** identifica o cluster alvo.

```bash
kubectl config current-context
kubectl get namespaces
kubectl -n observability get pods
kubectl -n observability describe pod <nome-do-pod>
kubectl -n observability logs deploy/checkout-api
```

Os três últimos comandos funcionam após a instalação. São leituras seguras: confira o contexto antes de alterar recursos.

## Arquitetura Kubernetes

```mermaid
flowchart TB
  App[checkout-api Deployment x2] -->|OTLP| GW[Alloy Gateway Deployment x2]
  App -->|stdout| Node[container runtime]
  Node --> DS[Alloy DaemonSet]
  GW --> Tempo[Tempo Service]
  DS --> Loki[Loki Service]
  Prom[Prometheus + Kubernetes SD] -->|scrape pods anotados| App
  Grafana --> Prom
  Grafana --> Loki
  Grafana --> Tempo
```

| Recurso | Função e nuance |
|---|---|
| `Deployment` | Mantém réplicas desejadas; app tem duas para que agregação e labels de pod façam sentido. |
| `Service` | DNS estável e load balancing para app, Alloy gateway e backends; app exporta traces ao Service, não ao IP de Pod. |
| `Alloy Gateway` | Deployment com duas réplicas. É o ponto para autenticar, enriquecer, limitar e fazer sampling antes do backend. |
| `Alloy logs` | DaemonSet: uma instância por node, com RBAC para descobrir logs dos Pods. Cada instância filtra Pods do próprio node, evitando duplicação. O lab usa API Kubernetes; produção frequentemente usa hostPath/arquivos CRI. |
| Prometheus | Usa Kubernetes SD `role: pod` e só mantém Pods anotados `prometheus.io/scrape=true`. RBAC é indispensável. |
| Probes/requests/limits | Liveness reinicia travamento; readiness tira Pod não pronto dos endpoints; requests influenciam scheduling e limits podem causar OOMKilled. |

## Subir localmente

```bash
# Uma vez: crie o cluster. kind é open source e usa Docker.
kind create cluster --name observability-lab

# Construa a imagem dentro do contexto do lab e disponibilize-a aos nodes kind.
docker build -t checkout-api:dev lab/app
kind load docker-image checkout-api:dev --name observability-lab

# Valide, renderize e instale a release declarativa.
helm lint charts/observability-lab
helm template observability-lab charts/observability-lab --namespace observability
helm upgrade --install observability-lab charts/observability-lab \
  --namespace observability --create-namespace \
  --set checkoutApi.image=checkout-api:dev \
  --set checkoutApi.imagePullPolicy=Never \
  --wait
kubectl -n observability get pods -w
```

Quando todos os Pods estiverem `Running`, em terminais separados:

```bash
kubectl -n observability port-forward svc/grafana 3000:3000
kubectl -n observability port-forward svc/checkout-api 8080:8080
curl http://localhost:8080/checkout
curl -i 'http://localhost:8080/checkout?scenario=error'
curl 'http://localhost:8080/checkout?scenario=slow'
```

Abra <http://localhost:3000> com `admin`/`admin`. Valide descoberta no Prometheus via `kubectl -n observability port-forward svc/prometheus 9090:9090`: em **Status → Targets**, a API deve estar `UP` e ter labels `namespace`, `pod` e `service`.

## Extensões Kubernetes (30–45 min após o núcleo)

O núcleo de duas horas exige apenas subir, validar e investigar `scenario=slow`. Faça mutações depois, com restauração explícita:

1. **Scheduling:** `kubectl -n observability get pods -o wide`; explique por que DaemonSet não é Deployment. O kind padrão tem um node; cluster multi-node é extensão.
2. **Descoberta:** execute `kubectl -n observability annotate deploy/checkout-api prometheus.io/scrape-`; observe o target desaparecer e restaure com `helm upgrade --install observability-lab charts/observability-lab -n observability`.
3. **Readiness:** altere a rota apenas em cópia de estudo; a restauração segura é `helm upgrade --install observability-lab charts/observability-lab -n observability`. Compare `kubectl get endpoints checkout-api` com `kubectl get pods`.
4. **OOM:** não execute no lab base; explique que um limite de memória baixo pode gerar `OOMKilled`, e que métricas de restart/eventos/logs são necessárias para a causa.
5. **Logs:** gere uma requisição e filtre Loki por `{namespace="observability",service="checkout-api"}`. O trace ID fica no corpo, não no label. Confirme uma ocorrência por linha: o filtro de node do DaemonSet evita cópias em multi-node.

## ServiceMonitor versus PodMonitor — quando migrar

Este lab usa Prometheus standalone com descoberta por annotations para expor o mecanismo. Em um cluster que já tenha **Prometheus Operator**, substitua o bloco de SD por CRDs:

```yaml
# ServiceMonitor: preferido para a API atrás de um Service estável.
apiVersion: monitoring.coreos.com/v1
kind: ServiceMonitor
metadata: {name: checkout-api, namespace: observability}
spec:
  selector: {matchLabels: {app.kubernetes.io/name: checkout-api}}
  endpoints: [{port: http, path: /metrics, interval: 15s}]
```

Use **PodMonitor** se não existe Service ou se quer selecionar um exporter/sidecar diretamente. Não instale Operator e mantenha `scrape_configs` para o mesmo alvo: escolha uma fonte de verdade para evitar scrape duplicado.

## Do lab para produção

Os manifests usam `emptyDir`, imagens/credenciais de lab e backends de uma réplica: são deliberadamente efêmeros e não HA. Em produção:

- Tempo e Loki usam object storage; replicas, ring/replicação, retenção e disaster recovery são planejados;
- Prometheus tem PVC local para período curto e remote write para retenção/global query;
- gateway recebe mTLS/auth, rate limits, quotas por tenant e tail sampling;
- RBAC segue mínimo privilégio; NetworkPolicies limitam ingestão; Grafana usa SSO/secrets, não `admin/admin`;
- dashboards/alertas/data sources são GitOps, com SLO e owner; recursos de observabilidade têm requests/limits próprios.

## Limpeza e evidências

```bash
helm uninstall observability-lab --namespace observability
kind delete cluster --name observability-lab
```

[Elite Assessment]: entregue captura de target Prometheus com labels Kubernetes, uma trace, um log correlacionado e uma explicação de por que Alloy é DaemonSet para logs e gateway Deployment para OTLP.
