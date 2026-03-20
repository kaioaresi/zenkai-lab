# dmesg — Buffer do Kernel e OOM Global

## O que é

`dmesg` mostra mensagens do kernel. É essencial para investigar:

- OOM kill global do kernel
- erros de hardware
- falhas de driver
- erros de filesystem e storage

> Em hosts com cgroups e systemd, `dmesg` sozinho pode não explicar por que um serviço inteiro foi encerrado. Nesses casos, complemente com `journalctl`, `oomctl` e `memory.events`.

## Anatomia da saída OOM

```text
[1234567.890123] python3 invoked oom-killer: gfp_mask=0x1100cca, order=0, oom_score_adj=0
[1234567.890456] oom-kill:constraint=CONSTRAINT_NONE,nodemask=(null),...
[1234567.890789] Out of memory: Killed process 4821 (python3) total-vm:2048000kB, anon-rss:1847296kB, file-rss:0kB
[1234567.891000] oom_reaper: reaped process 4821 (python3), now anon-rss:0kB, file-rss:0kB
```

| Campo | Significado |
|---|---|
| `invoked oom-killer` | Processo cuja alocação bateu na condição de OOM; não é garantia de causa raiz |
| `Killed process` | Processo escolhido para morrer |
| `total-vm` | Espaço virtual do processo |
| `anon-rss` | Memória anônima residente |
| `file-rss` | Memória residente baseada em arquivo |

## Como o kernel escolhe a vítima

O kernel usa heurísticas de OOM, incluindo consumo de memória e `oom_score_adj`.

```bash
cat /proc/PID/oom_score
cat /proc/PID/oom_score_adj
```

> `oom_score` é informativo, mas a análise final deve considerar contexto de cgroup, limites e política da unidade.

## Flags essenciais

| Flag | O que faz | Quando usar |
|---|---|---|
| `-T` | Mostra timestamps legíveis | Leitura humana |
| `-w` | Segue novas mensagens | Incidente ativo |
| `-l err,crit,alert,emerg` | Filtra severidade | Reduz ruído |

## Cenários reais

### Cenário 1: Processo desapareceu

```bash
dmesg -T | grep -Ei 'oom|killed process|out of memory'
journalctl -k -g 'oom|killed process|Out of memory'
```

**Interpretação:**
- se aparecer `Killed process`, houve kill do kernel
- se não aparecer nada, não conclua que não foi OOM; pode ter sido kill em cgroup ou por userspace OOM daemon

### Cenário 2: Precisa do bloco completo do OOM

```bash
dmesg -T | grep -A 80 'oom-killer'
```

**Interpretação:**
- o bloco pode mostrar estado da memória no momento do incidente
- use isso para saber se o problema foi pressão global do host

### Cenário 3: Erros de storage

```bash
dmesg -T | grep -Ei 'error|failed|fault|I/O error|EXT4-fs|xfs'
dmesg -T | grep -Ei 'sd[a-z]|nvme|ata'
```

**Interpretação:**
- erro de filesystem ou bloco repetido aponta para storage ou caminho de I/O
- correlacione com `iostat` e logs do serviço

## Quando `dmesg` não basta

Se o processo ou serviço foi finalizado em ambiente com cgroup v2 e systemd:

```bash
systemctl show SERVICE -p ControlGroup -p OOMPolicy -p MemoryCurrent -p MemoryHigh -p MemoryMax
oomctl
cat /sys/fs/cgroup/CGROUP_PATH/memory.events
cat /sys/fs/cgroup/CGROUP_PATH/memory.current
```

Consulte o guia dedicado:

- [09-cgroups-oom.md](./09-cgroups-oom.md)

## Cheat Sheet

| Objetivo | Comando |
|---|---|
| OOM kill do kernel | `dmesg -T \| grep -Ei 'oom|killed process|out of memory'` |
| OOM via journal do kernel | `journalctl -k -g 'oom\|killed process\|Out of memory'` |
| Bloco completo do OOM | `dmesg -T \| grep -A 80 'oom-killer'` |
| Erros de hardware | `dmesg -T \| grep -Ei 'error|failed|fault'` |
| Seguir em tempo real | `dmesg -w -T` |

## Combinando com outras ferramentas

| Use com | Quando |
|---|---|
| `sar -r` | Ver tendência histórica antes do OOM |
| `journalctl -u SERVICE` | Correlacionar com a unidade do systemd |
| `oomctl` | Ver atuação do systemd-oomd |
| `memory.events` | Confirmar OOM no cgroup |

## Referências Oficiais

- OOM no kernel: https://docs.kernel.org/6.8/mm/oom.html
- cgroup v2 e `memory.events`: https://docs.kernel.org/6.6/admin-guide/cgroup-v2.html
- `dmesg` e util-linux: https://www.kernel.org/pub/linux/utils/util-linux/
- `journalctl`: https://www.freedesktop.org/software/systemd/man/latest/journalctl.html
- `oomctl`: https://www.freedesktop.org/software/systemd/man/latest/oomctl.html
