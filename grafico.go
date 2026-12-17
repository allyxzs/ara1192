package main

import (
	"fmt"
	"strings"
)

// ChartSVG renders the wellbeing line over an icy timeline, deterministic byte-for-byte.
func ChartSVG(entries []Entry) string {
	s, _ := Analyze(entries)
	var b strings.Builder
	b.WriteString(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 880 460" role="img" aria-label="Wellbeing by day">` + "\n")
	b.WriteString(`<rect width="880" height="460" fill="#04141d"/><text x="40" y="46" font-family="monospace" font-size="23" font-weight="700" fill="#ecfeff">ARA 1192 — Wellbeing by day (1–5)</text>` + "\n")
	// gridlines for 1..5 -> y 380..100
	for v := 1; v <= 5; v++ {
		y := 380 - float64(v-1)/4*280
		b.WriteString(fmt.Sprintf(`<line x1="80" y1="%.1f" x2="820" y2="%.1f" stroke="#164e63" stroke-dasharray="4 6"/><text x="48" y="%.1f" font-family="monospace" font-size="14" fill="#a5f3fc">%d</text>`+"\n", y, y, y+5, v))
	}
	n := len(s.Entries)
	x := func(i int) float64 {
		if n == 1 {
			return 450
		}
		return 100 + float64(i)*(700/float64(n-1))
	}
	y := func(w float64) float64 { return 380 - (w-1)/4*280 }
	var pts []string
	for i, e := range s.Entries {
		pts = append(pts, fmt.Sprintf("%.1f,%.1f", x(i), y(e.Wellbeing)))
	}
	b.WriteString(fmt.Sprintf(`<polyline points="%s" fill="none" stroke="#67e8f9" stroke-width="5" stroke-linejoin="round" stroke-linecap="round"/>`+"\n", strings.Join(pts, " ")))
	for i, e := range s.Entries {
		fill := "#a5f3fc"
		if e.Attention {
			fill = "#f0abfc"
		}
		b.WriteString(fmt.Sprintf(`<circle cx="%.1f" cy="%.1f" r="9" fill="%s" stroke="#ecfeff" stroke-width="2"/>`, x(i), y(e.Wellbeing), fill))
		b.WriteString(fmt.Sprintf(`<text x="%.1f" y="%.1f" text-anchor="middle" font-family="monospace" font-size="13" font-weight="700" fill="#ffffff">%.2f</text>`, x(i), y(e.Wellbeing)-16, e.Wellbeing))
		b.WriteString(fmt.Sprintf(`<text x="%.1f" y="414" text-anchor="middle" font-family="monospace" font-size="12" fill="#7dd3fc">%s</text>`+"\n", x(i), e.Date[5:]))
	}
	b.WriteString(`<text x="40" y="444" font-family="monospace" font-size="13" fill="#a5f3fc">pink = attention day · self-reflection only, not therapy</text>` + "\n")
	b.WriteString("</svg>\n")
	return b.String()
}
