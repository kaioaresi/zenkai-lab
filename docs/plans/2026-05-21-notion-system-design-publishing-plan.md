# Plano de Publicacao no Notion: System Design

## Objetivo

Publicar o treinamento `treinamentos/system-design/` na pagina Notion `Zenkai lab`, preservando a hierarquia e o conteudo integral dos modulos.

Pagina raiz no Notion:

- Zenkai lab: `https://www.notion.so/366150db9d3c80a0bcc5f2153a1e1a72`

Pagina piloto criada:

- System Design on AWS: `https://www.notion.so/367150db9d3c81d4a64cee5172e34068`

## Modelo Editorial

1. Cada treinamento vira uma subpagina direta de `Zenkai lab`.
2. Cada fase/modulo vira uma subpagina direta do treinamento.
3. O conteudo do `README.md` de cada modulo deve ser copiado integralmente para sua pagina correspondente.
4. Conteudos complementares ficam no mesmo nivel das fases quando forem artefatos transversais:
   - desafio final
   - guia de entrevista
   - referencias
5. Exercicios e labs devem ser publicados depois da validacao do modelo:
   - como filhos da fase, quando ligados diretamente a uma fase
   - como bibliotecas separadas, quando forem colecoes transversais

## Mapeamento Inicial

| Notion | Fonte local | Status |
| --- | --- | --- |
| System Design on AWS | `treinamentos/system-design/README.md` | pagina criada com visao geral |
| Fase 0: Fundamentos dos 7 Pilares | `treinamentos/system-design/fase-00-fundamentos-7-pilares/README.md` | conteudo integral importado |
| Fase 1: Comunicacao | `treinamentos/system-design/fase-01-comunicacao/README.md` | conteudo integral importado |
| Fase 1B: Fronteiras de API e Composicao | `treinamentos/system-design/fase-01b-fronteiras-apis/README.md` | conteudo integral importado |
| Fase 2: Consistencia e Modelagem de Dados | `treinamentos/system-design/fase-02-consistencia/README.md` | conteudo integral importado |
| Fase 3: Disponibilidade, Confiabilidade e Tolerancia a Falhas | `treinamentos/system-design/fase-03-disponibilidade-confiabilidade-tolerancia-falhas/README.md` | conteudo integral importado |
| Fase 4: Escalabilidade | `treinamentos/system-design/fase-04-escalabilidade/README.md` | conteudo integral importado |
| Fase 5: Trade-offs e Manutenibilidade | `treinamentos/system-design/fase-05-trade-offs-manutenibilidade/README.md` | conteudo integral importado |
| Fase 6: Performance e Cache | `treinamentos/system-design/fase-06-performance-cache/README.md` | conteudo integral importado |
| Fase 7: Distribuicao Global | `treinamentos/system-design/fase-07-distribuicao-global/README.md` | conteudo integral importado |
| Fase 8: Seguranca e Fronteiras de Confianca | `treinamentos/system-design/fase-08-seguranca-fronteiras-confianca/README.md` | conteudo integral importado |
| Fase 9: Observabilidade e Operacao | `treinamentos/system-design/fase-09-observabilidade-operacao/README.md` | conteudo integral importado |
| Desafio Final: O Arquiteto | `treinamentos/system-design/desafio-final/README.md` | conteudo integral importado |
| Guia de Entrevista Staff | `treinamentos/system-design/guia-entrevista-staff/README.md` | conteudo integral importado |
| Referencias do Curso | `treinamentos/system-design/REFERENCIAS.md` | conteudo integral importado |

## Validacao do Piloto

Validar antes de publicar os demais treinamentos:

- A pagina do treinamento e facil de navegar?
- As fases devem ficar todas no mesmo nivel ou agrupadas por atos/passadas?
- Exercicios e labs devem ficar dentro de cada fase ou em secoes transversais?
- Diagramas Mermaid/SVG devem ser convertidos em imagem, mantidos como codigo ou substituidos por links para o repositorio?
- O Notion fica legivel com modulos longos entre 700 e 1.600 linhas?

## Proximo Passo

Importar o conteudo integral dos arquivos Markdown para as subpaginas ja criadas, uma pagina por vez, conferindo:

- headings preservados
- tabelas legiveis
- blocos de codigo preservados
- links relativos ajustados quando necessario
- diagramas tratados explicitamente
