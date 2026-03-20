# iostat — Diagnóstico de I/O de Disco

## O que é

`iostat` (I/O statistics) mostra estatísticas detalhadas de I/O por dispositivo de disco. Use quando `vmstat` mostrar `wa` (I/O wait) alto ou `b` (processos bloqueados) > 0. É a ferramenta para identificar qual disco está saturado e por quê.

> `vmstat` diz "tem problema de I/O". `iostat` diz qual dispositivo e o quão saturado está.

## Anatomia da saída

```bash
$ iostat -x 1
Device   r/s    w/s  rkB/s  wkB/s  rrqm/s wrqm/s  %rrqm  %wrqm r_await w_await aqu-sz rareq-sz wareq-sz  svctm  %util
sda     12.0  245.0  192.0 3920.0    0.0    8.0    0.0    3.2    0.8   48.3    11.8    16.0    16.0    3.9  100.0
sdb      0.5    1.2    8.0   19.2    0.0    0.0    0.0    0.0    0.4    0.3     0.0    16.0    16.0    0.8    0.2
nvme0n1  45.0  120.0  720.0 1920.0    0.0    0.0    0.0    0.0    0.2    0.3     0.1    16.0    16.0    0.1    1.6
```

| Campo | Significado | Alerta |
|---|---|---|
| `r/s` | Leituras por segundo | — |
| `w/s` | Escritas por segundo | — |
| `rkB/s` | KB lidos por segundo | — |
| `wkB/s` | KB escritos por segundo | — |
| `r_await` | Latência média de leitura (ms) | > 20ms HDD, > 1ms SSD = problema |
| `w_await` | Latência média de escrita (ms) | > 20ms HDD, > 1ms SSD = problema |
| `aqu-sz` | Tamanho médio da fila de I/O | > 1 = disco não consegue atender |
| `%util` | % do tempo que o disco estava ocupado | **> 80% = disco saturado** |

> **`%util` é o indicador principal.** 100% = disco no limite. Em SSDs NVMe, `%util` pode ser enganoso (são paralelos) — prefira `aqu-sz` e `r_await`/`w_await`.

## Flags essenciais

| Flag | O que faz | Quando usar |
|---|---|---|
| `-x` | Estatísticas extendidas (inclui %util, await, aqu-sz) | **Sempre** |
| `1` | Atualizar a cada 1 segundo | Monitorar em tempo real |
| `-d` | Apenas estatísticas de dispositivos (sem CPU) | Focar em I/O |
| `-h` | Saída human-readable (KB, MB) | Leitura mais fácil |
| `-p sda` | Apenas o dispositivo especificado | Focar em disco suspeito |
| `-g GROUP sda sdb` | Agrupar dispositivos | RAID / LVM |

## Cenários reais

### Cenário 1: Disco saturado — qual device está no limite?

**Sintoma:** `vmstat` mostra `wa` > 20%, sistema com I/O lento.

```bash
iostat -x 1 5
```

**Saída reveladora:**
```
Device   %util  r_await  w_await  aqu-sz
sda      100.0    0.8     245.3    18.7
sdb        2.1    0.3       0.4     0.0
```

**Interpretação:**
- `sda`: `%util=100%`, `w_await=245ms`, `aqu-sz=18.7` = completamente saturado em escritas
- `sdb`: normal
- Latência de escrita de 245ms em `sda` é o gargalo

**O que fazer:** Identificar qual processo está escrevendo em `sda` com `iotop -aoP` ou `lsof | grep sda`.

---

### Cenário 2: Latência alta mas utilização baixa

**Sintoma:** Aplicação com timeouts de I/O mas `%util` não está em 100%.

```bash
iostat -x 1 10
# Observe r_await e w_await mesmo com %util baixo
```

**Saída:**
```
Device   %util  r_await  w_await
sda       45.0    0.8     890.3
```

**Interpretação:**
- `%util=45%` mas `w_await=890ms` = disco responde devagar mesmo não estando saturado
- Possíveis causas: disco com setores defeituosos, RAID degradado, storage remoto com latência de rede

**O que fazer:** Verificar `dmesg -T | grep -i "sda\|error"` para erros de hardware.

---

### Cenário 3: Write-heavy — banco de dados ou logs sobrecarregando disco

**Sintoma:** wKB/s altíssimo, aplicação de escrita (DB, logs) degradada.

```bash
# Ver evolução das escritas
iostat -x -d 1 30 | grep sda
```

**Interpretação:**
- `wkB/s` > capacidade do disco = escritas se acumulam
- `w_await` crescendo = fila de escrita aumentando
- `aqu-sz` crescendo = confirmação de fila acumulada

**O que fazer:** Considerar throttling da aplicação, mover logs para outro volume, ou otimizar frequência de flush.

---

### Cenário 4: SSD NVMe — interpretar corretamente

**Sintoma:** NVMe com `%util` alto mas performance parece OK.

```bash
iostat -x 1 5
# Para NVMe, foque em r_await, w_await e aqu-sz
```

**Interpretação para NVMe:**
- `%util` em NVMe é menos significativo (processamento paralelo)
- `r_await` < 0.2ms e `w_await` < 0.5ms = saudável
- `aqu-sz` > 4 = fila real acumulando = saturação real

## Cheat Sheet

| Objetivo | Comando |
|---|---|
| Triagem de I/O (padrão) | `iostat -x 1 5` |
| Monitorar disco específico | `iostat -x -p sda 1` |
| Human-readable contínuo | `iostat -xh 1` |
| Identificar write-heavy | `iostat -x 1 \| grep -v "^$" \| awk '$7>1000'` |
| Latência por device | `iostat -x 1 5 \| awk 'NR>3 {print $1, $10, $11}'` |

## Combinando com outras ferramentas

| Use com | Quando |
|---|---|
| `vmstat 1` | Confirmar I/O wait geral antes de usar iostat |
| `iotop -aoP` | iostat identificou disco saturado, iotop identifica o processo |
| `lsof \| grep /dev/sda` | Processos com o device aberto |
| `dmesg -T \| grep sda` | iostat mostra latência estranha, dmesg revela erros de hardware |
| `sar -d` | iostat é tempo real, sar mostra histórico de I/O |
