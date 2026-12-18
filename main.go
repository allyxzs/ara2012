package main

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
)

func resultJSON(raw map[string]float64) map[string]any {
	ms := Compute(raw)
	metrics := map[string]float64{}
	for _, m := range ms { metrics[m.Key] = m.Value }
	return map[string]any{"agente": Agent, "input": Normalize(raw), "metrics": metrics, "score": Score(ms), "verdict": Verdict(Score(ms))}
}

func printResult(raw map[string]float64) {
	ms := Compute(raw)
	for _, m := range ms {
		if m.Unit != "" { fmt.Printf("%s: %.*f %s\n", m.Key, m.Dec, m.Value, m.Unit) } else { fmt.Printf("%s: %.*f\n", m.Key, m.Dec, m.Value) }
	}
	fmt.Printf("verdict: %s\n", Verdict(Score(ms)))
}

func handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/" { http.NotFound(w, r); return }
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		io.WriteString(w, PageHTML)
	})
	mux.HandleFunc("/api/health", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprintf(w, "{\"ok\":true,\"agente\":\"%s\",\"porta\":%d}", Agent, Port)
	})
	mux.HandleFunc("/api/demo", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(resultJSON(nil))
	})
	mux.HandleFunc("/api/mission", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost { http.Error(w, "POST only", 405); return }
		var in map[string]float64
		if err := json.NewDecoder(io.LimitReader(r.Body, 65536)).Decode(&in); err != nil {
			w.Header().Set("Content-Type", "application/json"); w.WriteHeader(400)
			io.WriteString(w, "{\"error\":\"invalid JSON\"}"); return
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(resultJSON(in))
	})
	return mux
}

func main() {
	args := os.Args[1:]
	if len(args) == 0 { args = []string{"demo"} }
	switch args[0] {
	case "--version", "version":
		fmt.Printf("ara2012 %s\n", Version)
	case "demo":
		printResult(nil)
	case "mission":
		if len(args) < 2 { fmt.Fprintln(os.Stderr, "usage: ara2012 mission exemplo/cenario.json"); os.Exit(2) }
		data, err := os.ReadFile(args[1])
		if err != nil { fmt.Fprintln(os.Stderr, err); os.Exit(1) }
		var in map[string]float64
		if err := json.Unmarshal(data, &in); err != nil { fmt.Fprintln(os.Stderr, "invalid JSON:", err); os.Exit(1) }
		printResult(in)
	case "grafico":
		if len(args) >= 2 {
			if err := os.WriteFile(args[1], []byte(GraficoSVG()), 0644); err != nil { fmt.Fprintln(os.Stderr, err); os.Exit(1) }
		} else { fmt.Print(GraficoSVG()) }
	case "serve":
		fmt.Printf("ARA 2012 Underwater Robot Mission Planner at http://127.0.0.1:%d\n", Port)
		if err := http.ListenAndServe(fmt.Sprintf("127.0.0.1:%d", Port), handler()); err != nil { fmt.Fprintln(os.Stderr, err); os.Exit(1) }
	default:
		fmt.Fprintf(os.Stderr, "commands: demo | mission <file.json> | grafico [path] | serve | --version\n")
		if strings.HasPrefix(args[0], "-") { os.Exit(2) }
		os.Exit(2)
	}
}
