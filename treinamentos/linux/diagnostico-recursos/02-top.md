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
