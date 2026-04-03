# Diagnostico: Pizzaria Monolito

## 1. Gargalo Identificado
<!-- Descreva o gargalo e como voce o identificou -->
- app monolica, tudo em um só lugar
- aplicação sem logs
- falta de monitoramento e o11y


## 2. Analise de Disponibilidade
<!-- O que acontece se o unico servidor cai? -->
<!-- Qual o impacto financeiro de 1h de downtime? -->

- se um servidor caiu, fica tudo fora
- cliente insatisfeito vão procurar outra opção
- gera um impacto na receita e na reputação da pizzaria

## 3. Proposta de Arquitetura
<!-- Desenhe em ASCII art como voce distribuiria -->

- cliente -> app (contianer x3) -> request para uma fila -> worker lendo fila -> retorno para o cliente -> cliente


## 4. Mapeamento AWS
| Problema | Servico AWS | Por que? |
|---|---|---|
| <!-- ex: servidor unico --> | <!-- ex: ELB + EC2 --> | <!-- porque... --> |

- ecs + elb, baixo custo

## 5. Reflexao Feynman
<!-- Explique System Design em 1 frase para uma crianca de 12 anos -->

System design é como uma professo do jardin que tem que cuidar de varias crianças, ela da banho, ajuda as crianças comerem e etc, porém ela tem um limite e quando chega perto desse limite se ela não tiver ajudar, algumas crianças não vão tomar banho e neim se alimentar, para isso precisamos organizar de forma com que quando ela estiver a uns 20-30% de não dar mais conta ela vai avisar para que outras professoas possam ajudar ela com as tarefas