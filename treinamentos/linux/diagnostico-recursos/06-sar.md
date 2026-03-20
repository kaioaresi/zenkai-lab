# sar — Histórico e Série Temporal de Recursos

## O que é

`sar` mostra dados históricos de CPU, memória, I/O e rede coletados pelo `sysstat`. É a ferramenta para responder o que aconteceu antes do incidente atual.

> `sar -u 1 10` é coleta em tempo real. Histórico de fato exige leitura de arquivos com `-f`.

## Pré-requisitos

`sar` faz parte do pacote `sysstat`. Dependendo da distribuição e da versão:

- os dados podem ficar em `/var/log/sa/`
- ou em `/var/log/sysstat/`
- o nome do arquivo pode ser `saDD`
- ou `saYYYYMMDD` em versões mais novas e retenções maiores

```bash
ls /var/log/sa /var/log/sysstat 2>/dev/null
```

## Flags essenciais

| Flag | O que reporta |
|---|---|
| `-u` | CPU |
| `-r` | Memória |
| `-d` | Disco |
| `-n DEV` | Rede por interface |
| `-q` | Load e fila |
| `-W` | Swap |
| `-A` | Relatório amplo |

## Formas de uso

### Tempo real

```bash
sar -u 1 10
```

### Histórico

```bash
sar -u -f /var/log/sa/sa20
sar -u -f /var/log/sa/sa20260320
sar -A -f /var/log/sa/sa20
```

### Intervalo de tempo

```bash
sar -u -f /var/log/sa/sa20 -s 13:00:00 -e 15:00:00
sar -r -f /var/log/sa/sa20 -s 13:00:00 -e 15:00:00
sar -d -f /var/log/sa/sa20 -s 13:00:00 -e 15:00:00
```

## Cenários reais

### Cenário 1: Incidente ontem às 14h

```bash
sar -A -f /var/log/sa/sa20 -s 13:30:00 -e 15:00:00
```

**Interpretação:**
- olhe CPU, memória, swap, disco e load no mesmo período
- correlacione com deploy, cron, backup e pico de tráfego

### Cenário 2: Baseline

```bash
sar -u -f /var/log/sa/sa20
sar -r -f /var/log/sa/sa20
sar -d -f /var/log/sa/sa20
sar -n DEV -f /var/log/sa/sa20
```

**Interpretação:**
- ajuda a separar pico normal de comportamento anômalo
- útil para calibrar alertas e capacidade

### Cenário 3: Crescimento de memória ao longo do dia

```bash
sar -r -f /var/log/sa/sa20
```

**Interpretação:**
- crescimento linear sem retorno merece investigação
- mas `sar` mostra host, não processo
- depois use `ps`, `top`, `/proc/PID/status` e `smaps_rollup`

### Cenário 4: Histórico de I/O

```bash
sar -d -f /var/log/sa/sa20 -s 14:00:00 -e 15:00:00
```

**Interpretação:**
- mostra se o problema de storage já vinha antes
- complemente com `iostat` para incidente atual

## Cheat Sheet

| Objetivo | Comando |
|---|---|
| CPU agora | `sar -u 1 10` |
| CPU histórica | `sar -u -f /var/log/sa/saDD` |
| Memória histórica | `sar -r -f /var/log/sa/saDD` |
| I/O histórico | `sar -d -f /var/log/sa/saDD` |
| Rede histórica | `sar -n DEV -f /var/log/sa/saDD` |
| Relatório amplo | `sar -A -f /var/log/sa/saDD` |

## Combinando com outras ferramentas

| Use com | Quando |
|---|---|
| `vmstat` | O histórico mostrou problema e você quer ver ao vivo |
| `iostat` | O histórico apontou storage |
| `dmesg` e `journalctl` | Ver se o pico terminou em OOM ou erro do kernel |
| `systemd-cgtop` | O histórico mostrou host pressionado e você quer o culpado por serviço |

## Referências Oficiais

- sysstat FAQ, incluindo formato de arquivos `saDD` e `saYYYYMMDD`: https://sysstat.github.io/faq.html
- sysstat: https://sysstat.github.io/
