# Glossário português–inglês

Na primeira ocorrência, use `termo em português (*English term*)`. Depois, prefira o termo português indicado, preservando siglas e termos profissionais quando a tradução reduzir clareza.

| Termo principal | English | Definição | Exemplo | Contraexemplo | Primeira lesson |
|---|---|---|---|---|---|
| Fronteira do sistema | System boundary | Limite das responsabilidades controladas pelo sistema de interesse. | Booking rules inside; SMS delivery external. | Firewall/network perimeter. | 1.1 |
| Parte interessada | Stakeholder | Pessoa/grupo afetado pela decisão. | Compliance officer. | Apenas quem clica na UI. | 1.1 |
| Ator | Actor | Pessoa/sistema que participa de um fluxo. | Patient requests a slot. | Todo stakeholder automaticamente. | 1.1 |
| Restrição | Constraint | Condição que remove opções atuais. | First release in eight weeks. | Preferência “gostamos de Redis”. | 1.1 |
| Hipótese | Assumption | Afirmação não validada usada para avançar. | 600 searches/day proposed. | Dado medido e confirmado. | 1.1 |
| Risco | Risk | Evento incerto com impacto e resposta possível. | Clinicians may not maintain availability. | Problema já ocorrido e ativo. | 1.1 |
| Decisão | Decision | Escolha entre alternativas baseada em drivers/evidência. | Start with appointment core. | Requirement imposto pelo negócio. | 1.1 |
| Responsável | Owner | Papel que responde por decisão, validação ou sistema. | Product validates adoption assumption. | “O time” sem accountability. | 1.1 |
| Requisito funcional | Functional requirement | Comportamento observável esperado. | Patient receives confirmation or conflict. | “Use Fastify”. | 1.2 |
| Invariante | Invariant | Condição verdadeira em todo estado válido. | No overlapping confirmed bookings. | Meta de p95. | 1.2 |
| Atributo de qualidade | Quality attribute | Como o comportamento deve ocorrer. | Performance/security. | Endpoint create booking. | 1.2 |
| Fonte | Source | Quem/o que gera o estímulo no quality scenario. | Authenticated patient. | Database technology. | 1.2 |
| Estímulo | Stimulus | Evento que exige resposta. | Search seven-day window. | “Fast”. | 1.2 |
| Ambiente | Environment | Condição em que o estímulo ocorre. | Launch peak. | Componente da aplicação. | 1.2 |
| Artefato afetado | Artifact | Parte do sistema sob o cenário. | Availability search capability. | Documento produzido pelo aluno, nesse contexto específico. | 1.2 |
| Resposta | Response | Comportamento esperado após estímulo. | Return slots or actionable error. | Medida numérica isolada. | 1.2 |
| Medida | Measure | Critério quantitativo/observável. | p95 ≤500 ms. | “Rapidly”. | 1.2 |
| Percentil | Percentile | Valor abaixo do qual cai uma proporção das observações. | p95 latency. | Média aritmética. | 1.2 |
| Workload | Workload | Conjunto/distribuição de operações usado na análise/teste. | Search + booking mix at peak. | Apenas número de usuários. | 1.2 |
| Baseline | Baseline | Referência inicial para comparação. | First measured p95. | Meta inventada tratada como medida. | 1.2 |
| QPS | Requests per second | Requisições por segundo no contexto do módulo. | 1,920/day ÷86,400. | Usuários por segundo. | 1.3 |
| Fator de pico | Peak factor | Multiplicador assumido para concentração acima da média. | 5× average QPS. | Peak observado sem indicar janela. | 1.3 |
| Sensibilidade | Sensitivity analysis | Variação de inputs para observar efeito na decisão. | 10× operations. | Arredondar o mesmo número. | 1.3 |
| Container C4 | C4 container | Aplicação ou data store executável/armazenável no modelo C4. | Web application. | Docker container por definição automática. | 1.3 |
| Diagrama de sequência | Sequence diagram | Ordem temporal de interações de um cenário. | Booking success/conflict. | Organograma estático. | 1.3 |
| Estimativa | Estimate | Cálculo baseado em hipóteses. | Peak QPS planning value. | Medição de produção. | 1.3 |
| Benchmark | Benchmark | Medição controlada de operação/componente. | SQLite query benchmark. | Guardanapo sem execução. | 1.3 |
| Teste de carga | Load test | Medição do sistema sob workload definido. | k6 campaign workload later. | Unit test. | 1.3 |
| LTS | Long-term support | Linha com suporte prolongado do runtime. | Node 24 LTS. | Versão Current automaticamente. | Setup |
| EOL | End of life | Versão sem suporte regular de segurança/manutenção. | Runtime encerrado. | Versão apenas antiga, mas suportada. | Setup |
| Daemon | Daemon | Processo de serviço em background. | Docker daemon. | Comando `docker` cliente. | Setup |
| Lockfile | Lockfile | Registro exato da resolução de dependências. | `package-lock.json`. | `package.json` ranges sozinho. | Setup |
| Código de saída | Exit code | Número retornado pelo processo; zero normalmente indica sucesso. | Validator exits 1 on fail. | Texto “PASS” com exit 1. | Setup |
| Compliance | Compliance | Atendimento verificável a obrigação/regra aplicável. | Retention approved by accountable role. | “Ser seguro” genericamente. | 1.1 |
| Trade-off | Trade-off | Benefício obtido aceitando custo/limitação. | Simplicity vs independent client evolution. | “Tudo é prioridade máxima”. | 1.2 |
| Driver arquitetural | Architecture driver | Requisito/restrição com pressão estrutural relevante. | No double booking. | Cor da marca. | 1.2 |

Termos de módulos futuros não devem ser usados como se já fossem dominados. Quando aparecerem como exemplo fora do escopo, declare isso explicitamente.
