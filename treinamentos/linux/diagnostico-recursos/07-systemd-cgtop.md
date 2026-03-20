# systemd-cgtop — Consumo por Serviço e Cgroup

## O que é

`systemd-cgtop` exibe o consumo de recursos (CPU, memória, I/O) **agrupado por cgroup** — serviços systemd, containers Docker/Podman, e slices. Use quando precisar saber qual **serviço específico** está consumindo recursos, sem precisar mapear PIDs manualmente.

> `top` mostra processos individuais. `systemd-cgtop` mostra serviços e containers como unidades.

## Anatomia da saída

```
Control Group                     Tasks   %CPU   Memory  Input/s Output/s
/                                   312   89.4     7.2G        -        -
/system.slice                       180   78.2     4.1G        -        -
/system.slice/mysql.service          42   65.3     3.2G        -    24.5M
/system.slice/nginx.service          12    8.7   128.0M        -        -
/system.slice/sshd.service            2    0.1    12.0M        -        -
/user.slice                          30    8.5   512.0M        -        -
/docker                              85   45.2     2.8G        -        -
/docker/a1b2c3d4e5f6                 12   38.1     2.1G        -    18.2M
```

| Campo | Significado | O que observar |
|---|---|---|
| `Control Group` | Path do cgroup (serviço, slice, container) | Hierarquia de grupos |
| `Tasks` | Número de processos/threads no cgroup | Proliferação de processos |
| `%CPU` | CPU consumida pelo cgroup e descendentes | > 80% por serviço = suspeito |
| `Memory` | RAM em uso pelo cgroup | Crescimento = leak |
| `Input/s` | I/O de leitura do cgroup | — |
| `Output/s` | I/O de escrita do cgroup | Escrita intensa |

### Hierarquia de cgroups

```
/                           ← raiz (total do sistema)
├── /system.slice           ← serviços systemd
│   ├── /nginx.service
│   ├── /mysql.service
│   └── /cron.service
├── /user.slice             ← sessões de usuário
├── /docker                 ← containers Docker
│   └── /docker/CONTAINER_ID
└── /kubepods               ← pods Kubernetes (se presente)
```

## Flags essenciais

| Flag | O que faz | Quando usar |
|---|---|---|
| `-n 1` | Captura única (não interativa) | Scripts, logging |
| `-d 2` | Atualizar a cada 2 segundos | Monitoramento contínuo |
| `--order=cpu` | Ordenar por CPU | CPU alta por serviço |
| `--order=memory` | Ordenar por memória | Memory hog por serviço |
| `--order=io` | Ordenar por I/O | Serviço com I/O intenso |
| `-r` | Mostrar raw bytes (não formatado) | Scripts e parsing |
| `--depth=3` | Profundidade da hierarquia | Containers dentro de serviços |

## Cenários reais

### Cenário 1: Qual serviço está consumindo CPU?

**Sintoma:** `top` mostra CPU alta, mas há muitos processos do mesmo serviço.

```bash
# Visão interativa ordenada por CPU
systemd-cgtop --order=cpu

# Captura única para log
systemd-cgtop -n 1 --order=cpu
```

**Saída:**
```
Control Group                          %CPU   Memory
/system.slice/mysql.service            72.3     3.2G
/system.slice/nginx.service             8.7   128.0M
```

**Interpretação:**
- `mysql.service` usando 72.3% de CPU = candidato principal
- Agora vá investigar especificamente o MySQL: `SHOW PROCESSLIST;` ou `pt-query-digest`

---

### Cenário 2: Identificar container Docker consumindo memória

**Sintoma:** Memória esgotando, múltiplos containers rodando.

```bash
# Ordenar por memória, focar em docker
systemd-cgtop --order=memory --depth=4 | grep docker
```

**Saída:**
```
/docker                             2.8G
/docker/a1b2c3d4e5f6                2.1G    ← container específico
/docker/f6e5d4c3b2a1               640.0M
```

**Interpretação:**
- Container `a1b2c3d4e5f6` usando 2.1GB
- Identificar o container: `docker inspect a1b2c3d4e5f6 | grep -i name`

---

### Cenário 3: Serviço com I/O intenso em produção

**Sintoma:** `iostat` mostra disco saturado, não sabe qual serviço.

```bash
# Ordenar por I/O
systemd-cgtop --order=io
```

**Saída:**
```
Control Group                      Output/s
/system.slice/elasticsearch.service   48.2M
/system.slice/mysql.service            2.4M
```

**Interpretação:**
- Elasticsearch escrevendo 48MB/s = candidate para o gargalo de I/O
- Verificar configuração de flush/merge do Elasticsearch

---

### Cenário 4: Monitorar serviço específico durante operação

**Sintoma:** Precisa monitorar consumo de um serviço durante deploy ou operação de risco.

```bash
# Monitorar apenas o serviço mysql a cada 2 segundos
watch -n 2 "systemd-cgtop -n 1 | grep mysql"

# Ou usar systemctl diretamente
systemctl status mysql.service
# (mostra memória atual e CPU na saída do status)
```

## Cheat Sheet

| Objetivo | Comando |
|---|---|
| Visão geral interativa | `systemd-cgtop` |
| Ordenar por CPU | `systemd-cgtop --order=cpu` |
| Ordenar por memória | `systemd-cgtop --order=memory` |
| Ordenar por I/O | `systemd-cgtop --order=io` |
| Captura única para log | `systemd-cgtop -n 1` |
| Incluir containers (mais profundo) | `systemd-cgtop --depth=5` |
| Ver apenas docker | `systemd-cgtop -n 1 \| grep docker` |
| Limites de cgroup de um serviço | `systemctl show mysql.service \| grep -i memory` |
| Ver cgroup de um PID | `cat /proc/PID/cgroup` |

## Combinando com outras ferramentas

| Use com | Quando |
|---|---|
| `top -c` | cgtop identificou o serviço, top mostra threads individuais |
| `journalctl -u mysql.service` | Logs do serviço identificado como culpado |
| `systemctl show SERVICE \| grep Memory` | Ver limites configurados de memória do cgroup |
| `docker stats` | cgtop identificou container, docker stats para mais detalhes |
