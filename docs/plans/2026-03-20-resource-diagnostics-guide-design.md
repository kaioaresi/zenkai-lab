# Design: Guia de Diagnóstico de Recursos Linux

**Data:** 2026-03-20
**Público:** SREs / Ops / Platform Engineers
**Idioma:** PT-BR

## Objetivo

Criar um guia operacional completo para diagnóstico de consumo de recursos no Linux — CPU, memória, I/O e processos — com foco em incidentes reais de produção. O guia deve treinar o raciocínio de SRE: *quando* usar cada ferramenta, *como* interpretar a saída e *o que fazer* a seguir.

## Localização

```
treinamentos/linux/diagnostico-recursos/
```

## Estrutura de Arquivos

```
treinamentos/linux/diagnostico-recursos/
├── README.md                    ← fluxo decisório de diagnóstico
├── 01-ps.md
├── 02-top.md
├── 03-dmesg.md
├── 04-vmstat.md
├── 05-iostat.md
├── 06-sar.md
├── 07-systemd-cgtop.md
└── 08-lsof.md
```

## README.md — Fluxo de Diagnóstico

O README contém um fluxograma decisório que guia o SRE pelo processo de triagem:

```
Sistema lento / recurso esgotado
         ↓
    vmstat (triagem geral)
         ↓
  ┌──────┼──────────┐
CPU alto  Swap alto  I/O wait alto
  ↓         ↓           ↓
 top      free/top    iostat
  ↓
processo específico?
  ├── ps (snapshot)
  └── lsof (file descriptors)

OOM kill ocorreu?
  └── dmesg

Por serviço/container?
  └── systemd-cgtop

Precisa de histórico/correlação?
  └── sar
```

## Template de Cada Guia de Ferramenta

Cada arquivo segue esta estrutura:

### 1. O que é
Uma linha: propósito e quando chamar no contexto de SRE.

### 2. Anatomia da saída
Breakdown campo a campo das colunas/linhas mais importantes.
Exemplo real de saída anotado com comentários.

### 3. Flags essenciais
Tabela: `flag | o que faz | quando usar`.

### 4. Cenários reais
3–4 cenários práticos com:
- Sintoma observado
- Comando exato
- Como interpretar a saída
- O que fazer depois

### 5. Cheat sheet
Tabela de comandos prontos para copiar em incidentes.

### 6. Combinando com outras ferramentas
"Use com X quando precisar de Y."

## Mapeamento Ferramenta → Cenários

| Ferramenta | Cenários principais |
|---|---|
| `ps` | Snapshot de processos por consumo, processo zumbi, estado antes de kill |
| `top` | CPU runaway em tempo real, load average alto, processo dominante |
| `dmesg` | OOM kill (quem foi morto e por quê), erros de kernel/hardware |
| `vmstat` | Primeiro passo de triagem: swap, CPU steal, I/O wait geral |
| `iostat` | Disco saturado, alta latência de I/O, device problemático |
| `sar` | Histórico de incidente, correlação temporal, baseline vs spike |
| `systemd-cgtop` | Consumo por service/container dentro do cgroup |
| `lsof` | File descriptor exhaustion, porta em uso, arquivo deletado mas aberto |

## Cenários Cobertos (distribuídos entre os guias)

- Memory leak progressivo
- CPU spike / processo runaway
- OOM kill (identificação via dmesg)
- Disco saturado / I/O wait alto
- File descriptor exhaustion
- Serviço consumindo recursos excessivos (cgroup)
