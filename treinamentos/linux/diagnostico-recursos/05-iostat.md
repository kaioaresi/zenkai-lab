# iostat — Diagnóstico de I/O de Disco

## O que é

`iostat` mostra estatísticas de I/O por dispositivo. Use quando houver `wa` alto, processos em `D`, latência de storage ou suspeita de fila em disco.

> `vmstat` aponta que existe problema de I/O. `iostat` ajuda a localizar o device e o padrão do gargalo.

## Anatomia da saída

```text
$ iostat -x 1
Device   r/s    w/s  rkB/s  wkB/s  rrqm/s wrqm/s  %rrqm  %wrqm r_await w_await aqu-sz rareq-sz wareq-sz  svctm  %util
sda     12.0  245.0  192.0 3920.0    0.0    8.0    0.0    3.2    0.8   48.3    11.8    16.0    16.0    3.9  100.0
nvme0n1 45.0  120.0  720.0 1920.0    0.0    0.0    0.0    0.0    0.2    0.3     0.1    16.0    16.0    0.1    1.6
```

| Campo | Significado | O que observar |
|---|---|---|
| `r/s`, `w/s` | IOPS de leitura e escrita | Volume |
| `rkB/s`, `wkB/s` | Vazão de leitura e escrita | Throughput |
| `r_await`, `w_await` | Tempo médio total por operação | Latência percebida |
| `aqu-sz` | Tamanho médio da fila | Acúmulo de backlog |
| `%util` | Tempo ocupado | Útil, mas não deve ser analisado sozinho |

> Em HDD e SATA/SAS simples, `%util` ajuda bastante. Em SSD/NVMe e storages paralelos, priorize `await` e `aqu-sz`.

## Flags essenciais

| Flag | O que faz | Quando usar |
|---|---|---|
| `-x` | Estatísticas estendidas | Sempre |
| `1 5` | 5 amostras em 1s | Incidente ativo |
| `-d` | Foca em dispositivos | Menos ruído |
| `-h` | Human readable | Leitura manual |
| `-p DEV` | Foca em device/partições | Aprofundar suspeito |

## Cenários reais

### Cenário 1: Disco saturado

```bash
iostat -x 1 5
```

**Interpretação:**
- `%util` alto com `await` e `aqu-sz` altos aponta gargalo real
- se o problema está só em escrita, `w_await` tende a disparar

### Cenário 2: Latência alta sem `%util` alto

```bash
iostat -x 1 10
```

**Interpretação:**
- em storage remoto, RAID, SAN ou NVMe, latência pode subir sem `%util` encostar em 100
- nesse caso `await` e `aqu-sz` valem mais que `%util`

### Cenário 3: Qual processo escreve no volume afetado

1. descubra qual filesystem ou mountpoint está sobre o device:

```bash
lsblk -f
findmnt
```

2. depois encontre os processos:

```bash
lsof +D /mount/point
iotop -aoP
```

> `lsof | grep /dev/sda` raramente é o melhor caminho para achar o escritor real.

### Cenário 4: NVMe

**Interpretação:**
- `%util` isolado pode enganar
- se `r_await` e `w_await` continuam baixos e `aqu-sz` pequeno, o device pode estar saudável mesmo com ocupação aparente alta

## Cheat Sheet

| Objetivo | Comando |
|---|---|
| Triagem de I/O | `iostat -x 1 5` |
| Focar em device | `iostat -x -p sda 1 5` |
| Human readable | `iostat -xh 1 5` |
| Ver devices com muita escrita | `iostat -x 1 5` |
| Mapear device para mountpoint | `lsblk -f` |

## Combinando com outras ferramentas

| Use com | Quando |
|---|---|
| `vmstat` | Confirmar `wa` e processos bloqueados |
| `iotop` | Encontrar o processo que gera I/O |
| `lsof +D /mountpoint` | Relacionar processo e volume |
| `dmesg` | Procurar erro de bloco, filesystem ou controlador |
| `sar -d -f ...` | Ver histórico do mesmo device |

## Referências Oficiais

- sysstat: https://sysstat.github.io/
- Recursos e FAQ do sysstat: https://sysstat.github.io/faq.html
