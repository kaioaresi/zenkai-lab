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
