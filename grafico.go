package main

import (
	"fmt"
	"math"
	"strings"
)

// GraficoSVG renders the demo metrics as a deterministic bar chart.
func GraficoSVG() string {
	ms := Compute(nil)
	maxv := 0.0
	for _, m := range ms { maxv = math.Max(maxv, math.Abs(m.Value)) }
	if maxv == 0 { maxv = 1 }
	h := 70 + len(ms)*44
	var b strings.Builder
	fmt.Fprintf(&b, "<svg xmlns=\"http://www.w3.org/2000/svg\" viewBox=\"0 0 760 %d\" width=\"760\" height=\"%d\"><rect width=\"760\" height=\"%d\" rx=\"18\" fill=\"#0b0f16\"/><text x=\"24\" y=\"36\" fill=\"#f8fafc\" font-size=\"20\" font-family=\"sans-serif\" font-weight=\"bold\">ARA 2012 — Underwater Robot Mission Planner (demo)</text>\n", h, h, h)
	for i, m := range ms {
		w := int(430 * math.Abs(m.Value) / maxv)
		if w < 4 { w = 4 }
		y := 58 + i*44
		fmt.Fprintf(&b, "<text x=\"24\" y=\"%d\" fill=\"#cbd5e1\" font-size=\"14\" font-family=\"sans-serif\">%s</text><rect x=\"250\" y=\"%d\" width=\"%d\" height=\"24\" rx=\"7\" fill=\"#2dd4bf\"/><text x=\"%d\" y=\"%d\" fill=\"#f8fafc\" font-size=\"14\" font-family=\"monospace\">%.*f %s</text>\n", y+17, m.Label, y, w, 258+w, y+17, m.Dec, m.Value, m.Unit)
	}
	b.WriteString("</svg>\n")
	return b.String()
}
