package main

import (
	"math"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
)

func TestDemoScore(t *testing.T) {
	ms := Compute(nil)
	if math.Abs(Score(ms)-71.8750) > 0.01 { t.Fatalf("score %v", Score(ms)) }
	if Verdict(Score(ms)) != "good" { t.Fatal("verdict") }
}
func TestClampAndDefaults(t *testing.T) {
	in := Normalize(map[string]float64{"depth_m": 1e9})
	if in["depth_m"] != 1000.0 { t.Fatal("clamp hi") }
	if in["speed_ms"] != 1.5 { t.Fatal("default") }
}
func TestGraficoDeterministic(t *testing.T) {
	if GraficoSVG() != GraficoSVG() || !strings.Contains(GraficoSVG(), "<svg") { t.Fatal("grafico") }
}
func TestTrilingual(t *testing.T) {
	if c := strings.Count(PageHTML, "\"inputs\":"); c != 3 { t.Errorf("i18n key inputs appears %d times, want 3", c) }
	if c := strings.Count(PageHTML, "\"results\":"); c != 3 { t.Errorf("i18n key results appears %d times, want 3", c) }
	if c := strings.Count(PageHTML, "\"demo\":"); c != 3 { t.Errorf("i18n key demo appears %d times, want 3", c) }
	if c := strings.Count(PageHTML, "\"cautious\":"); c != 3 { t.Errorf("i18n key cautious appears %d times, want 3", c) }
	if c := strings.Count(PageHTML, "\"bold\":"); c != 3 { t.Errorf("i18n key bold appears %d times, want 3", c) }
	if c := strings.Count(PageHTML, "\"score\":"); c != 3 { t.Errorf("i18n key score appears %d times, want 3", c) }
	if c := strings.Count(PageHTML, "\"good\":"); c != 3 { t.Errorf("i18n key good appears %d times, want 3", c) }
	if c := strings.Count(PageHTML, "\"mid\":"); c != 3 { t.Errorf("i18n key mid appears %d times, want 3", c) }
	if c := strings.Count(PageHTML, "\"bad\":"); c != 3 { t.Errorf("i18n key bad appears %d times, want 3", c) }
	if c := strings.Count(PageHTML, "\"notes\":"); c != 3 { t.Errorf("i18n key notes appears %d times, want 3", c) }
	if c := strings.Count(PageHTML, "\"footer\":"); c != 3 { t.Errorf("i18n key footer appears %d times, want 3", c) }
	if c := strings.Count(PageHTML, "\"api\":"); c != 3 { t.Errorf("i18n key api appears %d times, want 3", c) }
	if c := strings.Count(PageHTML, "\"live\":"); c != 3 { t.Errorf("i18n key live appears %d times, want 3", c) }
	if c := strings.Count(PageHTML, "\"slogan\":"); c != 3 { t.Errorf("i18n key slogan appears %d times, want 3", c) }
	if c := strings.Count(PageHTML, "\"about\":"); c != 3 { t.Errorf("i18n key about appears %d times, want 3", c) }
	if c := strings.Count(PageHTML, "\"note1\":"); c != 3 { t.Errorf("i18n key note1 appears %d times, want 3", c) }
	if c := strings.Count(PageHTML, "\"note2\":"); c != 3 { t.Errorf("i18n key note2 appears %d times, want 3", c) }
	if c := strings.Count(PageHTML, "\"disc\":"); c != 3 { t.Errorf("i18n key disc appears %d times, want 3", c) }
	if c := strings.Count(PageHTML, "\"f_depth_m\":"); c != 3 { t.Errorf("i18n key f_depth_m appears %d times, want 3", c) }
	if c := strings.Count(PageHTML, "\"f_speed_ms\":"); c != 3 { t.Errorf("i18n key f_speed_ms appears %d times, want 3", c) }
	if c := strings.Count(PageHTML, "\"f_battery_kwh\":"); c != 3 { t.Errorf("i18n key f_battery_kwh appears %d times, want 3", c) }
	if c := strings.Count(PageHTML, "\"f_power_kw\":"); c != 3 { t.Errorf("i18n key f_power_kw appears %d times, want 3", c) }
	if c := strings.Count(PageHTML, "\"f_current_ms\":"); c != 3 { t.Errorf("i18n key f_current_ms appears %d times, want 3", c) }
	if c := strings.Count(PageHTML, "\"f_distance_km\":"); c != 3 { t.Errorf("i18n key f_distance_km appears %d times, want 3", c) }
	if c := strings.Count(PageHTML, "\"m_endurance_h\":"); c != 3 { t.Errorf("i18n key m_endurance_h appears %d times, want 3", c) }
	if c := strings.Count(PageHTML, "\"m_ground_ms\":"); c != 3 { t.Errorf("i18n key m_ground_ms appears %d times, want 3", c) }
	if c := strings.Count(PageHTML, "\"m_mission_h\":"); c != 3 { t.Errorf("i18n key m_mission_h appears %d times, want 3", c) }
	if c := strings.Count(PageHTML, "\"m_reserve_pct\":"); c != 3 { t.Errorf("i18n key m_reserve_pct appears %d times, want 3", c) }
	if c := strings.Count(PageHTML, "\"m_pressure_bar\":"); c != 3 { t.Errorf("i18n key m_pressure_bar appears %d times, want 3", c) }
	if c := strings.Count(PageHTML, "\"m_score\":"); c != 3 { t.Errorf("i18n key m_score appears %d times, want 3", c) }
	for _, s := range []string{"localStorage", "data-lang=\"en\"", "data-lang=\"pt\"", "data-lang=\"es\""} {
		if !strings.Contains(PageHTML, s) { t.Errorf("page missing %s", s) }
	}
	for _, f := range []string{"README.md", "README.pt-BR.md", "README.es.md"} {
		b, err := os.ReadFile(f)
		if err != nil { t.Fatal(err) }
		for _, link := range []string{"README.md", "README.pt-BR.md", "README.es.md", "assets/demo.gif"} {
			if !strings.Contains(string(b), link) { t.Errorf("%s missing %s", f, link) }
		}
	}
}
func TestHealthAndPost(t *testing.T) {
	rec := httptest.NewRecorder()
	handler().ServeHTTP(rec, httptest.NewRequest("GET", "/api/health", nil))
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), "\"porta\":20120") { t.Fatal(rec.Body.String()) }
	rec = httptest.NewRecorder()
	req := httptest.NewRequest("POST", "/api/mission", strings.NewReader("{}"))
	handler().ServeHTTP(rec, req)
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), "\"score\"") { t.Fatal(rec.Body.String()) }
	rec = httptest.NewRecorder()
	handler().ServeHTTP(rec, httptest.NewRequest("POST", "/api/mission", strings.NewReader("nope")))
	if rec.Code != 400 { t.Fatal("want 400") }
	var _ = http.MethodGet
}
