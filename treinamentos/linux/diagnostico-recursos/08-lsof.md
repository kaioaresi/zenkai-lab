# lsof — Arquivos e File Descriptors Abertos

## O que é

`lsof` lista arquivos abertos por processos. Em Linux isso inclui arquivos regulares, sockets, pipes, devices e FDs diversos.

Use para investigar:

- exaustão de file descriptors
- porta ocupada
- arquivo deletado que continua consumindo espaço
- quais arquivos e sockets um processo mantém abertos

## Anatomia da saída

```text
$ lsof -p 1234 -n -P
COMMAND  PID     USER   FD   TYPE DEVICE SIZE/OFF    NODE NAME
python3  1234 www-data  cwd    DIR  8,1       4096  123456 /app
python3  1234 www-data  txt    REG  8,1    3748224   78901 /usr/bin/python3
python3  1234 www-data    3u  IPv4 567890      0t0         TCP *:8080 (LISTEN)
python3  1234 www-data    6w   REG  8,1         0   11111 /app/logs/app.log (deleted)
```

## Flags essenciais

| Flag | O que faz | Quando usar |
|---|---|---|
| `-p PID` | FDs de um processo | Processo suspeito |
| `-u usuario` | Filtra por usuário | Isolar serviço |
| `-i :8080` | Quem usa a porta | Conflito de bind |
| `-i TCP` | Sockets TCP | Rede |
| `-n -P` | Não resolve DNS nem nomes de porta | Sempre em produção |
| `+D /dir` | Procura processos que usam um diretório | Investigar mountpoint ou árvore específica |

> `lsof +D` pode ser caro em diretórios grandes.

## Cenários reais

### Cenário 1: "Too many open files"

```bash
PID=1234
prlimit -p "$PID" --nofile
lsof -p "$PID" -n -P | tail -n +2 | wc -l
lsof -p "$PID" -n -P | awk 'NR>1 {print $5}' | sort | uniq -c | sort -rn
cat /proc/sys/fs/file-max
cat /proc/sys/fs/file-nr
```

**Interpretação:**
- compare a contagem do processo com o limite da própria unidade ou processo
- muitos `REG` sugerem arquivos não fechados
- muitos sockets `ESTABLISHED` sugerem leak de conexão

> Em `file-nr`, os três números são: alocados, alocados mas não usados e máximo. Em kernels Linux 2.6+ o segundo costuma aparecer como `0`.

### Cenário 2: Porta ocupada

```bash
lsof -i :8080 -n -P
ss -tlnp | grep ':8080'
```

### Cenário 3: Arquivo deletado sem liberar espaço

```bash
lsof -n -P | grep deleted
lsof -n -P | grep deleted | awk '{print $7, $1, $2, $9}' | sort -rn | head -20
```

**Ação preferencial:**
- faça o processo reabrir logs corretamente
- ou reinicie a unidade com controle

**Ação de emergência, com muito cuidado:**

```bash
truncate -s 0 /proc/PID/fd/FD
```

Só faça isso se você confirmou exatamente qual FD aponta para o arquivo correto.

### Cenário 4: O que o processo está acessando

```bash
lsof -p 1234 -n -P
lsof -p 1234 -i -n -P
lsof -p 1234 -n -P | grep REG
```

## Cheat Sheet

| Objetivo | Comando |
|---|---|
| FDs do processo | `lsof -p PID -n -P` |
| Contar FDs | `lsof -p PID -n -P \| tail -n +2 \| wc -l` |
| Ver limite do processo | `prlimit -p PID --nofile` |
| Quem usa a porta | `lsof -i :8080 -n -P` |
| Arquivos deletados abertos | `lsof -n -P \| grep deleted` |
| Processos usando diretório | `lsof +D /var/log` |
| Uso global de file handles | `cat /proc/sys/fs/file-nr` |

## Combinando com outras ferramentas

| Use com | Quando |
|---|---|
| `ps` | Identificar o PID antes do detalhe de FD |
| `ss` | Ver portas e sockets de forma mais rápida |
| `systemctl show SERVICE -p LimitNOFILE` | Ver limite efetivo da unidade |
| `dmesg` e `journalctl` | Correlacionar com falha de processo ou serviço |

## Referências Oficiais

- `file-max` e `file-nr`: https://docs.kernel.org/admin-guide/sysctl/fs.html
- Visão geral de `/proc`: https://docs.kernel.org/filesystems/proc.html
