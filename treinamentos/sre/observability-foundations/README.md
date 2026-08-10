# Observabilidade Open Source — do sinal ao incidente

Treinamento hands-on, local e sem licenças para Platform Engineers começando em observabilidade. O resultado é uma API Go com métricas no Prometheus, logs no Loki, traces no Tempo, Alloy como pipeline e Grafana para correlação.

**Duração:** 130 minutos (as janelas pedidas somam 2h10; baixe as imagens antes para concluir próximo de 2h).  
**Pré-requisitos:** Docker, `kind`, `kubectl`, `helm`, navegador, `curl` e cerca de 4 GB livres. Go é opcional: o Docker compila a app.  
**Decisão do lab:** Kubernetes com Helm é o único caminho de instalação: o aluno aprende releases, values, rollback, namespace lifecycle, descoberta, RBAC, workloads, Services e probes. Compose e manifests Kustomize são referências legadas, fora do roteiro.

[Persona Context]: **ETH + CMU + NUS** — rigor para sinais/cardinalidade, sistemas operáveis e aplicação pragmática em produção.

| Módulo | Tempo | Conteúdo |
|---|---:|---|
| [1. Conceitos](module-01-core-concepts.md) | 20 min | Monitoring, observability e sinais |
| [2. Arquitetura](module-02-architecture.md) | 20 min | Fluxos, OTel, Alloy, Prometheus e Kubernetes |
| [3. Build lab](module-03-build-lab.md) | 30 min | Kubernetes e validação |
| [4. Instrumentação](module-04-instrumentation.md) | 20 min | Go, métricas, logs, traces e IDs |
| [5. Dashboards](module-05-dashboards.md) | 15 min | Golden Signals, RED, USE e alertas |
| [6. Troubleshooting](module-06-troubleshooting.md) | 10 min | Investigação por sinais combinados |
| [7. Produção](module-07-production-practices.md) | 15 min | Escala, custo e práticas seguras |

## Laboratórios complementares — tracing sem código

Depois de concluir a trilha principal, use os laboratórios abaixo para comparar estratégias de instrumentação que não exigem modificar a aplicação. Eles compartilham o stack Alloy, Tempo e Grafana do treinamento, mas são independentes e não fazem parte das 2h10 estimadas. Execute primeiro o Envoy/Istio para entender proxies, data plane e service mesh; depois o Beyla para auto-instrumentação eBPF.

| Laboratório | Estratégia | Quando escolher | Pré-requisito adicional |
|---|---|---|---|
| [1. Envoy + Istio](01-envoy-istio-tracing.md) | Sidecar por Pod via service mesh | Você também precisa de mTLS, políticas de tráfego ou autorização entre serviços | Helm |
| [2. Grafana Beyla + eBPF](02-beyla-ebpf-tracing.md) | DaemonSet por node, observando processos e rede | Você quer cobertura rápida, sem sidecars e sem mudar código ou imagem | Kernel Linux compatível com eBPF |

Escolha **Envoy/Istio** quando tracing vier acompanhado de necessidades de mesh, como mTLS, autorização ou gestão de tráfego. Escolha **Beyla/eBPF** para cobertura rápida e zero-code sem sidecars. Ambos oferecem visibilidade de rede e métricas RED, mas não substituem a instrumentação OpenTelemetry no código quando são necessários contexto de negócio e spans internos.

## Estrutura e início rápido

```text
charts/observability-lab/    # chart Helm: interface de instalação do lab
lab/                         # código Go e referência Compose legada
├── docker-compose.yml
├── app/                 # Go + OpenTelemetry SDK + Prometheus client
├── alloy/config.alloy   # OTLP receiver + leitura de logs
├── prometheus/  loki/  tempo/
└── grafana/provisioning # fontes e dashboard versionados
```

O guia de execução, manifests e nuances estão em [The Lab Kubernetes](k8s-lab.md). O atalho é:

```bash
cd treinamentos/sre/observability-foundations
kind create cluster --name observability-lab
docker build -t checkout-api:dev lab/app
kind load docker-image checkout-api:dev --name observability-lab
helm upgrade --install observability-lab charts/observability-lab \
  --namespace observability --create-namespace \
  --set checkoutApi.image=checkout-api:dev \
  --set checkoutApi.imagePullPolicy=Never \
  --wait
```

Grafana é acessado por `kubectl -n observability port-forward svc/grafana 3000:3000` (`admin` / `admin`). O Compose permanece apenas como referência de rede single-host, não como etapa do treinamento.

## The Lab e validação de domínio

**Entregável:** explique o fluxo de uma métrica, um log e um trace; gere os cenários `success`, `error` e `slow`; encontre o `trace_id` em Loki e abra a trace correspondente em Tempo/Grafana.

| Nível | Evidência |
|---|---|
| Inicial | Stack sobe e cada sinal aparece isolado. |
| Operacional | Correlaciona `trace_id` entre log e Tempo e interpreta p95. |
| Produção | Justifica labels, SLO/alerta, sampling e retenção por trade-offs. |

[Zenkai Boost]: crie uma segunda API, propague `traceparent` e prove no Tempo uma trace única atravessando os dois serviços.

Leituras: [Prometheus naming](https://prometheus.io/docs/practices/naming/), [OpenTelemetry concepts](https://opentelemetry.io/docs/concepts/), [Grafana Alloy](https://grafana.com/docs/alloy/latest/), [Loki labels](https://grafana.com/docs/loki/latest/get-started/labels/), [Tempo](https://grafana.com/docs/tempo/latest/) e [Google SRE Book](https://sre.google/sre-book/monitoring-distributed-systems/).
