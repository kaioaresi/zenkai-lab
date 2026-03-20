# Desafio 08 - Incident Bot (ChatOps)

## Contexto

Você precisa de um bot de incidentes que receba alertas via webhook, execute runbooks e responda a comandos de operação em Slack ou Discord.

## Requisitos Obrigatórios

- receiver de webhooks
- validação de assinatura
- roteamento por tipo de evento
- bot com comandos como `/status`, `/rollback`, `/runbook`
- integração com uma action executora
- testes de handlers e fluxo de automação

## Requisitos Bônus

- múltiplas fontes de webhook
- auditoria das ações executadas
- respostas assíncronas
- integração com filas

## Arquitetura Sugerida

- command router
- actions desacopladas do canal de chat
- validação e autorização antes da execução

## Critérios de Avaliação

- segurança da automação
- clareza do fluxo webhook -> ação -> resposta
- ergonomia operacional
