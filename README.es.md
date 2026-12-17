<p align="center"><img src="assets/demo.gif" alt="ARA1352 demo" width="720"></p>

<p align="center"><img src="assets/logo.svg" alt="ARA1352 logo" width="120"></p>

# ARA 1352 — Archivo de Danza

**Un fichero de cajones para la danza — cada grabación, sus metadatos y su riesgo de preservación.**

[English](README.md) · [Português](README.pt-BR.md) · [Español](README.es.md)

![CI](https://github.com/allyxzs/ara1352/actions/workflows/ci.yml/badge.svg)

## Qué hace

ARA 1352 audita un archivo de danza descrito en registros (id, título, año, formato, tamaño, checksum, copias): calcula el riesgo de preservación por registro (copia única, sin checksum, formato obsoleto), la completitud de metadatos, el riesgo medio y cuántos registros están en riesgo, del peor al mejor, para que la migración empiece donde importa.

- Cajones de fichero de coreografías, mayor riesgo arriba
- Riesgo 0–100 por registro con avisos (copia única, sin checksum, formato obsoleto)
- Interfaz trilingüe EN (predeterminado) / PT / ES con preferencia guardada
- CLI + API JSON local, demo determinista sin conexión, gráfico SVG del propio código

## Interfaz

![ARA 1352 — Archivo de Danza](assets/print.png)

## Gráfico generado por el propio código

![chart](assets/grafico.svg)

## Ejecutar localmente

Sin dependencias externas. (Go, solo biblioteca estándar)

```bash
./bin/ara1352 demo
./bin/ara1352 audit exemplo/registros.json
./bin/ara1352 grafico assets/grafico.svg
./bin/ara1352 serve   # http://127.0.0.1:13520
make check
```

## Demo determinista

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

## Ejemplo de entrada

Datos ficticios y fijos (fecha de referencia 2026-12-17), totalmente sin conexión. Mira [`exemplo/`](exemplo/)

## API local

| Método | Ruta | Descripción |
|---|---|---|
| GET | `/` | interfaz web trilingüe |
| GET | `/api/health` | `{"ok":true,"agente":"ara1352","porta":13520}` |
| GET | `/api/demo` | resumen de la demo determinista |
| POST | `/api/audit` | analiza tu JSON de entrada |

## Pruebas

```bash
make check
```

Pruebas unitarias/de integración, verificación trilingüe (mismas claves i18n en EN/PT/ES, README enlazados), diff del gráfico determinista y demo en copia limpia.

## Privacidad

Se ejecuta solo en `127.0.0.1`, sin llamadas de red, sin CDN, sin telemetría, sin cuentas. Tu entrada nunca sale de esta máquina.

## Límites honestos

Razona sobre los metadatos que proporcionas; no abre, reproduce, migra ni respalda ningún archivo multimedia, y un riesgo bajo no es garantía de preservación. Mantén copias reales bajo una política archivística adecuada.

## Licencia

MIT © 2026 allyxzs
