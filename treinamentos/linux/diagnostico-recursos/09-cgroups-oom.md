# cgroups, OOM e Motivo de Finalização

## O que este guia responde

Quando um processo ou serviço foi finalizado, este guia ajuda a responder:

- foi OOM global do kernel?
- foi limite do cgroup (`memory.max`)?
- o `systemd-oomd` matou a unidade?
- a unidade inteira caiu por `OOMPolicy=kill`?
- houve pressão de memória sem kill, mas com throttling ou reclaim?

## Ordem de investigação

### 1. Verifique o kernel

```bash
dmesg -T | grep -Ei 'oom|killed process|out of memory'
journalctl -k -g 'oom|killed process|Out of memory'
```

Se aparecer `Killed process`, houve OOM global do kernel ou kill associado a evento de memória observado no kernel.

### 2. Verifique a unidade do systemd

```bash
systemctl status SERVICE
systemctl show SERVICE -p ControlGroup -p OOMPolicy -p MemoryCurrent -p MemoryPeak -p MemoryHigh -p MemoryMax
journalctl -u SERVICE
```

Use `status` para leitura humana. Use `show` como fonte estável para automação e runbook.

### 3. Inspecione o cgroup da unidade

Primeiro obtenha o path:

```bash
systemctl show SERVICE -p ControlGroup
```

Depois consulte:

```bash
cat /sys/fs/cgroup/CGROUP_PATH/memory.current
cat /sys/fs/cgroup/CGROUP_PATH/memory.peak
cat /sys/fs/cgroup/CGROUP_PATH/memory.events
cat /sys/fs/cgroup/CGROUP_PATH/memory.events.local
```

Campos importantes em `memory.events`:

- `high`: o grupo bateu em `memory.high` e foi pressionado
- `max`: o grupo tentou passar de `memory.max`
- `oom`: houve condição de OOM no cgroup
- `oom_kill`: processos do cgroup foram mortos por OOM
- `oom_group_kill`: kill em grupo

### 4. Verifique userspace OOM killer

```bash
oomctl
journalctl -u systemd-oomd
```

Em hosts com `systemd-oomd`, o encerramento pode ter vindo do userspace OOM daemon, não do OOM global do kernel.

## Conceitos essenciais

### OOM global do host

O kernel entra em OOM quando não consegue satisfazer alocação importante e decide matar algum processo.

Sinais típicos:

- `dmesg` com `Out of memory: Killed process`
- forte pressão de memória no host inteiro

### OOM do cgroup

O cgroup bate em seu limite e o evento fica registrado em `memory.events`, mesmo quando o host como um todo ainda não morreu de memória.

Sinais típicos:

- `memory.max` configurado
- `memory.events` com `max`, `oom` ou `oom_kill`
- `systemctl show SERVICE -p MemoryMax`

### `OOMPolicy=kill`

Se um processo da unidade morre por OOM e a política é `kill`, o systemd pode encerrar o restante do grupo da unidade.

Sinal típico:

- um processo é vítima inicial, mas a unidade inteira cai logo depois

### Pressão sem kill

Nem todo incidente de memória termina em kill. O grupo pode sofrer reclaim e throttling.

Sinais típicos:

- `memory.events` com `high`
- PSI de memória elevado

```bash
cat /proc/pressure/memory
```

## Cenários reais

### Cenário 1: Serviço Java morreu e o host não caiu

```bash
systemctl show myapp.service -p ControlGroup -p MemoryCurrent -p MemoryMax -p OOMPolicy
cat /sys/fs/cgroup/CGROUP_PATH/memory.events
```

**Interpretação:**
- se `MemoryMax` existe e `oom_kill` subiu, o problema foi o limite do cgroup, não falta de RAM global necessariamente

### Cenário 2: Um processo morreu e a unidade inteira caiu

```bash
systemctl show myapp.service -p OOMPolicy
```

**Interpretação:**
- com `OOMPolicy=kill`, a unidade pode ser encerrada como grupo após um OOM em um processo membro

### Cenário 3: Latência e reclaim, sem kill

```bash
cat /sys/fs/cgroup/CGROUP_PATH/memory.events
cat /proc/pressure/memory
```

**Interpretação:**
- `high` subindo com PSI alto indica contenção real antes do colapso

## Cheat Sheet

| Objetivo | Comando |
|---|---|
| Ver OOM do kernel | `journalctl -k -g 'oom\|killed process\|Out of memory'` |
| Ver unidade e limites | `systemctl show SERVICE -p ControlGroup -p OOMPolicy -p MemoryCurrent -p MemoryHigh -p MemoryMax` |
| Ver eventos do cgroup | `cat /sys/fs/cgroup/CGROUP_PATH/memory.events` |
| Ver pico de memória | `cat /sys/fs/cgroup/CGROUP_PATH/memory.peak` |
| Ver OOM do userspace daemon | `oomctl` |
| Ver pressão de memória | `cat /proc/pressure/memory` |

## Referências Oficiais

- cgroup v2 e `memory.events`: https://docs.kernel.org/6.6/admin-guide/cgroup-v2.html
- OOM no kernel: https://docs.kernel.org/6.8/mm/oom.html
- PSI: https://docs.kernel.org/6.10/accounting/psi.html
- `systemd.service` e `OOMPolicy=`: https://www.freedesktop.org/software/systemd/man/latest/systemd.service.html
- `systemd.resource-control`: https://www.freedesktop.org/software/systemd/man/latest/systemd.resource-control.html
- `systemd-oomd`: https://www.freedesktop.org/software/systemd/man/latest/systemd-oomd.html
- `oomctl`: https://www.freedesktop.org/software/systemd/man/latest/oomctl.html
