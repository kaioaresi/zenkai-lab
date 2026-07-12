# Avaliação de retenção e transferência — Reserva de salas

**Aplicação recomendada:** 7–14 dias após o Module Review.  
**Domínio novo:** reserva de salas de reunião em um campus pequeno.  
**Objetivo:** verificar transferência do método, não memória de Alexandria Appointments.

## Enunciado

O campus usa calendários separados; equipes encontram reservas duplicadas, salas inadequadas e confirmações tardias. Você recebe somente essa informação inicial. Produza um pacote arquitetural do Module 1.

## Evidências esperadas

- problem statement e outcome;
- system boundary, actors, external dependencies, in/out scope;
- requisitos funcionais, invariantes e cinco quality scenarios;
- exatamente três drivers Must;
- estimates de average/peak QPS, storage, bandwidth e concurrency com hipóteses;
- C4 Context, duas alternativas de Container e sequence com success/conflict;
- recomendação, trade-offs e revisit triggers;
- gravação/transcrição ou ata da defesa;
- tentativa versionada antes da solução.

## Rubrica 0–4

Use [rubric-calibration.md](./rubric-calibration.md) para as seis dimensões. Transferência suficiente exige ≥3 em Explain, Draw, Defend, Implement, Critique e Write sem copiar nomes/regras do domínio de clínicas.

## Erros críticos

- copiar paciente/profissional/appointment sem adaptação;
- inventar volume como fato validado;
- usar arquitetura avançada sem driver;
- abrir a solução antes do commit inicial;
- omitir conflito de dupla reserva.

## Instruções de entrega

1. Faça perguntas; quando não houver interlocutor, declare hipóteses e owners de validação.
2. Trabalhe sem consultar artefatos Alexandria durante os primeiros 60 minutos.
3. Faça commit e registre tempo/ajuda usada.
4. Solicite revisão externa ou marque `TRANSFER REVIEW PENDING`.
5. Após pausa, compare com a solução em `../solutions/transfer-assessment-solution.md`.
6. Registre retenção: conceitos lembrados sem consulta, consultados e ainda incorretos.

## Variante adicional

Use locação de equipamentos audiovisuais com quantidade limitada e devolução prevista. Mantenha o escopo no Module 1.
