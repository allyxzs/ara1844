package main

import (
	"encoding/json"
	"fmt"
	"math"
	"strconv"
	"strings"
)

const chartTitle = "Night-train comfort score"

type Route struct {
	Name        string  `json:"name"`
	From        string  `json:"from"`
	To          string  `json:"to"`
	Depart      string  `json:"depart"`
	Arrive      string  `json:"arrive"`
	Berth       string  `json:"berth"`
	Price       float64 `json:"price"`
	BorderStops int     `json:"borderStops"`
	WakeUps     int     `json:"wakeUps"`
}
type input struct {
	Routes []Route `json:"routes"`
}

func parseTime(s string) (float64, error) {
	p := strings.Split(s, ":")
	if len(p) != 2 {
		return 0, fmt.Errorf("time %q must be HH:MM", s)
	}
	h, err1 := strconv.Atoi(p[0])
	m, err2 := strconv.Atoi(p[1])
	if err1 != nil || err2 != nil || h < 0 || h > 23 || m < 0 || m > 59 {
		return 0, fmt.Errorf("time %q must be HH:MM", s)
	}
	return float64(h) + float64(m)/60, nil
}

var berthComfort = map[string]float64{"seat": 35, "couchette": 65, "sleeper": 85, "private": 100}

func Analyze(routes []Route) (Report, error) {
	if len(routes) == 0 {
		return Report{}, fmt.Errorf("at least one route is required")
	}
	items := make([]Item, 0, len(routes))
	for _, r := range routes {
		if strings.TrimSpace(r.Name) == "" {
			return Report{}, fmt.Errorf("route name is required")
		}
		comfort, ok := berthComfort[r.Berth]
		if !ok {
			return Report{}, fmt.Errorf("%s: berth must be seat|couchette|sleeper|private", r.Name)
		}
		if r.Price < 0 || r.BorderStops < 0 || r.WakeUps < 0 {
			return Report{}, fmt.Errorf("%s: price/borderStops/wakeUps must be >= 0", r.Name)
		}
		dep, err := parseTime(r.Depart)
		if err != nil {
			return Report{}, fmt.Errorf("%s: %w", r.Name, err)
		}
		arr, err := parseTime(r.Arrive)
		if err != nil {
			return Report{}, fmt.Errorf("%s: %w", r.Name, err)
		}
		dur := arr - dep
		if dur <= 0 {
			dur += 24
		}
		sleep := math.Max(0, dur-1.2) // settling in + waking before arrival
		morning := 0.0
		switch {
		case arr >= 6 && arr <= 9.5:
			morning = 15
		case (arr >= 5 && arr < 6) || (arr > 9.5 && arr <= 10.5):
			morning = 8
		}
		score := comfort*0.45 + math.Min(sleep, 9)/9*35 + morning -
			float64(r.BorderStops)*4 - float64(r.WakeUps)*3 - math.Min(r.Price/20, 10)
		notes := []string{}
		if arr < 6 {
			notes = append(notes, "arrives before 06:00 — plan where to wait or pay for late checkout")
		}
		if r.BorderStops >= 2 {
			notes = append(notes, "two or more border stops: keep documents at hand, sleep will break")
		}
		if sleep < 6 {
			notes = append(notes, "under 6 h of realistic sleep — a day train may serve you better")
		}
		if r.Berth == "seat" && dur > 7 {
			notes = append(notes, "a seat for over 7 h overnight is rough; couchette is the usual minimum")
		}
		items = append(items, Item{
			Name: r.Name, Tag: r.Berth, Score: score,
			Main:   fmt.Sprintf("%.1f h · sleep %.1f h · €%.0f", dur, sleep, r.Price),
			Detail: fmt.Sprintf("%s %s → %s %s · %d border stop(s) · %d wake-up(s)", r.From, r.Depart, r.To, r.Arrive, r.BorderStops, r.WakeUps),
			Notes:  notes,
		})
	}
	return finish(items, "%d night trains compared · best berth: %s"), nil
}

func ParseInput(raw []byte) (Report, error) {
	var in input
	if err := json.Unmarshal(raw, &in); err != nil {
		return Report{}, fmt.Errorf("invalid JSON: %w", err)
	}
	return Analyze(in.Routes)
}

func DemoReport() (Report, error) {
	return Analyze([]Route{
		{Name: "Aurora Sleeper", From: "Porto Alto", To: "Vale Claro", Depart: "21:40", Arrive: "07:15", Berth: "sleeper", Price: 89, BorderStops: 1, WakeUps: 1},
		{Name: "Moon Couchette", From: "Porto Alto", To: "Serra Azul", Depart: "22:05", Arrive: "06:40", Berth: "couchette", Price: 54, BorderStops: 0, WakeUps: 0},
		{Name: "Capital Express", From: "Rio Novo", To: "Vale Claro", Depart: "20:30", Arrive: "05:10", Berth: "private", Price: 149, BorderStops: 2, WakeUps: 2},
		{Name: "Budget Night Seat", From: "Rio Novo", To: "Serra Azul", Depart: "23:15", Arrive: "07:50", Berth: "seat", Price: 29, BorderStops: 0, WakeUps: 1},
		{Name: "Border Hopper", From: "Vale Claro", To: "Fronteira", Depart: "21:00", Arrive: "08:20", Berth: "couchette", Price: 61, BorderStops: 3, WakeUps: 3},
	})
}
