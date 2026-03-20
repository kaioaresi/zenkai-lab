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
