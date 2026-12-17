package main

import (
	"encoding/json"
	"fmt"
	"os"
)

func printSummary(s Summary, lang string) {
	titles := map[string]string{
		"en": "ARA 1192 — Healthy Relationships Journal (demo, 2026-12-17)",
		"pt": "ARA 1192 — Diário de Relações Saudáveis (demo, 2026-12-17)",
		"es": "ARA 1192 — Diario de Relaciones Saludables (demo, 2026-12-17)",
	}
	labels := map[string][5]string{
		"en": {"connection", "calm", "gratitude", "conflict", "wellbeing"},
		"pt": {"conexão", "calma", "gratidão", "conflito", "bem-estar"},
		"es": {"conexión", "calma", "gratitud", "conflicto", "bienestar"},
	}
	l := labels[lang]
	fmt.Println(titles[lang])
	for _, e := range s.Entries {
		mark := ""
		if e.Attention {
			mark = "  *"
		}
		fmt.Printf("- %s  %s %d  %s %d  %s %d  %s %d  %s %.2f%s\n",
			e.Date, l[0], e.Connection, l[1], e.Calm, l[2], e.Gratitude, l[3], e.Conflict, l[4], e.Wellbeing, mark)
	}
	fmt.Printf("avg %s %.2f · %s %.2f · %s %.2f · %s %.2f · %s %.2f | streak %d/%d days | trend %+0.2f (%s)\n",
		l[0], s.AvgConnection, l[1], s.AvgCalm, l[2], s.AvgGratitude, l[3], s.AvgConflict, l[4], s.AvgWellbeing,
		s.CurrentStreak, s.LongestStreak, s.Trend, s.TrendDirection)
	fmt.Printf("best %s (%.2f) · worst %s (%.2f) · %d attention day(s) (*)\n",
		s.BestDay.Date, s.BestDay.Wellbeing, s.WorstDay.Date, s.WorstDay.Wellbeing, len(s.AttentionDays))
}

func langArg(args []string) string {
	for i, a := range args {
		if a == "--lang" && i+1 < len(args) && (args[i+1] == "pt" || args[i+1] == "es") {
			return args[i+1]
		}
	}
	return "en"
}

func main() {
	args := os.Args[1:]
	lang := langArg(args)
	cmd := "demo"
	if len(args) > 0 {
		cmd = args[0]
	}
	switch cmd {
	case "--version", "version":
		fmt.Println("ara1192 1.0.0")
	case "demo":
		s, err := Analyze(DemoEntries())
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		printSummary(s, lang)
	case "analyze", "analisar", "journal":
		if len(args) < 2 {
			fmt.Fprintln(os.Stderr, "usage: ara1192 analyze exemplo/diario.json")
			os.Exit(2)
		}
		raw, err := os.ReadFile(args[1])
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		var req analyzeRequest
		if err := json.Unmarshal(raw, &req); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		s, err := Analyze(req.Entries)
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		printSummary(s, lang)
	case "grafico":
		out := "assets/grafico.svg"
		if len(args) > 1 {
			out = args[1]
		}
		if err := os.WriteFile(out, []byte(ChartSVG(DemoEntries())), 0o644); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		fmt.Println("wrote", out)
	case "serve":
		if err := serve(); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
	default:
		fmt.Fprintln(os.Stderr, "commands: demo | analyze <file.json> | grafico [out.svg] | serve | --version  [--lang en|pt|es]")
		os.Exit(2)
	}
}
