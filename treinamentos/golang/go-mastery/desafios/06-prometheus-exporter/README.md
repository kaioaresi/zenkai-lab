# Desafio 06 - Prometheus Exporter

## Contexto

Você precisa construir um exporter Prometheus para uma API interna, traduzindo respostas da API em métricas consumíveis por Grafana e Alertmanager.

## Requisitos Obrigatórios

- endpoint `/metrics`
- uso de `client_golang`
- pelo menos 1 `Counter`, 1 `Gauge` e 1 `Histogram`
- custom collector para métricas sob demanda
- transformação de dados da API externa para métricas
- testes cobrindo scrape e mapeamento

## Requisitos Bônus

- registry dedicado
- labels configuráveis
- alerting rules geradas pelo projeto
- suporte a múltiplos targets

## Arquitetura Sugerida

- pacote de coleta desacoplado do HTTP
- collectors pequenos por domínio
- isolamento entre scrape remoto e exposição local

## Critérios de Avaliação

- desenho de métricas
- segurança contra cardinalidade excessiva
- qualidade da instrumentação
