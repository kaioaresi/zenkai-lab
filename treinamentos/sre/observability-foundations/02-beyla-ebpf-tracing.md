# Laboratório 2 — Auto-instrumentação com Grafana Beyla e eBPF

## 1. Objetivo

Este laboratório demonstra como capturar métricas RED e traces de aplicações Kubernetes sem:

- alterar o código;
- alterar a imagem;
- adicionar SDK;
- adicionar sidecar em cada Pod.

O Grafana Beyla usa **eBPF**, um mecanismo do kernel Linux, para observar processos e comunicação de rede. No Kubernetes, a topologia recomendada para cobertura do cluster é um **DaemonSet**, normalmente uma instância por node.

```text
Node Kubernetes
|
+-- Pod aplicação A
+-- Pod aplicação B
+-- Pod aplicação C
|
+-- Beyla DaemonSet
       |
       | OTLP traces
       v
   Grafana Alloy
       |
       v
   Grafana Tempo
       |
       v
     Grafana
```

Beyla também pode exportar métricas RED:

- Rate;
- Errors;
- Duration.

Essas métricas podem seguir por OTLP ou ser expostas em formato Prometheus.

## 2. O que é eBPF

eBPF não é protocolo.

É uma tecnologia do kernel Linux que permite carregar programas verificados e restritos no kernel para observar e processar eventos do sistema com baixo overhead relativo.

Entre os eventos observáveis estão:

- chamadas de rede;
- sockets;
- syscalls;
- processos;
- interfaces de rede;
- eventos de kernel;
- tráfego entre processos e containers.

O Beyla usa eBPF para transformar parte desses eventos em telemetria de aplicação.

## 3. O que esta solução entrega

Beyla consegue fornecer, dependendo da linguagem, protocolo, kernel e configuração:

- spans de transações HTTP/HTTPS;
- spans de gRPC em cenários suportados;
- latência;
- taxa de requisições;
- erros;
- origem e destino;
- metadados Kubernetes;
- métricas RED;
- service graph;
- traces sem alteração no código.

Ele não substitui completamente instrumentação OpenTelemetry no código.

Beyla normalmente não conhece:

- regra de negócio;
- ID de pedido;
- valor da transação;
- etapa interna específica;
- função executada;
- motivo semântico de uma falha;
- atributos customizados da aplicação;
- detalhes que não possam ser inferidos do processo ou da rede.

## 4. Quando usar

Use Beyla quando você precisa:

- cobertura rápida;
- zero-code instrumentation;
- evitar sidecars;
- instrumentar aplicações legadas;
- obter baseline de observabilidade;
- cobrir muitos Pods com agentes por node;
- descobrir dependências HTTP;
- gerar métricas RED automaticamente.

Combine com OpenTelemetry SDK ou auto-instrumentação nos serviços mais críticos quando precisar de profundidade interna e contexto de negócio.

## 5. Prós e contras

### Vantagens

- Sem mudança na aplicação.
- Sem alteração da imagem.
- Sem sidecar por Pod.
- Um DaemonSet por node.
- Boa cobertura horizontal.
- Funciona em ambientes heterogêneos.
- Gera traces e métricas RED.
- Integração nativa com OTLP, Alloy, Tempo e Prometheus.
- Onboarding pode ser feito por labels, namespaces, portas ou executáveis.

### Desvantagens

- Exige Linux e suporte adequado do kernel.
- Exige acesso privilegiado ou capabilities elevadas.
- Pode ser bloqueado por políticas de segurança.
- A profundidade é menor que instrumentação no código.
- Protocolos e runtimes possuem níveis diferentes de suporte.
- Tráfego criptografado e particularidades de TLS podem reduzir a visibilidade.
- Algumas formas de propagação distribuída têm requisitos adicionais.
- Debug de eBPF é mais especializado.
- Kind adiciona uma camada de containerização aos nodes.

## 6. Atenção específica ao Kind

Em Kind, cada node Kubernetes é um container Docker que compartilha o kernel Linux do host.

Consequências:

- Em Linux nativo, o laboratório tende a ser mais previsível.
- Docker Desktop adiciona uma VM Linux intermediária.
- macOS e Windows não executam eBPF nativamente no kernel do host; o experimento ocorre no kernel Linux da VM.
- Recursos, mounts e capabilities podem variar.
- Falhas podem ocorrer por incompatibilidade do kernel, ausência de BTF, cgroup, tracefs ou bloqueios de segurança.

Antes de usar Kind para validar comportamento de produção, confirme o mesmo laboratório em um cluster Linux real ou VM Linux.

## 7. Pré-requisitos

- Docker;
- Kind;
- kubectl;
- Helm;
- cluster Linux compatível;
- Alloy com receiver OTLP;
- Tempo;
- Grafana.

## 8. Criar o cluster Kind

Crie `kind-config.yaml`:

```yaml
kind: Cluster
apiVersion: kind.x-k8s.io/v1alpha4
nodes:
  - role: control-plane
  - role: worker
  - role: worker
```

```bash
kind create cluster --name beyla-lab --config kind-config.yaml
kubectl get nodes -o wide
```

Inspecione o kernel dentro de um node:

```bash
docker exec beyla-lab-worker uname -a
docker exec beyla-lab-worker mount | grep -E 'cgroup|tracefs|debugfs'
```

## 9. Preparar o Alloy

O Beyla enviará traces ao Alloy por OTLP HTTP neste laboratório:

```text
http://alloy.observability.svc.cluster.local:4318
```

Configuração Alloy mínima:

```hcl
otelcol.receiver.otlp "beyla" {
  grpc {
    endpoint = "0.0.0.0:4317"
  }

  http {
    endpoint = "0.0.0.0:4318"
  }

  output {
    traces  = [otelcol.processor.batch.default.input]
    metrics = [otelcol.processor.batch.default.input]
  }
}

otelcol.processor.batch "default" {
  output {
    traces  = [otelcol.exporter.otlp.tempo.input]
    metrics = [prometheus.exporter.default.input]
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

prometheus.exporter "default" {
  forward_to = [prometheus.remote_write.default.receiver]
}

prometheus.remote_write "default" {
  endpoint {
    url = "http://prometheus-operated.observability.svc.cluster.local:9090/api/v1/write"
  }
}
```

> Caso seu Prometheus não aceite remote write, exponha as métricas do Beyla em `/metrics` e use scraping/ServiceMonitor.

Confirme o Service:

```bash
kubectl get svc -n observability alloy
kubectl get endpoints -n observability alloy
```

## 10. Implantar uma aplicação de teste

Crie `demo-app.yaml`:

```yaml
apiVersion: v1
kind: Namespace
metadata:
  name: beyla-demo
  labels:
    platform.io/observability: enabled
---
apiVersion: apps/v1
kind: Deployment
metadata:
  name: httpbin
  namespace: beyla-demo
spec:
  replicas: 3
  selector:
    matchLabels:
      app: httpbin
  template:
    metadata:
      labels:
        app: httpbin
        app.kubernetes.io/name: httpbin
        app.kubernetes.io/version: v1
        platform.io/observability: enabled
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
  namespace: beyla-demo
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
  namespace: beyla-demo
spec:
  replicas: 1
  selector:
    matchLabels:
      app: curl
  template:
    metadata:
      labels:
        app: curl
    spec:
      containers:
        - name: curl
          image: curlimages/curl:8.12.1
          command: ["sh", "-c", "sleep infinity"]
```

```bash
kubectl apply -f demo-app.yaml
kubectl wait --for=condition=available deployment/httpbin \
  -n beyla-demo --timeout=180s
```

## 11. Instalar o Beyla com Helm

Adicione o repositório:

```bash
helm repo add grafana https://grafana.github.io/helm-charts
helm repo update
```

Antes de customizar, inspecione os valores da versão instalada:

```bash
helm show values grafana/beyla > beyla-default-values.yaml
helm search repo grafana/beyla --versions | head
```

Crie `beyla-values.yaml`:

```yaml
config:
  data:
    discovery:
      instrument:
        - k8s_namespace: beyla-demo

    attributes:
      kubernetes:
        enable: true

    routes:
      unmatched: heuristic

    otel_traces_export:
      endpoint: http://alloy.observability.svc.cluster.local:4318

    otel_metrics_export:
      endpoint: http://alloy.observability.svc.cluster.local:4318
      features:
        - application
        - application_span
        - application_service_graph

env:
  OTEL_EXPORTER_OTLP_PROTOCOL: http/protobuf
  OTEL_SERVICE_NAME: beyla

service:
  enabled: true

serviceMonitor:
  enabled: false
```

Instale:

```bash
helm upgrade --install beyla grafana/beyla \
  --namespace beyla \
  --create-namespace \
  --values beyla-values.yaml \
  --wait
```

Valide:

```bash
kubectl get daemonset -n beyla
kubectl get pods -n beyla -o wide
kubectl logs -n beyla -l app.kubernetes.io/name=beyla --tail=200
```

A quantidade esperada de Pods do Beyla é aproximadamente a quantidade de nodes elegíveis:

```bash
kubectl get nodes --no-headers | wc -l
kubectl get pods -n beyla --no-headers | wc -l
```

## 12. Alternativa: Beyla embutido no Grafana Alloy

O Alloy possui o componente `beyla.ebpf`. Nessa topologia, o próprio Alloy roda como DaemonSet e executa a instrumentação eBPF.

Macroarquitetura:

```text
Aplicações
    |
    v
Alloy DaemonSet
  ├── beyla.ebpf
  ├── processamento OTLP
  ├── logs
  └── exportação
       ├── Tempo
       ├── Loki
       └── Prometheus
```

Essa opção reduz o número de agentes, mas aumenta o acoplamento das funções no mesmo DaemonSet e exige capabilities elevadas no Alloy.

Para laboratório, o chart standalone do Beyla facilita separar problemas:

- problema de instrumentação eBPF;
- problema de transporte OTLP;
- problema do Alloy;
- problema do Tempo.

Após validar, consolide no Alloy quando fizer sentido.

## 13. Gerar tráfego

```bash
CURL_POD=$(kubectl get pod -n beyla-demo -l app=curl -o jsonpath='{.items[0].metadata.name}')

kubectl exec -n beyla-demo "$CURL_POD" -- \
  sh -c 'for i in $(seq 1 100); do curl -s http://httpbin/status/200 >/dev/null; done'

kubectl exec -n beyla-demo "$CURL_POD" -- \
  sh -c 'for i in $(seq 1 20); do curl -s http://httpbin/status/500 >/dev/null; done'

kubectl exec -n beyla-demo "$CURL_POD" -- \
  sh -c 'for i in $(seq 1 20); do curl -s http://httpbin/delay/1 >/dev/null; done'
```

## 14. Validar telemetria

### Logs do Beyla

```bash
kubectl logs -n beyla \
  -l app.kubernetes.io/name=beyla \
  --tail=300
```

Procure por:

- processos descobertos;
- serviços instrumentados;
- probes anexadas;
- falhas de capability;
- falhas ao montar cgroup/tracefs;
- erros de exportação OTLP.

### Logs do Alloy

```bash
kubectl logs -n observability \
  -l app.kubernetes.io/name=alloy \
  --tail=300
```

### Tempo

No Grafana:

1. Abra **Explore**.
2. Selecione **Tempo**.
3. Faça busca por traces recentes.
4. Filtre por namespace ou serviço.
5. Verifique duração, status e pares cliente/servidor.

### Prometheus

Exemplos de famílias de métricas podem variar conforme a versão e o modo de exportação. Procure inicialmente por:

```promql
{__name__=~".*http.*duration.*"}
```

```promql
{__name__=~".*request.*"}
```

```promql
{__name__=~".*service.*graph.*"}
```

Depois identifique os nomes exatos em **Status → TSDB** ou no autocomplete do Grafana.

## 15. Controle de escopo

Não instrumente todos os namespaces imediatamente.

Comece com seleção explícita:

```yaml
discovery:
  instrument:
    - k8s_namespace: payments
    - k8s_namespace: orders
```

Outros critérios possíveis, conforme a versão:

- namespace;
- Pod label;
- Deployment;
- porta;
- executable path;
- container;
- nome do serviço.

Estratégia recomendada:

```text
Fase 1: 3 aplicações
Fase 2: 20 aplicações
Fase 3: 10% do cluster
Fase 4: serviços críticos
Fase 5: cobertura ampliada
```

## 16. Segurança

eBPF exige acesso sensível ao host.

Controles mínimos:

- ServiceAccount exclusivo;
- RBAC mínimo;
- nodes dedicados no laboratório, quando possível;
- NetworkPolicy para restringir saída ao Alloy;
- imagens fixadas por versão ou digest;
- revisão de capabilities;
- proibição de endpoint OTLP público;
- separação entre Alloy privilegiado para eBPF e Alloy sem privilégio para outros sinais;
- auditoria de mudanças;
- monitoramento do agente.

Para traces distribuídos em nível de rede, a documentação do Beyla pode exigir:

- DaemonSet;
- `hostNetwork: true`;
- mount de `/sys/fs/cgroup`;
- mount de `/sys/kernel/tracing`;
- `CAP_NET_ADMIN`.

Valide os requisitos da versão do chart antes de aplicar em produção.

## 17. Gargalos em escala

Para milhares de Pods, o número de agentes não cresce diretamente com o número de Pods, mas o volume de eventos por node cresce.

Monitore:

- CPU do Beyla por node;
- memória;
- spans por segundo;
- métricas por segundo;
- fila de exportação;
- spans descartados;
- cardinalidade;
- tráfego OTLP;
- carga do Alloy;
- ingestão e compactação do Tempo;
- tamanho de retenção;
- impacto do sampling.

### Risco de cardinalidade

Evite transformar em labels:

- `trace_id`;
- `request_id`;
- user ID;
- order ID;
- URL completa com parâmetros;
- endereço IP efêmero;
- mensagens de erro completas.

Use route templates como:

```text
/orders/{order_id}
```

em vez de:

```text
/orders/73913482
```

## 18. Estratégia para produção

Uma abordagem equilibrada:

```text
Cobertura horizontal:
Beyla/eBPF em namespaces selecionados

Profundidade técnica:
OpenTelemetry auto-instrumentation nos serviços críticos

Contexto de negócio:
OpenTelemetry SDK no código para transações essenciais
```

Exemplo:

```text
6.000 Pods
├── 6.000 elegíveis para métricas RED
├── 2.000 cobertos inicialmente por Beyla
├── 300 com auto-instrumentação OpenTelemetry
└── 50 com instrumentação manual de negócio
```

## 19. Comparação com Envoy

| Critério | Envoy sidecar | Beyla/eBPF |
|---|---|---|
| Unidade de implantação | Um proxy por Pod | Um agente por node |
| Mudança no código | Não | Não |
| Mudança na imagem | Não | Não |
| Alteração no Pod | Sim, sidecar | Não |
| Posição | Caminho de rede do Pod | Kernel/node |
| Tracing de rede | Sim | Sim |
| Métricas RED | Sim | Sim |
| Service mesh | Sim | Não |
| mTLS e traffic policy | Sim | Não |
| Contexto interno | Limitado | Limitado |
| Privilégio no host | Normalmente não como eBPF | Sim/capabilities |
| Custo acumulado por Pod | Maior | Menor |
| Dependência de kernel | Menor | Maior |
| Adequação a milhares de Pods | Possível, mas cara | Geralmente mais eficiente |

## 20. Critério de sucesso

O laboratório está concluído quando:

- há um Pod Beyla por node;
- a imagem da aplicação não foi alterada;
- a aplicação não recebeu sidecar;
- o Beyla descobre os processos;
- o Alloy recebe OTLP;
- o Tempo armazena traces;
- o Grafana consulta os traces;
- o Prometheus recebe ou raspa métricas RED;
- você consegue demonstrar claramente as limitações da instrumentação inferida.

## 21. Troubleshooting rápido

### Beyla não inicia

```bash
kubectl describe pod -n beyla
kubectl logs -n beyla -l app.kubernetes.io/name=beyla
```

Verifique:

- capabilities;
- Pod Security Admission;
- mounts do host;
- kernel;
- cgroup;
- BTF;
- arquitetura da imagem.

### Nenhuma aplicação é descoberta

Verifique:

- namespace no selector;
- labels;
- porta em uso;
- protocolo;
- logs de discovery;
- processo realmente recebendo tráfego.

### Spans não chegam ao Tempo

Teste em sequência:

```text
Beyla → Alloy → Tempo → Grafana
```

Valide:

```bash
kubectl get endpoints -n observability alloy
kubectl logs -n beyla -l app.kubernetes.io/name=beyla
kubectl logs -n observability -l app.kubernetes.io/name=alloy
kubectl logs -n observability -l app.kubernetes.io/name=tempo
```

### Kind bloqueia eBPF

Reproduza em:

- VM Linux;
- cluster K3s local;
- Minikube com driver adequado;
- cluster Kubernetes Linux dedicado.

## 22. Limpeza

```bash
helm uninstall beyla -n beyla
kubectl delete namespace beyla
kubectl delete namespace beyla-demo
```

## 23. Referências oficiais

- Grafana Beyla: https://grafana.com/docs/beyla/latest/
- Beyla Helm chart: https://grafana.com/docs/beyla/latest/setup/kubernetes-helm/
- Beyla with Alloy Helm: https://grafana.com/docs/beyla/latest/setup/helm-alloy/
- Beyla distributed traces: https://grafana.com/docs/beyla/latest/distributed-traces/
- Beyla instrumentation control: https://grafana.com/docs/beyla/latest/configure/controlling-instrumentation/
- Alloy `beyla.ebpf`: https://grafana.com/docs/alloy/latest/reference/components/beyla/beyla.ebpf/
- Alloy Kubernetes permissions: https://grafana.com/docs/alloy/latest/access_permissions/kubernetes/
- Alloy Kubernetes installation: https://grafana.com/docs/alloy/latest/set-up/install/kubernetes/
- Tempo tracing setup: https://grafana.com/docs/tempo/latest/set-up-for-tracing/
