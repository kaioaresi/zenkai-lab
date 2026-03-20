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
