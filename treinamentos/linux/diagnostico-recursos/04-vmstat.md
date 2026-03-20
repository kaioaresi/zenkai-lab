# vmstat — Triagem Geral de Recursos

## O que é

`vmstat` oferece uma visão compacta de CPU, run queue, memória, swap, I/O e atividade do kernel. É excelente como primeira triagem.

> Regra prática: comece com `vmstat 1 5` e ignore a primeira linha de métricas, porque ela resume desde o boot.

## Anatomia da saída

```text
$ vmstat 1 5
procs -----------memory---------- ---swap-- -----io---- -system-- ------cpu-----
 r  b   swpd   free   buff  cache   si   so    bi    bo   in   cs us sy id wa st
 3  0      0 423000 128000 2637000    0    0     0   142  892 1823 78 12  6  4  0
 2  0      0 419000 128000 2637000    0    0     0    88  756 1654 75 14  8  3  0
 4  2      0 398000 128000 2637000    0  124   892  1456 1234 2890 65 18  2 15  0
 3  4   8192 312000 128000 2600000  256  512  2048  4096 2456 4123 45 22  1 32  0
```

## Colunas importantes

### Processos

| Campo | Significado | Alerta |
|---|---|---|
| `r` | Processos prontos para CPU | Persistentemente acima do número de CPUs sugere saturação |
| `b` | Processos bloqueados | Pode indicar I/O, reclaim ou locks |

### Memória e swap

| Campo | Significado | Alerta |
|---|---|---|
| `swpd` | Swap em uso | Sozinho não prova problema |
| `si` | Swap in | Atividade de swap em andamento |
| `so` | Swap out | Pressão de memória em andamento |

> `swpd` pode ficar alto por muito tempo sem crise aguda. Para pressão ativa, olhe `si` e `so`.

### I/O

| Campo | Significado | Observação |
|---|---|---|
| `bi` | Blocos lidos | Tendência importa mais que valor isolado |
| `bo` | Blocos escritos | Tendência importa mais que valor isolado |

### Kernel

| Campo | Significado | Observação |
|---|---|---|
| `in` | Interrupções por segundo | Alto sozinho não fecha diagnóstico |
| `cs` | Context switches por segundo | Muito alto pode indicar contenção, lock ou excesso de threads |

### CPU

| Campo | Significado | Alerta |
|---|---|---|
| `us` | User space | Aplicação usando CPU |
| `sy` | Kernel space | Syscalls, I/O, rede, locks |
| `id` | Idle | Muito baixo sugere saturação |
| `wa` | Espera por I/O | Alto sugere storage ou reclaim lento |
| `st` | CPU steal | Relevante em VMs |

## Flags essenciais

| Flag | O que faz | Quando usar |
|---|---|---|
| `vmstat 1 5` | 5 amostras em 1s | Triagem inicial |
| `vmstat 1` | Contínuo | Incidente ativo |
| `-s` | Estatísticas cumulativas | Visão geral desde o boot |
| `-a` | Active/inactive memory | Pressão de memória |
| `-m` | Slab | Kernel memory |
| `-d` | Estatísticas por device | Apenas confirmação superficial; para profundidade prefira `iostat` |

## Cenários reais

### Cenário 1: Triagem inicial

```bash
vmstat 1 5
```

| O que ver | O que significa | Próximo passo |
|---|---|---|
| `r` alto | CPU disputada | `top -c` |
| `wa` alto | Gargalo de I/O | `iostat -x 1 5` |
| `si`/`so` ativos | Pressão de memória | `top -c`, `ps --sort=-%mem`, `/proc/PID/status` |
| `b` alto | Threads bloqueadas | `iostat`, `ps ...wchan`, logs |
| `st` alto | Roubo de CPU no hypervisor | Escalar para infra |

### Cenário 2: Swap ativa

```bash
vmstat 1 10
```

**Interpretação:**
- `si` e `so` diferentes de zero em várias amostras indicam pressão real
- se junto de `wa` alto, o host pode estar degradando por reclaim e swap

### Cenário 3: Muitos context switches

```bash
vmstat 1 5
```

**Interpretação:**
- `cs` alto pode aparecer com excesso de threads, lock contention, polling ou carga de rede
- confirme com `top -H`, `pidstat -wt` ou `perf` se disponível

### Cenário 4: Tudo parece normal, mas a latência continua alta

`vmstat` pode não capturar bem contenção curta e recorrente. Nesses casos, complemente com PSI:

```bash
cat /proc/pressure/cpu
cat /proc/pressure/memory
cat /proc/pressure/io
```

## Cheat Sheet

| Objetivo | Comando |
|---|---|
| Triagem inicial | `vmstat 1 5` |
| Monitor contínuo | `vmstat 1` |
| Estatísticas desde boot | `vmstat -s` |
| Active/inactive | `vmstat -a 1 5` |
| Slab | `vmstat -m` |

## Combinando com outras ferramentas

| Use com | Quando |
|---|---|
| `top` | `r` alto ou CPU saturada |
| `iostat` | `wa` ou `b` altos |
| `ps` e `/proc/PID/status` | Pressão de memória |
| PSI | Latência percebida sem explicação clara no snapshot |

## Referências Oficiais

- PSI: https://docs.kernel.org/6.10/accounting/psi.html
- `/proc` e métricas do kernel: https://docs.kernel.org/filesystems/proc.html
