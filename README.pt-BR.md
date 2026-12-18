<p align="center"><img src="assets/demo.gif" alt="ARA 1844 demo" width="720"></p>

<p align="center"><img src="assets/logo.svg" alt="ARA 1844 logo" width="360"></p>

# ARA 1844 — Planejador de Trem Noturno

**Beliches, fronteiras e chegadas pela manhã — durma atravessando o mapa.**

[English](README.md) · [Português](README.pt-BR.md) · [Español](README.es.md)

![CI](https://github.com/allyxzs/ara1844/actions/workflows/ci.yml/badge.svg)

## O que faz

Compara opções de trem noturno que você descreve: horários, tipo de beliche, preço, paradas de fronteira e despertares viram duração, janela realista de sono, qualidade da chegada e nota de conforto (0–100), ordenadas com observações honestas.

- Beliches de cabine sob janela enluarada
- Janela de sono = viagem menos acomodação e despertar
- Alertas de fronteira e chegada cedo demais
- Trilingual interface EN (default) / PT / ES with saved preference
- CLI + local JSON API, deterministic offline demo, chart SVG from the code itself

## Interface

![ARA 1844](assets/print.png)

## Gráfico gerado pelo próprio código

![chart](assets/grafico.svg)

## Rodar localmente

Sem dependências externas. Só biblioteca padrão. (Go 1.22+, standard library only)

```bash
./bin/ara1844 demo
./bin/ara1844 plan exemplo/routes.json
./bin/ara1844 grafico assets/grafico.svg
./bin/ara1844 serve   # http://127.0.0.1:18440
make check
```

## Demo determinística

```text
ARA 1844 — Night Train Planner (demo, 2026-12-18)
- Aurora Sleeper            74.4  9.6 h · sleep 8.4 h · €89          Porto Alto 21:40 → Vale Claro 07:15 · 1 border stop(s) · 1 wake-up(s)
- Moon Couchette            70.3  8.6 h · sleep 7.4 h · €54          Porto Alto 22:05 → Serra Azul 06:40 · 0 border stop(s) · 0 wake-up(s)
- Capital Express           60.6  8.7 h · sleep 7.5 h · €149         Rio Novo 20:30 → Vale Claro 05:10 · 2 border stop(s) · 2 wake-up(s)
    ! arrives before 06:00 — plan where to wait or pay for late checkout
    ! two or more border stops: keep documents at hand, sleep will break
- Border Hopper             55.2  11.3 h · sleep 10.1 h · €61        Vale Claro 21:00 → Fronteira 08:20 · 3 border stop(s) · 3 wake-up(s)
    ! two or more border stops: keep documents at hand, sleep will break
- Budget Night Seat         55.0  8.6 h · sleep 7.4 h · €29          Rio Novo 23:15 → Serra Azul 07:50 · 0 border stop(s) · 1 wake-up(s)
    ! a seat for over 7 h overnight is rough; couchette is the usual minimum
5 night trains compared · best berth: Aurora Sleeper
```

## JSON de entrada

```json
{"routes":[{"name","from","to","depart":"21:40","arrive":"07:15","berth":"seat|couchette|sleeper|private","price","borderStops","wakeUps"}]}
```

See `exemplo/routes.json` for a complete fictional example (reference date 2026-12-18).

## API JSON local

- `GET /api/health` → `{"ok":true,"agente":"ara1844","porta":18440}`
- `GET /api/demo` → the deterministic demo as JSON
- `POST /api/plan` (alias `POST /api/analyze`) with the input JSON above → ranked report

## Testes

`make check` roda os testes (cálculos do núcleo, dicionários i18n com chaves idênticas em EN/PT/ES, links dos READMEs, saúde do servidor), regenera o gráfico com diff byte a byte e roda a demo e o exemplo.

## Privacidade

Roda só em `127.0.0.1:18440`. Sem chamadas de rede, sem CDN, sem telemetria; seus números nunca saem da máquina.

## Limites honestos

Apenas ajuda de planejamento: não conhece horários reais, disponibilidade nem regras de fronteira. Confira a operadora e as exigências oficiais antes de reservar; os preços são os que você digita.

## Licença

MIT © 2026 allyxzs
