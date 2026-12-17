package main

import (
	"fmt"
	"math"
	"sort"
	"strings"
	"time"
)

// Entry is one dated journal record. Scores are 1..5; Note is optional.
type Entry struct {
	Date       string `json:"date"`
	Connection int    `json:"connection"`
	Calm       int    `json:"calm"`
	Gratitude  int    `json:"gratitude"`
	Conflict   int    `json:"conflict"`
	Note       string `json:"note,omitempty"`
}

type DayReport struct {
	Date       string   `json:"date"`
	Connection int      `json:"connection"`
	Calm       int      `json:"calm"`
	Gratitude  int      `json:"gratitude"`
	Conflict   int      `json:"conflict"`
	Note       string   `json:"note,omitempty"`
	Wellbeing  float64  `json:"wellbeing"` // 1..5, conflict inverted
	Attention  bool     `json:"attention"`
	Reasons    []string `json:"reasons"` // high_conflict|low_calm|low_connection|low_wellbeing
}

type DayRef struct {
	Date      string  `json:"date"`
	Wellbeing float64 `json:"wellbeing"`
}

type Summary struct {
	Agent          string      `json:"agent"`
	Count          int         `json:"count"`
	From           string      `json:"from"`
	To             string      `json:"to"`
	AvgConnection  float64     `json:"avg_connection"`
	AvgCalm        float64     `json:"avg_calm"`
	AvgGratitude   float64     `json:"avg_gratitude"`
	AvgConflict    float64     `json:"avg_conflict"`
	AvgWellbeing   float64     `json:"avg_wellbeing"`
	LongestStreak  int         `json:"longest_streak_days"`
	CurrentStreak  int         `json:"current_streak_days"`
	Trend          float64     `json:"trend"`           // 2nd-half wellbeing avg minus 1st-half
	TrendDirection string      `json:"trend_direction"` // rising|stable|falling
	BestDay        DayRef      `json:"best_day"`
	WorstDay       DayRef      `json:"worst_day"`
	AttentionDays  []DayReport `json:"attention_days"`
	Entries        []DayReport `json:"entries"`
}

// Wellbeing blends the positive scores with inverted conflict, on 1..5.
func Wellbeing(e Entry) float64 {
	return round2((float64(e.Connection+e.Calm+e.Gratitude) + float64(6-e.Conflict)) / 4)
}

func attentionReasons(e Entry, w float64) []string {
	reasons := []string{}
	if e.Conflict >= 4 {
		reasons = append(reasons, "high_conflict")
	}
	if e.Calm <= 2 {
		reasons = append(reasons, "low_calm")
	}
	if e.Connection <= 2 {
		reasons = append(reasons, "low_connection")
	}
	if w < 2.5 {
		reasons = append(reasons, "low_wellbeing")
	}
	return reasons
}

func round2(v float64) float64 { return math.Round(v*100) / 100 }

func Analyze(entries []Entry) (Summary, error) {
	if len(entries) == 0 {
		return Summary{}, fmt.Errorf("no entries")
	}
	sorted := append([]Entry(nil), entries...)
	sort.SliceStable(sorted, func(i, j int) bool { return sorted[i].Date < sorted[j].Date })
	s := Summary{Agent: "ara1192", Count: len(sorted), AttentionDays: []DayReport{}}
	seen := map[string]bool{}
	var dates []time.Time
	var sumConn, sumCalm, sumGrat, sumConf, sumWell float64
	for _, e := range sorted {
		d, err := time.Parse("2006-01-02", e.Date)
		if err != nil {
			return Summary{}, fmt.Errorf("invalid date %q (want YYYY-MM-DD)", e.Date)
		}
		if seen[e.Date] {
			return Summary{}, fmt.Errorf("duplicate date %s", e.Date)
		}
		seen[e.Date] = true
		for name, v := range map[string]int{"connection": e.Connection, "calm": e.Calm, "gratitude": e.Gratitude, "conflict": e.Conflict} {
			if v < 1 || v > 5 {
				return Summary{}, fmt.Errorf("%s score %d on %s out of range 1..5", name, v, e.Date)
			}
		}
		dates = append(dates, d)
		w := Wellbeing(e)
		reasons := attentionReasons(e, w)
		rep := DayReport{Date: e.Date, Connection: e.Connection, Calm: e.Calm, Gratitude: e.Gratitude,
			Conflict: e.Conflict, Note: strings.TrimSpace(e.Note), Wellbeing: w,
			Attention: len(reasons) > 0, Reasons: reasons}
		s.Entries = append(s.Entries, rep)
		if rep.Attention {
			s.AttentionDays = append(s.AttentionDays, rep)
		}
		sumConn += float64(e.Connection)
		sumCalm += float64(e.Calm)
		sumGrat += float64(e.Gratitude)
		sumConf += float64(e.Conflict)
		sumWell += w
		if s.BestDay.Date == "" || w > s.BestDay.Wellbeing {
			s.BestDay = DayRef{e.Date, w}
		}
		if s.WorstDay.Date == "" || w < s.WorstDay.Wellbeing {
			s.WorstDay = DayRef{e.Date, w}
		}
	}
	n := float64(len(sorted))
	s.From, s.To = sorted[0].Date, sorted[len(sorted)-1].Date
	s.AvgConnection = round2(sumConn / n)
	s.AvgCalm = round2(sumCalm / n)
	s.AvgGratitude = round2(sumGrat / n)
	s.AvgConflict = round2(sumConf / n)
	s.AvgWellbeing = round2(sumWell / n)
	// Consecutive-day streaks.
	streak := 1
	s.LongestStreak = 1
	for i := 1; i < len(dates); i++ {
		if dates[i].Sub(dates[i-1]) == 24*time.Hour {
			streak++
		} else {
			streak = 1
		}
		if streak > s.LongestStreak {
			s.LongestStreak = streak
		}
	}
	s.CurrentStreak = streak
	// Trend: second half vs first half of wellbeing (middle day, if odd, in second half).
	if len(s.Entries) >= 2 {
		half := len(s.Entries) / 2
		var a, b float64
		for _, r := range s.Entries[:half] {
			a += r.Wellbeing
		}
		for _, r := range s.Entries[half:] {
			b += r.Wellbeing
		}
		s.Trend = round2(b/float64(len(s.Entries)-half) - a/float64(half))
	}
	switch {
	case s.Trend >= 0.25:
		s.TrendDirection = "rising"
	case s.Trend <= -0.25:
		s.TrendDirection = "falling"
	default:
		s.TrendDirection = "stable"
	}
	return s, nil
}

// DemoEntries is the deterministic, fictional demo journal (reference end date 2026-12-17).
func DemoEntries() []Entry {
	return []Entry{
		{"2026-12-08", 4, 3, 4, 2, "Shared dinner, easy conversation."},
		{"2026-12-09", 3, 3, 3, 3, "Busy day, brief check-in."},
		{"2026-12-10", 2, 2, 2, 4, "Tense talk about schedules."},
		{"2026-12-11", 4, 4, 4, 2, "Walked together after work."},
		{"2026-12-12", 5, 4, 5, 1, "Slow morning, lots of laughter."},
		{"2026-12-13", 4, 3, 4, 3, "Small disagreement, repaired quickly."},
		{"2026-12-14", 3, 2, 3, 4, "Tired and short with each other."},
		{"2026-12-15", 4, 4, 4, 2, "Cooked together, phones away."},
		{"2026-12-16", 5, 5, 4, 1, "Calm evening, felt close."},
		{"2026-12-17", 4, 4, 5, 2, "Grateful for patience today."},
	}
}
