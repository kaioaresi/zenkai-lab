# Módulo 3 — Build the Lab Kubernetes (30 min)

Siga [The Lab Kubernetes](k8s-lab.md). Resumo:

```bash
cd treinamentos/sre/observability-foundations
kind create cluster --name observability-lab
docker build -t checkout-api:dev lab/app
kind load docker-image checkout-api:dev --name observability-lab
helm lint charts/observability-lab
helm upgrade --install observability-lab charts/observability-lab \
  --namespace observability --create-namespace \
  --set checkoutApi.image=checkout-api:dev \
  --set checkoutApi.imagePullPolicy=Never --wait
kubectl -n observability get pods -w
```

Use `kubectl port-forward` para Grafana, Prometheus e API. Use `helm status observability-lab -n observability` para inspecionar a release e `helm uninstall observability-lab -n observability` para removê-la. O modo Compose permanece em `lab/docker-compose.yml` somente como referência legada.

| Configuração | Parâmetro importante / por quê |
|---|---|
| `charts/observability-lab/values.yaml` | Único ponto de ajuste do lab: imagem, réplicas, recursos e credenciais de desenvolvimento. |
| `charts/observability-lab/templates/` | Recursos Kubernetes versionados e instalados como uma release Helm; RBAC mínimo, gateway Alloy e DaemonSet de logs continuam parte do desenho. |
| `prometheus-config` | `scrape_interval: 15s` é resolução versus custo; Kubernetes SD filtra annotation e anexa namespace/pod/service. |
| Loki/Tempo | Storage local/`emptyDir` e 48h são lab de um nó, não HA. Produção usa object storage, retenção, auth e sampling. |

Valide após até 15s: target **UP**, `checkout_orders_total` cresce, Loki mostra JSON com `trace_id` e Tempo mostra `checkout.request` → `payment.authorize`. O batch do SDK pode levar alguns segundos. Limpeza: `helm uninstall observability-lab -n observability` e `kind delete cluster --name observability-lab`.
