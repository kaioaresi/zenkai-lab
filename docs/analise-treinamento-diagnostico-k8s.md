# Análise Crítica: Treinamento de Diagnóstico de Recursos Linux para Nodes K8s

**Data:** 2026-03-20
**Material analisado:** `treinamentos/linux/diagnostico-recursos/` (README.md + guias 01 a 09)
**Objetivo:** Avaliar se o material serve como guia de referência para equipes que operam nodes Kubernetes em produção.

---

## Painel de Analistas

| Papel | Foco da Análise |
|---|---|
| **SRE Senior** | Aplicabilidade em incidentes reais, fitness para 3h da manhã, gaps de cenários K8s |
| **DevOps Senior** | Praticidade operacional, automação, ferramentas faltantes, qualidade de conteúdo |
| **Analista SOC Senior** | Detecção de incidentes de segurança, valor forense, indicadores de comprometimento |

---

## 1. Notas por Guia (Consolidado)

| Guia | SRE (Incidente) | DevOps (Operação) | SOC (Forense) | Média |
|---|---|---|---|---|
| README.md | 4/5 | 4/5 | — | 4.0 |
| 01-ps.md | 3/5 | 3/5 | 3/5 | 3.0 |
| 02-top.md | 3/5 | 3/5 | 2/5 | 2.7 |
| 03-dmesg.md | 4/5 | 4/5 | 3/5 | 3.7 |
| 04-vmstat.md | 4/5 | 4/5 | 1/5 | 3.0 |
| 05-iostat.md | 3/5 | 3/5 | 2/5 | 2.7 |
| 06-sar.md | 2/5 | 2/5 | 3/5 | 2.3 |
| 07-systemd-cgtop.md | 3/5 | 3/5 | 2/5 | 2.7 |
| 08-lsof.md | 3/5 | 3/5 | 4/5 | 3.3 |
| 09-cgroups-oom.md | 4/5 | 4/5 | 2/5 | 3.3 |
| **Média geral** | **3.2** | **3.2** | **2.4** | **2.9** |

---

## 2. Pontos Fortes (Consenso dos 3 Analistas)

Os três analistas concordam que o material:

- **É tecnicamente correto** — comandos com sintaxe válida, warnings importantes presentes (`%util` em NVMe, primeira linha do vmstat, RSS vs leak)
- **Tem progressão lógica sólida** — fluxo de triagem no README partindo de sintoma para ferramenta
- **Interpreta, não apenas lista** — cada cenário explica o que observar e o que significa
- **Referencia `/proc` e `/sys` diretamente** — não se limita a wrappers, mostra `smaps_rollup`, `memory.events`, PSI
- **O guia 09-cgroups-oom é o mais maduro** — cobre distinção entre OOM global, cgroup, OOMPolicy e pressão sem kill

---

## 3. Lacuna Crítica Unânime: Ausência Total de Contexto Kubernetes

> **Nenhum dos 10 arquivos menciona Kubernetes uma única vez.**

Todos os três analistas identificaram isso como a falha estrutural principal:

### Perspectiva SRE
- Falta mapeamento PID host → pod/container (`/proc/PID/cgroup`, `crictl inspect`)
- Falta distinção entre OOM global do node vs OOM do cgroup de um pod
- Falta hierarquia de cgroups K8s (`kubepods.slice → kubepods-burstable.slice → pod<UID>`)
- Falta cenários de Node NotReady, kubelet crash, container runtime travado

### Perspectiva DevOps
- Falta integração com `crictl`, `kubectl top`, `kubectl describe node`, `kubectl debug node/`
- Falta orientação para nodes imutáveis (Bottlerocket, Talos, Container-Optimized OS) que não têm `sysstat` ou `lsof`
- Falta acesso sem SSH (`kubectl debug node/`, containers efêmeros)
- Falta script de coleta automatizada para incidentes

### Perspectiva SOC
- Falta distinguir anomalia de performance vs indicador de comprometimento
- Processos desconhecidos com CPU alta podem ser crypto miners, não bugs
- Conexões de rede suspeitas podem ser C2 beacons, não misconfigurações
- Risco: SRE pode matar processo malicioso destruindo evidências forenses

---

## 4. Gap Analysis Detalhado

### 4.1 Cenários K8s Ausentes (SRE + DevOps)

| Cenário | Gravidade | Status |
|---|---|---|
| Node NotReady (kubelet não responde) | CRÍTICA | Ausente |
| Kubelet OOMKilled ou crashloop | CRÍTICA | Ausente |
| Container runtime (containerd/CRI-O) travado | CRÍTICA | Ausente |
| Conntrack table full / CNI issues | ALTA | Ausente |
| PID exhaustion por cgroup namespace | ALTA | Ausente |
| Ephemeral storage eviction | ALTA | Ausente |
| Pod eviction por memory/disk pressure | ALTA | Ausente |
| Mapeamento PID host → pod/container | ALTA | Ausente |
| Overcommit de CPU/memória no node | MÉDIA | Ausente |
| QoS classes (Guaranteed/Burstable/BestEffort) e `oom_score_adj` | MÉDIA | Ausente |
| cgroup v1 vs v2 (migração K8s 1.25+) | MÉDIA | Ausente |
| etcd latency impactando node | MÉDIA | Ausente |

### 4.2 Ferramentas Ausentes (DevOps)

| Ferramenta | Prioridade | Justificativa |
|---|---|---|
| `crictl` (inspect, ps, stats) | ALTA | Única forma padrão de correlacionar PID com pod |
| `nsenter` | ALTA | Debug dentro do namespace de container a partir do host |
| `journalctl -u kubelet/containerd` | ALTA | 80% dos problemas de node se manifestam aqui |
| `kubectl top node/pod` | ALTA | Primeiro passo antes de SSH |
| `kubectl describe node` | ALTA | Conditions, allocated resources, events |
| `ss -tnp` | MÉDIA | Mais rápido e sempre disponível vs `lsof -i` |
| `/proc` e `/sys` (guia dedicado) | MÉDIA | Inspeção direta de `meminfo`, `diskstats`, cgroups kubepods |
| `ip` / `tc` | MÉDIA | Diagnóstico de rede CNI |
| `strace` | MÉDIA | Mencionado mas sem guia |
| `perf` / `bpftrace` | BAIXA | Investigações profundas de CPU |

### 4.3 Gaps de Segurança (SOC)

| Técnica Ausente | Ferramentas Nativas | Criticidade |
|---|---|---|
| Conexões de rede suspeitas (C2, exfiltração) | `ss -tnp`, `lsof -i` | CRÍTICA |
| Análise de linhagem de processos (PPID chain) | `ps -ef`, `ps fax`, `pstree -p` | ALTA |
| Binários em paths suspeitos (`/tmp`, `/dev/shm`) | `ps aux`, `readlink /proc/PID/exe` | ALTA |
| Processos com UID 0 inesperados | `ps -eo uid,pid,cmd` | ALTA |
| Capabilities elevadas | `getpcaps PID`, `/proc/PID/status` | ALTA |
| AppArmor/SELinux/seccomp violations | `dmesg`, `ausearch`, `journalctl` | ALTA |
| Verificação de integridade de binários | `rpm -Va`, `debsums` | ALTA |
| Módulos de kernel suspeitos (rootkits) | `lsmod`, `dmesg \| grep module` | MÉDIA |
| Log tampering (gaps, truncamento) | Análise de timestamps | MÉDIA |
| Anomalias em `/proc/PID` (processos ocultos) | `/proc/PID/maps`, `/proc/PID/ns` | MÉDIA |

### 4.4 Cenários K8s de Segurança Ausentes (SOC)

| Cenário | Sinais Detectáveis |
|---|---|
| **Crypto mining em pods** | CPU 100% sustentado, processos como `xmrig`/`kdevtmpfsi`, conexões para portas 3333/4444/5555 |
| **Container escape via exploit** | segfaults em `dmesg`, processo filho de runc fora do cgroup esperado |
| **Pod com host namespace** | Processo em kubepods com PID namespace do host (`/proc/PID/ns/pid`) |
| **Lateral movement** | Conexões pod-to-pod inesperadas, acesso ao kubelet API (10250) |
| **Privileged container não autorizado** | `CapEff: 000001ffffffffff` em `/proc/PID/status` |
| **Service account token theft** | Leitura de `/var/run/secrets/.../token` + conexão para API server (6443) |
| **Reverse shell** | `ps fax` mostrando `apache2 → bash → curl → /tmp/payload` |

---

## 5. Verificação de Acuidade Técnica

**Consenso: O material é tecnicamente correto.** Não foram encontrados erros factuais significativos.

Destaques positivos:
- Explicação de `%util` em NVMe está correta e evita erro clássico
- Distinção entre OOM global e OOM de cgroup é precisa
- Aviso de ignorar primeira linha do `vmstat` é correto
- Uso de `smaps_rollup` é superior à maioria dos guias
- Menção de PSI em múltiplos guias é moderna e relevante

Ponto menor de atenção:
- Em `06-sar.md`, o formato do arquivo `saDD` pode confundir dependendo da versão do sysstat

---

## 6. VEREDITO FINAL

### Pergunta: O material é suficiente como guia de referência para equipes que operam nodes K8s?

## ❌ NÃO — Insuficiente como está.

### Por quê?

O material é um **bom guia de diagnóstico Linux genérico** — tecnicamente correto, bem estruturado, com progressão lógica. Para VMs ou bare-metal com serviços systemd tradicionais, está acima da média.

Porém, para equipes que operam Kubernetes em produção, **faltam três camadas inteiras**:

| Camada | Status | Impacto |
|---|---|---|
| **Contexto Kubernetes** | Completamente ausente | SRE não consegue mapear diagnóstico do host para pods |
| **Perspectiva de Segurança** | Completamente ausente | Equipe pode destruir evidências ou ignorar comprometimento |
| **Ferramentas do ecossistema K8s** | Completamente ausente | Sem `crictl`, `journalctl kubelet`, `kubectl debug` |

---

## 7. Plano de Ação Recomendado

### Prioridade 1 — Bloqueante (deve ser feito antes de publicar como referência)

#### 7.1 Novo guia: `00-k8s-node-triage.md`
Ponto de entrada antes de qualquer ferramenta Linux:
- `kubectl describe node`, `kubectl top node`, `kubectl get events --field-selector involvedObject.name=<node>`
- Quando SSH vs `kubectl debug node/`
- Mapeamento pod → container → PID no host (`crictl ps`, `crictl inspect`, `/proc/PID/cgroup`)
- Hierarquia de cgroups: `kubepods.slice → kubepods-burstable.slice → pod<UID>`
- Node conditions: MemoryPressure, DiskPressure, PIDPressure, NetworkUnavailable

#### 7.2 Seção "Em Nodes Kubernetes" em cada guia existente
Adicionar ao final de cada guia uma seção curta com particularidades K8s:

| Guia | Conteúdo K8s necessário |
|---|---|
| 01-ps | Mapear PID para pod via `/proc/PID/cgroup`; zombies por falta de init (`tini`, `shareProcessNamespace`) |
| 02-top | `%CPU` vs cgroup limits; `st` (steal) em cloud; complementar com `kubectl top` |
| 03-dmesg | Distinguir OOM global vs cgroup de pod; conntrack table full; PID exhaustion (`fork rejected by pids controller`) |
| 05-iostat | Ephemeral storage, overlayfs, device de `/var/lib/containerd` |
| 07-systemd-cgtop | Ler hierarquia `kubepods.slice`; kubelet/containerd como serviços systemd |
| 08-lsof | FDs do kubelet/containerd; logs deletados de containers antigos |
| 09-cgroups-oom | Ponte `memory.max` ↔ `resources.limits.memory`; QoS classes e `oom_score_adj`; cgroup v1 vs v2 |

#### 7.3 Novo guia: `10-journalctl-kubelet-containerd.md`
- `journalctl -u kubelet --since "1 hour ago"`
- `journalctl -u containerd -p err`
- Logs de eviction, OOM, image pull errors, node conditions
- Correlação com `dmesg` e `systemd-cgtop`

#### 7.4 Novo guia (ou seção): `crictl` e `nsenter`
- `crictl ps`, `crictl inspect`, `crictl stats`, `crictl logs`
- `nsenter -t <PID> -n -- ss -tnp` (rede do container)
- `nsenter -t <PID> -m -p -- ps aux` (processos do container)

### Prioridade 2 — Recomendado (melhora significativa)

#### 7.5 Seção "Red Flags de Segurança" em cada guia existente
2-3 exemplos por guia de como a ferramenta pode revelar comprometimento:

| Guia | Red Flags |
|---|---|
| 01-ps | Binários em `/tmp`/`/dev/shm`; `readlink /proc/PID/exe` mostrando `(deleted)`; PPID chain suspeito |
| 02-top | CPU 100% sustentado em processo desconhecido = possível crypto miner |
| 03-dmesg | `segfault`, AppArmor/SELinux denials, `module loaded` inesperado |
| 05-iostat | I/O de escrita anômalo pode indicar staging de exfiltração |
| 06-sar | Preservar `/var/log/sa/` como evidência; `sar -n TCP` para explosão de conexões |
| 08-lsof | Conexões ESTABLISHED para IPs desconhecidos; bind em portas incomuns; `lsof +L1` (binários deletados em execução) |

#### 7.6 Novo guia: `11-security-indicators.md`
Checklist unificado de verificação de segurança durante triagem:
- Linhagem de processos (`ps fax`, PPID chains)
- Conexões de rede suspeitas (`ss -tnp`, `lsof -i`)
- Capabilities e namespaces (`/proc/PID/status`, `/proc/PID/ns/`)
- Mensagens de segurança do kernel (AppArmor, SELinux, seccomp)
- Cenários K8s: privileged containers, service account abuse, container escape
- **Procedimento forense:** preservar evidências ANTES de matar processos

#### 7.7 Ramo de segurança no fluxograma do README
```
Processo desconhecido / comportamento anômalo sem explicação de performance?
    → Verificar linhagem (PPID), path do binário, conexões de rede
    → Se suspeito: escalar para equipe de segurança ANTES de matar o processo
    → Preservar snapshots (ps, lsof, ss, dmesg, /proc/PID/)
```

### Prioridade 3 — Nice-to-have

- 7.8 Aviso em `06-sar.md`: nodes K8s modernos geralmente não têm sysstat; histórico vem de Prometheus
- 7.9 Cenário end-to-end que percorra o fluxo completo do README passando por 2-3 ferramentas
- 7.10 Tabela de disponibilidade de ferramentas por distribuição (Ubuntu, Amazon Linux, Bottlerocket, Talos)
- 7.11 Script de coleta rápida `node-snapshot.sh` como runbook automatizado
- 7.12 Guia de `ss` como complemento/substituto do `lsof -i`

---

## 8. Resumo Executivo

| Dimensão | Nota | Status |
|---|---|---|
| Qualidade técnica Linux | 4/5 | Sólido |
| Aplicabilidade em K8s | 2/5 | Insuficiente — sem contexto K8s |
| Cobertura de segurança | 1.5/5 | Crítico — completamente ausente |
| Pronto como referência de equipe? | **NÃO** | Requer P1 antes de publicação |

> **Em uma frase:** Material tecnicamente forte para fundamentos Linux, mas precisa urgentemente de uma camada Kubernetes e uma perspectiva de segurança para cumprir o papel de referência operacional de equipe em produção.

---

*Documento gerado pela análise conjunta dos agentes SRE, DevOps e SOC como referência para evolução do treinamento.*
