# sar — Histórico e Série Temporal de Recursos

## O que é

`sar` (System Activity Reporter) coleta e reporta **dados históricos** de CPU, memória, I/O e rede. É a ferramenta para responder "o que aconteceu às 14h de ontem?" — indispensável em análise post-mortem e para estabelecer baseline de performance.

> Enquanto `vmstat` e `top` mostram o presente, `sar` mostra o passado.

## Pré-requisitos

`sar` faz parte do pacote `sysstat`. Os dados são coletados automaticamente pelo serviço `sa1` (normalmente a cada 10 minutos) e armazenados em `/var/log/sa/` ou `/var/log/sysstat/`.

```bash
# Verificar se está instalado e coletando
systemctl status sysstat
ls /var/log/sa/

# Instalar se necessário
apt install sysstat   # Debian/Ubuntu
yum install sysstat   # RHEL/CentOS
```

## Anatomia da saída

```bash
$ sar -u 1 5
Linux 5.15.0 (hostname)   01/20/2025   _x86_64_  (4 CPU)

15:30:01     CPU     %user   %nice  %system  %iowait   %steal    %idle
15:30:02     all     78.25    0.00    12.44     2.81      0.00     6.50
15:30:03     all     75.12    0.00    14.33     3.12      0.00     7.43
15:30:04     all     82.44    0.00    11.22     1.89      0.00     4.45
```

| Campo | Significado |
|---|---|
| Timestamp | Horário exato da amostra |
| `%user` | CPU em user space |
| `%system` | CPU em kernel space |
| `%iowait` | CPU esperando I/O |
| `%steal` | CPU roubado pelo hypervisor |
| `%idle` | CPU ociosa |

## Flags essenciais

| Flag | O que reporta | Equivalente em tempo real |
|---|---|---|
| `-u` | CPU | `vmstat` coluna cpu / `top` |
| `-r` | Memória (RAM e swap) | `free -h` |
| `-d` | I/O por dispositivo de disco | `iostat -x` |
| `-n DEV` | Tráfego de rede por interface | `ip -s link` |
| `-b` | I/O geral (transferências, blocos) | `vmstat` coluna io |
| `-q` | Load average e run queue | `vmstat` coluna procs |
| `-W` | Estatísticas de swap | `vmstat` coluna swap |
| `-A` | Todos os relatórios | Visão completa |

**Opções de tempo:**

| Opção | O que faz |
|---|---|
| `sar -u 1 10` | 10 amostras a cada 1 segundo (tempo real) |
| `sar -u -f /var/log/sa/sa20` | Ler arquivo histórico do dia 20 |
| `sar -u --since "14:00:00" --until "15:00:00"` | Filtrar intervalo de tempo |
| `sar -u -s 14:00:00 -e 15:00:00` | Equivalente (forma curta) |

## Cenários reais

### Cenário 1: Post-mortem — o que aconteceu às 14h?

**Sintoma:** Incidente ocorreu às 14h, sistema já está normal, precisa investigar.

```bash
# CPU do dia atual, filtrado das 13h às 15h
sar -u -s 13:00:00 -e 15:00:00

# CPU de um dia específico (arquivo sa20 = dia 20 do mês)
sar -u -f /var/log/sa/sa20 -s 13:00:00 -e 15:00:00

# Memória no mesmo período
sar -r -f /var/log/sa/sa20 -s 13:00:00 -e 15:00:00
```

**Interpretação:**
- Correlacione o timestamp do pico com eventos conhecidos (deploy, cron job, aumento de tráfego)
- `%iowait` alto naquele horário → o gargalo era de disco
- `%steal` alto → problema de hypervisor

---

### Cenário 2: Estabelecer baseline — como é o dia normal?

**Sintoma:** Precisa definir limites de alerta realistas.

```bash
# CPU média por hora do dia de hoje
sar -u

# Memória ao longo do dia
sar -r

# I/O ao longo do dia
sar -d

# Rede ao longo do dia
sar -n DEV
```

**Interpretação:**
- Identifique horários de pico natural (ex: 9h-10h ao início do expediente)
- Identifique baseline idle (madrugada)
- Use esses valores para calibrar alertas (não alertar no pico normal)

---

### Cenário 3: Memory leak progressivo — confirmar crescimento ao longo do tempo

**Sintoma:** Suspeita de vazamento de memória, precisa confirmar tendência.

```bash
# Memória do dia (kbmemused = RAM em uso em KB)
sar -r -f /var/log/sa/sa20 | awk '{print $1, $4, $5}'
#                                         time  kbmemused  %memused
```

**Saída:**
```
00:00:01  4194304  26.32
06:00:01  4456448  27.97
12:00:01  5242880  32.91
18:00:01  6291456  39.48
23:50:01  7340032  46.07
```

**Interpretação:**
- Memória cresceu de 26% para 46% em 24 horas sem cair = crescimento linear consistente = memory leak confirmado
- Taxa: ~0.85% por hora → em ~55 horas o sistema fica sem memória

---

### Cenário 4: Correlacionar CPU + Memória + I/O em um período

**Sintoma:** Incidente complexo, múltiplos recursos envolvidos.

```bash
# Gerar relatório completo de um período
sar -u -r -d -s 14:00:00 -e 15:30:00 -f /var/log/sa/sa20 > /tmp/incident-20250120-14h.txt
```

**Interpretação:**
- Correlacione timestamps entre as seções
- Ex: CPU spike às 14:15 + iowait alto às 14:16 + memória subindo às 14:17 = sequência causal

## Cheat Sheet

| Objetivo | Comando |
|---|---|
| CPU hoje | `sar -u` |
| CPU intervalo específico | `sar -u -s 14:00:00 -e 15:00:00` |
| CPU dia específico | `sar -u -f /var/log/sa/sa20` |
| Memória hoje | `sar -r` |
| I/O de disco hoje | `sar -d` |
| Rede hoje | `sar -n DEV` |
| Swap hoje | `sar -W` |
| Load average histórico | `sar -q` |
| Relatório completo de um dia | `sar -A -f /var/log/sa/sa20 > relatorio.txt` |
| Onde estão os arquivos históricos | `ls /var/log/sa/` |

## Combinando com outras ferramentas

| Use com | Quando |
|---|---|
| `vmstat 1` | sar identificou o período de problema, vmstat para detalhar em tempo real |
| `dmesg -T` | sar mostrou pico de memória, dmesg verifica se houve OOM kill |
| `journalctl` | Correlacionar logs de serviço com os picos históricos do sar |
| `iostat -x` | sar -d identificou período com I/O alto, iostat para drill-down atual |
