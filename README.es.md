<p align="center"><img src="assets/demo.gif" alt="Demo de ARA 1192" width="720"></p>

<p align="center"><img src="assets/logo.svg" alt="Logo de ARA 1192" width="120"></p>

# ARA 1192 — Diario de Relaciones Saludables

**Puntúa conexión, calma, gratitud y conflicto cada día — y mira el patrón, solo en tu máquina.**

[English](README.md) · [Português](README.pt-BR.md) · [Español](README.es.md)

![CI](https://github.com/allyxzs/ara1192/actions/workflows/ci.yml/badge.svg)

> **Nota honesta:** este es un diario de autorreflexión, no es terapia y no sustituye a un terapeuta u otro profesional. Si hay violencia, abuso o riesgo para cualquier persona, busca ayuda profesional y los servicios locales de emergencia.

## Qué hace

ARA 1192 es un diario privado de relaciones: cada registro con fecha puntúa conexión, calma, gratitud y conflicto de 1 a 5, con nota opcional. El núcleo calcula promedios por nota, un bienestar diario (notas positivas combinadas con el conflicto invertido), racha de días consecutivos, tendencia (segunda mitad contra la primera), mejor día y día más difícil, y días de atención (conflicto alto, calma baja, conexión baja o bienestar bajo).

- Línea de tiempo de cristales de hielo con días de atención en rosa y formulario con controles de 1 a 5
- Los registros añadidos quedan en tu navegador (`localStorage`) y solo en `127.0.0.1`
- Interfaz trilingüe EN (predeterminado) / PT / ES con preferencia guardada
- CLI + API JSON local, demo determinista sin conexión, gráfico SVG generado por el propio código

## Interfaz

![ARA 1192](assets/print.png)

## Gráfico generado por el propio código

![gráfico](assets/grafico.svg)

## Cómo ejecutar

Sin dependencias externas. (Go, solo biblioteca estándar)

```bash
./bin/ara1192 demo
./bin/ara1192 demo --lang es        # también --lang pt
./bin/ara1192 analyze exemplo/diario.json
./bin/ara1192 grafico assets/grafico.svg
./bin/ara1192 serve   # http://127.0.0.1:11920
make check
```

## Demo determinista

```text
ARA 1192 — Healthy Relationships Journal (demo, 2026-12-17)
- 2026-12-10  connection 2  calm 2  gratitude 2  conflict 4  wellbeing 2.00  *
- 2026-12-12  connection 5  calm 4  gratitude 5  conflict 1  wellbeing 4.75
avg connection 3.80 · calm 3.40 · gratitude 3.80 · conflict 2.40 · wellbeing 3.65 | streak 10/10 days | trend +0.30 (rising)
best 2026-12-12 (4.75) · worst 2026-12-10 (2.00) · 2 attention day(s) (*)
```

## Ejemplo de entrada

Mira [`exemplo/diario.json`](exemplo/diario.json) — datos ficticios y fijos (fecha de referencia final 2026-12-17), totalmente sin conexión:

```json
{"entries": [{"date": "2026-12-17", "connection": 4, "calm": 4, "gratitude": 5, "conflict": 2, "note": "Grateful for patience today."}]}
```

## API local

| Método | Ruta | Descripción |
|---|---|---|
| GET | `/api/health` | `{"ok":true,"agente":"ara1192","porta":11920}` |
| GET | `/api/demo` | resumen de la demo determinista |
| POST | `/api/analyze` | analiza `{"entries":[...]}` |

## Pruebas

```bash
make test
make check   # pruebas + diff byte a byte del gráfico + demo + ejemplo
```

Las pruebas cubren el núcleo (promedios, racha, tendencia, mejor/peor día, días de atención, validación) y los tres idiomas (mismo conjunto de claves i18n en EN/PT/ES, selector visible, `localStorage`, inglés predeterminado, tres READMEs enlazados).

## Privacidad

Funciona solo en `127.0.0.1:11920`, sin conexión, sin telemetría, sin CDN y sin nube. Tu diario nunca sale de tu máquina. La interfaz es trilingüe (EN predeterminado, PT, ES) con la preferencia guardada en `localStorage`.

## Límites honestos

Este es un diario de autorreflexión: organiza las notas que tú mismo te das y muestra patrones simples. **No es terapia**, no diagnostica nada y no sustituye a un terapeuta, consejero u otro profesional. Los días de atención son señales ilustrativas, no juicios clínicos. Si hay violencia, abuso, coerción o riesgo para ti o cualquier persona, busca ayuda profesional y los servicios locales de emergencia de inmediato.

## Licencia

MIT © 2026 allyxzs. Mira [LICENSE](LICENSE).
