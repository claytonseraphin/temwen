package witness

import (
	"testing"
	"time"

	"github.com/claytonseraphin/temwen/internal/config"
)

func TestRouteByYear(t *testing.T) {
	date := func(y, m, d int) config.Date {
		return config.Date{Time: time.Date(y, time.Month(m), d, 0, 0, 0, 0, time.UTC)}
	}
	lines := func(s string) config.HandoffLines {
		return config.HandoffLines{HT: s + " ht", FR: s + " fr", EN: s + " en"}
	}
	toW1 := config.Handoff{Direction: config.Earlier, Era: "to-1804", Lines: lines("w1")}
	toW2 := config.Handoff{Direction: config.Later, Era: "1804-1915", Lines: lines("w2")}
	toW3 := config.Handoff{Direction: config.Later, Era: "1915-1986", Lines: lines("w3")}

	w1 := config.Witness{
		Era:     config.Era{End: date(1804, 1, 1)},
		Handoff: map[string]config.Handoff{"w2": toW2},
	}
	w2 := config.Witness{
		Era:     config.Era{Start: date(1804, 1, 1), End: date(1915, 7, 28)},
		Handoff: map[string]config.Handoff{"w1": toW1, "w3": toW3},
	}
	noEnd := config.Witness{Handoff: map[string]config.Handoff{"w2": toW2}}
	noTarget := config.Witness{Era: w1.Era}
	w2NoEarlier := config.Witness{Era: w2.Era, Handoff: map[string]config.Handoff{"w3": toW3}}

	tests := []struct {
		name       string
		question   string
		w          config.Witness
		wantTarget string // "" means not routed
		wantEra    string
	}{
		// w1 (forward only), as before the change.
		{"w1: after the era", "Poukisa Lafrans te fòse Ayiti peye yon dèt an 1825?", w1, "w2", "1804-1915"},
		{"w1: inside the era", "Konbyen esklav ki te genyen nan Sen Domeng an 1789?", w1, "", ""},
		{"w1: last year of the era", "Kisa ki te pase an 1803?", w1, "", ""},
		{"w1: era end is exclusive", "Kisa ki te pase an 1804?", w1, "w2", "1804-1915"},
		{"w1: no year", "Kisa Desalin te fè apre li te pwoklame endepandans lan?", w1, "", ""},
		{"w1: year next to punctuation", "En 1825, que s'est-il passé ?", w1, "w2", "1804-1915"},
		{"w1: part of a longer number", "Code 18250", w1, "", ""},
		{"w1: above the year range", "An 2100", w1, "", ""},
		{"w1: no era end", "Kisa ki te pase an 1825?", noEnd, "", ""},
		{"w1: nowhere to hand off", "Kisa ki te pase an 1825?", noTarget, "", ""},
		// An in-era year wins: a question spanning two eras is answered.
		{"w1: one year in, one after", "Kisa ki te chanje ant 1791 ak 1825?", w1, "", ""},
		{"w1: in-era year after an outside one", "Ant 1825 ak 1791?", w1, "", ""},

		// w2, both directions.
		{"w2: before the era", "Kisa ki te pase nan Bwa Kayiman an 1791?", w2, "w1", "to-1804"},
		{"w2: after the era, target not built yet", "Kisa ki te pase an 1920?", w2, "w3", "1915-1986"},
		{"w2: inside the era", "Poukisa Lafrans te fòse Ayiti peye yon dèt an 1825?", w2, "", ""},
		{"w2: first year of the era", "Kisa ki te pase an 1804?", w2, "", ""},
		{"w2: last year before the era", "Kisa ki te pase an 1803?", w2, "w1", "to-1804"},
		{"w2: year of the era end routes", "Kisa ki te pase an 1915?", w2, "w3", "1915-1986"},
		{"w2: spans its own era", "Ant 1791 ak 1825?", w2, "", ""},
		{"w2: before and after, first year picks", "Ant 1791 ak 1920?", w2, "w1", "to-1804"},
		{"w2: no earlier handoff", "An 1791?", w2NoEarlier, "", ""},
		{"w2: no earlier handoff, later year routes", "An 1791 ak 1920?", w2NoEarlier, "w3", "1915-1986"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			target, h, ok := RouteByYear(tt.question, tt.w)
			if ok != (tt.wantTarget != "") || target != tt.wantTarget || h.Era != tt.wantEra {
				t.Fatalf("RouteByYear(%q) = (%q, era %q, %v), want (%q, era %q)",
					tt.question, target, h.Era, ok, tt.wantTarget, tt.wantEra)
			}
			if ok {
				if line, _ := h.Lines.For("ht"); line != tt.wantTarget+" ht" {
					t.Errorf("ht line = %q, want %q", line, tt.wantTarget+" ht")
				}
			}
		})
	}
}
