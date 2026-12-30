package main

import (
	"strings"
	"testing"

	"github.com/claytonseraphin/temwen/internal/config"
	"github.com/claytonseraphin/temwen/internal/witness"
)

func TestRoutedReply(t *testing.T) {
	h := config.Handoff{
		Direction: config.Later,
		Era:       "1804-1915",
		Lines:     config.HandoffLines{HT: "Liy ht.", FR: "Ligne fr.", EN: "English line."},
	}

	reply, err := routedReply("w1", "w2", h, "fr")
	if err != nil {
		t.Fatalf("routedReply returned an error: %v", err)
	}
	if want := "Ligne fr.\nHANDOFF: 1804-1915\nSOURCES: none"; reply.Content != want {
		t.Errorf("Content = %q, want %q", reply.Content, want)
	}
	if reply.FinishReason != "stop" || reply.OutputTokens != 0 || reply.Latency != 0 {
		t.Errorf("reply = %+v, want finish reason stop, 0 tokens, 0 latency", reply)
	}

	// The answer must parse the same way a model's handoff does.
	a := witness.ParseAnswer(reply.Content)
	if a.Spoken != "Ligne fr." || a.Handoff != "1804-1915" || !a.HasSourcesLine || len(a.Cited) != 0 {
		t.Errorf("parsed answer = %+v, want spoken line, handoff 1804-1915, a SOURCES line and no citations", a)
	}

	_, err = routedReply("w1", "w2", h, "es")
	if err == nil || !strings.Contains(err.Error(), `witness w1: handoff w2: no line for lang "es"`) {
		t.Errorf("expected a missing-line error, got %v", err)
	}
}

// TestRoutedReplyRegistry routes with the real registry: w1's forward
// handoff is unchanged by the move to keyed handoffs, and w2 routes both ways,
// including to w3, which has no witness yet.
func TestRoutedReplyRegistry(t *testing.T) {
	reg, err := config.Load("../../config/registry.yaml")
	if err != nil {
		t.Fatalf("load registry: %v", err)
	}

	tests := []struct {
		witness, question, lang, want string
	}{
		{"w1", "Poukisa Lafrans te fòse Ayiti peye yon dèt an 1825?", "ht",
			"Pou sa ki te pase apre endepandans peyi a, pwochen temwen an ka ranseye w sou sa.\nHANDOFF: 1804-1915\nSOURCES: none"},
		{"w2", "Kisa ki te pase an 1791?", "ht",
			"Pou sa ki te pase anvan endepandans lan, temwen anvan an ka ranseye w sou sa.\nHANDOFF: to-1804\nSOURCES: none"},
		{"w2", "What happened in 1920?", "en",
			"For what happened after the American occupation began, the next witness can tell you about it.\nHANDOFF: 1915-1986\nSOURCES: none"},
	}
	for _, tt := range tests {
		t.Run(tt.witness+" "+tt.question, func(t *testing.T) {
			w := reg.Witnesses[tt.witness]
			target, h, ok := witness.RouteByYear(tt.question, w)
			if !ok {
				t.Fatal("not routed")
			}
			reply, err := routedReply(w.ID, target, h, tt.lang)
			if err != nil {
				t.Fatal(err)
			}
			if reply.Content != tt.want {
				t.Errorf("Content =\n%s\nwant\n%s", reply.Content, tt.want)
			}
		})
	}

	if _, _, ok := witness.RouteByYear("Poukisa Lafrans te fòse Ayiti peye yon dèt an 1825?", reg.Witnesses["w2"]); ok {
		t.Error("w2 routed 1825, which is inside its era")
	}
}
