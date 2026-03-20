# top — Monitor Interativo em Tempo Real

## O que é

`top` mostra processos em tempo real, com atualização contínua. É uma das primeiras ferramentas para entender CPU, memória, load average e pressão geral do host.

> Use `ps` para fotografia detalhada. Use `top` para ver o problema acontecendo agora.

## Anatomia da saída

```text
top - 15:43:21 up 12 days,  3:22,  2 users,  load average: 4.12, 3.87, 2.94
Tasks: 312 total,   3 running, 309 sleeping,   0 stopped,   0 zombie
%Cpu(s): 78.3 us, 12.4 sy, 0.0 ni, 6.1 id, 2.8 wa, 0.0 hi, 0.4 si, 0.0 st
MiB Mem : 15908.2 total, 423.1 free, 12847.6 used, 2637.5 buff/cache
MiB Swap:  2048.0 total, 512.3 free, 1535.7 used. 1823.4 avail Mem
```

### Linha do sistema

| Campo | Significado | Observação |
|---|---|---|
| `load average` | Carga média em 1m, 5m, 15m | Inclui tarefas rodando e tarefas em espera não interruptível |
| `Tasks` | Quantidade de processos | Muitos `running` ou `D` merecem atenção |

> Load alto não significa necessariamente CPU esgotada. Também pode refletir processos presos em I/O.

### Linha de CPU

| Campo | Significado | Alerta |
|---|---|---|
| `us` | CPU em user space | Aplicação consumindo CPU |
| `sy` | CPU em kernel | Syscalls, rede, locks, I/O |
| `id` | CPU idle | Muito baixo sugere saturação |
| `wa` | Tempo esperando I/O | Alto sugere storage lento ou fila de I/O |
| `st` | CPU steal | Relevante em VMs |

### Linha de memória

| Campo | Significado | Observação |
|---|---|---|
| `free` | RAM livre imediata | Sozinha não diz muita coisa |
| `used` | Memória atualmente ocupada | Interprete junto com `buff/cache` |
| `buff/cache` | Cache e buffers do kernel | Pode ser recuperado |
| `avail Mem` | Estimativa de memória disponível sem swap pesada | Melhor sinal que `free` |

> Para afirmar leak, não use só `RES` ou `%MEM`. Confirme com `/proc/PID/status` e `/proc/PID/smaps_rollup`.

### Colunas de processo

| Coluna | Significado | O que observar |
|---|---|---|
| `PID` | Processo | Base para aprofundar análise |
| `PR`/`NI` | Prioridade e nice | Alterações indevidas afetam disputa por CPU |
| `VIRT` | Memória virtual | Inclui mapeamentos e regiões não residentes |
| `RES` | Memória residente | Sinal inicial de uso real em RAM |
| `SHR` | Memória compartilhada | Não trate como memória exclusiva do processo |
| `S` | Estado | `R`, `S`, `D`, `Z` |
| `%CPU` | CPU atual | Pode passar de 100% em processos multi-thread |
| `%MEM` | Percentual da RAM | Ranking útil, mas não prova leak |
| `TIME+` | CPU acumulado | Bom para contexto histórico |

## Teclas essenciais

| Tecla | Ação |
|---|---|
| `P` | Ordenar por CPU |
| `M` | Ordenar por memória |
| `T` | Ordenar por `TIME+` |
| `c` | Mostrar linha de comando completa |
| `1` | Mostrar CPUs individuais |
| `H` | Mostrar threads |
| `u` | Filtrar por usuário |
| `k` | Enviar sinal para processo |
| `r` | Ajustar nice |
| `q` | Sair |

## Flags essenciais

| Flag | O que faz | Quando usar |
|---|---|---|
| `-c` | Mostra command line completa | Diagnóstico manual |
| `-b -n 1` | Modo batch, uma captura | Logs e scripts |
| `-u usuario` | Filtra por usuário | Isolar serviço |
| `-p PID` | Foca em PID específico | Acompanhar suspeito |
| `-d 1` | Atualiza a cada 1s | Incidente ativo |
| `-H` | Exibe threads | CPU alta em app multi-thread |

## Cenários reais

### Cenário 1: CPU alta

```bash
top -c -d 1
```

**Interpretação:**
- processo no topo com `%CPU` alto e persistente merece aprofundamento
- se o processo tiver muitas threads, use `top -H -p PID`
- valide o snapshot com `ps` antes de agir

### Cenário 2: Load alto com CPU idle alto

```bash
top -c -d 1
```

**Interpretação:**
- load alto com `id` ainda alto costuma apontar para tarefas em `D`
- verifique a coluna `S`
- confirme em `vmstat 1 5` e depois `iostat -x 1 5`

### Cenário 3: Pressão de memória

```bash
top -c -d 2
```

**Interpretação:**
- `avail Mem` caindo e swap ativa merecem investigação
- ordene por memória com `M`
- confirme no processo suspeito:

```bash
cat /proc/PID/status | egrep 'VmRSS|RssAnon|RssFile|RssShmem|VmSwap'
cat /proc/PID/smaps_rollup | egrep 'Rss:|Pss:|Private|Shared'
```

### Cenário 4: Threads quentes

```bash
top -H -p 1234
```

**Interpretação:**
- mostra TIDs individuais
- útil para apps Java, Go, Python com pools de worker e servidores multi-thread

## Cheat Sheet

| Objetivo | Comando |
|---|---|
| Monitor padrão | `top -c` |
| Ordenar por memória | `top -c` e tecla `M` |
| Monitorar PID | `top -p 1234` |
| Ver threads | `top -H -p 1234` |
| Captura única | `top -b -n 1 -c` |
| Capturas por 1 minuto | `top -b -n 12 -d 5 -c > /tmp/top.log` |

## Combinando com outras ferramentas

| Use com | Quando |
|---|---|
| `ps` | Registrar snapshot estável do processo |
| `vmstat` | Confirmar impacto global no host |
| `iostat` | `wa` ou estado `D` sugerem gargalo de I/O |
| `/proc/PID/status` | Separar memória anônima, arquivo e swap |

## Referências Oficiais

- Visão de `/proc` e métricas por processo: https://docs.kernel.org/6.9/filesystems/proc.html
- PSI, para contenção real de CPU, memória e I/O: https://docs.kernel.org/6.10/accounting/psi.html
