package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"regexp"
	"strings"
	"testing"
)

func TestDemoRanked(t *testing.T) {
	r, err := DemoReport()
	if err != nil {
		t.Fatal(err)
	}
	if len(r.Items) != 5 || r.Best != r.Items[0].Name {
		t.Fatalf("demo shape: %+v", r)
	}
	for i, it := range r.Items {
		if it.Score < 0 || it.Score > 100 {
			t.Fatalf("score out of range: %+v", it)
		}
		if i > 0 && r.Items[i-1].Score < it.Score {
			t.Fatal("items not sorted by score desc")
		}
	}
}
func TestSleepWindowMath(t *testing.T) {
	r, err := Analyze([]Route{{Name: "T", From: "A", To: "B", Depart: "21:40", Arrive: "07:15", Berth: "sleeper", Price: 89, BorderStops: 1, WakeUps: 1}})
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(r.Items[0].Main, "9.6 h") || !strings.Contains(r.Items[0].Main, "sleep 8.4 h") {
		t.Fatalf("unexpected main: %s", r.Items[0].Main)
	}
}
func TestBadBerthAndTime(t *testing.T) {
	if _, err := Analyze([]Route{{Name: "T", Depart: "21:40", Arrive: "07:15", Berth: "hammock"}}); err == nil {
		t.Fatal("unknown berth must error")
	}
	if _, err := Analyze([]Route{{Name: "T", Depart: "25:00", Arrive: "07:15", Berth: "seat"}}); err == nil {
		t.Fatal("bad time must error")
	}
}

func TestInvalidInput(t *testing.T) {
	if _, err := ParseInput([]byte(`{"routes":[]}`)); err == nil {
		t.Fatal("empty input must error")
	}
	if _, err := ParseInput([]byte(`not json`)); err == nil {
		t.Fatal("bad json must error")
	}
}
func TestChartDeterministic(t *testing.T) {
	r, _ := DemoReport()
	a, b := ChartSVG(r), ChartSVG(r)
	if a != b || !strings.Contains(a, r.Items[0].Name) || !strings.Contains(a, "#a78bfa") {
		t.Fatal("chart not deterministic or missing content")
	}
}
func TestHealthAndPage(t *testing.T) {
	rec := httptest.NewRecorder()
	handler().ServeHTTP(rec, httptest.NewRequest("GET", "/api/health", nil))
	var h map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &h); err != nil || h["ok"] != true || h["agente"] != "ara1844" {
		t.Fatalf("health: %s", rec.Body.String())
	}
	rec = httptest.NewRecorder()
	handler().ServeHTTP(rec, httptest.NewRequest("GET", "/", nil))
	body := rec.Body.String()
	for _, s := range []string{`data-lang="en"`, `data-lang="pt"`, `data-lang="es"`, "localStorage", "ara1844-lang"} {
		if !strings.Contains(body, s) {
			t.Fatalf("page missing %s", s)
		}
	}
}
func TestI18nKeysEqual(t *testing.T) {
	m := regexp.MustCompile(`const I18N=(\{.*?\});`).FindStringSubmatch(pageHTML)
	if m == nil {
		t.Fatal("I18N dictionary not found")
	}
	var dict map[string]map[string]string
	if err := json.Unmarshal([]byte(m[1]), &dict); err != nil {
		t.Fatal(err)
	}
	for _, lg := range []string{"en", "pt", "es"} {
		if len(dict[lg]) != len(dict["en"]) || len(dict[lg]) < 12 {
			t.Fatalf("i18n key mismatch for %s: %d vs %d", lg, len(dict[lg]), len(dict["en"]))
		}
		for k := range dict["en"] {
			if dict[lg][k] == "" {
				t.Fatalf("missing %s.%s", lg, k)
			}
		}
	}
}
func TestReadmesLinked(t *testing.T) {
	for _, f := range []string{"README.md", "README.pt-BR.md", "README.es.md"} {
		raw, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		for _, link := range []string{"README.md", "README.pt-BR.md", "README.es.md", "assets/demo.gif", "assets/print.png", "assets/grafico.svg"} {
			if !strings.Contains(string(raw), link) {
				t.Fatalf("%s missing link %s", f, link)
			}
		}
	}
}
func TestPostEndpoint(t *testing.T) {
	rec := httptest.NewRecorder()
	req := httptest.NewRequest("POST", "/api/plan", strings.NewReader(`{"routes":[{"name":"T","from":"A","to":"B","depart":"21:40","arrive":"07:15","berth":"sleeper","price":89,"borderStops":1,"wakeUps":1}]}`))
	handler().ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("POST status %d: %s", rec.Code, rec.Body.String())
	}
}
