# Fase 11 — O Engenheiro de Plataforma

> **Nivel:** Mestre+ | **Exercicios:** 21 | **Labs:** 7 | **Projeto Integrador:** Platform Toolkit

> **Pergunta Gatilho:** "Docker, Kubernetes, Terraform, Prometheus — todos escritos em Go. E se voce pudesse criar ferramentas desse calibre?"

## Filosofia

Imagine que voce e o arquiteto de um **aeroporto**. Os passageiros (desenvolvedores) so querem embarcar e desembarcar (fazer deploy e rodar codigo). Mas para isso funcionar, alguem precisa construir as pistas, os terminais, os sistemas de radar, a torre de controle e a logistica de bagagem. **Voce e essa pessoa.** O Engenheiro de Plataforma constroi a plataforma onde os outros codificam.

Go nasceu dentro do Google justamente para resolver problemas de infraestrutura em larga escala. Nao e coincidencia que as ferramentas que definiram a era cloud-native sao todas escritas em Go:

- **Docker** — container runtime
- **Kubernetes** — orquestracao de containers
- **Terraform** — infraestrutura como codigo
- **Prometheus** — monitoramento e alertas
- **etcd** — banco de dados distribuido
- **Consul, Vault, Nomad** — stack HashiCorp

Nesta fase, voce vai aprender a estender essas ferramentas e criar as suas proprias.

## Pre-requisitos

| Requisito | Descricao |
|-----------|-----------|
| Fases 00-10 | Todo o conteudo anterior do Go Mastery |
| Cluster Kubernetes | minikube, kind ou k3d instalado e funcionando |
| Terraform | >= 1.5 instalado |
| kubectl | Configurado e apontando para o cluster local |
| Docker | Para build de imagens e testes locais |

## Metodologia

| Componente | Peso | Descricao |
|------------|------|-----------|
| Teoria | 20% | Conceitos com analogias Feynman |
| Labs guiados | 30% | Code-along passo a passo |
| Exercicios | 30% | Desafios progressivos (Facil → Dificil) |
| Projeto integrador | 20% | Platform Toolkit completo |

---

## Modulo 1 — Kubernetes client-go

> **Analogia:** client-go e como ser o `kubectl`, mas com superpoderes. O kubectl e um canivete suico — resolve muita coisa, mas so faz o que o menu permite. Com client-go, voce tem acesso a **oficina inteira** — pode criar ferramentas personalizadas, automatizar fluxos complexos, e reagir a eventos em tempo real.

### Conceitos Fundamentais

#### Autenticacao: In-Cluster vs Kubeconfig

Quando sua aplicacao roda **dentro** do cluster (como um Pod), ela usa automaticamente o ServiceAccount montado em `/var/run/secrets/kubernetes.io/serviceaccount/`. Quando roda **fora** (sua maquina), ela usa o `~/.kube/config`.

```go
import (
    "k8s.io/client-go/kubernetes"
    "k8s.io/client-go/rest"
    "k8s.io/client-go/tools/clientcmd"
    "os"
    "path/filepath"
)

// buildConfig detecta automaticamente o ambiente
func buildConfig() (*rest.Config, error) {
    // Tenta in-cluster primeiro (roda dentro do K8s)
    config, err := rest.InClusterConfig()
    if err == nil {
        return config, nil
    }

    // Fallback: kubeconfig local
    home, _ := os.UserHomeDir()
    kubeconfig := filepath.Join(home, ".kube", "config")
    return clientcmd.BuildConfigFromFlags("", kubeconfig)
}
```

#### Clientset e Typed Clients

O `clientset` e o ponto de entrada para todas as APIs do Kubernetes. Cada grupo de API (core/v1, apps/v1, batch/v1) tem seu proprio **typed client**.

```go
clientset, err := kubernetes.NewForConfig(config)
if err != nil {
    log.Fatal(err)
}

// CoreV1 — Pods, Services, ConfigMaps, Secrets, Namespaces
pods, err := clientset.CoreV1().Pods("default").List(ctx, metav1.ListOptions{})

// AppsV1 — Deployments, StatefulSets, DaemonSets
deploys, err := clientset.AppsV1().Deployments("default").List(ctx, metav1.ListOptions{})

// BatchV1 — Jobs, CronJobs
jobs, err := clientset.BatchV1().Jobs("default").List(ctx, metav1.ListOptions{})
```

#### Informers e Cache

Fazer polling constante na API do Kubernetes e ineficiente e caro. **Informers** resolvem isso mantendo um cache local sincronizado via watch.

```go
import (
    "k8s.io/client-go/informers"
    "k8s.io/client-go/tools/cache"
    "time"
)

// SharedInformerFactory cria informers para todos os recursos
factory := informers.NewSharedInformerFactory(clientset, 30*time.Second)

// Informer especifico para Pods
podInformer := factory.Core().V1().Pods().Informer()

// Registrar handlers para eventos
podInformer.AddEventHandler(cache.ResourceEventHandlerFuncs{
    AddFunc: func(obj interface{}) {
        pod := obj.(*corev1.Pod)
        fmt.Printf("Pod criado: %s/%s\n", pod.Namespace, pod.Name)
    },
    UpdateFunc: func(oldObj, newObj interface{}) {
        pod := newObj.(*corev1.Pod)
        fmt.Printf("Pod atualizado: %s/%s\n", pod.Namespace, pod.Name)
    },
    DeleteFunc: func(obj interface{}) {
        pod := obj.(*corev1.Pod)
        fmt.Printf("Pod removido: %s/%s\n", pod.Namespace, pod.Name)
    },
})

// Iniciar todos os informers
factory.Start(stopCh)
factory.WaitForCacheSync(stopCh)
```

#### Label e Field Selectors

```go
// Label selector — filtra por labels dos recursos
opts := metav1.ListOptions{
    LabelSelector: "app=minha-api,env=production",
}

// Field selector — filtra por campos do objeto
opts = metav1.ListOptions{
    FieldSelector: "status.phase=Running",
}
```

> **Na pratica:** Ferramentas como o `kubecost`, `kube-state-metrics` e o proprio `kubectl` usam client-go internamente. Quando voce cria um CLI que interage com K8s, voce esta usando a mesma base.

**Lab:** `lab_00_client_go.go` | **Exercicios:** `ex_01`, `ex_02`, `ex_03`

---

## Modulo 2 — Custom Kubernetes Operator

> **Analogia:** Um operator e como um SRE que nunca dorme — ele observa, decide e age automaticamente. Imagine que voce contratou um funcionario que conhece TODAS as regras operacionais do seu sistema. Ele fica olhando o cluster 24/7: "O banco caiu? Eu restauro. Precisa escalar? Eu escalo. Tem certificado expirando? Eu renovo." Isso e um operator.

### Conceitos Fundamentais

#### O que e um Operator?

Um Operator e um controlador customizado que estende o Kubernetes para gerenciar aplicacoes complexas. Ele segue o **principio de reconciliacao**: compara o estado desejado com o estado atual e age para convergir os dois.

```
Estado Desejado (spec)  →  Reconciliation Loop  →  Estado Atual (status)
         ↑                        ↓
         └── Cria/Atualiza/Deleta recursos ──┘
```

#### CRDs — Custom Resource Definitions

CRDs permitem criar seus proprios tipos de recurso no Kubernetes:

```go
// Definicao do tipo customizado
type Database struct {
    metav1.TypeMeta   `json:",inline"`
    metav1.ObjectMeta `json:"metadata,omitempty"`

    Spec   DatabaseSpec   `json:"spec,omitempty"`
    Status DatabaseStatus `json:"status,omitempty"`
}

type DatabaseSpec struct {
    Engine   string `json:"engine"`   // postgres, mysql, redis
    Version  string `json:"version"`  // 16, 8.0, 7.2
    Replicas int32  `json:"replicas"` // numero de replicas
    Storage  string `json:"storage"`  // 10Gi, 50Gi
}

type DatabaseStatus struct {
    Phase      string `json:"phase"`      // Pending, Running, Failed
    Ready      bool   `json:"ready"`
    Endpoint   string `json:"endpoint"`
    Conditions []metav1.Condition `json:"conditions,omitempty"`
}
```

#### Controller-Runtime e Reconciliation Loop

```go
import (
    ctrl "sigs.k8s.io/controller-runtime"
    "sigs.k8s.io/controller-runtime/pkg/client"
    "sigs.k8s.io/controller-runtime/pkg/reconcile"
)

type DatabaseReconciler struct {
    client.Client
    Scheme *runtime.Scheme
}

// Reconcile e chamado toda vez que o estado muda
func (r *DatabaseReconciler) Reconcile(ctx context.Context, req reconcile.Request) (reconcile.Result, error) {
    log := ctrl.LoggerFrom(ctx)

    // 1. Buscar o recurso
    var db Database
    if err := r.Get(ctx, req.NamespacedName, &db); err != nil {
        return reconcile.Result{}, client.IgnoreNotFound(err)
    }

    // 2. Verificar se esta sendo deletado (finalizer)
    if !db.DeletionTimestamp.IsZero() {
        return r.handleDeletion(ctx, &db)
    }

    // 3. Reconciliar — garantir que o estado atual == estado desejado
    log.Info("Reconciliando database", "name", db.Name, "engine", db.Spec.Engine)

    // 4. Criar/atualizar recursos dependentes (StatefulSet, Service, etc.)
    if err := r.ensureStatefulSet(ctx, &db); err != nil {
        return reconcile.Result{}, err
    }

    // 5. Atualizar status
    db.Status.Phase = "Running"
    db.Status.Ready = true
    if err := r.Status().Update(ctx, &db); err != nil {
        return reconcile.Result{}, err
    }

    return reconcile.Result{RequeueAfter: 30 * time.Second}, nil
}
```

#### Manager, Scheme e Setup

```go
func main() {
    // Manager gerencia todos os controllers
    mgr, err := ctrl.NewManager(ctrl.GetConfigOrDie(), ctrl.Options{
        Scheme: scheme,
        Port:   9443,
    })
    if err != nil {
        log.Fatal(err)
    }

    // Registrar o reconciler
    if err := ctrl.NewControllerManagedBy(mgr).
        For(&Database{}).                    // Recurso principal
        Owns(&appsv1.StatefulSet{}).         // Recursos filhos
        Owns(&corev1.Service{}).
        WithEventFilter(predicate.GenerationChangedPredicate{}). // Filtrar eventos
        Complete(&DatabaseReconciler{
            Client: mgr.GetClient(),
            Scheme: mgr.GetScheme(),
        }); err != nil {
        log.Fatal(err)
    }

    // Iniciar o manager (bloqueia)
    if err := mgr.Start(ctrl.SetupSignalHandler()); err != nil {
        log.Fatal(err)
    }
}
```

#### Finalizers e Owner References

```go
// Finalizer impede a delecao ate que a limpeza seja feita
const finalizerName = "database.example.com/finalizer"

func (r *DatabaseReconciler) handleDeletion(ctx context.Context, db *Database) (reconcile.Result, error) {
    if controllerutil.ContainsFinalizer(db, finalizerName) {
        // Fazer cleanup (ex: deletar backup, remover DNS)
        if err := r.cleanupResources(ctx, db); err != nil {
            return reconcile.Result{}, err
        }
        // Remover finalizer para permitir delecao
        controllerutil.RemoveFinalizer(db, finalizerName)
        if err := r.Update(ctx, db); err != nil {
            return reconcile.Result{}, err
        }
    }
    return reconcile.Result{}, nil
}

// Owner Reference vincula recursos filhos ao pai
func (r *DatabaseReconciler) ensureStatefulSet(ctx context.Context, db *Database) error {
    sts := &appsv1.StatefulSet{
        ObjectMeta: metav1.ObjectMeta{
            Name:      db.Name,
            Namespace: db.Namespace,
        },
    }
    // SetControllerReference faz o GC automatico
    ctrl.SetControllerReference(db, sts, r.Scheme)
    // ...
    return nil
}
```

> **Na pratica:** Operators reais incluem o Prometheus Operator, cert-manager, ArgoCD, e Crossplane. Todos seguem esse padrao de reconciliacao.

**Lab:** `lab_01_operator.go` | **Exercicios:** `ex_04`, `ex_05`, `ex_06`

---

## Modulo 3 — Terraform Provider SDK

> **Analogia:** Um Terraform provider e um tradutor — traduz HCL declarativo em chamadas de API imperativas. Voce escreve "quero um servidor com 4 CPUs" e o provider traduz isso em: `POST /api/servers { "cpus": 4 }`. O provider e a ponte entre o mundo declarativo do Terraform e o mundo imperativo das APIs.

### Conceitos Fundamentais

#### Plugin Framework

O Terraform Plugin Framework (v2) e a forma moderna de criar providers. Cada provider define **resources** (CRUD) e **data sources** (read-only).

```go
import (
    "github.com/hashicorp/terraform-plugin-framework/provider"
    "github.com/hashicorp/terraform-plugin-framework/resource"
    "github.com/hashicorp/terraform-plugin-framework/datasource"
)

// Provider principal
type MyProvider struct {
    version string
}

func (p *MyProvider) Metadata(_ context.Context, _ provider.MetadataRequest, resp *provider.MetadataResponse) {
    resp.TypeName = "mycloud"
    resp.Version = p.version
}

func (p *MyProvider) Schema(_ context.Context, _ provider.SchemaRequest, resp *provider.SchemaResponse) {
    resp.Schema = schema.Schema{
        Attributes: map[string]schema.Attribute{
            "api_key": schema.StringAttribute{
                Required:  true,
                Sensitive: true,
            },
            "endpoint": schema.StringAttribute{
                Optional: true,
                Computed: true,
            },
        },
    }
}

func (p *MyProvider) Resources(_ context.Context) []func() resource.Resource {
    return []func() resource.Resource{
        NewServerResource,
        NewDatabaseResource,
    }
}

func (p *MyProvider) DataSources(_ context.Context) []func() datasource.DataSource {
    return []func() datasource.DataSource{
        NewImageDataSource,
    }
}
```

#### Ciclo de Vida CRUD de um Resource

```go
type ServerResource struct {
    client *api.Client
}

type ServerModel struct {
    ID     types.String `tfsdk:"id"`
    Name   types.String `tfsdk:"name"`
    CPUs   types.Int64  `tfsdk:"cpus"`
    Memory types.Int64  `tfsdk:"memory"`
    Status types.String `tfsdk:"status"`
}

// Create — terraform apply (recurso novo)
func (r *ServerResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
    var plan ServerModel
    diags := req.Plan.Get(ctx, &plan)
    resp.Diagnostics.Append(diags...)

    // Chamar API para criar o servidor
    server, err := r.client.CreateServer(api.CreateServerRequest{
        Name:   plan.Name.ValueString(),
        CPUs:   int(plan.CPUs.ValueInt64()),
        Memory: int(plan.Memory.ValueInt64()),
    })
    if err != nil {
        resp.Diagnostics.AddError("Erro ao criar servidor", err.Error())
        return
    }

    // Mapear resposta para o state
    plan.ID = types.StringValue(server.ID)
    plan.Status = types.StringValue(server.Status)
    resp.State.Set(ctx, plan)
}

// Read — terraform plan (sincronizar state)
func (r *ServerResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
    var state ServerModel
    req.State.Get(ctx, &state)

    server, err := r.client.GetServer(state.ID.ValueString())
    if err != nil {
        resp.State.RemoveResource(ctx) // Recurso nao existe mais
        return
    }

    state.Name = types.StringValue(server.Name)
    state.Status = types.StringValue(server.Status)
    resp.State.Set(ctx, state)
}

// Update — terraform apply (recurso existente com mudancas)
func (r *ServerResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
    var plan ServerModel
    req.Plan.Get(ctx, &plan)

    _, err := r.client.UpdateServer(plan.ID.ValueString(), api.UpdateServerRequest{
        Name: plan.Name.ValueString(),
        CPUs: int(plan.CPUs.ValueInt64()),
    })
    if err != nil {
        resp.Diagnostics.AddError("Erro ao atualizar", err.Error())
        return
    }

    resp.State.Set(ctx, plan)
}

// Delete — terraform destroy
func (r *ServerResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
    var state ServerModel
    req.State.Get(ctx, &state)

    err := r.client.DeleteServer(state.ID.ValueString())
    if err != nil {
        resp.Diagnostics.AddError("Erro ao deletar", err.Error())
    }
}
```

#### Acceptance Tests

```go
func TestAccServerResource(t *testing.T) {
    resource.Test(t, resource.TestCase{
        ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
        Steps: []resource.TestStep{
            {
                Config: `
                    resource "mycloud_server" "test" {
                        name   = "test-server"
                        cpus   = 2
                        memory = 4096
                    }
                `,
                Check: resource.ComposeTestCheckFunc(
                    resource.TestCheckResourceAttr("mycloud_server.test", "name", "test-server"),
                    resource.TestCheckResourceAttr("mycloud_server.test", "cpus", "2"),
                ),
            },
        },
    })
}
```

> **Na pratica:** Providers oficiais como AWS, GCP, Azure e Cloudflare seguem exatamente esse padrao. A comunidade mantem centenas de providers no Terraform Registry.

**Lab:** `lab_02_terraform.go` | **Exercicios:** `ex_07`, `ex_08`, `ex_09`

---

## Modulo 4 — Prometheus Instrumentation

> **Analogia:** Prometheus e como um medico que faz check-up periodico — ele **vem ate voce** e pergunta como voce esta. Diferente de outros sistemas onde a aplicacao envia metricas (push), no Prometheus a aplicacao **expoe** metricas e o Prometheus **coleta** (pull/scrape). E como ter um termometro, um oximetro e um medidor de pressao sempre visiveis no painel.

### Conceitos Fundamentais

#### Tipos de Metricas

| Tipo | Descricao | Exemplo |
|------|-----------|---------|
| **Counter** | So sobe, nunca desce | Total de requests, erros |
| **Gauge** | Sobe e desce | Temperatura, goroutines ativas |
| **Histogram** | Distribuicao de valores em buckets | Latencia de requests |
| **Summary** | Quantis calculados no cliente | Percentis de duracao |

#### client_golang Basico

```go
import (
    "github.com/prometheus/client_golang/prometheus"
    "github.com/prometheus/client_golang/prometheus/promhttp"
    "net/http"
)

// Definir metricas
var (
    httpRequestsTotal = prometheus.NewCounterVec(
        prometheus.CounterOpts{
            Name: "http_requests_total",
            Help: "Total de requests HTTP recebidos",
        },
        []string{"method", "path", "status"}, // variableLabels
    )

    httpRequestDuration = prometheus.NewHistogramVec(
        prometheus.HistogramOpts{
            Name:    "http_request_duration_seconds",
            Help:    "Duracao dos requests HTTP em segundos",
            Buckets: prometheus.DefBuckets, // .005, .01, .025, .05, .1, .25, .5, 1, 2.5, 5, 10
        },
        []string{"method", "path"},
    )

    activeConnections = prometheus.NewGauge(
        prometheus.GaugeOpts{
            Name: "active_connections",
            Help: "Numero de conexoes ativas no momento",
        },
    )
)

func init() {
    prometheus.MustRegister(httpRequestsTotal, httpRequestDuration, activeConnections)
}

func main() {
    // Middleware que instrumenta cada request
    http.Handle("/metrics", promhttp.Handler())
    http.Handle("/api/", instrumentHandler(apiHandler))
    http.ListenAndServe(":8080", nil)
}

func instrumentHandler(next http.HandlerFunc) http.Handler {
    return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
        timer := prometheus.NewTimer(httpRequestDuration.WithLabelValues(r.Method, r.URL.Path))
        defer timer.ObserveDuration()

        activeConnections.Inc()
        defer activeConnections.Dec()

        // Chamar handler real
        next(w, r)

        httpRequestsTotal.WithLabelValues(r.Method, r.URL.Path, "200").Inc()
    })
}
```

#### Custom Collector (Describe/Collect)

Para metricas que nao se encaixam nos tipos padrao ou que precisam ser coletadas sob demanda:

```go
type DatabaseCollector struct {
    db *sql.DB

    // Descritores das metricas
    connectionsActive *prometheus.Desc
    queryDuration     *prometheus.Desc
    tableRows         *prometheus.Desc
}

func NewDatabaseCollector(db *sql.DB) *DatabaseCollector {
    return &DatabaseCollector{
        db: db,
        connectionsActive: prometheus.NewDesc(
            "db_connections_active",
            "Numero de conexoes ativas no pool",
            nil, // sem variableLabels
            prometheus.Labels{"driver": "postgres"}, // constLabels
        ),
        queryDuration: prometheus.NewDesc(
            "db_query_duration_seconds",
            "Duracao das queries em segundos",
            []string{"query_type"}, // variableLabels
            nil,
        ),
        tableRows: prometheus.NewDesc(
            "db_table_rows_total",
            "Total de linhas por tabela",
            []string{"table"}, // variableLabels
            nil,
        ),
    }
}

// Describe envia os descritores das metricas
func (c *DatabaseCollector) Describe(ch chan<- *prometheus.Desc) {
    ch <- c.connectionsActive
    ch <- c.queryDuration
    ch <- c.tableRows
}

// Collect e chamado a cada scrape do Prometheus
func (c *DatabaseCollector) Collect(ch chan<- prometheus.Metric) {
    stats := c.db.Stats()
    ch <- prometheus.MustNewConstMetric(
        c.connectionsActive, prometheus.GaugeValue, float64(stats.InUse),
    )
    // ... coletar outras metricas sob demanda
}
```

#### constLabels vs variableLabels

- **constLabels**: Fixas por instancia do coletor. Ex: `driver="postgres"`. Nao mudam entre scrapes.
- **variableLabels**: Mudam por metrica. Ex: `method="GET"`, `path="/api/users"`. Definidas na chamada `WithLabelValues()`.

> **Na pratica:** Toda aplicacao Go em producao deveria expor metricas Prometheus. Ferramentas como Grafana consomem essas metricas para dashboards, e o Alertmanager dispara alertas baseado em regras PromQL.

**Lab:** `lab_03_prometheus.go` | **Exercicios:** `ex_10`, `ex_11`, `ex_12`

---

## Modulo 5 — Automacao de Infra (SSH)

> **Analogia:** SSH programatico e como ter um controle remoto universal para todos os seus servidores. Em vez de abrir um terminal, digitar `ssh user@server`, rodar comandos manualmente e copiar arquivos com `scp`, voce programa tudo isso em Go. E como a diferenca entre trocar canais na TV manualmente e programar uma automacao na smart home.

### Conceitos Fundamentais

#### Conexao e Autenticacao

```go
import (
    "golang.org/x/crypto/ssh"
    "os"
)

// Autenticacao por chave privada
func connectWithKey(host, user, keyPath string) (*ssh.Client, error) {
    key, err := os.ReadFile(keyPath)
    if err != nil {
        return nil, fmt.Errorf("erro ao ler chave: %w", err)
    }

    signer, err := ssh.ParsePrivateKey(key)
    if err != nil {
        return nil, fmt.Errorf("erro ao parsear chave: %w", err)
    }

    config := &ssh.ClientConfig{
        User: user,
        Auth: []ssh.AuthMethod{
            ssh.PublicKeys(signer),
        },
        HostKeyCallback: ssh.InsecureIgnoreHostKey(), // Em producao, use known_hosts!
        Timeout:         10 * time.Second,
    }

    return ssh.Dial("tcp", host+":22", config)
}

// Autenticacao por senha
func connectWithPassword(host, user, password string) (*ssh.Client, error) {
    config := &ssh.ClientConfig{
        User: user,
        Auth: []ssh.AuthMethod{
            ssh.Password(password),
        },
        HostKeyCallback: ssh.InsecureIgnoreHostKey(),
    }
    return ssh.Dial("tcp", host+":22", config)
}
```

#### Execucao de Comandos

```go
func runCommand(client *ssh.Client, cmd string) (string, error) {
    session, err := client.NewSession()
    if err != nil {
        return "", err
    }
    defer session.Close()

    // CombinedOutput captura stdout + stderr
    output, err := session.CombinedOutput(cmd)
    return string(output), err
}

// Execucao com streaming de output
func runCommandStreaming(client *ssh.Client, cmd string) error {
    session, err := client.NewSession()
    if err != nil {
        return err
    }
    defer session.Close()

    session.Stdout = os.Stdout
    session.Stderr = os.Stderr

    return session.Run(cmd)
}
```

#### SFTP — Transferencia de Arquivos

```go
import "github.com/pkg/sftp"

func uploadFile(client *ssh.Client, localPath, remotePath string) error {
    sftpClient, err := sftp.NewClient(client)
    if err != nil {
        return err
    }
    defer sftpClient.Close()

    // Abrir arquivo local
    srcFile, err := os.Open(localPath)
    if err != nil {
        return err
    }
    defer srcFile.Close()

    // Criar arquivo remoto
    dstFile, err := sftpClient.Create(remotePath)
    if err != nil {
        return err
    }
    defer dstFile.Close()

    // Copiar conteudo
    _, err = io.Copy(dstFile, srcFile)
    return err
}
```

#### Jump Hosts (Bastion)

```go
func connectViaBastion(bastionAddr, targetAddr, user, keyPath string) (*ssh.Client, error) {
    // Conectar ao bastion primeiro
    bastionClient, err := connectWithKey(bastionAddr, user, keyPath)
    if err != nil {
        return nil, fmt.Errorf("erro ao conectar no bastion: %w", err)
    }

    // Criar conexao TCP do bastion ate o alvo
    conn, err := bastionClient.Dial("tcp", targetAddr+":22")
    if err != nil {
        return nil, fmt.Errorf("erro ao criar tunel: %w", err)
    }

    // Estabelecer sessao SSH sobre a conexao tunelada
    key, _ := os.ReadFile(keyPath)
    signer, _ := ssh.ParsePrivateKey(key)

    ncc, chans, reqs, err := ssh.NewClientConn(conn, targetAddr, &ssh.ClientConfig{
        User:            user,
        Auth:            []ssh.AuthMethod{ssh.PublicKeys(signer)},
        HostKeyCallback: ssh.InsecureIgnoreHostKey(),
    })
    if err != nil {
        return nil, err
    }

    return ssh.NewClient(ncc, chans, reqs), nil
}
```

> **Na pratica:** Ferramentas como Ansible (em Python) e Bolt (em Ruby) fazem isso internamente. Em Go, voce pode criar runbooks automatizados, deploy scripts, e ferramentas de troubleshooting que conectam em dezenas de servidores simultaneamente usando goroutines.

**Lab:** `lab_04_ssh.go` | **Exercicios:** `ex_13`, `ex_14`, `ex_15`

---

## Modulo 6 — Chaos Engineering

> **Analogia:** Chaos Engineering e como um simulado de incendio — voce causa o problema **de proposito** para saber se esta preparado. Bombeiros nao esperam o predio pegar fogo para testar os equipamentos. Eles simulam cenarios, medem o tempo de resposta e identificam falhas no plano. Voce faz o mesmo com sua infraestrutura.

### Conceitos Fundamentais

#### Principios (Netflix)

1. **Defina o estado estavel** — como e o comportamento normal do sistema?
2. **Hipotetize** — "acredito que o sistema continua funcionando se X falhar"
3. **Introduza variaveis do mundo real** — mate um processo, injete latencia, corte a rede
4. **Tente refutar a hipotese** — busque diferencas entre o controle e o experimento
5. **Minimize o raio de explosao** — comece pequeno, em ambiente controlado

#### Circuit Breaker com gobreaker

O circuit breaker impede chamadas a servicos que estao falhando, dando tempo para eles se recuperarem:

```go
import "github.com/sony/gobreaker"

// Configurar o circuit breaker
cb := gobreaker.NewCircuitBreaker(gobreaker.Settings{
    Name:        "api-externa",
    MaxRequests: 3,                // Requests permitidos no estado half-open
    Interval:    10 * time.Second, // Intervalo para resetar contadores
    Timeout:     30 * time.Second, // Tempo no estado open antes de tentar half-open
    ReadyToTrip: func(counts gobreaker.Counts) bool {
        // Abrir o circuito se mais de 60% das requests falharem
        failureRatio := float64(counts.TotalFailures) / float64(counts.Requests)
        return counts.Requests >= 5 && failureRatio >= 0.6
    },
    OnStateChange: func(name string, from, to gobreaker.State) {
        fmt.Printf("[CircuitBreaker] %s: %s -> %s\n", name, from, to)
    },
})

// Usar o circuit breaker
result, err := cb.Execute(func() (interface{}, error) {
    return http.Get("https://api-externa.com/data")
})
if err != nil {
    // Se o circuito esta aberto, err sera gobreaker.ErrOpenState
    fmt.Println("Fallback: usando cache local")
}
```

#### Retry com Exponential Backoff

```go
func retryWithBackoff(ctx context.Context, maxRetries int, fn func() error) error {
    baseDelay := 100 * time.Millisecond
    maxDelay := 30 * time.Second

    for attempt := 0; attempt <= maxRetries; attempt++ {
        err := fn()
        if err == nil {
            return nil
        }

        if attempt == maxRetries {
            return fmt.Errorf("falhou apos %d tentativas: %w", maxRetries, err)
        }

        // Exponential backoff com jitter
        delay := baseDelay * time.Duration(1<<uint(attempt))
        if delay > maxDelay {
            delay = maxDelay
        }
        // Adicionar jitter aleatorio (0-50% do delay)
        jitter := time.Duration(rand.Int63n(int64(delay / 2)))
        delay += jitter

        fmt.Printf("Tentativa %d falhou, retry em %v\n", attempt+1, delay)

        select {
        case <-ctx.Done():
            return ctx.Err()
        case <-time.After(delay):
        }
    }
    return nil
}
```

#### Fault Injection

```go
// Middleware que injeta falhas aleatoriamente
type FaultInjector struct {
    latencyPercent  float64       // % de requests com latencia injetada
    latencyDuration time.Duration // duracao da latencia
    errorPercent    float64       // % de requests que retornam erro
    enabled         bool
}

func (fi *FaultInjector) Middleware(next http.Handler) http.Handler {
    return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
        if !fi.enabled {
            next.ServeHTTP(w, r)
            return
        }

        // Injetar latencia
        if rand.Float64() < fi.latencyPercent {
            time.Sleep(fi.latencyDuration)
        }

        // Injetar erro
        if rand.Float64() < fi.errorPercent {
            w.WriteHeader(http.StatusInternalServerError)
            w.Write([]byte(`{"error": "falha injetada pelo chaos engineering"}`))
            return
        }

        next.ServeHTTP(w, r)
    })
}
```

#### Health Checks e Graceful Degradation

```go
type HealthChecker struct {
    checks map[string]func() error
}

func (hc *HealthChecker) Handler(w http.ResponseWriter, r *http.Request) {
    status := "healthy"
    results := make(map[string]string)
    httpStatus := http.StatusOK

    for name, check := range hc.checks {
        if err := check(); err != nil {
            results[name] = "unhealthy: " + err.Error()
            status = "degraded"
            httpStatus = http.StatusServiceUnavailable
        } else {
            results[name] = "healthy"
        }
    }

    w.WriteHeader(httpStatus)
    json.NewEncoder(w).Encode(map[string]interface{}{
        "status": status,
        "checks": results,
    })
}
```

> **Na pratica:** Netflix usa o Chaos Monkey para matar instancias em producao. AWS tem o Fault Injection Simulator. O Litmus Chaos roda dentro do Kubernetes. Todas essas ferramentas seguem os principios descritos aqui.

**Lab:** `lab_05_chaos.go` | **Exercicios:** `ex_16`, `ex_17`, `ex_18`

---

## Modulo 7 — ChatOps & Webhooks

> **Analogia:** ChatOps e como ter um estagiario superinteligente no canal do Slack que executa qualquer tarefa que voce pedir. Em vez de abrir o terminal, conectar no servidor, rodar comandos e copiar o resultado de volta, voce simplesmente digita no Slack: `/deploy production` e o bot faz tudo para voce — e ainda posta o resultado no canal para todo mundo ver.

### Conceitos Fundamentais

#### Webhook Receiver

Webhooks sao callbacks HTTP que sistemas externos enviam quando algo acontece:

```go
import (
    "crypto/hmac"
    "crypto/sha256"
    "encoding/hex"
    "encoding/json"
    "io"
    "net/http"
)

// Verificacao HMAC de webhook do GitHub
func verifyGitHubSignature(payload []byte, signature, secret string) bool {
    mac := hmac.New(sha256.New, []byte(secret))
    mac.Write(payload)
    expected := "sha256=" + hex.EncodeToString(mac.Sum(nil))
    return hmac.Equal([]byte(expected), []byte(signature))
}

// Handler para webhooks do GitHub
func githubWebhookHandler(w http.ResponseWriter, r *http.Request) {
    body, err := io.ReadAll(r.Body)
    if err != nil {
        http.Error(w, "Erro ao ler body", http.StatusBadRequest)
        return
    }

    // Verificar assinatura HMAC
    signature := r.Header.Get("X-Hub-Signature-256")
    if !verifyGitHubSignature(body, signature, webhookSecret) {
        http.Error(w, "Assinatura invalida", http.StatusUnauthorized)
        return
    }

    // Processar evento
    event := r.Header.Get("X-GitHub-Event")
    switch event {
    case "push":
        var pushEvent PushEvent
        json.Unmarshal(body, &pushEvent)
        handlePush(pushEvent)
    case "pull_request":
        var prEvent PREvent
        json.Unmarshal(body, &prEvent)
        handlePR(prEvent)
    }

    w.WriteHeader(http.StatusOK)
}
```

#### Slack Bot com slack-go

```go
import "github.com/slack-go/slack"

func main() {
    api := slack.New("xoxb-seu-token-aqui")

    // Socket Mode para receber eventos em tempo real
    socketClient := slack.NewSocketModeHandler(api)

    // Registrar handler para comandos slash
    socketClient.HandleSlashCommand("/deploy", func(evt *slack.SlashCommand, client *slack.Client) {
        // Parsear argumentos: /deploy production v1.2.3
        args := strings.Fields(evt.Text)
        env := args[0]
        version := args[1]

        // Resposta imediata (dentro de 3 segundos)
        client.PostEphemeral(evt.ChannelID, evt.UserID,
            slack.MsgOptionText(
                fmt.Sprintf("Iniciando deploy de %s para %s...", version, env),
                false,
            ),
        )

        // Executar deploy em background
        go func() {
            result := executeDeploy(env, version)

            // Postar resultado no canal
            client.PostMessage(evt.ChannelID,
                slack.MsgOptionBlocks(
                    slack.NewSectionBlock(
                        slack.NewTextBlockObject("mrkdwn",
                            fmt.Sprintf("*Deploy concluido!*\nEnv: `%s`\nVersion: `%s`\nStatus: %s",
                                env, version, result),
                            false, false,
                        ),
                        nil, nil,
                    ),
                ),
            )
        }()
    })

    socketClient.RunEventLoop()
}
```

#### Command Router

```go
type CommandRouter struct {
    commands map[string]CommandHandler
}

type CommandHandler struct {
    Description string
    Handler     func(args []string) (string, error)
    RequireAuth bool
}

func NewCommandRouter() *CommandRouter {
    r := &CommandRouter{
        commands: make(map[string]CommandHandler),
    }

    // Registrar comandos
    r.Register("status", CommandHandler{
        Description: "Mostra o status dos servicos",
        Handler:     handleStatus,
    })
    r.Register("deploy", CommandHandler{
        Description: "Faz deploy de uma versao",
        Handler:     handleDeploy,
        RequireAuth: true,
    })
    r.Register("rollback", CommandHandler{
        Description: "Faz rollback para a versao anterior",
        Handler:     handleRollback,
        RequireAuth: true,
    })
    r.Register("help", CommandHandler{
        Description: "Mostra comandos disponiveis",
        Handler:     r.handleHelp,
    })

    return r
}

func (r *CommandRouter) Route(input string) (string, error) {
    parts := strings.Fields(input)
    if len(parts) == 0 {
        return "", fmt.Errorf("comando vazio")
    }

    cmd, ok := r.commands[parts[0]]
    if !ok {
        return "", fmt.Errorf("comando desconhecido: %s. Use 'help' para ver opcoes", parts[0])
    }

    return cmd.Handler(parts[1:])
}
```

#### Event-Driven Automation

```go
// Alertmanager webhook — automatizar resposta a alertas
type AlertManagerWebhook struct {
    Status string  `json:"status"`
    Alerts []Alert `json:"alerts"`
}

type Alert struct {
    Status      string            `json:"status"`
    Labels      map[string]string `json:"labels"`
    Annotations map[string]string `json:"annotations"`
}

func alertWebhookHandler(w http.ResponseWriter, r *http.Request) {
    var webhook AlertManagerWebhook
    json.NewDecoder(r.Body).Decode(&webhook)

    for _, alert := range webhook.Alerts {
        alertName := alert.Labels["alertname"]

        switch alertName {
        case "HighMemoryUsage":
            // Automatizar restart do pod
            go restartPod(alert.Labels["pod"], alert.Labels["namespace"])
        case "DiskSpaceLow":
            // Automatizar limpeza de logs
            go cleanupLogs(alert.Labels["instance"])
        case "CertificateExpiring":
            // Automatizar renovacao
            go renewCertificate(alert.Labels["domain"])
        }

        // Notificar no Slack
        notifySlack(fmt.Sprintf("Alerta: %s - %s", alertName, alert.Annotations["description"]))
    }

    w.WriteHeader(http.StatusOK)
}
```

> **Na pratica:** Times de SRE usam ChatOps extensivamente. O PagerDuty, Opsgenie e Grafana OnCall todos suportam webhooks. Bots como Hubot (GitHub), Errbot e Lita popularizaram o conceito.

**Lab:** `lab_06_chatops.go` | **Exercicios:** `ex_19`, `ex_20`, `ex_21`

---

## Projeto Integrador: Platform Toolkit

### Contexto

Voce foi contratado como Engenheiro de Plataforma em uma empresa que esta migrando para Kubernetes. Sua missao: criar um **toolkit** unificado que os times de desenvolvimento possam usar para gerenciar seus servicos. O toolkit deve integrar monitoramento, automacao, resiliencia e comunicacao.

### Requisitos Obrigatorios

1. **CLI com Cobra** que agrupe todos os subcomandos
2. **Kubernetes client** que liste, monitore e gerencie recursos (pods, deployments, services)
3. **Custom metrics exporter** que exponha metricas Prometheus da saude do cluster
4. **Webhook receiver** para GitHub (CI/CD triggers) e Alertmanager (auto-remediation)
5. **SSH executor** para rodar comandos em servidores que nao estao no K8s
6. **Circuit breaker** em todas as chamadas externas
7. **Health check endpoint** com status agregado de todas as dependencias
8. **Slack integration** para notificacoes e comandos basicos

### Requisitos Bonus

- Operator customizado para um recurso simples (ex: CronBackup)
- Terraform provider mock para um recurso interno
- Gameday runner que executa cenarios de chaos automaticamente
- Dashboard TUI com bubbletea mostrando status em tempo real
- Rate limiting nos webhooks
- Audit log de todas as acoes executadas

### Arquitetura Sugerida

```
platform-toolkit/
├── cmd/
│   └── toolkit/
│       └── main.go              // Entrypoint com Cobra
├── internal/
│   ├── k8s/
│   │   ├── client.go            // Wrapper do client-go
│   │   ├── watcher.go           // Informers e event handlers
│   │   └── metrics.go           // Coletor de metricas do cluster
│   ├── ssh/
│   │   ├── executor.go          // Execucao remota de comandos
│   │   └── transfer.go          // Upload/download de arquivos
│   ├── webhook/
│   │   ├── github.go            // Handler de webhooks GitHub
│   │   ├── alertmanager.go      // Handler de alertas
│   │   └── verify.go            // Verificacao HMAC
│   ├── chatops/
│   │   ├── slack.go             // Integracao Slack
│   │   └── router.go            // Command routing
│   ├── chaos/
│   │   ├── injector.go          // Fault injection
│   │   └── resilience.go        // Circuit breaker, retry
│   └── health/
│       └── checker.go           // Health checks agregados
├── pkg/
│   └── metrics/
│       └── collector.go         // Custom Prometheus collector
├── configs/
│   └── toolkit.yaml             // Configuracao (Viper)
├── Dockerfile
├── Makefile
├── go.mod
└── go.sum
```

### Criterios de Avaliacao

| # | Criterio | Peso |
|---|----------|------|
| 1 | **Funcionalidade** — Todos os requisitos obrigatorios implementados | 20% |
| 2 | **Arquitetura** — Separacao clara de responsabilidades, clean architecture | 15% |
| 3 | **Resiliencia** — Circuit breaker, retry, graceful degradation em uso | 10% |
| 4 | **Observabilidade** — Metricas Prometheus, logs estruturados, health checks | 10% |
| 5 | **Seguranca** — HMAC verification, secrets via env vars, RBAC no K8s | 10% |
| 6 | **Testes** — Unit tests para logica de negocio, integration tests para webhooks | 10% |
| 7 | **Concorrencia** — Uso correto de goroutines, channels, context | 5% |
| 8 | **Documentacao** — README claro, comentarios nos pontos complexos | 5% |
| 9 | **DevOps** — Dockerfile multi-stage, Makefile, CI/CD configurado | 10% |
| 10 | **Bonus** — Implementacao de requisitos extras | 5% |

### Dicas para o Projeto

- Comece pelo CLI (Cobra) e va adicionando subcomandos
- Use interfaces para todas as dependencias externas (facilita testes)
- O circuit breaker deve ser configuravel via YAML
- Metricas Prometheus devem seguir as convencoes de nomenclatura
- O webhook receiver DEVE validar assinaturas HMAC
- Use context.Context em todas as funcoes que fazem I/O

---

> **Proximo passo:** Apos completar esta fase, voce estara pronto para o **Desafio Final** — onde todos os conceitos de todas as fases convergem em um projeto de escala real.
