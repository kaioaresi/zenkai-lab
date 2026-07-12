# Revisão de mesa — perspectiva de aluno iniciante

**Natureza da evidência:** walkthrough documental executado em 2026-07-12; não é observação de aluno nem turma piloto.

## Percurso realizado

1. Partida pela raiz do repositório e leitura do checklist oficial.
2. Instalação por lockfile e verificação isolada do starter.
3. Entrada na Lesson 1, entrevista solo, criação dos artefatos e interpretação dos estados do validator.
4. Seguimento dos links lesson → lab → assessment → solução → remediação.
5. Repetição conceitual para Lessons 2 e 3 e avaliação de transferência.

## Problemas encontrados e correções

| Achado | Risco para iniciante | Correção aplicada |
|---|---|---|
| Comandos alternavam entre raiz do repositório e raiz do Level I | `file not found` sem causa clara | Comandos normativos agora partem da raiz e usam caminhos completos |
| Lab 1 dependia de conhecimento do instrutor | Caminho solo bloqueado | CLI determinístico, cartas manuais, log e revelação posterior |
| `PASS` parecia aprovação | Aluno poderia autocertificar domínio | Quatro estados separados e limitação explícita |
| Solução aparecia junto ao enunciado | Tentativa contaminada | Soluções separadas e pausa/commit/remediação obrigatórios |
| Setup supunha Docker, `jq` e rede funcionando | Falha sem recuperação | Matriz de diagnóstico, caminho nativo e alternativa sem `jq` |
| Instruções de progresso estavam dispersas | Entregas omitidas ou duplicadas | `progress.md` é a fonte única de estado |

## Limitações percebidas

- A quantidade de leitura e produção em 9h15 ainda não foi observada com iniciantes.
- O aluno solo consegue praticar, mas aprovação formal continua dependente de revisor autorizado.
- O simulador orienta revelação; não avalia a qualidade investigativa da pergunta.
- A compreensão das soluções expandidas em inglês não foi medida; o caminho obrigatório permanece em português predominante.

## Resultado da revisão de mesa

Não foi encontrado passo técnico oculto no caminho obrigatório após as correções. Isso sustenta entrada em piloto, não comprova autonomia pedagógica real.

