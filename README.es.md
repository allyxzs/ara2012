[English](README.md) · [Português](README.pt-BR.md) · [Español](README.es.md)

![demo](assets/demo.gif)

# <img src="assets/logo.svg" width="42" alt="logo"> ARA 2012 — Underwater Robot Mission Planner

> Presupuesta la batería antes de que la corriente te presupueste.

## Qué hace

Planifica misiones AUV: autonomía, velocidad sobre el fondo contra la corriente, tiempo de misión, energía usada, reserva de batería y presión a profundidad.

Una corriente de 0,4 m/s contra un vehículo de 1,5 m/s consume un cuarto de la misión en silencio. Mantén al menos 20% de reserva para recuperación, corrientes y sorpresas.

The web interface is fully trilingual (English by default, Português, Español) with a visible selector and saved preference.

## Entradas

| Campo | | Valor demo |
|---|---|---|
| `depth_m` | Profundidad de misión | 120 m |
| `speed_ms` | Velocidad del vehículo | 1.5 m/s |
| `battery_kwh` | Batería | 8 kWh |
| `power_kw` | Consumo medio | 0.9 kW |
| `current_ms` | Corriente contraria | 0.4 m/s |
| `distance_km` | Distancia de misión | 18 km |

## Métricas

| Métrica | | Resultado demo |
|---|---|---|
| `endurance_h` | Autonomía | 8.89 h |
| `ground_ms` | Velocidad sobre el fondo | 1.10 m/s |
| `mission_h` | Tiempo de misión | 4.55 h |
| `reserve_pct` | Reserva de batería | 48.9 % |
| `pressure_bar` | Presión a profundidad | 13.0 bar |
| `score` | Nota de la misión | 71.9 /100 |

## Demo (determinista, sin conexión)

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

## Captura de pantalla

![print](assets/print.png)

## Gráfico

![grafico](assets/grafico.svg)

## Cómo ejecutarlo

Cero dependencias, solo biblioteca estándar. El servidor escucha solo en **127.0.0.1:20120**.

```console
./bin/ara2012 demo
./bin/ara2012 mission exemplo/cenario.json
./bin/ara2012 grafico assets/grafico.svg
./bin/ara2012 serve        # http://127.0.0.1:20120
./bin/ara2012 --version
```

## API JSON

- `GET /api/health` → `{"ok":true,"agente":"ara2012","porta":20120}`
- `GET /api/demo` → demo scenario result as JSON
- `POST /api/mission` → JSON body with the input fields above; missing fields use demo defaults, values are clamped to safe ranges

## Pruebas

`make check` ejecuta las pruebas (incluidas las comprobaciones trilingües EN/PT/ES), regenera el gráfico y lo compara byte a byte, y ejecuta la demo y el comando principal en el ejemplo.

## Privacidad

Local y privado: sin nube, sin telemetría, sin peticiones externas. Tu escenario nunca sale de esta máquina.

## Límites honestos

Modelo de energía simplificado; las misiones reales necesitan ajuste de flotabilidad, presupuesto de error y plan de recuperación.

## Licencia

MIT © 2026 allyxzs. Ver [LICENSE](LICENSE).
