# Laboratório 1 — Tracing sem alteração de código com Envoy e Istio

## 1. Objetivo

Este laboratório demonstra como adicionar **tracing de rede** a aplicações Kubernetes sem alterar suas imagens e sem adicionar bibliotecas OpenTelemetry ao código.

O Istio injeta um **Envoy Proxy como sidecar** em cada Pod. O Envoy intercepta o tráfego HTTP/gRPC de entrada e saída, gera spans e os envia por **OTLP** ao Grafana Alloy. O Alloy processa os spans e os encaminha ao Grafana Tempo.

```text
Cliente
   |
   v
+---------------------------+
| Pod                       |
| +-----------+  +--------+ |
| | Aplicação |  | Envoy  | |
| +-----------+  +---+----+ |
+--------------------|------+
                     | OTLP
                     v
                Grafana Alloy
                     |
                     v
                Grafana Tempo
                     |
                     v
                   Grafana
```

## 2. O que esta solução entrega

O Envoy consegue observar:

- requisições HTTP e gRPC;
- origem e destino da comunicação;
- código de status;
- duração da requisição;
- quantidade de chamadas;
- erros observados pelo proxy;
- dependências entre serviços que participam do mesh.

O Envoy **não consegue observar diretamente**:

- funções internas;
- regras de negócio;
- consultas executadas dentro da aplicação, quando não atravessam o proxy;
- etapas internas de uma transação;
- atributos de negócio;
- exceções que não alterem a resposta observada na rede.

### Limitação fundamental

Para formar um único trace distribuído entre vários serviços, as aplicações precisam propagar headers como:

- `traceparent`;
- `tracestate`;
- `baggage`;
- headers B3, caso esse propagador seja utilizado.

O proxy pode gerar spans para cada salto, mas não consegue obrigar uma aplicação a copiar o contexto recebido para uma nova requisição de saída. Sem propagação, você pode encontrar spans separados em vez de uma árvore única.

## 3. Quando usar

Use esta estratégia quando você também deseja capacidades de service mesh:

- mTLS entre workloads;
- autorização entre serviços;
- traffic shifting;
- canary;
- retries;
- timeout;
- circuit breaking;
- políticas de tráfego;
- telemetria uniforme da rede.

Não adote um service mesh somente porque precisa de traces internos profundos. Para isso, auto-instrumentação OpenTelemetry ou instrumentação no código são superiores.

## 4. Prós e contras

### Vantagens

- Não modifica o código-fonte.
- Injeção automática controlada por namespace.
- Cobertura uniforme do tráfego que passa pelo proxy.
- Excelente visão da comunicação service-to-service.
- Possibilita padronizar segurança e políticas de tráfego.
- Integração nativa com OpenTelemetry/OTLP.

### Desvantagens

- Um proxy adicional por Pod.
- Consumo adicional de CPU e memória.
- Aumento de latência no caminho de rede.
- Amplia a superfície operacional do cluster.
- Upgrades do control plane e data plane precisam ser administrados.
- Tracing distribuído depende da propagação de contexto.
- Visibilidade interna da aplicação é limitada.
- Para milhares de Pods, o custo acumulado dos sidecars pode ser significativo.

## 5. Pré-requisitos

- Docker;
- Kind;
- kubectl;
- Helm 3.6 ou superior;
- Grafana Alloy recebendo OTLP;
- Grafana Tempo;
- Grafana com Tempo configurado como data source.

Validação:

```bash
docker version
kind version
kubectl version --client
helm version
```

## 6. Criar o cluster Kind

Crie `kind-config.yaml`:

```yaml
kind: Cluster
apiVersion: kind.x-k8s.io/v1alpha4
nodes:
  - role: control-plane
  - role: worker
  - role: worker
```

Crie o cluster:

```bash
kind create cluster --name o11y-lab --config kind-config.yaml
kubectl cluster-info --context kind-o11y-lab
kubectl get nodes
```

## 7. Instalar o Istio com Helm

Adicione o repositório:

```bash
helm repo add istio https://istio-release.storage.googleapis.com/charts
helm repo update
```

Instale os componentes:

```bash
helm upgrade --install istio-base istio/base \
  --namespace istio-system \
  --create-namespace \
  --wait

helm upgrade --install istiod istio/istiod \
  --namespace istio-system \
  --wait
```

Valide:

```bash
kubectl get pods -n istio-system
kubectl get crd | grep istio
```

## 8. Preparar o endpoint OTLP do Alloy

O Istio precisa alcançar um receiver OTLP no Alloy.

Endpoint esperado neste laboratório:

```text
alloy.observability.svc.cluster.local:4317
```

Exemplo mínimo de configuração Alloy:

```hcl
otelcol.receiver.otlp "default" {
  grpc {
    endpoint = "0.0.0.0:4317"
  }

  http {
    endpoint = "0.0.0.0:4318"
  }

  output {
    traces = [otelcol.processor.batch.default.input]
  }
}

otelcol.processor.batch "default" {
  output {
    traces = [otelcol.exporter.otlp.tempo.input]
  }
}

otelcol.exporter.otlp "tempo" {
  client {
    endpoint = "tempo.observability.svc.cluster.local:4317"

    tls {
      insecure = true
    }
  }
}
```

O Service do Alloy precisa expor `4317/TCP`:

```yaml
apiVersion: v1
kind: Service
metadata:
  name: alloy
  namespace: observability
spec:
  selector:
    app.kubernetes.io/name: alloy
  ports:
    - name: otlp-grpc
      port: 4317
      targetPort: 4317
    - name: otlp-http
      port: 4318
      targetPort: 4318
```

Confirme antes de prosseguir:

```bash
kubectl get svc -n observability alloy
kubectl get endpoints -n observability alloy
```

## 9. Configurar o Istio para exportar OTLP

Crie `istio-tracing-values.yaml`:

```yaml
meshConfig:
  enableTracing: true

  defaultConfig:
    tracing: {}

  extensionProviders:
    - name: otel-tracing
      opentelemetry:
        service: alloy.observability.svc.cluster.local
        port: 4317
```

Atualize o `istiod`:

```bash
helm upgrade istiod istio/istiod \
  --namespace istio-system \
  --values istio-tracing-values.yaml \
  --wait
```

Crie uma política global de tracing, `telemetry.yaml`:

```yaml
apiVersion: telemetry.istio.io/v1
kind: Telemetry
metadata:
  name: mesh-default
  namespace: istio-system
spec:
  tracing:
    - providers:
        - name: otel-tracing
      randomSamplingPercentage: 100
```

Aplique:

```bash
kubectl apply -f telemetry.yaml
```

> Para laboratório, `100%` facilita a validação. Em produção, use sampling menor ou políticas mais inteligentes.

## 10. Criar namespace com injeção automática

```bash
kubectl create namespace envoy-demo
kubectl label namespace envoy-demo istio-injection=enabled
kubectl get namespace envoy-demo --show-labels
```

Somente Pods criados **depois** da label receberão o sidecar. Para workloads existentes:

```bash
kubectl rollout restart deployment -n envoy-demo
```

## 11. Implantar uma aplicação de teste

Crie `sample-app.yaml`:

```yaml
apiVersion: apps/v1
kind: Deployment
metadata:
  name: httpbin
  namespace: envoy-demo
spec:
  replicas: 2
  selector:
    matchLabels:
      app: httpbin
  template:
    metadata:
      labels:
        app: httpbin
        app.kubernetes.io/name: httpbin
        app.kubernetes.io/version: v1
    spec:
      containers:
        - name: httpbin
          image: mccutchen/go-httpbin:v2.15.0
          ports:
            - containerPort: 8080
---
apiVersion: v1
kind: Service
metadata:
  name: httpbin
  namespace: envoy-demo
spec:
  selector:
    app: httpbin
  ports:
    - name: http
      port: 80
      targetPort: 8080
---
apiVersion: apps/v1
kind: Deployment
metadata:
  name: curl
  namespace: envoy-demo
spec:
  replicas: 1
  selector:
    matchLabels:
      app: curl
  template:
    metadata:
      labels:
        app: curl
        app.kubernetes.io/name: curl
    spec:
      containers:
        - name: curl
          image: curlimages/curl:8.12.1
          command: ["sh", "-c", "sleep infinity"]
```

Aplique:

```bash
kubectl apply -f sample-app.yaml
kubectl wait --for=condition=available deployment/httpbin -n envoy-demo --timeout=180s
kubectl wait --for=condition=available deployment/curl -n envoy-demo --timeout=180s
```

Valide os dois containers por Pod:

```bash
kubectl get pods -n envoy-demo
kubectl get pod -n envoy-demo \
  -o jsonpath='{range .items[*]}{.metadata.name}{" containers="}{range .spec.containers[*]}{.name}{" "}{end}{"\n"}{end}'
```

Resultado esperado:

```text
httpbin-... containers=httpbin istio-proxy
curl-...    containers=curl istio-proxy
```

## 12. Gerar tráfego

```bash
CURL_POD=$(kubectl get pod -n envoy-demo -l app=curl -o jsonpath='{.items[0].metadata.name}')

kubectl exec -n envoy-demo "$CURL_POD" -c curl -- \
  sh -c 'for i in $(seq 1 50); do curl -s http://httpbin/status/200 >/dev/null; done'

kubectl exec -n envoy-demo "$CURL_POD" -c curl -- \
  sh -c 'for i in $(seq 1 10); do curl -s http://httpbin/status/500 >/dev/null; done'
```

## 13. Validar o tracing

### Validar configuração do proxy

```bash
kubectl logs -n envoy-demo deployment/httpbin -c istio-proxy --tail=100
kubectl get telemetry -A
```

### Validar o Alloy

```bash
kubectl logs -n observability \
  -l app.kubernetes.io/name=alloy \
  --tail=200
```

Procure por:

- erros de conexão OTLP;
- spans descartados;
- falhas de exportação;
- endpoint do Tempo indisponível.

### Consultar no Grafana

1. Abra **Explore**.
2. Selecione o data source **Tempo**.
3. Use **Search**.
4. Filtre por `service.name`.
5. Abra um trace.
6. Verifique spans do cliente e do servidor.

## 14. Gargalos em escala

Para 6.000 Pods, sidecar mode pode implicar até 6.000 proxies adicionais.

Analise:

- CPU por proxy;
- memória por proxy;
- conexões simultâneas;
- taxa de requisições;
- volume de spans;
- latência p50, p95 e p99;
- tempo de rollout;
- pressão sobre o control plane;
- impacto de upgrades;
- cardinalidade de tags;
- sampling.

### Estratégias de mitigação

- habilitar mesh apenas em namespaces necessários;
- definir requests/limits para `istio-proxy`;
- reduzir sampling;
- evitar tags de alta cardinalidade;
- padronizar labels de serviço;
- usar revision-based upgrades;
- realizar rollout progressivo;
- monitorar o próprio Envoy;
- considerar Istio Ambient quando o objetivo arquitetural justificar outro modelo de data plane.

## 15. Critério de sucesso

O laboratório está concluído quando:

- o namespace injeta Envoy automaticamente;
- cada Pod possui `istio-proxy`;
- chamadas entre workloads aparecem no Tempo;
- o Grafana consegue abrir os traces;
- erros HTTP aparecem nos spans;
- você entende que esses spans descrevem a comunicação observada pelo proxy, não a execução interna da aplicação.

## 16. Limpeza

```bash
kubectl delete namespace envoy-demo

helm uninstall istiod -n istio-system
helm uninstall istio-base -n istio-system
kubectl delete namespace istio-system
```

## 17. Referências oficiais

- Istio — Helm installation: https://istio.io/latest/docs/setup/install/helm/
- Istio — Sidecar injection: https://istio.io/latest/docs/setup/additional-setup/sidecar-injection/
- Istio — Distributed tracing: https://istio.io/latest/docs/tasks/observability/distributed-tracing/
- Istio — OpenTelemetry provider: https://istio.io/latest/docs/tasks/observability/distributed-tracing/opentelemetry/
- Istio — Telemetry API: https://istio.io/latest/docs/tasks/observability/distributed-tracing/telemetry-api/
- Istio — Performance and scalability: https://istio.io/latest/docs/ops/deployment/performance-and-scalability/
