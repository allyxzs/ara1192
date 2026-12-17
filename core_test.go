package main

import (
	"os"
	"strings"
	"testing"
)

func TestWellbeing(t *testing.T) {
	if Wellbeing(Entry{Connection: 5, Calm: 5, Gratitude: 5, Conflict: 1}) != 5 {
		t.Fatal("max wellbeing should be 5")
	}
	if Wellbeing(Entry{Connection: 1, Calm: 1, Gratitude: 1, Conflict: 5}) != 1 {
		t.Fatal("min wellbeing should be 1")
	}
}

func TestAnalyzeDemo(t *testing.T) {
	s, err := Analyze(DemoEntries())
	if err != nil {
		t.Fatal(err)
	}
	if s.Count != 10 || s.AvgConnection != 3.8 || s.AvgCalm != 3.4 || s.AvgGratitude != 3.8 ||
		s.AvgConflict != 2.4 || s.AvgWellbeing != 3.65 {
		t.Fatalf("averages: %+v", s)
	}
	if s.LongestStreak != 10 || s.CurrentStreak != 10 {
		t.Fatalf("streaks %d/%d", s.CurrentStreak, s.LongestStreak)
	}
	if s.Trend != 0.3 || s.TrendDirection != "rising" {
		t.Fatalf("trend %+v %s", s.Trend, s.TrendDirection)
	}
	if s.BestDay.Date != "2026-12-12" || s.BestDay.Wellbeing != 4.75 ||
		s.WorstDay.Date != "2026-12-10" || s.WorstDay.Wellbeing != 2 {
		t.Fatalf("best/worst %+v %+v", s.BestDay, s.WorstDay)
	}
	if len(s.AttentionDays) != 2 || s.AttentionDays[0].Date != "2026-12-10" || s.AttentionDays[1].Date != "2026-12-14" {
		t.Fatalf("attention %+v", s.AttentionDays)
	}
}

func TestStreakGapAndSorting(t *testing.T) {
	s, err := Analyze([]Entry{
		{Date: "2026-12-05", Connection: 3, Calm: 3, Gratitude: 3, Conflict: 3},
		{Date: "2026-12-01", Connection: 3, Calm: 3, Gratitude: 3, Conflict: 3},
		{Date: "2026-12-02", Connection: 3, Calm: 3, Gratitude: 3, Conflict: 3},
		{Date: "2026-12-06", Connection: 3, Calm: 3, Gratitude: 3, Conflict: 3},
	})
	if err != nil || s.LongestStreak != 2 || s.CurrentStreak != 2 || s.Entries[0].Date != "2026-12-01" || s.TrendDirection != "stable" {
		t.Fatalf("%+v %v", s, err)
	}
}

func TestAnalyzeErrors(t *testing.T) {
	bad := [][]Entry{
		nil,
		{{Date: "17/12/2026", Connection: 3, Calm: 3, Gratitude: 3, Conflict: 3}},
		{{Date: "2026-12-17", Connection: 0, Calm: 3, Gratitude: 3, Conflict: 3}},
		{{Date: "2026-12-17", Connection: 3, Calm: 3, Gratitude: 3, Conflict: 6}},
		{{Date: "2026-12-17", Connection: 3, Calm: 3, Gratitude: 3, Conflict: 3},
			{Date: "2026-12-17", Connection: 4, Calm: 4, Gratitude: 4, Conflict: 2}},
	}
	for i, entries := range bad {
		if _, err := Analyze(entries); err == nil {
			t.Errorf("case %d should fail", i)
		}
	}
}

func TestChartDeterministic(t *testing.T) {
	a, b := ChartSVG(DemoEntries()), ChartSVG(DemoEntries())
	if a != b || !strings.Contains(a, "ARA 1192") || !strings.Contains(a, "12-10") {
		t.Fatal("chart")
	}
}

func TestTrilingualPage(t *testing.T) {
	for _, needle := range []string{"en:{", "pt:{", "es:{", "localStorage", "ara1192-lang", "ara1192-entries",
		`data-lang="en"`, `data-lang="pt"`, `data-lang="es"`, `||"en"`, "document.documentElement.lang"} {
		if !strings.Contains(pageHTML, needle) {
			t.Errorf("page missing %s", needle)
		}
	}
	// same key set in the three dictionaries: each key appears 3 times as "key:\""
	for _, key := range []string{"title", "subtitle", "disclaimer", "addTitle", "connection", "calm",
		"gratitude", "conflict", "note", "add", "reset", "timeline", "indicators", "wellbeing",
		"streak", "trend", "best", "worst", "attention", "privacy", "ok", "err"} {
		if n := strings.Count(pageHTML, "{"+key+":\"") + strings.Count(pageHTML, ","+key+":\""); n != 3 {
			t.Errorf("key %s appears %d times, want 3", key, n)
		}
	}
}

func TestReadmesTrilingual(t *testing.T) {
	for _, f := range []string{"README.md", "README.pt-BR.md", "README.es.md"} {
		raw, err := os.ReadFile(f)
		if err != nil {
			t.Fatalf("%s: %v", f, err)
		}
		for _, link := range []string{"README.md", "README.pt-BR.md", "README.es.md", "assets/demo.gif", "11920"} {
			if !strings.Contains(string(raw), link) {
				t.Errorf("%s missing %s", f, link)
			}
		}
	}
}
