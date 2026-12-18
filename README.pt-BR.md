[English](README.md) · [Português](README.pt-BR.md) · [Español](README.es.md)

![demo](assets/demo.gif)

# <img src="assets/logo.svg" width="42" alt="logo"> ARA 2012 — Underwater Robot Mission Planner

> Orce a bateria antes que a corrente orce você.

## O que faz

Planeja missões de AUV: autonomia, velocidade sobre o fundo contra a corrente, tempo de missão, energia usada, reserva de bateria e pressão na profundidade.

Uma corrente de 0,4 m/s contra um veículo de 1,5 m/s consome um quarto da missão em silêncio. Mantenha pelo menos 20% de reserva para recuperação, correntes e surpresas.

The web interface is fully trilingual (English by default, Português, Español) with a visible selector and saved preference.

## Entradas

| Campo | | Valor demo |
|---|---|---|
| `depth_m` | Profundidade da missão | 120 m |
| `speed_ms` | Velocidade do veículo | 1.5 m/s |
| `battery_kwh` | Bateria | 8 kWh |
| `power_kw` | Consumo médio | 0.9 kW |
| `current_ms` | Corrente contrária | 0.4 m/s |
| `distance_km` | Distância da missão | 18 km |

## Métricas

| Métrica | | Resultado demo |
|---|---|---|
| `endurance_h` | Autonomia | 8.89 h |
| `ground_ms` | Velocidade sobre o fundo | 1.10 m/s |
| `mission_h` | Tempo de missão | 4.55 h |
| `reserve_pct` | Reserva de bateria | 48.9 % |
| `pressure_bar` | Pressão na profundidade | 13.0 bar |
| `score` | Nota da missão | 71.9 /100 |

## Demo (determinística, offline)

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

## Print da interface

![print](assets/print.png)

## Gráfico

![grafico](assets/grafico.svg)

## Como rodar

Zero dependências, só biblioteca padrão. O servidor escuta só em **127.0.0.1:20120**.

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

## Testes

`make check` roda os testes (incluindo as conferências trilíngues EN/PT/ES), regenera o gráfico e compara byte a byte, e executa a demo e o comando principal no exemplo.

## Privacidade

Local e privado: sem nuvem, sem telemetria, sem requisições externas. Seu cenário nunca sai desta máquina.

## Limites honestos

Modelo de energia simplificado; missões reais precisam de ajuste de flutuabilidade, orçamento de erro de navegação e plano de recuperação.

## Licença

MIT © 2026 allyxzs. Veja [LICENSE](LICENSE).
