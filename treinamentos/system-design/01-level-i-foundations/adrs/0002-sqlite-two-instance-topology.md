# ADR-0002 — SQLite na topologia local com duas instâncias

- **Status:** Accepted for future Modules 5–6 implementation
- **Date:** 2026-07-12

## Context

O capstone exige duas instâncias da aplicação atrás do Nginx e mantém SQLite para ensinar limites. Bancos separados por instância criariam fontes divergentes; compartilhar SQLite por rede/múltiplos hosts ensinaria uma prática insegura.

## Options

1. Um arquivo SQLite por instância.
2. Um único arquivo em volume Docker local, montado nas duas instâncias no mesmo host.
3. Trocar o caminho oficial para PostgreSQL antes da aula de escala.

## Decision

No laboratório local, ambas as instâncias acessam **um único arquivo SQLite** em volume Docker local no mesmo host. Escritas são serializadas pelos locks do SQLite; configura-se `busy_timeout` e os testes demonstram contenção/limite.

Não usar:

- arquivos copiados por instância;
- sincronização manual;
- NFS/EFS/network filesystem;
- containers em hosts diferentes;
- esta topologia como recomendação de produção.

## Consequences

- Leituras podem concorrer, mas há apenas um writer efetivo por vez.
- Scale-out da aplicação não escala linearmente a escrita.
- Falha/corrupção do único arquivo continua um single point of failure.
- O laboratório demonstra por que um banco servidor será uma evolução natural, sem introduzi-lo antes dos fundamentos.

## Validation required later

- duas instâncias leem o mesmo seed;
- booking em uma instância aparece na outra;
- teste concorrente não produz double booking;
- nenhuma instância cria arquivo próprio;
- contenção/`SQLITE_BUSY` é observada e explicada;
- documentação marca explicitamente “local educational topology, not production multi-host design”.
