# Diagnóstico de Recursos Linux

Guia operacional para SREs e DevOps diagnosticarem CPU, memória, I/O, processos e encerramentos por pressão de recursos em Linux.

## Fluxo de Diagnóstico

Use este fluxo como ponto de partida em qualquer incidente de recurso:

```text
Sistema lento / recurso esgotado / processo finalizado
         ↓
    [vmstat 1 5]  ← triagem geral (ignore a 1ª linha, ela resume desde o boot)
         ↓
  ┌──────────────┬──────────────┬──────────────────────┐
CPU alto (r/us/sy) Swap ativo   I/O wait alto (b/wa)   Processo ou serviço morreu
       ↓              ↓               ↓                         ↓
   [top -c]      [top -c] +       [iostat -x 1 5]      [dmesg -T] + [journalctl]
       ↓          [ps ...%mem]            ↓                         ↓
processo específico?              qual device?             OOM global ou cgroup?
  ├── [ps] snapshot detalhado        ↓                         ↓
  ├── [/proc/PID/status]         [lsof/iotop]            [09-cgroups-oom]
  └── [/proc/PID/smaps_rollup]        ↓                         ↓
                                qual serviço?           limite, política ou kill?
                                      ↓
                               [systemd-cgtop]

Precisa de histórico / correlação temporal?
  └── [sar -A -f /var/log/sa/saDD] ou [sar -A -f /var/log/sa/saYYYYMMDD]
```

## Ferramentas

| Ferramenta | Propósito | Quando chamar |
|---|---|---|
| [vmstat](./04-vmstat.md) | Triagem geral de recursos | Sempre primeiro |
| [top](./02-top.md) | Monitor interativo em tempo real | CPU alta, memória sob pressão |
| [ps](./01-ps.md) | Snapshot de processos | Confirmar PID, estado e consumo |
| [dmesg](./03-dmesg.md) | Buffer do kernel e eventos OOM globais | Processo morreu sem explicação clara |
| [iostat](./05-iostat.md) | Diagnóstico de I/O por dispositivo | `wa` alto, processos em `D` |
| [sar](./06-sar.md) | Histórico e correlação temporal | Incidente passado, baseline |
| [systemd-cgtop](./07-systemd-cgtop.md) | Consumo por cgroup/unidade | Ambientes com systemd |
| [lsof](./08-lsof.md) | FDs, portas, arquivos abertos e deletados | FD exhaustion, porta ocupada, espaço não liberado |
| [cgroups e OOM](./09-cgroups-oom.md) | Motivo de finalização por limite, OOM ou policy | Serviço/processo foi finalizado |

## Cenários de Referência Rápida

| Sintoma | Ferramenta inicial | Comando |
|---|---|---|
| Sistema lento sem causa óbvia | vmstat | `vmstat 1 5` |
| CPU alta | top | `top -c` |
| Memória pressionada | vmstat + top + ps | `vmstat 1 5` + `top -c` + `ps aux --sort=-%mem \| head -11` |
| Processo morreu sozinho | dmesg + journalctl | `dmesg -T` + `journalctl -k` |
| Serviço foi finalizado | cgroups e OOM | `systemctl show SERVICE -p ControlGroup -p MemoryCurrent -p MemoryMax -p OOMPolicy` |
| Disco travando I/O | iostat | `iostat -x 1 5` |
| "Too many open files" | lsof | `prlimit -p PID --nofile` + `lsof -p PID -n -P` |
| Qual serviço está consumindo mais | systemd-cgtop | `systemd-cgtop -n 1 --order=cpu` |
| Pico de ontem às 14h | sar | `sar -A -f /var/log/sa/saDD` |

## Referências Oficiais

- Kernel docs, `/proc`, cgroup v2 e OOM: https://docs.kernel.org/
- systemd man pages: https://www.freedesktop.org/software/systemd/man/latest/
- sysstat (`sar`, `iostat`): https://sysstat.github.io/
