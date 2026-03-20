# lsof — Arquivos e File Descriptors Abertos

## O que é

`lsof` (list open files) lista todos os **arquivos abertos por processos** — e no Linux, tudo é arquivo: arquivos regulares, sockets de rede, pipes, dispositivos, file descriptors. Use para investigar:
- **File descriptor exhaustion** ("too many open files")
- Qual processo está usando uma porta de rede
- Arquivo "deletado" mas ainda consumindo espaço em disco
- O que um processo está fazendo no sistema de arquivos

> Regra Linux: tudo é arquivo. lsof vê tudo.

## Anatomia da saída

```bash
$ lsof -p 1234
COMMAND  PID     USER   FD   TYPE DEVICE SIZE/OFF    NODE NAME
python3  1234 www-data  cwd    DIR  8,1       4096  123456 /app
python3  1234 www-data  txt    REG  8,1     3748224  78901 /usr/bin/python3
python3  1234 www-data  mem    REG  8,1     1956352  45678 /lib/x86_64-linux-gnu/libc.so
python3  1234 www-data    0u   CHR  136,0      0t0       3 /dev/pts/0
python3  1234 www-data    1u   CHR  136,0      0t0       3 /dev/pts/0
python3  1234 www-data    2u   CHR  136,0      0t0       3 /dev/pts/0
python3  1234 www-data    3u  IPv4  567890      0t0     TCP *:8080 (LISTEN)
python3  1234 www-data    4u  IPv4  567891      0t0     TCP 10.0.0.1:8080->10.0.0.2:54321 (ESTABLISHED)
python3  1234 www-data    5r   REG  8,1     1048576  98765 /app/data.db
python3  1234 www-data    6w   REG  8,1           0  11111 /app/logs/app.log (deleted)
```

| Campo | Significado | O que observar |
|---|---|---|
| `COMMAND` | Nome do processo | — |
| `PID` | ID do processo | — |
| `USER` | Usuário | Processos de usuário inesperado |
| `FD` | File descriptor | Número crescente = acúmulo |
| `TYPE` | Tipo de arquivo | Ver tabela abaixo |
| `DEVICE` | Dispositivo | — |
| `SIZE/OFF` | Tamanho do arquivo | Arquivo crescendo = log não rotacionado |
| `NAME` | Caminho ou endereço | `(deleted)` = arquivo deletado ainda aberto |

### Tipos de FD (campo FD)

| FD | Significado |
|---|---|
| `0u`, `1u`, `2u` | stdin, stdout, stderr |
| `3u`, `4r`, `5w` | Arquivo aberto (u=leitura+escrita, r=leitura, w=escrita) |
| `cwd` | Diretório atual do processo |
| `txt` | Executável do processo |
| `mem` | Arquivo mapeado em memória (biblioteca) |

### Tipos de arquivo (campo TYPE)

| TYPE | Significado |
|---|---|
| `REG` | Arquivo regular |
| `DIR` | Diretório |
| `IPv4` / `IPv6` | Socket de rede |
| `TCP` / `UDP` | Protocolo |
| `FIFO` | Pipe |
| `CHR` | Dispositivo de caractere |
| `BLK` | Dispositivo de bloco |
| `unix` | Socket Unix |

## Flags essenciais

| Flag | O que faz | Quando usar |
|---|---|---|
| `-p PID` | Arquivos de um processo específico | Investigar processo suspeito |
| `-u usuario` | Arquivos de processos de um usuário | Isolar por dono |
| `-i :8080` | Quem está usando a porta 8080 | Conflito de porta |
| `-i TCP` | Todos os sockets TCP abertos | Visão de rede |
| `-i TCP:80,443` | Sockets nas portas 80 e 443 | Monitorar web server |
| `+D /diretorio` | Todos os processos com arquivos nesse dir | Investigar uso de diretório |
| `-n` | Não resolver nomes DNS (mais rápido) | **Sempre em produção** |
| `-P` | Não resolver nomes de porta (mais rápido) | **Sempre em produção** |
| `\| wc -l` | Contar total de FDs | Medir pressão de FDs |

## Cenários reais

### Cenário 1: "Too many open files" — file descriptor exhaustion

**Sintoma:** Aplicação retorna erro `EMFILE: too many open files` ou `accept: too many open files`.

```bash
# Ver limite atual e uso de um processo
PID=1234
cat /proc/$PID/limits | grep "open files"
lsof -p $PID | wc -l

# Ver os tipos de FD para identificar o vazamento
lsof -p $PID | awk '{print $5}' | sort | uniq -c | sort -rn

# Limite global do sistema
cat /proc/sys/fs/file-max
cat /proc/sys/fs/file-nr  # usado / livre / máximo
```

**Interpretação:**
- Se `lsof -p PID | wc -l` ≈ limite de `open files` = exausto
- Se muitos FDs são `IPv4/TCP (ESTABLISHED)` = connection leak
- Se muitos FDs são `REG` = arquivo aberto e não fechado

**O que fazer:**
```bash
# Ver limite atual (soft e hard limit)
ulimit -n

# Aumentar temporariamente (para processo existente não funciona, apenas novos)
ulimit -n 65536

# Configuração permanente em /etc/security/limits.conf
# www-data soft nofile 65536
# www-data hard nofile 65536
```

---

### Cenário 2: Qual processo está usando a porta 8080?

**Sintoma:** `bind: address already in use` ao tentar iniciar serviço.

```bash
# Identificar quem está na porta 8080
lsof -i :8080 -n -P

# Ou mais rápido
ss -tlnp | grep :8080
```

**Saída:**
```
COMMAND  PID     USER   FD   TYPE  DEVICE SIZE/OFF NODE NAME
python3  1234 www-data   3u  IPv4  567890      0t0  TCP *:8080 (LISTEN)
```

**Interpretação:**
- `python3` com PID `1234` está escutando na porta `8080`
- Se for um processo antigo travado: `kill -15 1234`

---

### Cenário 3: Arquivo deletado mas ainda consumindo espaço

**Sintoma:** `df` mostra disco cheio mas `du` mostra pouco uso. Arquivo foi deletado mas o espaço não foi liberado.

```bash
# Encontrar arquivos deletados ainda abertos (os que ainda consomem espaço)
lsof | grep deleted

# Filtrar os maiores
lsof | grep deleted | awk '{print $7, $1, $2, $9}' | sort -rn | head -20
```

**Saída:**
```
10737418240 nginx   5678   /var/log/nginx/access.log (deleted)
```

**Interpretação:**
- `nginx` com PID `5678` tem o arquivo `access.log` deletado mas ainda aberto
- O arquivo ocupa 10GB e o espaço não será liberado até que o processo feche o FD

**O que fazer:**
```bash
# Opção 1: Reiniciar o processo (libera o FD e o espaço)
systemctl restart nginx

# Opção 2: Truncar o arquivo sem reiniciar (libera espaço imediatamente)
> /proc/5678/fd/3   # fd 3 é o FD do arquivo
# ou
truncate -s 0 /proc/5678/fd/3
```

---

### Cenário 4: O que um processo está acessando (investigação)

**Sintoma:** Processo suspeito ou comportamento inesperado.

```bash
# Visão completa do que o processo acessa
lsof -p 1234 -n -P

# Apenas conexões de rede
lsof -p 1234 -i -n -P

# Apenas arquivos regulares
lsof -p 1234 | grep REG
```

**Interpretação:**
- Sockets TCP para IPs externos inesperados = tráfego suspeito
- Acesso a arquivos de configuração/credenciais = verificar se é legítimo
- Muitos FDs em `/tmp` = pode ser arquivo temporário não limpo

## Cheat Sheet

| Objetivo | Comando |
|---|---|
| Todos os FDs de um processo | `lsof -p PID -n -P` |
| Contar FDs de um processo | `lsof -p PID \| wc -l` |
| Quem usa a porta X | `lsof -i :8080 -n -P` |
| Todos os sockets TCP | `lsof -i TCP -n -P` |
| Arquivos deletados ainda abertos | `lsof \| grep deleted` |
| Processos acessando um diretório | `lsof +D /var/log` |
| Arquivos abertos por usuário | `lsof -u www-data -n -P` |
| Conexões de um processo | `lsof -p PID -i -n -P` |
| Limite de FD do processo | `cat /proc/PID/limits \| grep files` |
| Uso global de FDs do sistema | `cat /proc/sys/fs/file-nr` |

## Combinando com outras ferramentas

| Use com | Quando |
|---|---|
| `ps aux` | Identificar o processo antes de usar lsof |
| `ss -tlnp` | Alternativa mais rápida para verificar portas |
| `strace -p PID` | lsof identificou arquivo suspeito, strace monitora syscalls |
| `dmesg` | lsof mostra FDs acumulando, dmesg confirma se houve OOM kill |
| `systemctl restart` | Liberar FDs de arquivo deletado reiniciando o serviço |
