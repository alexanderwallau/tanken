package main

import (
	"io"
	"strings"
	"testing"
	"time"
)

// Trimmed from a real result page.
const page = `
<a href="/tankstelle_details/1024" onmouseover="x()">
  <div class="no-price-text price text-color-ct-blue">-.--</div>
  <span class="price-changed">öffnet<br></span>
  <span class="fuel-station-location-name">ED</span>
</a>
<a href="/tankstelle_details/1503" onmouseover="x()">
  <div class="price-text price text-color-ct-blue">
      1.98<sup>9</sup>
  </div>
  <span class="fuel-station-location-name">A&amp;B&#27;[31m</span>
</a>
<a href="/tankstelle_details/478" onmouseover="x()">
  <div class="price-text price text-color-ct-blue">
      1.97<sup>9</sup>
  </div>
  <span class="price-changed">geändert<br></span>
  <span class="price-changed">Heute<br></span>
  <span class="price-changed">vor 3 Std.
  </span>
  <span class="fuel-station-location-name">SVG-Nordrhein eG</span>
  <div class="fuel-station-location-distance d-flex justify-content-end">
     <span>1.9 km</span>
  </div>
  <div class="fuel-station-location-street">Potsdamer Platz 7</div>
  <div class="fuel-station-location-city"> 53119 Bonn</div>
</a>`

func TestParseStations(t *testing.T) {
	got, err := parseStations(page)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 2 {
		t.Fatalf("want 2 open stations, got %+v", got)
	}
	s := got[0]
	if s.ID != "478" || s.Price != 1.979 || s.Name != "SVG-Nordrhein eG" || s.Street != "Potsdamer Platz 7" ||
		s.City != "53119 Bonn" || s.Distance != "1.9 km" || s.Changed != "Heute vor 3 Std." {
		t.Errorf("wrong station: %+v", s)
	}
	if got[1].Name != "A&B[31m" {
		t.Errorf("name not cleaned: %q", got[1].Name)
	}
	for _, bad := range []string{"", `<a href="/tankstelle_details/1">new layout</a>`} {
		if _, err := parseStations(bad); err == nil {
			t.Errorf("no error for %q", bad)
		}
	}
}

func TestGraph(t *testing.T) {
	from := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	to := from.Add(graphWidth * time.Hour)
	h := []point{{from, 1}, {from.Add(graphWidth / 2 * time.Hour).Add(time.Minute), 2}}
	g := graph(h, from, to, 1, 2)
	half := graphWidth / 2
	if want := strings.Repeat(" ", half) + strings.Repeat("█", graphWidth-half); g[0] != want {
		t.Errorf("top line %q, want %q", g[0], want)
	}
	if want := strings.Repeat("▁", half) + strings.Repeat("█", graphWidth-half); g[graphHeight-1] != want {
		t.Errorf("bottom line %q, want %q", g[graphHeight-1], want)
	}
}

func TestRender(t *testing.T) {
	from := time.Date(2026, 1, 1, 6, 0, 0, 0, time.UTC)
	s := []station{{Name: "A", History: []point{{from, 1.5}, {from.Add(12 * time.Hour), 2}}}, {Name: "B"}}
	plain := render(s, from, from.Add(24*time.Hour), 80, false)
	for _, want := range []string{"2.000┤", "1.750┤", "1.500┤", "06:00  18:00  06:00", "no price history"} {
		if !strings.Contains(plain, want) {
			t.Errorf("%q missing in\n%s", want, plain)
		}
	}
	if strings.Contains(plain, "\x1b") {
		t.Error("escape sequences without color")
	}
	if week := render(s, from, from.AddDate(0, 0, 7), 80, false); !strings.Contains(week, "01.01  04.01  08.01") {
		t.Errorf("dates missing in\n%s", week)
	}
	if none := render(s[1:], from, from.Add(time.Hour), 80, true); strings.Contains(none, "Inf") || strings.Contains(none, "┤") {
		t.Errorf("axis without history in\n%s", none)
	}
}

func TestSetup(t *testing.T) {
	in := "\n53111 Bonn\nwater\n1\n3\n10\n" // empty location, bad fuel, bad radius get asked again
	got, err := setup(strings.NewReader(in), io.Discard, config{Fuel: "e10", Radius: 5})
	if err != nil {
		t.Fatal(err)
	}
	if want := (config{"53111 Bonn", "diesel", 10}); got != want {
		t.Errorf("got %+v, want %+v", got, want)
	}
	if _, err := setup(strings.NewReader("53111\n"), io.Discard, config{}); err == nil {
		t.Error("no error on early EOF")
	}
}
