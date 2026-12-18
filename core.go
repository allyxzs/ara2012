package main

import "math"

// ARA 2012 Underwater Robot Mission Planner — core model. Plans AUV missions: endurance, ground speed against the current, mission time, energy used, battery reserve and pressure at depth.
// A 0.4 m/s current against a 1.5 m/s vehicle quietly eats a quarter of the mission.

const Agent = "ara2012"
const Port = 20120
const Version = "1.0.0"

type Field struct { Key string; Def, Lo, Hi float64; Unit string }
type Metric struct { Key, Label, Unit string; Dec int; Value float64 }

var Fields = []Field{{"depth_m", 120.0, 5.0, 1000.0, "m"},
{"speed_ms", 1.5, 0.3, 4.0, "m/s"},
{"battery_kwh", 8.0, 0.5, 60.0, "kWh"},
{"power_kw", 0.9, 0.1, 6.0, "kW"},
{"current_ms", 0.4, 0.0, 2.0, "m/s"},
{"distance_km", 18.0, 1.0, 200.0, "km"}}

func mn(a, b float64) float64 { return math.Min(a, b) }
func mx(a, b float64) float64 { return math.Max(a, b) }
func sq(x float64) float64 { return math.Sqrt(x) }
func tn(x float64) float64 { return math.Tan(x) }
func cl(x, a, b float64) float64 { return math.Max(a, math.Min(b, x)) }
func ab(x float64) float64 { return math.Abs(x) }

// Normalize fills defaults and clamps every field to its safe range.
func Normalize(in map[string]float64) map[string]float64 {
	out := map[string]float64{}
	for _, f := range Fields {
		v, ok := in[f.Key]
		if !ok || math.IsNaN(v) || math.IsInf(v, 0) { v = f.Def }
		out[f.Key] = cl(v, f.Lo, f.Hi)
	}
	return out
}

func DemoInput() map[string]float64 { return Normalize(nil) }

// Compute evaluates the domain model. Keep at least 20% reserve for recovery, currents and surprises.
func Compute(raw map[string]float64) []Metric {
	in := Normalize(raw)
	depth_m := in["depth_m"]; _ = depth_m
	speed_ms := in["speed_ms"]; _ = speed_ms
	battery_kwh := in["battery_kwh"]; _ = battery_kwh
	power_kw := in["power_kw"]; _ = power_kw
	current_ms := in["current_ms"]; _ = current_ms
	distance_km := in["distance_km"]; _ = distance_km
	_ = in
	return []Metric{{"endurance_h", "Endurance", "h", 2, battery_kwh/power_kw},
{"ground_ms", "Ground speed", "m/s", 2, mx(0.1,speed_ms-current_ms)},
{"mission_h", "Mission time", "h", 2, distance_km/(mx(0.1,speed_ms-current_ms)*3.6)},
{"reserve_pct", "Battery reserve", "%", 1, 100.0*(1.0-power_kw*(distance_km/(mx(0.1,speed_ms-current_ms)*3.6))/battery_kwh)},
{"pressure_bar", "Pressure at depth", "bar", 1, 1.0+depth_m/10.0},
{"score", "Mission score", "/100", 1, cl(45.0+0.55*100.0*(1.0-power_kw*(distance_km/(mx(0.1,speed_ms-current_ms)*3.6))/battery_kwh)-mx(0.0,depth_m-400.0)*0.02,0.0,100.0)}}
}

func Score(ms []Metric) float64 {
	for _, m := range ms { if m.Key == "score" { return m.Value } }
	return 0
}

func Verdict(score float64) string {
	if score >= 65 { return "good" }
	if score >= 40 { return "mid" }
	return "bad"
}
