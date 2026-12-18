[English](README.md) · [Português](README.pt-BR.md) · [Español](README.es.md)

![demo](assets/demo.gif)

# <img src="assets/logo.svg" width="42" alt="logo"> ARA 2012 — Underwater Robot Mission Planner

> Budget the battery before the current budgets you.

## What it does

Plans AUV missions: endurance, ground speed against the current, mission time, energy used, battery reserve and pressure at depth.

A 0.4 m/s current against a 1.5 m/s vehicle quietly eats a quarter of the mission. Keep at least 20% reserve for recovery, currents and surprises.

The web interface is fully trilingual (English by default, Português, Español) with a visible selector and saved preference.

## Inputs

| Field | | Demo value |
|---|---|---|
| `depth_m` | Mission depth | 120 m |
| `speed_ms` | Vehicle speed | 1.5 m/s |
| `battery_kwh` | Battery | 8 kWh |
| `power_kw` | Average power draw | 0.9 kW |
| `current_ms` | Opposing current | 0.4 m/s |
| `distance_km` | Mission distance | 18 km |

## Metrics

| Metric | | Demo result |
|---|---|---|
| `endurance_h` | Endurance | 8.89 h |
| `ground_ms` | Ground speed | 1.10 m/s |
| `mission_h` | Mission time | 4.55 h |
| `reserve_pct` | Battery reserve | 48.9 % |
| `pressure_bar` | Pressure at depth | 13.0 bar |
| `score` | Mission score | 71.9 /100 |

## Demo (deterministic, offline)

```console
$ ./bin/ara2012 demo
endurance_h: 8.89 h
ground_ms: 1.10 m/s
mission_h: 4.55 h
reserve_pct: 48.9 %
pressure_bar: 13.0 bar
score: 71.9 /100
verdict: good
```

## Screenshot

![print](assets/print.png)

## Chart

![grafico](assets/grafico.svg)

## Run it

Zero dependencies, standard library only. The server binds **127.0.0.1:20120** only.

```console
./bin/ara2012 demo
./bin/ara2012 mission exemplo/cenario.json
./bin/ara2012 grafico assets/grafico.svg
./bin/ara2012 serve        # http://127.0.0.1:20120
./bin/ara2012 --version
```

## JSON API

- `GET /api/health` → `{"ok":true,"agente":"ara2012","porta":20120}`
- `GET /api/demo` → demo scenario result as JSON
- `POST /api/mission` → JSON body with the input fields above; missing fields use demo defaults, values are clamped to safe ranges

## Tests

`make check` runs the test suite (including trilingual EN/PT/ES checks), regenerates the chart and diffs it byte for byte, and runs the demo plus the main command on the example.

## Privacy

Local and private: no cloud, no telemetry, no external requests. Your scenario never leaves this machine.

## Honest limits

Simplified energy model; real missions need buoyancy trim, navigation error budgets and a recovery plan.

## License

MIT © 2026 allyxzs. See [LICENSE](LICENSE).
