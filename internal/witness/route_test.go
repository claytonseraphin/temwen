package witness

import (
	"testing"
	"time"

	"github.com/claytonseraphin/temwen/internal/config"
)

func TestRouteByYear(t *testing.T) {
	w1 := config.Witness{
		Era:       config.Era{End: config.Date{Time: time.Date(1804, 1, 1, 0, 0, 0, 0, time.UTC)}},
		HandoffTo: []string{"w2"},
	}
	noEnd := config.Witness{HandoffTo: []string{"w2"}}
	noTarget := config.Witness{Era: w1.Era}

	tests := []struct {
		name     string
		question string
		w        config.Witness
		want     bool
	}{
		{"after the era", "Poukisa Lafrans te fòse Ayiti peye yon dèt an 1825?", w1, true},
		{"inside the era", "Konbyen esklav ki te genyen nan Sen Domeng an 1789?", w1, false},
		{"last year of the era", "Kisa ki te pase an 1803?", w1, false},
		{"era end is exclusive", "Kisa ki te pase an 1804?", w1, true},
		{"no year", "Kisa Desalin te fè apre li te pwoklame endepandans lan?", w1, false},
		{"one year in, one after", "Kisa ki te chanje ant 1791 ak 1825?", w1, true},
		{"year next to punctuation", "En 1825, que s'est-il passé ?", w1, true},
		{"part of a longer number", "Code 18250", w1, false},
		{"above the year range", "An 2100", w1, false},
		{"no era end", "Kisa ki te pase an 1825?", noEnd, false},
		{"nowhere to hand off", "Kisa ki te pase an 1825?", noTarget, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := RouteByYear(tt.question, tt.w); got != tt.want {
				t.Errorf("RouteByYear(%q) = %v, want %v", tt.question, got, tt.want)
			}
		})
	}
}
