<p align="center"><img src="assets/demo.gif" alt="ARA1352 demo" width="720"></p>

<p align="center"><img src="assets/logo.svg" alt="ARA1352 logo" width="120"></p>

# ARA 1352 — Arquivo de Dança

**Um fichário de gavetas para a dança — cada gravação, seus metadados e seu risco de preservação.**

[English](README.md) · [Português](README.pt-BR.md) · [Español](README.es.md)

![CI](https://github.com/allyxzs/ara1352/actions/workflows/ci.yml/badge.svg)

## O que faz

O ARA 1352 audita um arquivo de dança descrito em registros (id, título, ano, formato, tamanho, checksum, cópias): calcula o risco de preservação por registro (cópia única, sem checksum, formato obsoleto), a completude dos metadados, o risco médio e quantos registros estão em risco, do pior para o melhor, para a migração começar onde importa.

- Gavetas de fichário de coreografias, maior risco no topo
- Risco 0–100 por registro com avisos (cópia única, sem checksum, formato obsoleto)
- Interface trilíngue EN (padrão) / PT / ES com preferência salva
- CLI + API JSON local, demo offline determinística, gráfico SVG do próprio código

## Interface

![ARA 1352 — Arquivo de Dança](assets/print.png)

## Gráfico gerado pelo próprio código

![chart](assets/grafico.svg)

## Rodar localmente

Sem dependências externas. (Go, só biblioteca padrão)

```bash
./bin/ara1352 demo
./bin/ara1352 audit exemplo/registros.json
./bin/ara1352 grafico assets/grafico.svg
./bin/ara1352 serve   # http://127.0.0.1:13520
make check
```

## Demo determinística

```text
ARA 1352 — Dance Archive (demo, 2026-12-17)
- VHS-1987  Spring Recital 1987          vhs 1987 copies=1 risk=100
- DAT-1994  Studio rehearsal audio       dat 1994 copies=1 risk=70
- FLV-2009  Web clip, street battle      flv 2009 copies=1 risk=70
- MOV-2019  Backstage interviews         mov 2019 copies=2 risk=30
- MP4-2021  River Ballet premiere        mp4 2021 copies=3 risk=0
- MP4-2023  Dawn Finale, full cast       mp4 2023 copies=2 risk=0
6 records · mean risk 45.0 · 3 at risk · metadata 96.7%
warning: single_copy
warning: missing_checksum
warning: obsolete_format
```

## Exemplo de entrada

Dados fictícios e fixos (data de referência 2026-12-17), totalmente offline. Veja [`exemplo/`](exemplo/)

## API local

| Método | Rota | Descrição |
|---|---|---|
| GET | `/` | interface web trilíngue |
| GET | `/api/health` | `{"ok":true,"agente":"ara1352","porta":13520}` |
| GET | `/api/demo` | resumo da demo determinística |
| POST | `/api/audit` | analisa seu JSON de entrada |

## Testes

```bash
make check
```

Testes unitários/de integração, conferência trilíngue (mesmas chaves i18n em EN/PT/ES, READMEs linkados), diff do gráfico determinístico e demo em cópia limpa.

## Privacidade

Roda só em `127.0.0.1`, sem chamadas de rede, sem CDN, sem telemetria, sem contas. Sua entrada nunca sai desta máquina.

## Limites honestos

Ele raciocina sobre os metadados que você fornece; não abre, reproduz, migra nem faz backup de nenhum arquivo de mídia, e risco baixo não é garantia de preservação. Mantenha backups reais sob uma política arquivística adequada.

## Licença

MIT © 2026 allyxzs
