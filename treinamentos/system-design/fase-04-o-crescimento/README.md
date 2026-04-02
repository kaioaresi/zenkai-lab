# Fase 4: O Crescimento

> **Pergunta Gatilho:** O Twitter passou de 20.000 tweets/dia em 2007 para 500 milhoes/dia
> em 2013. Como voce prepararia um sistema para crescer 25.000x sem reescrever tudo?

---

## A Analogia Feynman: A Rede de Restaurantes

Imagine que voce tem um restaurante lotado. Voce tem duas opcoes:

**Opcao A: Cozinha Maior (Scale Up)**
- Derruba a parede, compra um fogao industrial, contrata mais cozinheiros
- Funciona ate certo ponto... mas o predio tem limite fisico
- Se o restaurante pegar fogo, TUDO para

**Opcao B: Mais Restaurantes (Scale Out)**
- Abre uma filial no bairro vizinho, depois outra, depois outra
- Cada filial funciona independente
- Se uma filial fecha pra reforma, as outras continuam funcionando
- Precisa de um sistema para distribuir clientes entre as filiais

```
SCALE UP (Cozinha Maior)              SCALE OUT (Mais Restaurantes)

+---------------------------+         +--------+  +--------+  +--------+
|                           |         |Rest. 1 |  |Rest. 2 |  |Rest. 3 |
|   RESTAURANTE GIGANTE     |         |  :-)   |  |  :-)   |  |  :-)   |
|                           |         +--------+  +--------+  +--------+
|  Fogao industrial         |              |           |           |
|  50 cozinheiros           |              +-----------+-----------+
|  Mesa para 500            |                          |
|                           |                   +------+------+
|  Custo: $$$$$$$           |                   | DISTRIBUIDOR|
|  Limite: teto do predio   |                   | de clientes |
|                           |                   +-------------+
+---------------------------+
                                      Custo: $$$ cada (mas cresce infinito)
Um ponto de falha.                    Se um cai, os outros seguram.
```

**Feynman diria:** *"Se voce precisa carregar mais peso, e melhor chamar mais amigos
do que tentar ficar mais forte sozinho. Musculo tem limite, amigos nao."*

---

## Conceito Core: Escalabilidade e Manutenibilidade (30%)

### O que e Escalabilidade?

Escalabilidade e a capacidade de um sistema **lidar com aumento de carga** sem
degradar a performance. Nao e sobre ser rapido -- e sobre CONTINUAR rapido quando
a carga multiplica por 10, 100 ou 25.000.

```
CARGA CRESCE 10x:

Sistema NAO escalavel:          Sistema escalavel:
  Latencia: 50ms -> 5000ms       Latencia: 50ms -> 55ms
  Erros:    0% -> 30%             Erros:    0% -> 0.1%
  Usuarios: furiosos              Usuarios: nem percebem
```

### Tipo 1: Escalabilidade Vertical (Scale Up)

Voce pega o MESMO servidor e coloca mais recursos nele.

```
ANTES                    DEPOIS (Scale Up)

+------------+           +------------------+
| EC2 t3.micro|          | EC2 m5.4xlarge   |
|             |          |                  |
| 1 vCPU     |   --->   | 16 vCPUs         |
| 1 GB RAM   |          | 64 GB RAM        |
| 8 GB disco |          | 500 GB SSD       |
|             |          |                  |
| $8/mes      |          | $560/mes         |
+------------+           +------------------+
```

**Na AWS:** Trocar o tipo da instancia EC2. Parar a instancia, mudar de `t3.micro`
para `m5.4xlarge`, iniciar de novo. Pronto.

| Vantagem | Desvantagem |
|---|---|
| Simples: nao muda codigo | Limite fisico (a maior instancia da AWS tem 448 vCPUs) |
| Sem complexidade de rede | Downtime durante a troca |
| Dados ficam no mesmo lugar | Custo cresce exponencialmente |
| Zero mudanca na arquitetura | Ponto unico de falha |

**Quando usar:** Banco de dados relacional (RDS), aplicacoes legadas que nao foram
pensadas para distribuicao, cargas de trabalho que precisam de muita memoria (in-memory).

### Tipo 2: Escalabilidade Horizontal (Scale Out)

Voce adiciona MAIS servidores identicos e distribui a carga entre eles.

```
ANTES                    DEPOIS (Scale Out)

+----------+             +------+  +------+  +------+  +------+
| Servidor |             |Srv 1 |  |Srv 2 |  |Srv 3 |  |Srv 4 |
| solitario|             |      |  |      |  |      |  |      |
|          |    --->     +------+  +------+  +------+  +------+
| 100 req/s|                 |        |         |         |
+----------+                 +--------+---------+---------+
                                      |
                              +-------+-------+
                              | Load Balancer |
                              | (distribui)   |
                              | 400 req/s     |
                              +---------------+
```

**Na AWS:** Auto Scaling Groups (ASG) + Elastic Load Balancer (ELB). A AWS cria e
destroi instancias automaticamente baseado em metricas.

| Vantagem | Desvantagem |
|---|---|
| Sem limite teorico de crescimento | Precisa de aplicacao stateless |
| Sem ponto unico de falha | Complexidade de rede e consistencia |
| Custo cresce linearmente | Precisa de load balancer |
| Pode escalar e desescalar automaticamente | Sessoes/estado precisam ser externalizados |

**Quando usar:** Aplicacoes web stateless, APIs, microsservicos, qualquer coisa que
possa rodar em multiplas copias independentes.

### Quando Usar Qual?

```
DECISAO DE ESCALABILIDADE:

  Sua aplicacao e stateless?
       |
       +-- NAO --> Scale UP (ou refatore para stateless)
       |
       +-- SIM --> Scale OUT
                     |
                     +-- Carga previsivel? --> Instancias fixas
                     |
                     +-- Carga variavel? --> Auto Scaling Group
                     |
                     +-- Picos extremos? --> Serverless (Lambda)
```

**Regra pratica:**
1. **Comece com vertical** - e mais simples, resolve 80% dos casos iniciais
2. **Va para horizontal quando** o servidor mais potente nao der conta OU voce precisar
   de alta disponibilidade OU o custo vertical ficar absurdo

### Comparativo Visual

```
+--------------------------------------------------------------------+
|                VERTICAL vs HORIZONTAL                               |
+--------------------------------------------------------------------+
|                                                                     |
|  VERTICAL (Scale Up)         |  HORIZONTAL (Scale Out)             |
|                              |                                      |
|  Capacidade                  |  Capacidade                         |
|  ^                           |  ^                                   |
|  |         _____ LIMITE      |  |                          /       |
|  |        /     FISICO       |  |                        /         |
|  |       /                   |  |                      /           |
|  |      /                    |  |                    /             |
|  |     /                     |  |                  /               |
|  |    /                      |  |                / (sem limite)    |
|  |   /                       |  |              /                   |
|  |  /                        |  |            /                     |
|  | /                         |  |          /                       |
|  |/                          |  |        /                         |
|  +---------> Custo           |  +---------> Custo                  |
|                              |                                      |
|  Cresce ate bater no teto    |  Cresce infinitamente               |
+--------------------------------------------------------------------+
```

### Manutenibilidade: O Outro Lado da Moeda

Escalabilidade sem manutenibilidade e uma bomba-relogio. De nada adianta escalar
para 1 milhao de usuarios se ninguem consegue dar manutencao no sistema.

O livro define tres pilares da manutenibilidade:

| Pilar | Significado | Exemplo pratico |
|---|---|---|
| **Operabilidade** | Facil de operar no dia a dia | Monitoramento automatizado, runbooks, alertas claros |
| **Simplicidade** (Lucidity) | Facil de entender | Codigo limpo, documentacao, abstracoes claras |
| **Modificabilidade** (Evolvability) | Facil de mudar | Modular, desacoplado, testes automatizados |

```
SISTEMA MANUTENIVEL:

+------------------+     +------------------+     +------------------+
|   OPERABILIDADE  |     |     LUCIDEZ      |     | MODIFICABILIDADE |
|                  |     |                  |     |                  |
| - Logs claros    |     | - Codigo legivel |     | - Modulos        |
| - Metricas       |     | - Sem "magica"   |     |   independentes  |
| - Alertas        |     | - Bem documentado|     | - Testes         |
| - Deploy facil   |     | - Abstracoes     |     | - CI/CD          |
|                  |     |   simples        |     | - Feature flags  |
+------------------+     +------------------+     +------------------+
        |                        |                        |
        +------------------------+------------------------+
                                 |
                    "Se eu sair de ferias por 1 mes,
                     a equipe consegue operar, entender
                     e modificar o sistema sem mim?"
```

**Feynman diria:** *"Se voce precisa de um PhD pra entender como seu sistema funciona,
voce projetou errado."*

### Mapeamento AWS

| Conceito | Servico AWS | O que faz |
|---|---|---|
| Scale Up | Trocar tipo EC2 / RDS | Mais CPU, RAM, storage |
| Scale Out | Auto Scaling Group | Cria/destroi instancias automaticamente |
| Distribuir carga | Elastic Load Balancer | Manda requests pro servidor certo |
| Metricas | CloudWatch | Monitora CPU, memoria, latencia |
| Regras de scaling | CloudWatch Alarms | "Se CPU > 70%, adiciona instancia" |
| Operabilidade | CloudWatch Logs + Dashboards | Logs centralizados, graficos |
| Deploy facil | CodeDeploy / ECS | Deploy sem downtime |

---

## Lab 4: Sentindo a Escalabilidade Horizontal na Pratica (70%)

**Objetivo:** Construir uma aplicacao web, medir performance com 1 instancia, e depois
escalar horizontalmente com Docker Compose para 4 instancias + nginx como load balancer.
Voce vai MEDIR a diferenca.

### Opcao Go

Arquivos equivalentes:
- `../labs-golang/lab_04_app.go`
- `../labs-golang/lab_04_benchmark.go`
- `../labs-golang/lab_04_go.Dockerfile`
- `../labs-golang/lab_04_go.docker-compose-single.yml`
- `../labs-golang/lab_04_go.docker-compose-scaled.yml`
- `../labs-golang/lab_04_go.nginx.conf`

```bash
cd treinamentos/system-design/labs-golang
go run lab_04_app.go
go run lab_04_benchmark.go 100 20 http://localhost:8080
docker compose -f lab_04_go.docker-compose-single.yml up --build
```

### Passo 1: A aplicacao web (simula processamento)

```python
# arquivo: labs/lab_04_app.py
"""
LAB 4: App Web que Simula Processamento Pesado
================================================
Cada request "processa" dados (simula CPU-bound work).
Vamos medir o throughput com 1 instancia e depois com 4.
"""

from fastapi import FastAPI
import time
import os
import hashlib

app = FastAPI(title="App Escalavel")

INSTANCE_ID = os.getenv("INSTANCE_ID", "solo")


def trabalho_pesado(dados: str) -> str:
    """
    Simula processamento CPU-bound.
    Em producao, isso poderia ser: redimensionar imagem,
    processar pagamento, gerar relatorio, etc.
    """
    resultado = dados
    for _ in range(50000):
        resultado = hashlib.sha256(resultado.encode()).hexdigest()
    return resultado


@app.get("/health")
def health():
    return {"status": "ok", "instance": INSTANCE_ID}


@app.post("/processar/{dados}")
def processar(dados: str):
    """Processa dados e retorna resultado com ID da instancia."""
    inicio = time.time()
    resultado = trabalho_pesado(dados)
    duracao = time.time() - inicio

    return {
        "instance": INSTANCE_ID,
        "dados": dados,
        "hash": resultado[:16],
        "tempo_processamento": f"{duracao:.3f}s"
    }


@app.get("/info")
def info():
    """Mostra informacoes da instancia."""
    return {
        "instance_id": INSTANCE_ID,
        "pid": os.getpid(),
        "hostname": os.uname().nodename
    }
```

### Passo 2: Dockerfile

```dockerfile
# arquivo: labs/lab_04_Dockerfile
FROM python:3.11-slim

WORKDIR /app

RUN pip install fastapi uvicorn

COPY lab_04_app.py app.py

CMD ["uvicorn", "app:app", "--host", "0.0.0.0", "--port", "8000", "--workers", "1"]
```

### Passo 3: Configuracao do nginx (load balancer)

```nginx
# arquivo: labs/lab_04_nginx.conf
upstream app_servers {
    # Round-robin por padrao: distribui requests igualmente
    server app1:8000;
    server app2:8000;
    server app3:8000;
    server app4:8000;
}

server {
    listen 80;

    location / {
        proxy_pass http://app_servers;
        proxy_set_header Host $host;
        proxy_set_header X-Real-IP $remote_addr;
        proxy_set_header X-Forwarded-For $proxy_add_x_forwarded_for;

        # Headers para debug - mostra qual instancia respondeu
        add_header X-Upstream-Addr $upstream_addr;
    }

    location /nginx-status {
        stub_status on;
    }
}
```

### Passo 4: Docker Compose - versao com 1 instancia

```yaml
# arquivo: labs/lab_04_docker-compose-single.yml
#
# CENARIO 1: Uma unica instancia (o "monolito")
# Rode: docker compose -f lab_04_docker-compose-single.yml up --build

services:
  app:
    build:
      context: .
      dockerfile: lab_04_Dockerfile
    environment:
      - INSTANCE_ID=solo-1
    ports:
      - "8000:8000"
```

### Passo 5: Docker Compose - versao com 4 instancias + load balancer

```yaml
# arquivo: labs/lab_04_docker-compose-scaled.yml
#
# CENARIO 2: Quatro instancias com nginx load balancer
# Rode: docker compose -f lab_04_docker-compose-scaled.yml up --build

services:
  app1:
    build:
      context: .
      dockerfile: lab_04_Dockerfile
    environment:
      - INSTANCE_ID=worker-1
    expose:
      - "8000"

  app2:
    build:
      context: .
      dockerfile: lab_04_Dockerfile
    environment:
      - INSTANCE_ID=worker-2
    expose:
      - "8000"

  app3:
    build:
      context: .
      dockerfile: lab_04_Dockerfile
    environment:
      - INSTANCE_ID=worker-3
    expose:
      - "8000"

  app4:
    build:
      context: .
      dockerfile: lab_04_Dockerfile
    environment:
      - INSTANCE_ID=worker-4
    expose:
      - "8000"

  nginx:
    image: nginx:alpine
    ports:
      - "8000:80"
    volumes:
      - ./lab_04_nginx.conf:/etc/nginx/conf.d/default.conf:ro
    depends_on:
      - app1
      - app2
      - app3
      - app4
```

### Passo 6: Script de benchmark

```python
# arquivo: labs/lab_04_benchmark.py
"""
LAB 4: Benchmark - Mede throughput em cada cenario
====================================================
Roda o MESMO teste de carga contra:
  1. Uma unica instancia
  2. Quatro instancias com load balancer

Voce vai VER a diferenca de throughput.
"""

import asyncio
import aiohttp
import time
import sys
from collections import Counter


async def benchmark(url, num_requests, concurrency):
    """Executa benchmark e retorna metricas."""
    resultados = {
        "sucesso": 0,
        "falha": 0,
        "latencias": [],
        "instancias": Counter()
    }

    semaforo = asyncio.Semaphore(concurrency)

    async def fazer_request(session, i):
        async with semaforo:
            inicio = time.time()
            try:
                async with session.post(
                    f"{url}/processar/dado-{i}",
                    timeout=aiohttp.ClientTimeout(total=30)
                ) as resp:
                    duracao = time.time() - inicio
                    resultados["latencias"].append(duracao)
                    if resp.status == 200:
                        resultados["sucesso"] += 1
                        body = await resp.json()
                        resultados["instancias"][body.get("instance", "?")] += 1
                    else:
                        resultados["falha"] += 1
            except Exception as e:
                resultados["falha"] += 1
                resultados["latencias"].append(time.time() - inicio)

    inicio_total = time.time()

    async with aiohttp.ClientSession() as session:
        tasks = [fazer_request(session, i) for i in range(num_requests)]
        await asyncio.gather(*tasks)

    duracao_total = time.time() - inicio_total
    lats = sorted(resultados["latencias"])
    total = resultados["sucesso"] + resultados["falha"]

    print(f"\n{'='*60}")
    print(f"  BENCHMARK: {url}")
    print(f"{'='*60}")
    print(f"  Requests totais:   {total}")
    print(f"  Concorrencia:      {concurrency}")
    print(f"  Sucesso:           {resultados['sucesso']}")
    print(f"  Falha:             {resultados['falha']}")
    print(f"  Duracao total:     {duracao_total:.2f}s")
    print(f"  Throughput:        {total/duracao_total:.1f} req/s")

    if lats:
        print(f"  Latencia media:    {sum(lats)/len(lats)*1000:.0f}ms")
        print(f"  Latencia p50:      {lats[len(lats)//2]*1000:.0f}ms")
        print(f"  Latencia p95:      {lats[int(len(lats)*0.95)]*1000:.0f}ms")
        print(f"  Latencia p99:      {lats[int(len(lats)*0.99)]*1000:.0f}ms")

    if resultados["instancias"]:
        print(f"\n  Distribuicao por instancia:")
        for inst, count in sorted(resultados["instancias"].items()):
            barra = "#" * (count * 30 // max(resultados["instancias"].values()))
            print(f"    {inst:12s}: {count:4d} requests  {barra}")

    print(f"{'='*60}")

    return {
        "throughput": total / duracao_total,
        "p50": lats[len(lats)//2] * 1000 if lats else 0,
        "p99": lats[int(len(lats)*0.99)] * 1000 if lats else 0,
    }


async def main():
    num_requests = int(sys.argv[1]) if len(sys.argv) > 1 else 100
    concurrency = int(sys.argv[2]) if len(sys.argv) > 2 else 20
    url = sys.argv[3] if len(sys.argv) > 3 else "http://localhost:8000"

    print("\n" + "=" * 60)
    print("  TESTE DE ESCALABILIDADE HORIZONTAL")
    print("  Mesmo app, mesmo hardware, mais instancias")
    print("=" * 60)

    resultado = await benchmark(url, num_requests, concurrency)

    print(f"\n  RESUMO FINAL:")
    print(f"    Throughput:  {resultado['throughput']:.1f} req/s")
    print(f"    Latencia p50: {resultado['p50']:.0f}ms")
    print(f"    Latencia p99: {resultado['p99']:.0f}ms")


if __name__ == "__main__":
    asyncio.run(main())
```

### Como rodar o Lab:

```bash
# -----------------------------------------------
# CENARIO 1: Uma unica instancia
# -----------------------------------------------
cd labs/
docker compose -f lab_04_docker-compose-single.yml up --build -d

# Espere subir e rode o benchmark
python lab_04_benchmark.py 100 20 http://localhost:8000

# Anote o throughput! (ex: ~15 req/s)

# Para o cenario 1
docker compose -f lab_04_docker-compose-single.yml down

# -----------------------------------------------
# CENARIO 2: Quatro instancias + nginx
# -----------------------------------------------
docker compose -f lab_04_docker-compose-scaled.yml up --build -d

# Rode o MESMO benchmark
python lab_04_benchmark.py 100 20 http://localhost:8000

# Anote o throughput! (ex: ~55 req/s)

# Para tudo
docker compose -f lab_04_docker-compose-scaled.yml down
```

### Resultado esperado:

```
+---------------------------------------------+
|  COMPARACAO DE THROUGHPUT                    |
+---------------------------------------------+
|                                              |
|  1 instancia:    ~15 req/s    ####           |
|  4 instancias:   ~55 req/s   ##############  |
|                                              |
|  Ganho: ~3.7x com 4x instancias             |
|  (nao e 4x perfeito por causa do overhead    |
|   do load balancer e contenção de CPU)       |
|                                              |
+---------------------------------------------+

Distribuicao das requests entre instancias:
  worker-1:  25 requests  ########
  worker-2:  25 requests  ########
  worker-3:  25 requests  ########
  worker-4:  25 requests  ########

  Round-robin: distribuicao ~uniforme!
```

**O que voce aprendeu:**
1. Escalar horizontalmente multiplica o throughput de forma quase linear
2. O nginx distribui requests igualmente entre as instancias (round-robin)
3. Se um worker morrer, os outros 3 continuam atendendo (resiliencia!)
4. Na AWS, o Auto Scaling Group faz isso AUTOMATICAMENTE

---

## Desafio 4: Auto Scaling na AWS com CloudWatch

> **Missao:** Configure um Auto Scaling Group que escala de 1 a 4 instancias
> baseado no uso de CPU. Use LocalStack para simular, ou escreva o codigo
> Terraform/CDK e desenhe a arquitetura.

### Arquitetura alvo:

```
                    +------------------+
                    |  CloudWatch      |
                    |  Alarm           |
                    |  CPU > 70%       |-----> Scale OUT (adiciona instancia)
                    |  CPU < 30%       |-----> Scale IN  (remove instancia)
                    +--------+---------+
                             |
                    +--------+---------+
                    | Auto Scaling     |
                    | Group            |
                    | min: 1, max: 4   |
                    | desired: 1       |
                    +--------+---------+
                             |
           +-----------------+-----------------+
           |                 |                 |
      +----+----+      +----+----+       +----+----+
      |  EC2 1  |      |  EC2 2  |       |  EC2 3  |
      | (sempre)|      | (se CPU)|       | (se CPU)|
      +---------+      +---------+       +---------+
           |                 |                 |
           +-----------------+-----------------+
                             |
                    +--------+---------+
                    | Application      |
                    | Load Balancer    |
                    +--------+---------+
                             |
                        Usuarios
```

### Codigo Terraform (referencia):

```hcl
# arquivo: exercicios/desafio_04_autoscaling/main.tf
#
# DESAFIO 4: Auto Scaling com CloudWatch
# ========================================
# Instrucoes:
# 1. Use LocalStack: docker run -p 4566:4566 localstack/localstack
# 2. Configure o provider AWS apontando para LocalStack
# 3. Aplique o Terraform e teste
# 4. BONUS: Adicione scaling por latencia alem de CPU

provider "aws" {
  region                      = "us-east-1"
  access_key                  = "test"
  secret_key                  = "test"
  skip_credentials_validation = true
  skip_metadata_api_check     = true
  skip_requesting_account_id  = true

  endpoints {
    ec2            = "http://localhost:4566"
    autoscaling    = "http://localhost:4566"
    cloudwatch     = "http://localhost:4566"
    elb            = "http://localhost:4566"
    elbv2          = "http://localhost:4566"
  }
}

# --- Launch Template ---
resource "aws_launch_template" "app" {
  name_prefix   = "app-escalavel-"
  image_id      = "ami-0c55b159cbfafe1f0"  # Amazon Linux 2
  instance_type = "t3.micro"

  user_data = base64encode(<<-EOF
    #!/bin/bash
    yum install -y python3 pip
    pip3 install fastapi uvicorn
    # Em producao: puxaria a app de um S3 ou ECR
    uvicorn app:app --host 0.0.0.0 --port 8000 --workers 1
  EOF
  )

  tag_specifications {
    resource_type = "instance"
    tags = {
      Name = "app-escalavel"
    }
  }
}

# --- Auto Scaling Group ---
resource "aws_autoscaling_group" "app" {
  name                = "app-escalavel-asg"
  min_size            = 1
  max_size            = 4
  desired_capacity    = 1
  vpc_zone_identifier = ["subnet-abc123"]  # Substitua pela sua subnet

  launch_template {
    id      = aws_launch_template.app.id
    version = "$Latest"
  }

  tag {
    key                 = "Name"
    value               = "app-escalavel"
    propagate_at_launch = true
  }
}

# --- CloudWatch Alarm: Scale OUT (CPU > 70%) ---
resource "aws_cloudwatch_metric_alarm" "cpu_alta" {
  alarm_name          = "cpu-alta-scale-out"
  comparison_operator = "GreaterThanThreshold"
  evaluation_periods  = 2
  metric_name         = "CPUUtilization"
  namespace           = "AWS/EC2"
  period              = 60
  statistic           = "Average"
  threshold           = 70
  alarm_description   = "CPU acima de 70% por 2 minutos - adiciona instancia"

  dimensions = {
    AutoScalingGroupName = aws_autoscaling_group.app.name
  }

  alarm_actions = [aws_autoscaling_policy.scale_out.arn]
}

# --- CloudWatch Alarm: Scale IN (CPU < 30%) ---
resource "aws_cloudwatch_metric_alarm" "cpu_baixa" {
  alarm_name          = "cpu-baixa-scale-in"
  comparison_operator = "LessThanThreshold"
  evaluation_periods  = 5
  metric_name         = "CPUUtilization"
  namespace           = "AWS/EC2"
  period              = 60
  statistic           = "Average"
  threshold           = 30
  alarm_description   = "CPU abaixo de 30% por 5 minutos - remove instancia"

  dimensions = {
    AutoScalingGroupName = aws_autoscaling_group.app.name
  }

  alarm_actions = [aws_autoscaling_policy.scale_in.arn]
}

# --- Scaling Policies ---
resource "aws_autoscaling_policy" "scale_out" {
  name                   = "scale-out"
  autoscaling_group_name = aws_autoscaling_group.app.name
  adjustment_type        = "ChangeInCapacity"
  scaling_adjustment     = 1
  cooldown               = 120
}

resource "aws_autoscaling_policy" "scale_in" {
  name                   = "scale-in"
  autoscaling_group_name = aws_autoscaling_group.app.name
  adjustment_type        = "ChangeInCapacity"
  scaling_adjustment     = -1
  cooldown               = 300
}
```

### O que voce deve observar:

```
TIMELINE DE UM AUTO SCALING:

Tempo 0:     1 instancia rodando tranquila (CPU ~20%)
             [####................] 20%

Tempo 5min:  Pico de trafego! CPU sobe para 80%
             [################....] 80%  --> CloudWatch: "CPU > 70%!"

Tempo 7min:  Alarm dispara, ASG cria instancia 2
             [################....] 80%  inst1
             [....................] 0%   inst2 (subindo...)

Tempo 9min:  Instancia 2 pronta, load balancer distribui
             [########............] 40%  inst1
             [########............] 40%  inst2

Tempo 20min: Trafego volta ao normal
             [####................] 20%  inst1
             [####................] 20%  inst2

Tempo 25min: CPU < 30% por 5 min, ASG remove instancia 2
             [####................] 20%  inst1

Custo: voce so pagou pela instancia 2 durante 20 minutos!
```

---

## Reflexao da Fase 4

Antes de seguir, responda em **uma frase**:

> "Por que escalar horizontalmente e geralmente melhor que verticalmente para sistemas web?"

Se voce respondeu algo como *"Porque escalar horizontalmente nao tem limite fisico,
elimina ponto unico de falha, e permite crescer e encolher automaticamente conforme
a demanda"*, voce entendeu o conceito.

---

## Conexao com o Livro

| Topico desta fase | Referencia no livro |
|---|---|
| Escalabilidade: conceito e tipos | Cap. 1 - Scalability, p. 16-17 |
| Manutenibilidade e seus pilares | Cap. 1 - Maintainability, p. 17-18 |
| Vertical vs Horizontal scaling | Cap. 1 - System Design Concepts, p. 2 |
| Auto Scaling na AWS | Cap. 3 - Compute Services (EC2, Auto Scaling) |

---

**Proximo:** [Fase 5 - A Balanca](../fase-05-a-balanca/README.md) - Trade-offs, falacias e as regras do jogo
