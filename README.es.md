<p align="center"><img src="assets/demo.gif" alt="ARA 1844 demo" width="720"></p>

<p align="center"><img src="assets/logo.svg" alt="ARA 1844 logo" width="360"></p>

# ARA 1844 — Planificador de Tren Nocturno

**Literas, fronteras y llegadas por la mañana — duerme cruzando el mapa.**

[English](README.md) · [Português](README.pt-BR.md) · [Español](README.es.md)

![CI](https://github.com/allyxzs/ara1844/actions/workflows/ci.yml/badge.svg)

## Qué hace

Compara opciones de tren nocturno que describes: horarios, tipo de litera, precio, paradas fronterizas y despertares se convierten en duración, ventana realista de sueño, calidad de llegada y nota de confort (0–100), ordenadas con notas honestas.

- Literas de cabina bajo ventana con luna
- Ventana de sueño = viaje menos acomodación y despertar
- Avisos de frontera y llegada demasiado temprana
- Trilingual interface EN (default) / PT / ES with saved preference
- CLI + local JSON API, deterministic offline demo, chart SVG from the code itself

## Interfaz

![ARA 1844](assets/print.png)

## Gráfico generado por el propio código

![chart](assets/grafico.svg)

## Ejecutar localmente

Sin dependencias externas. Solo biblioteca estándar. (Go 1.22+, standard library only)

```bash
./bin/ara1844 demo
./bin/ara1844 plan exemplo/routes.json
./bin/ara1844 grafico assets/grafico.svg
./bin/ara1844 serve   # http://127.0.0.1:18440
make check
```

## Demo determinista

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

## Pruebas

`make check` ejecuta las pruebas (cálculos del núcleo, diccionarios i18n con claves idénticas en EN/PT/ES, enlaces de los README, salud del servidor), regenera el gráfico con diff byte a byte y ejecuta la demo y el ejemplo.

## Privacidad

Se ejecuta solo en `127.0.0.1:18440`. Sin llamadas de red, sin CDN, sin telemetría; tus números nunca salen de la máquina.

## Límites honestos

Solo ayuda de planificación: no conoce horarios reales, disponibilidad ni normas fronterizas. Consulta al operador y los requisitos oficiales antes de reservar; los precios son los que escribes.

## Licencia

MIT © 2026 allyxzs
