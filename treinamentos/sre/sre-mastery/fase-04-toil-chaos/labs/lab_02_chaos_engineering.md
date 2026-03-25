# Lab 02 — Chaos Engineering: Primeiro Experimento

**Objetivo:** Executar um experimento de chaos engineering com hipótese documentada, observar o comportamento do sistema sob falha, e produzir um action item baseado em evidências.

**Tempo estimado:** 90 minutos

**Pré-requisito:** Ambiente completo rodando (Prometheus + Grafana + sample-app + Toxiproxy do Lab 01 da Fase 02).

---

## Princípios de Chaos Engineering

Do manifesto em https://principlesofchaos.org/:

1. **Steady State Hypothesis:** defina o que "normal" significa antes de injetar caos
2. **Vary Real-world Events:** injete falhas reais (latência, erros, partições de rede)
3. **Run Experiments in Production** (ou o mais próximo possível)
4. **Automate Experiments to Run Continuously**
5. **Minimize Blast Radius:** comece pequeno — uma dependência, baixa taxa

---

## Experimento 1 — Latência em Dependência Externa

**Cenário:** O `sample-app` depende de um serviço externo (simulado pelo Toxiproxy). O que acontece com o SLO quando essa dependência fica lenta?

### Passo 1 — Definir a Hipótese

Escreva em um arquivo `chaos-experiment-01.md`:

```markdown
## Hipótese

**Steady state:** p99 de latência do sample-app < 200ms com error rate < 0.1%

**Evento injetado:** Dependência externa com latência de 1000ms (1s)

**Hipótese:** O sample-app implementa timeout de 500ms na chamada à dependência.
Portanto, em 1 segundo de latência da dependência, esperamos ver:
- p99 do sample-app subindo para ~500ms (timeout)
- Error rate subindo para ~X% (timeouts viram 503)
- SLO burn rate > 1x (mas < 14.4x, não chegando a page)

**Blast radius:** somente o endpoint que chama a dependência externa
```

### Passo 2 — Verificar o Steady State

```bash
# Confirme o estado normal antes de injetar
curl -s "http://localhost:9090/api/v1/query?query=histogram_quantile(0.99,rate(http_request_duration_seconds_bucket%7Bjob%3D%22sample-app%22%7D%5B5m%5D))" \
  | python3 -c "import json,sys; data=json.load(sys.stdin); print('p99:', data['data']['result'][0]['value'][1] if data['data']['result'] else 'no data')"
```

### Passo 3 — Injetar o Caos

```bash
# Setup do Toxiproxy (se ainda não configurado)
docker run -d \
  --name toxiproxy \
  --network sre-lab_sre-net \
  -p 8474:8474 \
  -p 8082:8082 \
  ghcr.io/shopify/toxiproxy

# Criar proxy para simular dependência externa
curl -s -X POST http://localhost:8474/proxies \
  -H "Content-Type: application/json" \
  -d '{"name":"external-dep","listen":"0.0.0.0:8082","upstream":"sample-app:8080","enabled":true}'

# Injetar latência de 1000ms
curl -s -X POST http://localhost:8474/proxies/external-dep/toxics \
  -H "Content-Type: application/json" \
  -d '{"name":"slow-dep","type":"latency","attributes":{"latency":1000,"jitter":200}}'

echo "Caos injetado. Acompanhe o dashboard por 5 minutos."
```

### Passo 4 — Observar (5 minutos)

No Prometheus, execute periodicamente:

```promql
# Latência p99 atual
histogram_quantile(0.99,
  sum by(le) (rate(http_request_duration_seconds_bucket{job="sample-app"}[1m]))
)

# Error rate
sum(rate(http_requests_total{job="sample-app",status=~"5.."}[1m]))
/ sum(rate(http_requests_total{job="sample-app"}[1m]))

# Burn rate
(1 - sum(rate(http_requests_total{job="sample-app",status=~"2.."}[1h]))
     / sum(rate(http_requests_total{job="sample-app"}[1h])))
/ (1 - 0.995)
```

### Passo 5 — Rollback

```bash
curl -s -X DELETE http://localhost:8474/proxies/external-dep/toxics/slow-dep
echo "Caos removido."
```

### Passo 6 — Documentar Resultado

No `chaos-experiment-01.md`, adicione:

```markdown
## Resultado

**Steady state confirmado antes:** p99 = Xms, error rate = Y%

**O que observamos durante o caos:**
- p99 subiu para: [valor observado]
- Error rate: [valor observado]
- Burn rate: [valor observado]
- Alertas disparados: [sim/não, quais]

**Hipótese confirmada ou refutada:** [confirmada/refutada]
**Por quê:** [explicação baseada nos dados]

## Action Item

[Se a hipótese foi refutada:]
- O sistema não tem timeout configurado na chamada à dependência.
- Action: configurar timeout de 500ms com circuit breaker.
- Owner: time de backend
- Deadline: próximo sprint
```

---

## Experimento 2 — Load Test com k6

**Objetivo:** Encontrar o breaking point do sistema e correlacionar com o SLO.

### Passo 1 — Instalar k6

```bash
# Linux
sudo snap install k6

# ou via Docker
docker run -i grafana/k6 run - < load-test.js
```

### Passo 2 — Script de Load Test

Crie `load-test.js`:

```javascript
import http from 'k6/http';
import { check, sleep } from 'k6';
import { Rate, Trend } from 'k6/metrics';

// Métricas customizadas
const errorRate = new Rate('slo_errors');
const sloLatency = new Trend('slo_latency', true);

export const options = {
  // Ramp-up progressivo para encontrar o breaking point
  stages: [
    { duration: '1m', target: 10 },   // Warm up: 10 usuários
    { duration: '2m', target: 50 },   // Carga normal: 50 usuários
    { duration: '2m', target: 100 },  // Carga elevada: 100 usuários
    { duration: '2m', target: 200 },  // Stress: 200 usuários
    { duration: '2m', target: 300 },  // Breaking point: 300 usuários
    { duration: '1m', target: 0 },    // Cool down
  ],
  thresholds: {
    // SLO: 99.5% das requests devem ter status 2xx
    'http_req_failed': ['rate<0.005'],
    // SLO: p99 deve estar abaixo de 300ms
    'http_req_duration{status:200}': ['p(99)<300'],
    // Métricas customizadas mapeadas ao SLO
    'slo_errors': ['rate<0.005'],
    'slo_latency': ['p(99)<300'],
  },
};

const BASE_URL = __ENV.BASE_URL || 'http://localhost:8080';

export default function () {
  // Simula mix de tráfego realista: 80% GET, 20% outras
  const routes = [
    { path: '/', weight: 80 },
    { path: '/metrics', weight: 20 },
  ];

  const route = weightedRandom(routes);
  const url = `${BASE_URL}${route.path}`;

  const res = http.get(url, {
    timeout: '10s',
    tags: { name: route.path },
  });

  // Registrar nas métricas de SLO
  const isSuccess = res.status >= 200 && res.status < 300;
  const isWithinLatency = res.timings.duration < 300;

  errorRate.add(!isSuccess);
  sloLatency.add(res.timings.duration);

  check(res, {
    'status is 2xx': (r) => r.status >= 200 && r.status < 300,
    'latency < 300ms': (r) => r.timings.duration < 300,
  });

  sleep(0.1); // 10 req/s por usuário virtual
}

function weightedRandom(items) {
  const totalWeight = items.reduce((sum, item) => sum + item.weight, 0);
  let random = Math.random() * totalWeight;
  for (const item of items) {
    random -= item.weight;
    if (random <= 0) return item;
  }
  return items[items.length - 1];
}
```

### Passo 3 — Executar

```bash
k6 run load-test.js

# Com output para análise posterior
k6 run --out json=results.json load-test.js

# Monitorar em tempo real no Grafana (requer k6 extension ou InfluxDB)
k6 run --out influxdb=http://localhost:8086/k6 load-test.js
```

### Passo 4 — Analisar Resultados

Após o teste, identifique:

```
1. Em qual estágio (número de VUs) o p99 ultrapassou 300ms?
   → Esse é o breaking point de latência

2. Em qual estágio o error rate ultrapassou 0.5%?
   → Esse é o breaking point de disponibilidade

3. Correlacione com o SLO da Fase 01:
   → "O sistema mantém o SLO de 99.5% disponibilidade até X req/s"
   → "O SLO de latência (p99 < 300ms) é violado a partir de Y usuários simultâneos"
```

---

## Critério de Sucesso

- [ ] `chaos-experiment-01.md` tem hipótese escrita ANTES de injetar caos
- [ ] Resultado documentado com valores reais observados no Prometheus
- [ ] Script k6 executa sem erro de sintaxe: `k6 run load-test.js`
- [ ] Breaking point de latência identificado (em qual estágio p99 > 300ms)
- [ ] Pelo menos 1 action item gerado baseado em evidência dos experimentos
