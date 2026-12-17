<p align="center"><img src="assets/demo.gif" alt="Demo do ARA 1192" width="720"></p>

<p align="center"><img src="assets/logo.svg" alt="Logo do ARA 1192" width="120"></p>

# ARA 1192 — Diário de Relações Saudáveis

**Avalie conexão, calma, gratidão e conflito a cada dia — e veja o padrão, só na sua máquina.**

[English](README.md) · [Português](README.pt-BR.md) · [Español](README.es.md)

![CI](https://github.com/allyxzs/ara1192/actions/workflows/ci.yml/badge.svg)

> **Ressalva honesta:** este é um diário de autorreflexão, não é terapia e não substitui terapeuta ou outro profissional. Em caso de violência, abuso ou risco para qualquer pessoa, procure ajuda profissional e os serviços locais de emergência.

## O que faz

O ARA 1192 é um diário privado de relações: cada registro datado pontua conexão, calma, gratidão e conflito de 1 a 5, com nota opcional. O núcleo calcula médias por nota, um bem-estar diário (notas positivas combinadas com o conflito invertido), sequência de dias consecutivos, tendência (segunda metade contra a primeira), melhor dia e dia mais difícil, e dias de atenção (conflito alto, calma baixa, conexão baixa ou bem-estar baixo).

- Linha do tempo de cristais de gelo com dias de atenção em rosa e formulário com sliders de 1 a 5
- Registros adicionados ficam no seu navegador (`localStorage`) e só em `127.0.0.1`
- Interface trilíngue EN (padrão) / PT / ES com preferência salva
- CLI + API JSON local, demo determinística offline, gráfico SVG gerado pelo próprio código

## Interface

![ARA 1192](assets/print.png)

## Gráfico gerado pelo próprio código

![gráfico](assets/grafico.svg)

## Como rodar

Sem dependências externas. (Go, só biblioteca padrão)

```bash
./bin/ara1192 demo
./bin/ara1192 demo --lang pt        # também --lang es
./bin/ara1192 analyze exemplo/diario.json
./bin/ara1192 grafico assets/grafico.svg
./bin/ara1192 serve   # http://127.0.0.1:11920
make check
```

## Demo determinística

```text
ARA 1192 — Healthy Relationships Journal (demo, 2026-12-17)
- 2026-12-10  connection 2  calm 2  gratitude 2  conflict 4  wellbeing 2.00  *
- 2026-12-12  connection 5  calm 4  gratitude 5  conflict 1  wellbeing 4.75
avg connection 3.80 · calm 3.40 · gratitude 3.80 · conflict 2.40 · wellbeing 3.65 | streak 10/10 days | trend +0.30 (rising)
best 2026-12-12 (4.75) · worst 2026-12-10 (2.00) · 2 attention day(s) (*)
```

## Exemplo de entrada

Veja [`exemplo/diario.json`](exemplo/diario.json) — dados fictícios e fixos (data de referência final 2026-12-17), totalmente offline:

```json
{"entries": [{"date": "2026-12-17", "connection": 4, "calm": 4, "gratitude": 5, "conflict": 2, "note": "Grateful for patience today."}]}
```

## API local

| Método | Rota | Descrição |
|---|---|---|
| GET | `/api/health` | `{"ok":true,"agente":"ara1192","porta":11920}` |
| GET | `/api/demo` | resumo da demo determinística |
| POST | `/api/analyze` | analisa `{"entries":[...]}` |

## Testes

```bash
make test
make check   # testes + diff byte a byte do gráfico + demo + exemplo
```

Os testes cobrem o núcleo (médias, sequência, tendência, melhor/pior dia, dias de atenção, validação) e os três idiomas (mesmo conjunto de chaves i18n em EN/PT/ES, seletor visível, `localStorage`, inglês padrão, três READMEs linkados).

## Privacidade

Roda só em `127.0.0.1:11920`, offline, sem telemetria, sem CDN e sem nuvem. Seu diário nunca sai da sua máquina. A interface é trilíngue (EN padrão, PT, ES) com a preferência salva em `localStorage`.

## Limites honestos

Este é um diário de autorreflexão: organiza as notas que você mesmo se dá e mostra padrões simples. **Não é terapia**, não diagnostica nada e não substitui terapeuta, conselheiro ou outro profissional. Dias de atenção são sinalizações ilustrativas, não julgamentos clínicos. Em caso de violência, abuso, coerção ou risco para você ou qualquer pessoa, procure ajuda profissional e os serviços locais de emergência imediatamente.

## Licença

MIT © 2026 allyxzs. Veja [LICENSE](LICENSE).
