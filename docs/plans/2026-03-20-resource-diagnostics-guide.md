# Linux Resource Diagnostics Guide — Implementation Plan

> **For Claude:** REQUIRED SUB-SKILL: Use superpowers:executing-plans to implement this plan task-by-task.

**Goal:** Criar um guia operacional completo de diagnóstico de recursos Linux para SREs, cobrindo 8 ferramentas com anatomia de saída, cenários reais e cheat sheets.

**Architecture:** Um README com fluxo decisório de triagem + um arquivo por ferramenta seguindo template padronizado (o que é → anatomia → flags → cenários reais → cheat sheet → combinações).

**Tech Stack:** Markdown, Linux CLI tools (ps, top, dmesg, vmstat, iostat, sar, systemd-cgtop, lsof)

---

## Estrutura final esperada

```
treinamentos/linux/diagnostico-recursos/
├── README.md
├── 01-ps.md
├── 02-top.md
├── 03-dmesg.md
├── 04-vmstat.md
├── 05-iostat.md
├── 06-sar.md
├── 07-systemd-cgtop.md
└── 08-lsof.md
```

---

### Task 1: Criar estrutura de diretórios e README com fluxo de diagnóstico

**Files:**
- Create: `treinamentos/linux/diagnostico-recursos/README.md`

**Step 1: Criar o diretório**

```bash
mkdir -p treinamentos/linux/diagnostico-recursos
```

**Step 2: Criar README.md**

Conteúdo de `treinamentos/linux/diagnostico-recursos/README.md`:

```markdown
# Diagnóstico de Recursos Linux

Guia operacional para SREs diagnosticarem consumo de CPU, memória, I/O e processos em produção.

## Fluxo de Diagnóstico

Use este fluxo como ponto de partida em qualquer incidente de recurso:

```
Sistema lento / recurso esgotado
         ↓
    [vmstat 1 5]  ← triagem geral (CPU, swap, I/O wait)
         ↓
  ┌──────────────┬──────────────┐
CPU alto (us/sy) Swap ativo    I/O wait alto (wa)
       ↓              ↓               ↓
   [top -c]      [free -h]        [iostat -x 1]
       ↓
processo específico identificado?
  ├── [ps aux] → snapshot completo
  └── [lsof -p PID] → o que ele está acessando

OOM kill aconteceu?
  └── [dmesg -T | grep -i oom] → quem foi morto e por quê

Consumo por serviço systemd / container?
  └── [systemd-cgtop] → ranking por cgroup

Precisa de histórico / correlação temporal?
  └── [sar -u -r -d 1 10] → série histórica
```

## Ferramentas

| Ferramenta | Propósito | Quando chamar |
|---|---|---|
| [vmstat](./04-vmstat.md) | Triagem geral de recursos | **Sempre primeiro** |
| [top](./02-top.md) | Monitor interativo em tempo real | CPU alto identificado |
| [ps](./01-ps.md) | Snapshot de processos | Identificar processo específico |
| [dmesg](./03-dmesg.md) | Log do kernel / OOM kill | Processo morreu misteriosamente |
| [iostat](./05-iostat.md) | Diagnóstico de I/O de disco | I/O wait alto |
| [sar](./06-sar.md) | Histórico e série temporal | Investigar incidente passado |
| [systemd-cgtop](./07-systemd-cgtop.md) | Consumo por service/container | Ambiente com systemd/containers |
| [lsof](./08-lsof.md) | Arquivos e file descriptors abertos | FD exhaustion, porta em uso |

## Cenários de Referência Rápida

| Sintoma | Ferramenta inicial | Comando |
|---|---|---|
| Sistema lento sem causa óbvia | vmstat | `vmstat 1 5` |
| CPU em 100% | top | `top -c` → tecla `P` |
| Memória esgotando | vmstat + dmesg | `vmstat 1 5` + `dmesg -T \| grep oom` |
| Processo morreu sozinho | dmesg | `dmesg -T \| grep -i "killed process"` |
| Disco travando I/O | iostat | `iostat -x 1 5` |
| "Too many open files" | lsof | `lsof -p PID \| wc -l` |
| Qual service está consumindo mais | systemd-cgtop | `systemd-cgtop -n 1` |
| Pico de ontem às 14h | sar | `sar -u -f /var/log/sa/saDD` |
```

**Step 3: Commit**

```bash
git add treinamentos/linux/diagnostico-recursos/README.md
git commit -m "feat: add linux diagnostics guide - README with decision flow"
```

---

### Task 2: Guia do ps

**Files:**
- Create: `treinamentos/linux/diagnostico-recursos/01-ps.md`

**Step 1: Criar `01-ps.md`**

```markdown
# ps — Snapshot de Processos

## O que é

`ps` (process status) captura um **snapshot estático** do estado atual dos processos. Use para identificar processos por consumo de recursos, encontrar zumbis e obter informações detalhadas de um PID específico antes de agir.

> Diferença chave: `ps` é snapshot (momento único), `top` é contínuo (tempo real).

## Anatomia da saída

```bash
$ ps aux
USER       PID %CPU %MEM    VSZ   RSS TTY      STAT START   TIME COMMAND
root         1  0.0  0.1 169036 13200 ?        Ss   Jan10   0:12 /sbin/init
www-data  1234  98.2  4.5 512000 180000 ?      R    14:32   23:10 /usr/bin/python3 app.py
mysql     5678  0.5  12.3 2048000 492000 ?     Sl   Jan10  45:22 /usr/sbin/mysqld
nobody    9999  0.0  0.0      0     0 ?         Z    15:01   0:00 [defunct]
```

| Campo | Significado | O que observar |
|---|---|---|
| `USER` | Usuário dono do processo | Processos root inesperados |
| `PID` | ID do processo | Para usar com kill, lsof, strace |
| `%CPU` | CPU desde início do processo | >90% por processo = runaway |
| `%MEM` | % da RAM física usada | Crescimento contínuo = memory leak |
| `VSZ` | Memória virtual total (KB) | Inclui swap e mmap |
| `RSS` | RAM física real alocada (KB) | Métrica real de uso de memória |
| `STAT` | Estado do processo | Ver tabela abaixo |
| `TIME` | CPU acumulado consumido | Valor alto = processo antigo pesado |
| `COMMAND` | Comando completo | `[brackets]` = kernel thread |

### Estados (STAT)

| Estado | Significado | Ação |
|---|---|---|
| `R` | Running / Runnable | Normal (pode ser runaway se %CPU alto) |
| `S` | Sleeping (interruptível) | Normal |
| `D` | Disk sleep (não interruptível) | Problema de I/O — investigue iostat |
| `Z` | Zombie | Processo morto, pai não coletou. Inofensivo em pequena quantidade |
| `T` | Stopped | Pausado (SIGSTOP ou background job) |
| `s` | Session leader | Normal |
| `l` | Multi-threaded | Normal |
| `<` | Alta prioridade | Verificar se é legítimo |
| `N` | Baixa prioridade (nice) | Normal |

## Flags essenciais

| Flag | O que faz | Quando usar |
|---|---|---|
| `aux` | Todos processos, todos usuários, formato BSD | Visão geral completa |
| `-ef` | Todos processos, formato UNIX com PPID | Ver hierarquia pai/filho |
| `--sort=-%cpu` | Ordenar por CPU decrescente | Encontrar CPU hog |
| `--sort=-%mem` | Ordenar por memória decrescente | Encontrar memory hog |
| `-p PID` | Apenas o processo com esse PID | Detalhar processo específico |
| `-u usuario` | Processos de um usuário | Isolar por dono |
| `fax` | Árvore de processos ASCII | Ver relações pai/filho |
| `--no-headers` | Remove cabeçalho | Usar em scripts |

## Cenários reais

### Cenário 1: CPU spike — qual processo está consumindo?

**Sintoma:** Load average alto, sistema lento.

```bash
# Ranking por CPU, top 10
ps aux --sort=-%cpu | head -11

# Com árvore para ver hierarquia
ps fax --sort=-%cpu | head -20
```

**Interpretação:**
- `%CPU` > 90% por processo único = runaway
- Veja o `TIME` — se for alto, está consumindo há tempo
- `STAT = R` com CPU alto = confirma

**O que fazer:** Identifique o PID, vá para `lsof -p PID` para ver o que está acessando, depois decida entre investigar ou matar.

---

### Cenário 2: Suspeita de memory leak

**Sintoma:** Memória esgotando progressivamente, sistema ficando lento ao longo de horas.

```bash
# Ranking por RSS (memória física real)
ps aux --sort=-%mem | head -11

# Ver RSS de um processo específico ao longo do tempo (executar múltiplas vezes)
watch -n 5 'ps -p 1234 -o pid,rss,vsz,%mem,etime'
```

**Interpretação:**
- `RSS` crescendo continuamente = memory leak clássico
- `VSZ` muito maior que `RSS` = memória reservada mas não usada (normal em alguns casos)
- `etime` mostra há quanto tempo o processo roda

**O que fazer:** Compare RSS em dois momentos. Se crescer >10% por hora sem justificativa, é candidato a leak.

---

### Cenário 3: Processos zumbi acumulando

**Sintoma:** `ps aux` mostra muitos processos com `STAT = Z`.

```bash
# Listar todos os zumbis
ps aux | awk '$8 == "Z"'

# Ver quem é o pai dos zumbis
ps -ef | grep defunct

# Identificar o pai (PPID) de um zumbi específico
ps -o ppid= -p ZOMBIE_PID
```

**Interpretação:**
- Zumbi em si não consome recursos (só uma entrada na tabela de processos)
- Muitos zumbis = processo pai com bug (não chama `wait()`)
- O processo pai é o problema real

**O que fazer:** Identifique e reinicie o processo pai. Se não puder, a entrada de zumbi some quando o pai morrer.

---

### Cenário 4: Snapshot antes de matar um processo

**Sintoma:** Precisa encerrar um processo mas quer registrar o estado antes.

```bash
# Capturar estado completo para log/análise post-mortem
ps -p 1234 -o pid,ppid,user,%cpu,%mem,vsz,rss,stat,etime,cmd > /tmp/pre-kill-1234.txt

# Depois matar
kill -15 1234  # SIGTERM primeiro (graceful)
sleep 5
kill -9 1234   # SIGKILL se não parou
```

## Cheat Sheet

| Objetivo | Comando |
|---|---|
| Top 10 por CPU | `ps aux --sort=-%cpu \| head -11` |
| Top 10 por memória | `ps aux --sort=-%mem \| head -11` |
| Árvore de processos | `ps fax` |
| Todos de um usuário | `ps -u www-data` |
| Detalhar PID específico | `ps -p 1234 -o pid,ppid,user,%cpu,%mem,rss,stat,etime,cmd` |
| Listar zumbis | `ps aux \| awk '$8=="Z"'` |
| Processos em D (I/O wait) | `ps aux \| awk '$8~/D/'` |
| PID por nome | `pgrep -a nginx` |
| Monitorar RSS de um PID | `watch -n 5 'ps -p PID -o pid,rss,%mem'` |

## Combinando com outras ferramentas

| Use com | Quando |
|---|---|
| `top` | ps identificou o culpado, top mostra evolução em tempo real |
| `lsof -p PID` | Saber quais arquivos/conexões o processo tem abertos |
| `strace -p PID` | Entender o que o processo está fazendo (syscalls) |
| `dmesg` | ps mostra processo morto? dmesg explica se foi OOM kill |
```

**Step 2: Commit**

```bash
git add treinamentos/linux/diagnostico-recursos/01-ps.md
git commit -m "feat: add ps guide - process snapshot for SRE diagnostics"
```

---

### Task 3: Guia do top

**Files:**
- Create: `treinamentos/linux/diagnostico-recursos/02-top.md`

**Step 1: Criar `02-top.md`**

```markdown
# top — Monitor Interativo em Tempo Real

## O que é

`top` exibe processos em **tempo real**, atualizando continuamente. É a ferramenta de primeira resposta para CPU alta — mostra quem está consumindo agora, com contexto geral do sistema (load average, memória, swap).

> Use `ps` para snapshot detalhado depois que `top` identificar o culpado.

## Anatomia da saída

```
top - 15:43:21 up 12 days,  3:22,  2 users,  load average: 4.12, 3.87, 2.94
Tasks: 312 total,   3 running, 309 sleeping,   0 stopped,   0 zombie
%Cpu(s): 78.3 us,  12.4 sy,  0.0 ni,  6.1 id,  2.8 wa,  0.0 hi,  0.4 si,  0.0 st
MiB Mem :  15908.2 total,    423.1 free,  12847.6 used,   2637.5 buff/cache
MiB Swap:   2048.0 total,    512.3 free,   1535.7 used.   1823.4 avail Mem

  PID USER      PR  NI    VIRT    RES    SHR S  %CPU  %MEM     TIME+ COMMAND
 1234 www-data  20   0  512000 180000   8000 R  98.2   4.5  23:10.44 python3
 5678 mysql     20   0 2048000 492000  12000 S   8.5  12.3  45:22.12 mysqld
```

### Linha 1 — Sistema

| Campo | Significado | Alerta |
|---|---|---|
| `up 12 days` | Uptime | — |
| `load average: 4.12, 3.87, 2.94` | Carga média (1m, 5m, 15m) | > nº de CPUs = sistema sobrecarregado |

> **Load average:** se sua máquina tem 4 CPUs e load = 4.0, está no limite. Load = 8.0 significa o dobro da capacidade.

### Linha 3 — CPU

| Campo | Significado | Alerta |
|---|---|---|
| `us` | User space | App consumindo CPU |
| `sy` | Kernel/system | Calls de sistema altas (I/O, syscalls) |
| `id` | Idle | <10% = sistema saturado |
| `wa` | I/O wait | >20% = gargalo de disco |
| `st` | Steal (VM) | >5% em VM = hypervisor roubando CPU |

### Linha 4/5 — Memória

| Campo | Significado |
|---|---|
| `free` | RAM livre imediata |
| `used` | RAM em uso por processos |
| `buff/cache` | Cache de disco (pode ser liberado pelo kernel) |
| `avail Mem` | Memória disponível real (inclui o que pode ser liberado do cache) |

> **Importante:** `avail Mem` é mais relevante que `free`. O kernel usa RAM sobrando como cache — isso é normal e saudável.

### Colunas de Processos

| Coluna | Significado | O que observar |
|---|---|---|
| `PID` | ID do processo | Para kill, lsof |
| `PR` | Prioridade | 20 = normal |
| `NI` | Nice value | Negativo = mais prioridade |
| `VIRT` | Memória virtual total | Inclui swap e mmap |
| `RES` | RAM física em uso | Uso real |
| `SHR` | Memória compartilhada | Bibliotecas compartilhadas |
| `S` | Estado | R=running, D=disk wait, Z=zombie |
| `%CPU` | CPU atual | >90% por processo = runaway |
| `%MEM` | % RAM física | Crescendo? = leak |
| `TIME+` | CPU total acumulado | Processo antigo e pesado |

## Teclas interativas essenciais

| Tecla | Ação |
|---|---|
| `P` | Ordenar por CPU (padrão) |
| `M` | Ordenar por memória |
| `T` | Ordenar por TIME+ (CPU acumulado) |
| `k` | Matar processo (pede PID e sinal) |
| `r` | Renice (mudar prioridade) |
| `u` | Filtrar por usuário |
| `c` | Mostrar command line completa |
| `1` | Expandir CPUs individuais |
| `H` | Mostrar threads em vez de processos |
| `d` | Mudar intervalo de atualização |
| `q` | Sair |
| `W` | Salvar configuração atual |

## Flags essenciais (linha de comando)

| Flag | O que faz | Quando usar |
|---|---|---|
| `-c` | Mostrar command line completa | Sempre em produção |
| `-b -n 1` | Modo batch (uma captura, não interativo) | Scripts e logs |
| `-u usuario` | Filtrar por usuário | Isolar processos de um serviço |
| `-p PID` | Monitorar PID específico | Acompanhar processo suspeito |
| `-d 1` | Atualizar a cada 1 segundo | Incidentes ativos |

## Cenários reais

### Cenário 1: CPU em 100% — identificar o culpado

**Sintoma:** Load average alto, sistema irresponsivo.

```bash
top -c -d 1
# Pressione P (ordenar por CPU)
```

**Interpretação:**
- Processo no topo com %CPU próximo de 100 (ou múltiplos de 100 em multi-thread) = runaway
- Verifique `S` = `R` (confirmado em execução)
- `TIME+` alto = está assim há tempo

**O que fazer:**
```bash
# Anota o PID, depois investiga
lsof -p PID        # o que está acessando
strace -p PID -c   # quais syscalls está fazendo
```

---

### Cenário 2: Load average alto mas CPU idle também alto

**Sintoma:** `load average: 8.0` mas `id = 70%` na linha de CPU.

```bash
top -c -d 1
# Observe coluna S dos top processos
# Procure processos com S = D
```

**Interpretação:**
- Load alto + CPU idle alto = processos bloqueados em I/O (estado `D`)
- O load average conta processos em `D`, mas eles não usam CPU
- Problema é no disco, não na CPU

**O que fazer:** Vá para `iostat -x 1` para identificar o device com problemas.

---

### Cenário 3: Memória esgotando — acompanhar evolução

**Sintoma:** `avail Mem` diminuindo progressivamente.

```bash
# Monitorar processo específico suspeito
top -p 1234 -d 2 -b -n 30 | grep -E "PID|1234" > /tmp/mem-evolution.txt
```

**Interpretação:**
- `RES` crescendo a cada captura = memory leak clássico
- `VIRT` estável mas `RES` crescendo = aplicação alocando e não liberando

**O que fazer:** Com PID confirmado, use `ps` para snapshot detalhado e planeje restart controlado.

---

### Cenário 4: Investigar threads de um processo

**Sintoma:** Processo com muitas threads, algumas consumindo CPU.

```bash
top -H -p 1234
```

**Interpretação:**
- Cada linha é uma thread do processo
- Identifica qual thread específica está com problema
- TID (thread ID) pode ser usado com `gdb` para análise

## Cheat Sheet

| Objetivo | Comando |
|---|---|
| Monitor padrão com command line completa | `top -c` |
| Ordenar por memória | `top -c` depois `M` |
| Monitorar PID específico | `top -p 1234` |
| Ver threads | `top -H -p 1234` |
| Captura única para log | `top -b -n 1 -c` |
| Captura a cada 5s por 1 min | `top -b -n 12 -d 5 -c > /tmp/top.log` |
| Filtrar por usuário | `top -u www-data` |
| Ver CPUs individuais | `top -c` depois `1` |

## Combinando com outras ferramentas

| Use com | Quando |
|---|---|
| `ps aux --sort=-%cpu` | top identificou o culpado, ps para snapshot detalhado |
| `lsof -p PID` | Entender o que o processo está fazendo (arquivos, sockets) |
| `vmstat 1` | top mostra processo pesado, vmstat confirma impacto no sistema |
| `iostat` | `wa` alto no top → iostat para identificar o disco |
```

**Step 2: Commit**

```bash
git add treinamentos/linux/diagnostico-recursos/02-top.md
git commit -m "feat: add top guide - real-time process monitor for SRE"
```

---

### Task 4: Guia do dmesg

**Files:**
- Create: `treinamentos/linux/diagnostico-recursos/03-dmesg.md`

**Step 1: Criar `03-dmesg.md`**

```markdown
# dmesg — Log do Kernel e OOM Killer

## O que é

`dmesg` exibe o **ring buffer do kernel** — mensagens geradas pelo kernel durante boot e operação. É a ferramenta definitiva para investigar:
- **OOM kills** (quem foi morto, por quê, quanto de memória havia)
- Erros de hardware (disco, memória, rede)
- Falhas de driver
- Eventos de sistema não registrados em `/var/log/`

> Se um processo morreu sem explicação, `dmesg` é o primeiro lugar a olhar.

## Anatomia da saída OOM

```
[1234567.890123] python3 invoked oom-killer: gfp_mask=0x1100cca, order=0, oom_score_adj=0
[1234567.890456] oom-kill:constraint=CONSTRAINT_NONE,nodemask=(null),...
[1234567.890789] Out of memory: Killed process 4821 (python3) total-vm:2048000kB, anon-rss:1847296kB, file-rss:0kB
[1234567.891000] oom_reaper: reaped process 4821 (python3), now anon-rss:0kB, file-rss:0kB
```

| Campo | Significado |
|---|---|
| `[timestamp]` | Segundos desde o boot (use `-T` para data/hora real) |
| `invoked oom-killer` | Processo que *causou* a pressão de memória (nem sempre o que morre) |
| `Killed process 4821` | Processo que o kernel escolheu matar |
| `total-vm` | Memória virtual total do processo morto |
| `anon-rss` | RAM física anônima em uso (a que importa) |

### Como o kernel escolhe quem matar

O kernel calcula um `oom_score` para cada processo (0-1000). Quanto maior, mais candidato a ser morto. Fatores:
- Quanto de memória consome
- Tempo de vida
- `oom_score_adj` (pode ser ajustado manualmente)

```bash
# Ver oom_score atual de um processo
cat /proc/PID/oom_score

# Ver oom_score_adj (ajuste manual, -1000 a 1000)
cat /proc/PID/oom_score_adj
```

## Flags essenciais

| Flag | O que faz | Quando usar |
|---|---|---|
| `-T` | Timestamps em data/hora legível | **Sempre** |
| `-H` | Human-readable com timestamps relativos | Leitura fácil |
| `-l err` | Apenas mensagens de erro | Filtrar ruído |
| `-l warn,err,crit` | Warnings e acima | Visão geral de problemas |
| `--since "1 hour ago"` | Mensagens da última hora | Investigar incidente recente |
| `--since "2025-01-20 14:00"` | Desde horário específico | Correlacionar com incidente |
| `-w` | Seguir novas mensagens em tempo real | Monitorar problema ativo |
| `-c` | Limpar o ring buffer (cuidado!) | Apenas em debug controlado |

## Cenários reais

### Cenário 1: Processo morreu — foi OOM kill?

**Sintoma:** Processo desapareceu, sem log de erro da aplicação.

```bash
# Verificar OOM kills recentes
dmesg -T | grep -i "oom\|killed process\|out of memory"

# Mais detalhado: últimas horas
dmesg -T --since "2 hours ago" | grep -i oom
```

**Saída típica:**
```
[Thu Jan 20 14:32:15 2025] Out of memory: Killed process 4821 (python3) total-vm:2048000kB, anon-rss:1847296kB
```

**Interpretação:**
- `Killed process 4821 (python3)` = esse foi o processo morto
- `anon-rss:1847296kB` ≈ 1.8GB de RAM física no momento da morte
- O processo que `invoked oom-killer` pode ser diferente — é quem *causou* a pressão

**O que fazer:** Entender por que o processo estava com 1.8GB. Checar histórico de memória com `sar -r`.

---

### Cenário 2: Investigar OOM kill completo (quem causou, estado da memória)

**Sintoma:** Múltiplos OOM kills, precisa entender a causa raiz.

```bash
# Capturar bloco completo do OOM (inclui estado da memória)
dmesg -T | grep -A 50 "oom-killer"
```

**Saída típica (truncada):**
```
[...] python3 invoked oom-killer: gfp_mask=0x1100cca
[...] Mem-Info:
[...] active_anon:450000 inactive_anon:12000 ...
[...] Node 0 DMA: 0*4kB 0*8kB ...
[...] Out of memory: Killed process 4821 (python3)
```

**Interpretação:**
- `Mem-Info` mostra o estado da memória no momento do OOM
- `active_anon` = memória anônima ativa (heap de processos)
- Se `active_anon` é grande = muita memória em uso por processos

---

### Cenário 3: Erros de hardware — disco com setores defeituosos

**Sintoma:** I/O lento, erros esporádicos, aplicação com timeouts.

```bash
# Erros de disco
dmesg -T | grep -i "error\|failed\|fault\|i/o error"

# Específico para SCSI/SATA
dmesg -T | grep -iE "sd[a-z]|nvme|ata"
```

**Saída típica:**
```
[Thu Jan 20 15:10:22 2025] end_request: I/O error, dev sda, sector 1234567890
[Thu Jan 20 15:10:22 2025] EXT4-fs error (device sda1): ...
```

**Interpretação:**
- `I/O error, dev sda` = disco `sda` com erro físico
- `sector 1234567890` = setor defeituoso específico
- Erros repetidos no mesmo disco = falha iminente

**O que fazer:** Checar SMART do disco: `smartctl -a /dev/sda`. Iniciar processo de troca de hardware.

---

### Cenário 4: Monitorar eventos em tempo real durante incidente

**Sintoma:** Incidente ativo, quer ver eventos do kernel à medida que ocorrem.

```bash
# Seguir novos eventos em tempo real
dmesg -T -w

# Filtrar apenas erros em tempo real
dmesg -w -l err,crit,alert,emerg
```

## Cheat Sheet

| Objetivo | Comando |
|---|---|
| OOM kills recentes | `dmesg -T \| grep -i "killed process"` |
| Todos os eventos OOM | `dmesg -T \| grep -i oom` |
| Bloco OOM completo (estado de memória) | `dmesg -T \| grep -A 50 "oom-killer"` |
| Erros de hardware | `dmesg -T \| grep -i "error\|failed"` |
| Erros de disco específico | `dmesg -T \| grep -i "sda\|nvme"` |
| Última hora | `dmesg -T --since "1 hour ago"` |
| Desde horário específico | `dmesg -T --since "2025-01-20 14:00"` |
| Seguir em tempo real | `dmesg -w -T` |
| Apenas erros e acima | `dmesg -T -l err,crit,alert,emerg` |

## Combinando com outras ferramentas

| Use com | Quando |
|---|---|
| `sar -r` | dmesg confirmou OOM, sar mostra histórico de memória antes do evento |
| `journalctl -k` | Alternativa ao dmesg com melhor integração ao systemd |
| `ps aux` antes do kill | Capturar estado antes de um kill planejado |
| `smartctl -a /dev/sdX` | dmesg mostrou erro de disco, smartctl detalha saúde do hardware |
```

**Step 2: Commit**

```bash
git add treinamentos/linux/diagnostico-recursos/03-dmesg.md
git commit -m "feat: add dmesg guide - kernel log and OOM kill investigation"
```

---

### Task 5: Guia do vmstat

**Files:**
- Create: `treinamentos/linux/diagnostico-recursos/04-vmstat.md`

**Step 1: Criar `04-vmstat.md`**

```markdown
# vmstat — Triagem Geral de Recursos

## O que é

`vmstat` (virtual memory statistics) oferece uma **visão geral e instantânea** do sistema: CPU, memória, swap, I/O e processos em uma única linha. É a **primeira ferramenta a usar** em qualquer incidente — em 5 segundos você sabe onde está o gargalo.

> Regra de ouro: `vmstat 1 5` antes de qualquer outra coisa.

## Anatomia da saída

```bash
$ vmstat 1 5
procs -----------memory---------- ---swap-- -----io---- -system-- ------cpu-----
 r  b   swpd   free   buff  cache   si   so    bi    bo   in   cs us sy id wa st
 3  0      0 423000 128000 2637000    0    0     0   142  892 1823 78 12  6  4  0
 2  0      0 419000 128000 2637000    0    0     0    88  756 1654 75 14  8  3  0
 4  2      0 398000 128000 2637000    0  124   892  1456  1234 2890 65 18  2 15  0
 3  4   8192 312000 128000 2600000  256  512   2048  4096 2456 4123 45 22  1 32  0
```

### Coluna por coluna

**procs:**

| Campo | Significado | Alerta |
|---|---|---|
| `r` | Processos aguardando CPU (run queue) | > nº de CPUs = saturação |
| `b` | Processos bloqueados em I/O (estado D) | > 2 = gargalo de I/O |

**memory (KB):**

| Campo | Significado | Alerta |
|---|---|---|
| `swpd` | Swap em uso | > 0 e crescendo = pressão de memória |
| `free` | RAM livre | Valor baixo sozinho não é problema |
| `buff` | Buffer de metadados de disco | — |
| `cache` | Cache de arquivos (liberável) | — |

**swap:**

| Campo | Significado | Alerta |
|---|---|---|
| `si` | Swap in (disco → RAM, KB/s) | > 0 = sistema usando swap ativamente |
| `so` | Swap out (RAM → disco, KB/s) | > 0 = pressão de memória crítica |

**io:**

| Campo | Significado | Alerta |
|---|---|---|
| `bi` | Blocos lidos do disco (blocks/s) | Alto = leitura intensa |
| `bo` | Blocos escritos no disco (blocks/s) | Alto = escrita intensa |

**system:**

| Campo | Significado | Alerta |
|---|---|---|
| `in` | Interrupções por segundo | Muito alto = hardware ou driver problemático |
| `cs` | Context switches por segundo | Muito alto = muitos processos competindo por CPU |

**cpu (%):**

| Campo | Significado | Alerta |
|---|---|---|
| `us` | CPU em user space | App pesada |
| `sy` | CPU em kernel/system | I/O intenso, syscalls |
| `id` | CPU idle | < 10% = saturado |
| `wa` | CPU esperando I/O | > 20% = gargalo de disco |
| `st` | Steal (roubado pelo hypervisor) | > 5% em VM = problema no host |

## Flags essenciais

| Flag | O que faz | Quando usar |
|---|---|---|
| `vmstat 1 5` | 5 amostras a cada 1 segundo | **Triagem inicial padrão** |
| `vmstat 1` | Contínuo a cada 1 segundo | Monitorar incidente ativo |
| `-s` | Estatísticas cumulativas desde boot | Visão histórica geral |
| `-d` | Estatísticas de disco por device | Confirmar I/O por dispositivo |
| `-m` | Estatísticas de slab memory (kernel) | Investigar uso de memória do kernel |
| `-a` | Memória active/inactive | Entender pressão de memória |

## Cenários reais

### Cenário 1: Triagem inicial — sistema lento, causa desconhecida

**Sintoma:** Usuários reportando lentidão, causa desconhecida.

```bash
vmstat 1 5
```

**Leitura do resultado:**

| O que ver | O que significa | Próximo passo |
|---|---|---|
| `r` > nº CPUs | CPU saturada | → `top -c` |
| `wa` > 20% | Gargalo de I/O | → `iostat -x 1` |
| `si`/`so` > 0 | Pressão de memória/swap | → `free -h` + `top M` |
| `b` > 2 | Processos travados em I/O | → `iostat -x 1` |
| `st` > 5% | Hypervisor roubando CPU | → Escalar para time de infra |
| Tudo normal | Problema pode ser de rede ou app | → `ss -tulpn` + logs da app |

---

### Cenário 2: Swap sendo usado ativamente

**Sintoma:** Sistema lento, suspeita de falta de memória.

```bash
vmstat 1 10
```

**Saída preocupante:**
```
 r  b   swpd   free   si   so   ...
 2  0  524288  12000  256  512  ...
 2  0  786432   8000  512  768  ...
```

**Interpretação:**
- `swpd` crescendo = mais memória sendo movida para swap
- `so` (swap out) > 0 = kernel está ativamente paginando para disco — isso é lento
- `si` (swap in) > 0 = dados do swap sendo puxados de volta — thrashing

**O que fazer:** Identificar o processo consumindo mais RAM com `top -c` (ordenar por `M`). Considerar restart ou adicionar memória.

---

### Cenário 3: CPU steal em VM — hypervisor roubando recursos

**Sintoma:** Aplicação lenta sem justificativa, sistema com carga baixa.

```bash
vmstat 1 10
# Observe coluna 'st'
```

**Saída:**
```
us sy id wa st
45 12 38  1  4   # st=4% → borderline
60 15 10  1 14   # st=14% → problema real
```

**Interpretação:**
- `st` = CPU steal = tempo que o kernel queria usar CPU mas o hypervisor negou
- > 5% = outros VMs no mesmo host estão consumindo demais
- A aplicação está sendo prejudicada por vizinhos ruidosos ("noisy neighbor")

**O que fazer:** Escalar para equipe de infraestrutura/cloud. Considerar migrar para outro host ou mudar tipo de instância.

---

### Cenário 4: Alta taxa de context switches

**Sintoma:** CPU alta em `sy`, muitos processos ativos.

```bash
vmstat 1 5
# Observe coluna 'cs' (context switches)
```

**Interpretação:**
- `cs` muito alto (>100.000/s em servidores busy) pode indicar:
  - Muitas threads competindo por locks
  - Configuração incorreta de threads (mais do que CPUs)
  - Polling intensivo

**O que fazer:** Combinar com `perf top` para identificar hot spots, ou analisar configuração de threads da aplicação.

## Cheat Sheet

| Objetivo | Comando |
|---|---|
| Triagem inicial padrão | `vmstat 1 5` |
| Monitorar incidente contínuo | `vmstat 1` |
| Estatísticas cumulativas desde boot | `vmstat -s` |
| I/O por device | `vmstat -d` |
| Memória active/inactive | `vmstat -a 1 5` |
| Salvar para análise posterior | `vmstat 1 60 > /tmp/vmstat-incidente.txt` |

## Combinando com outras ferramentas

| Use com | Quando |
|---|---|
| `top -c` | vmstat mostrou `r` alto (CPU saturada) |
| `iostat -x 1` | vmstat mostrou `wa` alto ou `b` > 2 |
| `free -h` | vmstat mostrou `si`/`so` > 0 (pressão de memória) |
| `sar -u -r` | vmstat é ponto no tempo, sar mostra histórico |
```

**Step 2: Commit**

```bash
git add treinamentos/linux/diagnostico-recursos/04-vmstat.md
git commit -m "feat: add vmstat guide - first tool in any incident triage"
```

---

### Task 6: Guia do iostat

**Files:**
- Create: `treinamentos/linux/diagnostico-recursos/05-iostat.md`

**Step 1: Criar `05-iostat.md`**

```markdown
# iostat — Diagnóstico de I/O de Disco

## O que é

`iostat` (I/O statistics) mostra estatísticas detalhadas de I/O por dispositivo de disco. Use quando `vmstat` mostrar `wa` (I/O wait) alto ou `b` (processos bloqueados) > 0. É a ferramenta para identificar qual disco está saturado e por quê.

> `vmstat` diz "tem problema de I/O". `iostat` diz qual dispositivo e o quão saturado está.

## Anatomia da saída

```bash
$ iostat -x 1
Device   r/s    w/s  rkB/s  wkB/s  rrqm/s wrqm/s  %rrqm  %wrqm r_await w_await aqu-sz rareq-sz wareq-sz  svctm  %util
sda     12.0  245.0  192.0 3920.0    0.0    8.0    0.0    3.2    0.8   48.3    11.8    16.0    16.0    3.9  100.0
sdb      0.5    1.2    8.0   19.2    0.0    0.0    0.0    0.0    0.4    0.3     0.0    16.0    16.0    0.8    0.2
nvme0n1  45.0  120.0  720.0 1920.0    0.0    0.0    0.0    0.0    0.2    0.3     0.1    16.0    16.0    0.1    1.6
```

| Campo | Significado | Alerta |
|---|---|---|
| `r/s` | Leituras por segundo | — |
| `w/s` | Escritas por segundo | — |
| `rkB/s` | KB lidos por segundo | — |
| `wkB/s` | KB escritos por segundo | — |
| `r_await` | Latência média de leitura (ms) | > 20ms HDD, > 1ms SSD = problema |
| `w_await` | Latência média de escrita (ms) | > 20ms HDD, > 1ms SSD = problema |
| `aqu-sz` | Tamanho médio da fila de I/O | > 1 = disco não consegue atender |
| `%util` | % do tempo que o disco estava ocupado | **> 80% = disco saturado** |

> **`%util` é o indicador principal.** 100% = disco no limite. Em SSDs NVMe, `%util` pode ser enganoso (são paralelos) — prefira `aqu-sz` e `r_await`/`w_await`.

## Flags essenciais

| Flag | O que faz | Quando usar |
|---|---|---|
| `-x` | Estatísticas extendidas (inclui %util, await, aqu-sz) | **Sempre** |
| `1` | Atualizar a cada 1 segundo | Monitorar em tempo real |
| `-d` | Apenas estatísticas de dispositivos (sem CPU) | Focar em I/O |
| `-h` | Saída human-readable (KB, MB) | Leitura mais fácil |
| `-p sda` | Apenas o dispositivo especificado | Focar em disco suspeito |
| `-g GROUP sda sdb` | Agrupar dispositivos | RAID / LVM |

## Cenários reais

### Cenário 1: Disco saturado — qual device está no limite?

**Sintoma:** `vmstat` mostra `wa` > 20%, sistema com I/O lento.

```bash
iostat -x 1 5
```

**Saída reveladora:**
```
Device   %util  r_await  w_await  aqu-sz
sda      100.0    0.8     245.3    18.7
sdb        2.1    0.3       0.4     0.0
```

**Interpretação:**
- `sda`: `%util=100%`, `w_await=245ms`, `aqu-sz=18.7` = completamente saturado em escritas
- `sdb`: normal
- Latência de escrita de 245ms em `sda` é o gargalo

**O que fazer:** Identificar qual processo está escrevendo em `sda` com `iotop -aoP` ou `lsof | grep sda`.

---

### Cenário 2: Latência alta mas utilização baixa

**Sintoma:** Aplicação com timeouts de I/O mas `%util` não está em 100%.

```bash
iostat -x 1 10
# Observe r_await e w_await mesmo com %util baixo
```

**Saída:**
```
Device   %util  r_await  w_await
sda       45.0    0.8     890.3
```

**Interpretação:**
- `%util=45%` mas `w_await=890ms` = disco responde devagar mesmo não estando saturado
- Possíveis causas: disco com setores defeituosos, RAID degradado, storage remoto com latência de rede

**O que fazer:** Verificar `dmesg -T | grep -i "sda\|error"` para erros de hardware.

---

### Cenário 3: Write-heavy — banco de dados ou logs sobrecarregando disco

**Sintoma:** wKB/s altíssimo, aplicação de escrita (DB, logs) degradada.

```bash
# Ver evolução das escritas
iostat -x -d 1 30 | grep sda
```

**Interpretação:**
- `wkB/s` > capacidade do disco = escritas se acumulam
- `w_await` crescendo = fila de escrita aumentando
- `aqu-sz` crescendo = confirmação de fila acumulada

**O que fazer:** Considerar throttling da aplicação, mover logs para outro volume, ou otimizar frequência de flush.

---

### Cenário 4: SSD NVMe — interpretar corretamente

**Sintoma:** NVMe com `%util` alto mas performance parece OK.

```bash
iostat -x 1 5
# Para NVMe, foque em r_await, w_await e aqu-sz
```

**Interpretação para NVMe:**
- `%util` em NVMe é menos significativo (processamento paralelo)
- `r_await` < 0.2ms e `w_await` < 0.5ms = saudável
- `aqu-sz` > 4 = fila real acumulando = saturação real

## Cheat Sheet

| Objetivo | Comando |
|---|---|
| Triagem de I/O (padrão) | `iostat -x 1 5` |
| Monitorar disco específico | `iostat -x -p sda 1` |
| Human-readable contínuo | `iostat -xh 1` |
| Identificar write-heavy | `iostat -x 1 \| grep -v "^$" \| awk '$7>1000'` |
| Latência por device | `iostat -x 1 5 \| awk 'NR>3 {print $1, $10, $11}'` |

## Combinando com outras ferramentas

| Use com | Quando |
|---|---|
| `vmstat 1` | Confirmar I/O wait geral antes de usar iostat |
| `iotop -aoP` | iostat identificou disco saturado, iotop identifica o processo |
| `lsof \| grep /dev/sda` | Processos com o device aberto |
| `dmesg -T \| grep sda` | iostat mostra latência estranha, dmesg revela erros de hardware |
| `sar -d` | iostat é tempo real, sar mostra histórico de I/O |
```

**Step 2: Commit**

```bash
git add treinamentos/linux/diagnostico-recursos/05-iostat.md
git commit -m "feat: add iostat guide - disk I/O saturation diagnosis"
```

---

### Task 7: Guia do sar

**Files:**
- Create: `treinamentos/linux/diagnostico-recursos/06-sar.md`

**Step 1: Criar `06-sar.md`**

```markdown
# sar — Histórico e Série Temporal de Recursos

## O que é

`sar` (System Activity Reporter) coleta e reporta **dados históricos** de CPU, memória, I/O e rede. É a ferramenta para responder "o que aconteceu às 14h de ontem?" — indispensável em análise post-mortem e para estabelecer baseline de performance.

> Enquanto `vmstat` e `top` mostram o presente, `sar` mostra o passado.

## Pré-requisitos

`sar` faz parte do pacote `sysstat`. Os dados são coletados automaticamente pelo serviço `sa1` (normalmente a cada 10 minutos) e armazenados em `/var/log/sa/` ou `/var/log/sysstat/`.

```bash
# Verificar se está instalado e coletando
systemctl status sysstat
ls /var/log/sa/

# Instalar se necessário
apt install sysstat   # Debian/Ubuntu
yum install sysstat   # RHEL/CentOS
```

## Anatomia da saída

```bash
$ sar -u 1 5
Linux 5.15.0 (hostname)   01/20/2025   _x86_64_  (4 CPU)

15:30:01     CPU     %user   %nice  %system  %iowait   %steal    %idle
15:30:02     all     78.25    0.00    12.44     2.81      0.00     6.50
15:30:03     all     75.12    0.00    14.33     3.12      0.00     7.43
15:30:04     all     82.44    0.00    11.22     1.89      0.00     4.45
```

| Campo | Significado |
|---|---|
| Timestamp | Horário exato da amostra |
| `%user` | CPU em user space |
| `%system` | CPU em kernel space |
| `%iowait` | CPU esperando I/O |
| `%steal` | CPU roubado pelo hypervisor |
| `%idle` | CPU ociosa |

## Flags essenciais

| Flag | O que reporta | Equivalente em tempo real |
|---|---|---|
| `-u` | CPU | `vmstat` coluna cpu / `top` |
| `-r` | Memória (RAM e swap) | `free -h` |
| `-d` | I/O por dispositivo de disco | `iostat -x` |
| `-n DEV` | Tráfego de rede por interface | `ip -s link` |
| `-b` | I/O geral (transferências, blocos) | `vmstat` coluna io |
| `-q` | Load average e run queue | `vmstat` coluna procs |
| `-W` | Estatísticas de swap | `vmstat` coluna swap |
| `-A` | Todos os relatórios | Visão completa |

**Opções de tempo:**

| Opção | O que faz |
|---|---|
| `sar -u 1 10` | 10 amostras a cada 1 segundo (tempo real) |
| `sar -u -f /var/log/sa/sa20` | Ler arquivo histórico do dia 20 |
| `sar -u --since "14:00:00" --until "15:00:00"` | Filtrar intervalo de tempo |
| `sar -u -s 14:00:00 -e 15:00:00` | Equivalente (forma curta) |

## Cenários reais

### Cenário 1: Post-mortem — o que aconteceu às 14h?

**Sintoma:** Incidente ocorreu às 14h, sistema já está normal, precisa investigar.

```bash
# CPU do dia atual, filtrado das 13h às 15h
sar -u -s 13:00:00 -e 15:00:00

# CPU de um dia específico (arquivo sa20 = dia 20 do mês)
sar -u -f /var/log/sa/sa20 -s 13:00:00 -e 15:00:00

# Memória no mesmo período
sar -r -f /var/log/sa/sa20 -s 13:00:00 -e 15:00:00
```

**Interpretação:**
- Correlacione o timestamp do pico com eventos conhecidos (deploy, cron job, aumento de tráfego)
- `%iowait` alto naquele horário → o gargalo era de disco
- `%steal` alto → problema de hypervisor

---

### Cenário 2: Estabelecer baseline — como é o dia normal?

**Sintoma:** Precisa definir limites de alerta realistas.

```bash
# CPU média por hora do dia de hoje
sar -u

# Memória ao longo do dia
sar -r

# I/O ao longo do dia
sar -d

# Rede ao longo do dia
sar -n DEV
```

**Interpretação:**
- Identifique horários de pico natural (ex: 9h-10h ao início do expediente)
- Identifique baseline idle (madrugada)
- Use esses valores para calibrar alertas (não alertar no pico normal)

---

### Cenário 3: Memory leak progressivo — confirmar crescimento ao longo do tempo

**Sintoma:** Suspeita de vazamento de memória, precisa confirmar tendência.

```bash
# Memória do dia (kbmemused = RAM em uso em KB)
sar -r -f /var/log/sa/sa20 | awk '{print $1, $4, $5}'
#                                         time  kbmemused  %memused
```

**Saída:**
```
00:00:01  4194304  26.32
06:00:01  4456448  27.97
12:00:01  5242880  32.91
18:00:01  6291456  39.48
23:50:01  7340032  46.07
```

**Interpretação:**
- Memória cresceu de 26% para 46% em 24 horas sem cair = crescimento linear consistente = memory leak confirmado
- Taxa: ~0.85% por hora → em ~55 horas o sistema fica sem memória

---

### Cenário 4: Correlacionar CPU + Memória + I/O em um período

**Sintoma:** Incidente complexo, múltiplos recursos envolvidos.

```bash
# Gerar relatório completo de um período
sar -u -r -d -s 14:00:00 -e 15:30:00 -f /var/log/sa/sa20 > /tmp/incident-20250120-14h.txt
```

**Interpretação:**
- Correlacione timestamps entre as seções
- Ex: CPU spike às 14:15 + iowait alto às 14:16 + memória subindo às 14:17 = sequência causal

## Cheat Sheet

| Objetivo | Comando |
|---|---|
| CPU hoje | `sar -u` |
| CPU intervalo específico | `sar -u -s 14:00:00 -e 15:00:00` |
| CPU dia específico | `sar -u -f /var/log/sa/sa20` |
| Memória hoje | `sar -r` |
| I/O de disco hoje | `sar -d` |
| Rede hoje | `sar -n DEV` |
| Swap hoje | `sar -W` |
| Load average histórico | `sar -q` |
| Relatório completo de um dia | `sar -A -f /var/log/sa/sa20 > relatorio.txt` |
| Onde estão os arquivos históricos | `ls /var/log/sa/` |

## Combinando com outras ferramentas

| Use com | Quando |
|---|---|
| `vmstat 1` | sar identificou o período de problema, vmstat para detalhar em tempo real |
| `dmesg -T` | sar mostrou pico de memória, dmesg verifica se houve OOM kill |
| `journalctl` | Correlacionar logs de serviço com os picos históricos do sar |
| `iostat -x` | sar -d identificou período com I/O alto, iostat para drill-down atual |
```

**Step 2: Commit**

```bash
git add treinamentos/linux/diagnostico-recursos/06-sar.md
git commit -m "feat: add sar guide - historical resource analysis and post-mortem"
```

---

### Task 8: Guia do systemd-cgtop

**Files:**
- Create: `treinamentos/linux/diagnostico-recursos/07-systemd-cgtop.md`

**Step 1: Criar `07-systemd-cgtop.md`**

```markdown
# systemd-cgtop — Consumo por Serviço e Cgroup

## O que é

`systemd-cgtop` exibe o consumo de recursos (CPU, memória, I/O) **agrupado por cgroup** — serviços systemd, containers Docker/Podman, e slices. Use quando precisar saber qual **serviço específico** está consumindo recursos, sem precisar mapear PIDs manualmente.

> `top` mostra processos individuais. `systemd-cgtop` mostra serviços e containers como unidades.

## Anatomia da saída

```
Control Group                     Tasks   %CPU   Memory  Input/s Output/s
/                                   312   89.4     7.2G        -        -
/system.slice                       180   78.2     4.1G        -        -
/system.slice/mysql.service          42   65.3     3.2G        -    24.5M
/system.slice/nginx.service          12    8.7   128.0M        -        -
/system.slice/sshd.service            2    0.1    12.0M        -        -
/user.slice                          30    8.5   512.0M        -        -
/docker                              85   45.2     2.8G        -        -
/docker/a1b2c3d4e5f6                 12   38.1     2.1G        -    18.2M
```

| Campo | Significado | O que observar |
|---|---|---|
| `Control Group` | Path do cgroup (serviço, slice, container) | Hierarquia de grupos |
| `Tasks` | Número de processos/threads no cgroup | Proliferação de processos |
| `%CPU` | CPU consumida pelo cgroup e descendentes | > 80% por serviço = suspeito |
| `Memory` | RAM em uso pelo cgroup | Crescimento = leak |
| `Input/s` | I/O de leitura do cgroup | — |
| `Output/s` | I/O de escrita do cgroup | Escrita intensa |

### Hierarquia de cgroups

```
/                           ← raiz (total do sistema)
├── /system.slice           ← serviços systemd
│   ├── /nginx.service
│   ├── /mysql.service
│   └── /cron.service
├── /user.slice             ← sessões de usuário
├── /docker                 ← containers Docker
│   └── /docker/CONTAINER_ID
└── /kubepods               ← pods Kubernetes (se presente)
```

## Flags essenciais

| Flag | O que faz | Quando usar |
|---|---|---|
| `-n 1` | Captura única (não interativa) | Scripts, logging |
| `-d 2` | Atualizar a cada 2 segundos | Monitoramento contínuo |
| `--order=cpu` | Ordenar por CPU | CPU alta por serviço |
| `--order=memory` | Ordenar por memória | Memory hog por serviço |
| `--order=io` | Ordenar por I/O | Serviço com I/O intenso |
| `-r` | Mostrar raw bytes (não formatado) | Scripts e parsing |
| `--depth=3` | Profundidade da hierarquia | Containers dentro de serviços |

## Cenários reais

### Cenário 1: Qual serviço está consumindo CPU?

**Sintoma:** `top` mostra CPU alta, mas há muitos processos do mesmo serviço.

```bash
# Visão interativa ordenada por CPU
systemd-cgtop --order=cpu

# Captura única para log
systemd-cgtop -n 1 --order=cpu
```

**Saída:**
```
Control Group                          %CPU   Memory
/system.slice/mysql.service            72.3     3.2G
/system.slice/nginx.service             8.7   128.0M
```

**Interpretação:**
- `mysql.service` usando 72.3% de CPU = candidato principal
- Agora vá investigar especificamente o MySQL: `SHOW PROCESSLIST;` ou `pt-query-digest`

---

### Cenário 2: Identificar container Docker consumindo memória

**Sintoma:** Memória esgotando, múltiplos containers rodando.

```bash
# Ordenar por memória, focar em docker
systemd-cgtop --order=memory --depth=4 | grep docker
```

**Saída:**
```
/docker                             2.8G
/docker/a1b2c3d4e5f6                2.1G    ← container específico
/docker/f6e5d4c3b2a1               640.0M
```

**Interpretação:**
- Container `a1b2c3d4e5f6` usando 2.1GB
- Identificar o container: `docker inspect a1b2c3d4e5f6 | grep -i name`

---

### Cenário 3: Serviço com I/O intenso em produção

**Sintoma:** `iostat` mostra disco saturado, não sabe qual serviço.

```bash
# Ordenar por I/O
systemd-cgtop --order=io
```

**Saída:**
```
Control Group                      Output/s
/system.slice/elasticsearch.service   48.2M
/system.slice/mysql.service            2.4M
```

**Interpretação:**
- Elasticsearch escrevendo 48MB/s = candidate para o gargalo de I/O
- Verificar configuração de flush/merge do Elasticsearch

---

### Cenário 4: Monitorar serviço específico durante operação

**Sintoma:** Precisa monitorar consumo de um serviço durante deploy ou operação de risco.

```bash
# Monitorar apenas o serviço mysql a cada 2 segundos
watch -n 2 "systemd-cgtop -n 1 | grep mysql"

# Ou usar systemctl diretamente
systemctl status mysql.service
# (mostra memória atual e CPU na saída do status)
```

## Cheat Sheet

| Objetivo | Comando |
|---|---|
| Visão geral interativa | `systemd-cgtop` |
| Ordenar por CPU | `systemd-cgtop --order=cpu` |
| Ordenar por memória | `systemd-cgtop --order=memory` |
| Ordenar por I/O | `systemd-cgtop --order=io` |
| Captura única para log | `systemd-cgtop -n 1` |
| Incluir containers (mais profundo) | `systemd-cgtop --depth=5` |
| Ver apenas docker | `systemd-cgtop -n 1 \| grep docker` |
| Limites de cgroup de um serviço | `systemctl show mysql.service \| grep -i memory` |
| Ver cgroup de um PID | `cat /proc/PID/cgroup` |

## Combinando com outras ferramentas

| Use com | Quando |
|---|---|
| `top -c` | cgtop identificou o serviço, top mostra threads individuais |
| `journalctl -u mysql.service` | Logs do serviço identificado como culpado |
| `systemctl show SERVICE \| grep Memory` | Ver limites configurados de memória do cgroup |
| `docker stats` | cgtop identificou container, docker stats para mais detalhes |
```

**Step 2: Commit**

```bash
git add treinamentos/linux/diagnostico-recursos/07-systemd-cgtop.md
git commit -m "feat: add systemd-cgtop guide - resource usage by service and cgroup"
```

---

### Task 9: Guia do lsof

**Files:**
- Create: `treinamentos/linux/diagnostico-recursos/08-lsof.md`

**Step 1: Criar `08-lsof.md`**

```markdown
# lsof — Arquivos e File Descriptors Abertos

## O que é

`lsof` (list open files) lista todos os **arquivos abertos por processos** — e no Linux, tudo é arquivo: arquivos regulares, sockets de rede, pipes, dispositivos, file descriptors. Use para investigar:
- **File descriptor exhaustion** ("too many open files")
- Qual processo está usando uma porta de rede
- Arquivo "deletado" mas ainda consumindo espaço em disco
- O que um processo está fazendo no sistema de arquivos

> Regra Linux: tudo é arquivo. lsof vê tudo.

## Anatomia da saída

```bash
$ lsof -p 1234
COMMAND  PID     USER   FD   TYPE DEVICE SIZE/OFF    NODE NAME
python3  1234 www-data  cwd    DIR  8,1       4096  123456 /app
python3  1234 www-data  txt    REG  8,1     3748224  78901 /usr/bin/python3
python3  1234 www-data  mem    REG  8,1     1956352  45678 /lib/x86_64-linux-gnu/libc.so
python3  1234 www-data    0u   CHR  136,0      0t0       3 /dev/pts/0
python3  1234 www-data    1u   CHR  136,0      0t0       3 /dev/pts/0
python3  1234 www-data    2u   CHR  136,0      0t0       3 /dev/pts/0
python3  1234 www-data    3u  IPv4  567890      0t0     TCP *:8080 (LISTEN)
python3  1234 www-data    4u  IPv4  567891      0t0     TCP 10.0.0.1:8080->10.0.0.2:54321 (ESTABLISHED)
python3  1234 www-data    5r   REG  8,1     1048576  98765 /app/data.db
python3  1234 www-data    6w   REG  8,1           0  11111 /app/logs/app.log (deleted)
```

| Campo | Significado | O que observar |
|---|---|---|
| `COMMAND` | Nome do processo | — |
| `PID` | ID do processo | — |
| `USER` | Usuário | Processos de usuário inesperado |
| `FD` | File descriptor | Número crescente = acúmulo |
| `TYPE` | Tipo de arquivo | Ver tabela abaixo |
| `DEVICE` | Dispositivo | — |
| `SIZE/OFF` | Tamanho do arquivo | Arquivo crescendo = log não rotacionado |
| `NAME` | Caminho ou endereço | `(deleted)` = arquivo deletado ainda aberto |

### Tipos de FD (campo FD)

| FD | Significado |
|---|---|
| `0u`, `1u`, `2u` | stdin, stdout, stderr |
| `3u`, `4r`, `5w` | Arquivo aberto (u=leitura+escrita, r=leitura, w=escrita) |
| `cwd` | Diretório atual do processo |
| `txt` | Executável do processo |
| `mem` | Arquivo mapeado em memória (biblioteca) |

### Tipos de arquivo (campo TYPE)

| TYPE | Significado |
|---|---|
| `REG` | Arquivo regular |
| `DIR` | Diretório |
| `IPv4` / `IPv6` | Socket de rede |
| `TCP` / `UDP` | Protocolo |
| `FIFO` | Pipe |
| `CHR` | Dispositivo de caractere |
| `BLK` | Dispositivo de bloco |
| `unix` | Socket Unix |

## Flags essenciais

| Flag | O que faz | Quando usar |
|---|---|---|
| `-p PID` | Arquivos de um processo específico | Investigar processo suspeito |
| `-u usuario` | Arquivos de processos de um usuário | Isolar por dono |
| `-i :8080` | Quem está usando a porta 8080 | Conflito de porta |
| `-i TCP` | Todos os sockets TCP abertos | Visão de rede |
| `-i TCP:80,443` | Sockets nas portas 80 e 443 | Monitorar web server |
| `+D /diretorio` | Todos os processos com arquivos nesse dir | Investigar uso de diretório |
| `-n` | Não resolver nomes DNS (mais rápido) | **Sempre em produção** |
| `-P` | Não resolver nomes de porta (mais rápido) | **Sempre em produção** |
| `\| wc -l` | Contar total de FDs | Medir pressão de FDs |

## Cenários reais

### Cenário 1: "Too many open files" — file descriptor exhaustion

**Sintoma:** Aplicação retorna erro `EMFILE: too many open files` ou `accept: too many open files`.

```bash
# Ver limite atual e uso de um processo
PID=1234
cat /proc/$PID/limits | grep "open files"
lsof -p $PID | wc -l

# Ver os tipos de FD para identificar o vazamento
lsof -p $PID | awk '{print $5}' | sort | uniq -c | sort -rn

# Limite global do sistema
cat /proc/sys/fs/file-max
cat /proc/sys/fs/file-nr  # usado / livre / máximo
```

**Interpretação:**
- Se `lsof -p PID | wc -l` ≈ limite de `open files` = exausto
- Se muitos FDs são `IPv4/TCP (ESTABLISHED)` = connection leak
- Se muitos FDs são `REG` = arquivo aberto e não fechado

**O que fazer:**
```bash
# Ver limite atual (soft e hard limit)
ulimit -n

# Aumentar temporariamente (para processo existente não funciona, apenas novos)
ulimit -n 65536

# Configuração permanente em /etc/security/limits.conf
# www-data soft nofile 65536
# www-data hard nofile 65536
```

---

### Cenário 2: Qual processo está usando a porta 8080?

**Sintoma:** `bind: address already in use` ao tentar iniciar serviço.

```bash
# Identificar quem está na porta 8080
lsof -i :8080 -n -P

# Ou mais rápido
ss -tlnp | grep :8080
```

**Saída:**
```
COMMAND  PID     USER   FD   TYPE  DEVICE SIZE/OFF NODE NAME
python3  1234 www-data   3u  IPv4  567890      0t0  TCP *:8080 (LISTEN)
```

**Interpretação:**
- `python3` com PID `1234` está escutando na porta `8080`
- Se for um processo antigo travado: `kill -15 1234`

---

### Cenário 3: Arquivo deletado mas ainda consumindo espaço

**Sintoma:** `df` mostra disco cheio mas `du` mostra pouco uso. Arquivo foi deletado mas o espaço não foi liberado.

```bash
# Encontrar arquivos deletados ainda abertos (os que ainda consomem espaço)
lsof | grep deleted

# Filtrar os maiores
lsof | grep deleted | awk '{print $7, $1, $2, $9}' | sort -rn | head -20
```

**Saída:**
```
10737418240 nginx   5678   /var/log/nginx/access.log (deleted)
```

**Interpretação:**
- `nginx` com PID `5678` tem o arquivo `access.log` deletado mas ainda aberto
- O arquivo ocupa 10GB e o espaço não será liberado até que o processo feche o FD

**O que fazer:**
```bash
# Opção 1: Reiniciar o processo (libera o FD e o espaço)
systemctl restart nginx

# Opção 2: Truncar o arquivo sem reiniciar (libera espaço imediatamente)
> /proc/5678/fd/3   # fd 3 é o FD do arquivo
# ou
truncate -s 0 /proc/5678/fd/3
```

---

### Cenário 4: O que um processo está acessando (investigação)

**Sintoma:** Processo suspeito ou comportamento inesperado.

```bash
# Visão completa do que o processo acessa
lsof -p 1234 -n -P

# Apenas conexões de rede
lsof -p 1234 -i -n -P

# Apenas arquivos regulares
lsof -p 1234 | grep REG
```

**Interpretação:**
- Sockets TCP para IPs externos inesperados = tráfego suspeito
- Acesso a arquivos de configuração/credenciais = verificar se é legítimo
- Muitos FDs em `/tmp` = pode ser arquivo temporário não limpo

## Cheat Sheet

| Objetivo | Comando |
|---|---|
| Todos os FDs de um processo | `lsof -p PID -n -P` |
| Contar FDs de um processo | `lsof -p PID \| wc -l` |
| Quem usa a porta X | `lsof -i :8080 -n -P` |
| Todos os sockets TCP | `lsof -i TCP -n -P` |
| Arquivos deletados ainda abertos | `lsof \| grep deleted` |
| Processos acessando um diretório | `lsof +D /var/log` |
| Arquivos abertos por usuário | `lsof -u www-data -n -P` |
| Conexões de um processo | `lsof -p PID -i -n -P` |
| Limite de FD do processo | `cat /proc/PID/limits \| grep files` |
| Uso global de FDs do sistema | `cat /proc/sys/fs/file-nr` |

## Combinando com outras ferramentas

| Use com | Quando |
|---|---|
| `ps aux` | Identificar o processo antes de usar lsof |
| `ss -tlnp` | Alternativa mais rápida para verificar portas |
| `strace -p PID` | lsof identificou arquivo suspeito, strace monitora syscalls |
| `dmesg` | lsof mostra FDs acumulando, dmesg confirma se houve OOM kill |
| `systemctl restart` | Liberar FDs de arquivo deletado reiniciando o serviço |
```

**Step 2: Commit**

```bash
git add treinamentos/linux/diagnostico-recursos/08-lsof.md
git commit -m "feat: add lsof guide - open files and file descriptor diagnostics"
```

---

### Task 10: Atualizar README principal do Zenkai Lab

**Files:**
- Modify: `README.md`

**Step 1: Adicionar a nova seção Linux no README principal**

Localizar a seção `## Treinamentos Disponíveis` e adicionar após a seção `Cloud`:

```markdown
### Linux

| Treinamento | Descrição | Ferramentas |
|---|---|---|
| [Diagnóstico de Recursos](./treinamentos/linux/diagnostico-recursos/) | Guia operacional para SREs diagnosticarem CPU, memória, I/O e processos em produção | ps, top, dmesg, vmstat, iostat, sar, systemd-cgtop, lsof |
```

**Step 2: Commit**

```bash
git add README.md
git commit -m "docs: add Linux diagnostics guide to main README"
```
