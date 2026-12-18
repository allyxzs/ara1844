package main

import (
	"fmt"
	"math"
	"sort"
	"strings"
)

type Item struct {
	Name   string   `json:"name"`
	Tag    string   `json:"tag"`
	Score  float64  `json:"score"`
	Main   string   `json:"main"`
	Detail string   `json:"detail"`
	Notes  []string `json:"notes"`
}

type Report struct {
	Agent   string `json:"agent"`
	Items   []Item `json:"items"`
	Best    string `json:"best"`
	Summary string `json:"summary"`
}

func clamp(v, lo, hi float64) float64 { return math.Max(lo, math.Min(hi, v)) }
func round1(v float64) float64        { return math.Round(v*10) / 10 }
func round2(v float64) float64        { return math.Round(v*100) / 100 }

func finish(items []Item, summaryFmt string) Report {
	sort.SliceStable(items, func(i, j int) bool { return items[i].Score > items[j].Score })
	for i := range items {
		items[i].Score = round1(clamp(items[i].Score, 0, 100))
		if items[i].Notes == nil {
			items[i].Notes = []string{}
		}
	}
	best := ""
	if len(items) > 0 {
		best = items[0].Name
	}
	return Report{Agent: "ara1844", Items: items, Best: best,
		Summary: fmt.Sprintf(summaryFmt, len(items), best)}
}

func printReport(r Report, title string) {
	fmt.Println(title)
	for _, it := range r.Items {
		fmt.Printf("- %-24s %5.1f  %-34s %s\n", it.Name, it.Score, it.Main, it.Detail)
		for _, n := range it.Notes {
			fmt.Printf("    ! %s\n", n)
		}
	}
	fmt.Println(r.Summary)
}

var _ = strings.TrimSpace
