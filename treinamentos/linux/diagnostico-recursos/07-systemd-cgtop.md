# systemd-cgtop — Consumo por Serviço e Cgroup

## O que é

`systemd-cgtop` mostra consumo de CPU, memória e I/O agrupado por cgroup. É útil para sair do nível de PID e enxergar a unidade do systemd ou o slice responsável pela pressão no host.

> Atenção: os números dependem de accounting habilitado. Sem `MemoryAccounting=` e `IOAccounting=`, memória e I/O podem aparecer incompletos ou vazios.

## Anatomia da saída

```text
Control Group                     Tasks   %CPU   Memory  Input/s Output/s
/                                   312   89.4     7.2G        -        -
/system.slice                       180   78.2     4.1G        -        -
/system.slice/mysql.service          42   65.3     3.2G        -    24.5M
/system.slice/nginx.service          12    8.7   128.0M        -        -
```

| Campo | Significado | O que observar |
|---|---|---|
| `Control Group` | Path do cgroup | Unidade, slice ou scope |
| `Tasks` | Quantidade de tasks | Explosão de processos/threads |
| `%CPU` | CPU do grupo e descendentes | Serviço dominante |
| `Memory` | Memória contabilizada do grupo | Requer accounting |
| `Input/s`, `Output/s` | I/O do grupo | Requer accounting |

## Pré-checagem importante

Antes de confiar nos números:

```bash
systemctl show SERVICE -p CPUAccounting -p MemoryAccounting -p IOAccounting -p TasksAccounting
```

Se `MemoryAccounting=no` ou `IOAccounting=no`, trate a saída como parcial.

## Flags essenciais

| Flag | O que faz | Quando usar |
|---|---|---|
| `-n 1` | Captura única | Script e evidência |
| `-d 2` | Atualiza a cada 2s | Incidente ativo |
| `--order=cpu` | Ordena por CPU | CPU alta |
| `--order=memory` | Ordena por memória | Pressão de memória |
| `--order=io` | Ordena por I/O | Storage |
| `--depth=3` | Aumenta profundidade | Hierarquia complexa |
| `-r` | Raw bytes | Parsing |

## Cenários reais

### Cenário 1: Qual serviço está consumindo CPU

```bash
systemd-cgtop -n 1 --order=cpu
```

Depois confirme na unidade:

```bash
systemctl show SERVICE -p CPUUsageNSec -p TasksCurrent
```

### Cenário 2: Pressão de memória por serviço

```bash
systemd-cgtop -n 1 --order=memory
systemctl show SERVICE -p MemoryCurrent -p MemoryPeak -p MemoryHigh -p MemoryMax
```

> Para motivo de finalização, a referência mais forte é o cgroup da unidade, não apenas a tela do `cgtop`.

### Cenário 3: I/O por grupo

```bash
systemd-cgtop -n 1 --order=io
systemctl show SERVICE -p IOAccounting
```

Se `IOAccounting=no`, complemente com `iostat`, `iotop` e `lsof`.

### Cenário 4: Descobrir o cgroup da unidade

```bash
systemctl show SERVICE -p ControlGroup
systemd-cgls
cat /proc/PID/cgroup
```

## Cheat Sheet

| Objetivo | Comando |
|---|---|
| Visão geral | `systemd-cgtop` |
| Captura única | `systemd-cgtop -n 1` |
| Ordenar por CPU | `systemd-cgtop -n 1 --order=cpu` |
| Ordenar por memória | `systemd-cgtop -n 1 --order=memory` |
| Ordenar por I/O | `systemd-cgtop -n 1 --order=io` |
| Ver accounting da unidade | `systemctl show SERVICE -p CPUAccounting -p MemoryAccounting -p IOAccounting` |
| Ver consumo estável da unidade | `systemctl show SERVICE -p MemoryCurrent -p MemoryPeak -p TasksCurrent` |
| Ver cgroup | `systemctl show SERVICE -p ControlGroup` |

## Combinando com outras ferramentas

| Use com | Quando |
|---|---|
| `top -c` | Você quer sair do serviço para o PID específico |
| `journalctl -u SERVICE` | Correlacionar consumo com logs da unidade |
| `systemctl show` | Interface estável para limites e métricas |
| [09-cgroups-oom.md](./09-cgroups-oom.md) | Serviço foi encerrado por pressão de memória ou política |

## Referências Oficiais

- `systemd-cgtop`: https://www.freedesktop.org/software/systemd/man/latest/systemd-cgtop.html
- Controle de recursos no systemd: https://www.freedesktop.org/software/systemd/man/latest/systemd.resource-control.html
- `systemctl show`: https://www.freedesktop.org/software/systemd/man/latest/systemctl.html
