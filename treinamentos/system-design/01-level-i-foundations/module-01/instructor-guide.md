# Guia do instrutor — Módulo 1

## Intenção pedagógica

O módulo muda o comportamento padrão de “nomear tecnologias” para “explicitar problema, evidência e decisão”. Não premie um diagrama sofisticado quando o problema permanece indefinido.

## Preparação

- Leia as três aulas e laboratórios antes do encontro.
- Prepare um repositório de exemplo com `portfolio/module-01/`.
- Tenha um pedido deliberadamente ambíguo, um diagrama que mistura contexto/containers/código e uma calculadora.
- Não introduza microserviços, filas, cache, Kubernetes ou serviços de cloud como respostas.
- Calibre-se com [rubric-calibration.md](./assessments/rubric-calibration.md) antes de corrigir.
- Mantenha `solutions/` indisponível até o aluno registrar a tentativa e o commit.
- Use o [pacote de piloto](./pilot/README.md) apenas como protocolo; não existe evidência de piloto.

## Fatos do cenário de referência

Responda somente ao que o aluno perguntou. Fatos não perguntados permanecem desconhecidos. O aluno solo usa o [simulador](./solo/README.md) ou as cartas manuais e não consulta esta tabela.

| Área | Resposta de referência |
|---|---|
| Organização | Três clínicas na mesma cidade. |
| Usuários | Pacientes, recepcionistas e profissionais. |
| Fluxo atual | Telefone/WhatsApp e planilhas separadas. |
| Dor principal | Agendas conflitantes e confirmação lenta. |
| Objetivo inicial | Permitir pedido de horário disponível e confirmação. |
| Volume de lançamento | 3.000 pacientes ativos; 30 profissionais. |
| Uso esperado | 600 buscas de disponibilidade/dia; 120 tentativas de reserva/dia. |
| Fator de pico (*peak factor*) | 5× a média entre 08:00–10:00 e em campanhas. |
| Retenção | 24 meses no cenário didático, sujeita a revisão jurídica. |
| Invariante | Um profissional não pode ter agendamentos confirmados sobrepostos. |
| Fora do escopo | Pagamento, telemedicina, seguro e app móvel nativo. |
| Restrição | Equipe pequena; primeira versão útil em oito semanas. |

## Condução das aulas

### Aula 1.1

1. Pergunte qual tecnologia escolheriam e registre sem validar.
2. Mostre que usuário, volume, regras e prazo ainda são desconhecidos.
3. Conduza a entrevista respondendo apenas à pergunta feita.
4. Exija separação entre fatos e hipóteses.
5. Revise pessoas, sistema, dependências e relações nomeadas.

**Insight esperado:** fronteira do sistema é decisão sobre responsabilidade, não perímetro de rede.

**Erro comum:** “WhatsApp fica dentro porque o negócio usa”. Pergunte quem possui e altera o WhatsApp.

### Aula 1.2

1. Escreva “rápido, seguro, disponível, barato”.
2. Pergunte como provar cada palavra verdadeira ou falsa.
3. Construa um cenário de qualidade em conjunto.
4. Limite a exatamente três drivers Must no primeiro release.
5. Use ISO/IEC 25010 como vocabulário, não checklist integral.

**Insight esperado:** atributo de qualidade pressiona arquitetura quando possui contexto e medida.

**Erro comum:** tratar tecnologia como requisito. “Usar Redis” costuma ser decisão ou restrição, não necessidade do usuário.

### Aula 1.3

1. Derive cada fórmula com unidades visíveis.
2. Separe média de pico.
3. Mude uma hipótese em 10× e recalcule.
4. Desenhe contexto antes de containers e sequência.
5. Revise cada vista pela pergunta da audiência, não pela estética.

**Insight esperado:** estimativa orienta a próxima pergunta; não comprova capacidade em produção.

**Erro comum:** usar `requisições/dia ÷ 86.400` como pico. Exija janela ou fator de pico.

## Cálculos de referência

São uma resposta válida, não a única. A derivação completa está em [calculation-audit.md](./solutions/calculation-audit.md).

- Carga: `600 × 3 + 120 = 1.920 requisições/dia`.
- QPS médio: `1.920 ÷ 86.400 = 0,022222...`, reportado como `0,022 QPS`.
- QPS de pico proposto: `0,022222... × 5 = 0,111111...`, reportado como `0,11 QPS`.
- Concorrência aproximada com 500 ms: `0,111111... req/s × 0,5 s = 0,055555...`, reportada como `0,056 requisição em voo em média`.
- Armazenamento bruto: `120 × 2 KiB × 365 = 87.600 KiB = 85,546875 MiB`, reportado como `85,5 MiB/ano`.
- Planejamento 3×: `256,640625 MiB`, reportado como `257 MiB/ano`.

Não aceite esses números sem entradas, unidades, arredondamento, interpretação e limitação. Nenhum deles prova capacidade; benchmark e teste de carga respondem perguntas diferentes.

## Artefatos mínimos

### Brief

- resultado mensurável;
- três atores e três fluxos;
- ao menos quatro exclusões;
- fatos, hipóteses, restrições, riscos e perguntas separados.

### Catálogo de requisitos

- requisitos funcionais no formato ator/ação/resultado;
- cenários com estímulo, ambiente, resposta, medida e status;
- Must/Should/Could defendidos e conflitos visíveis.

### Diagramas

- título, legenda e descrição textual;
- contexto com exatamente um sistema de interesse;
- containers lógicos, sem nós de implantação;
- sequência de sucesso e conflito;
- relações direcionais nomeadas.

## Orientação de avaliação

Avalie cada dimensão separadamente. Documento polido não compensa incapacidade de explicar ou criticar. As descrições 0–4 abaixo são resumos; use as âncoras completas e casos 2↔3 em [rubric-calibration.md](./assessments/rubric-calibration.md).

- **0:** ausente, prejudicial ou evidência fabricada.
- **1:** repete vocabulário sem aplicar.
- **2:** parcialmente correto ou depende de correção.
- **3:** correto, independente e justificado no cenário.
- **4:** preciso, baseado em evidência e adaptável a mudança.

## Estados de evidência

- **Autoavaliação formativa:** tentativa versionada, gravação/transcrição ou ata, pausa, comparação e remediação. Nunca aprovação formal.
- **Revisão por pares/instrutor:** avaliador nomeado e justificativa por rubrica; autoridade depende da política.
- **Aprovação formal:** revisor externo autorizado, todas as dimensões ≥3, transferência e nenhum erro crítico.

Siga [assessment-flow.md](./assessments/assessment-flow.md). Respostas-modelo existem apenas em `solutions/`.

## Dupla correção

No piloto, dois avaliadores corrigem independentemente a amostra da rubrica. Registre notas, diferença absoluta e adjudicação em `pilot/evaluator-ratings.csv`. Não declare concordância antes de observar dados.

## Perguntas da banca

1. Qual frase do brief mais parece hipótese disfarçada de fato?
2. Qual atributo exerce maior pressão arquitetural e por quê?
3. Qual número altera a decisão se crescer 10×?
4. Que pergunta cada diagrama responde que os outros não respondem?
5. Que assunto de Level II você está recusando introduzir agora?

## Critério de saída

Aprovação formal exige:

- assessments das aulas ≥3 nas dimensões selecionadas e revisão do módulo ≥3 nas seis;
- cálculos reproduzíveis com unidades;
- diagramas coerentes com escopo e entre si;
- decisões ligadas a problema ou restrição;
- redesenho do contexto em cinco minutos;
- transferência revisada externamente;
- aprovação registrada por revisor autorizado.

Sem revisão externa, registre `AUTOAVALIAÇÃO FORMATIVA — APROVAÇÃO FORMAL PENDENTE`.
