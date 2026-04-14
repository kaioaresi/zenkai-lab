# Semana 11 — Automacao com Guardrails

> Toda automacao operacional precisa responder a uma pergunta simples: “o que acontece se eu estiver errado?”. Se a resposta for “o incidente piora rapido”, faltam guardrails.

---

## Objetivo Mensuravel

Ao final desta semana, voce sera capaz de:

- Executar remediacao automatizada em lab com runbook versionado
- Exigir aprovacao humana para acoes destrutivas
- Implementar circuit breaker para interromper automacao ruim
- Distinguir quando usar Ansible vs. Terraform
- Desenhar pipeline alerta -> RCA -> remediacao -> validacao

---

## 1. Leitura Pre-Lab

| PDF | Secao | Ideias a extrair |
|-----|-------|-----------------|
| `ansible.pdf` | Getting Started, Playbooks | (1) Agentless (2) Idempotencia (3) Playbook como runbook |
| `terraform.pdf` | Cap. 1, 3 | (1) Convergencia declarativa (2) Plan antes de apply |
| `intelligent-workflows-with-llms-mcp-a2a-and-more.pdf` | secoes iniciais de workflows autonomos | (1) Quando agir (2) Quando escalar para humano |

**Docs oficiais (consultar durante labs):**
- [Ansible Docs](https://docs.ansible.com/)
- [Terraform Docs](https://developer.hashicorp.com/terraform/docs)

---

## 2. Infraestrutura Base

```bash
mkdir -p ~/aiops-labs/semana-11/{ansible,terraform,webhook,reports}
cd ~/aiops-labs/semana-11
```

Monte um ambiente simples:

- servico simulado com falha reversivel
- webhook receptor de alertas
- executor de runbook
- estado de aprovacao humana simulado em arquivo/endpoint

---

## 3. Dia 1 — Runbook com Ansible

### Objetivo

Vincular alerta a playbook idempotente.

### BUILD (40 min)

Crie um playbook para remediacao segura, por exemplo:

- limpar cache local
- reiniciar worker stateless
- revalidar healthcheck

Fluxo:

```text
alerta -> webhook -> playbook -> validacao -> fechar ticket
```

### BREAK (20 min)

Faça o playbook falhar no meio e verifique:

- estado final
- idempotencia
- registro do erro

### EXPLAIN (5 min)

- O que e idempotencia?
- Por que runbook operacional sem idempotencia e perigoso?
- O que voce precisa registrar apos cada execucao?

### REFINE (15 min)

Adicione:

- pre-check
- post-check
- rollback seguro quando aplicavel

---

## 4. Dia 2 — Aprovacao Humana

### Objetivo

Bloquear acoes destrutivas sem aprovacao.

### BUILD (40 min)

Classifique acoes:

- seguras e reversiveis
- criticas
- destrutivas

Exemplo:

```md
| Acao | Nivel | Requer aprovacao |
|------|-------|------------------|
| limpar cache | baixo | nao |
| reiniciar deployment | medio | sim |
| rollback de banco | alto | sim |
```

Implemente gate simples:

- sem aprovacao -> bloqueia
- com aprovacao -> executa

### BREAK (20 min)

Envie acao destrutiva sem aprovacao e comprove bloqueio.

### EXPLAIN (5 min)

- Por que aprovacao humana para acoes destrutivas?
- O que faz uma acao parecer “segura” e nao ser?
- O que deve entrar no pedido de aprovacao?

### REFINE (15 min)

Adicione contexto minimo no pedido:

- incidente
- evidencias
- risco
- reversibilidade

---

## 5. Dia 3 — Circuit Breaker para Automacao

### Objetivo

Interromper automacao que esta piorando o sistema.

### BUILD (40 min)

Implemente regra:

- se a remediacao falhar 3 vezes
- ou piorar metrica alvo
- ou aumentar restart loop

entao:

- pausar automacao
- escalar para humano
- abrir incidente

### BREAK (20 min)

Simule loop:

- alerta
- restart
- servico piora
- novo alerta
- novo restart

O circuit breaker deve cortar o ciclo.

### EXPLAIN (5 min)

- O que e circuit breaker em automacao?
- Por que ele e critico?
- Qual sinal define “automacao piorou a situacao”?

### REFINE (15 min)

Crie politica de pausa:

- quantas tentativas
- janela temporal
- criterios de reset

---

## 6. Dia 4 — Terraform com Controle

### Objetivo

Versionar mudanca de infra com `plan` antes de `apply`.

### BUILD (40 min)

Monte exemplo pequeno:

- alterar replicas
- criar recurso auxiliar
- ajustar configuracao reversivel

Fluxo minimo:

```text
mudanca -> terraform plan -> revisao -> aprovacao -> apply
```

### BREAK (20 min)

Simule `apply` que produz resultado indesejado e documente:

- o que o `plan` mostrava
- o que faltou revisar
- como voltar ao estado anterior

### EXPLAIN (5 min)

- Qual a diferenca entre Ansible e Terraform?
- Quando usar cada um?
- Por que `plan` e obrigatorio?

### REFINE (15 min)

Crie checklist de revisao:

- blast radius
- dependencias
- rollback
- aprovador

---

## 7. Dia 5 — Pipeline Completo de Self-Healing com Limites

### Objetivo

Montar pipeline completo com restricoes claras.

### BUILD (40 min)

Monte:

```text
alerta -> correlacao/rca -> escolha de runbook -> guardrails ->
aprovacao se necessario -> execucao -> validacao -> audit trail
```

Inclua pelo menos 3 guardrails:

- allowlist de acoes
- aprovacao humana
- circuit breaker

### BREAK (20 min)

Simule 3 cenarios:

1. remediacao segura e reversivel
2. remediacao que requer aprovacao
3. remediacao que deve ser bloqueada

### EXPLAIN (5 min)

- Onde voce nao automatizaria?
- Qual a diferenca entre automacao util e automacao irresponsavel?
- Como desenhar sistema self-healing com limites claros?

### REFINE (15 min)

Produza uma matriz:

```md
| Tipo de incidente | Automatizar? | Guardrails | Motivo |
```

---

## Checkpoint de Validacao — Semana 11

- [ ] Runbook com Ansible funcional e idempotente
- [ ] Aprovacao humana comprovada para acao destrutiva
- [ ] Circuit breaker funcional comprovado
- [ ] Fluxo `plan -> review -> apply` documentado para Terraform
- [ ] Pipeline end-to-end automatizado em lab
- [ ] Pelo menos 3 guardrails implementados
- [ ] Explicacao Feynman sem gaps sobre idempotencia, circuit breaker e `plan` vs `apply`
