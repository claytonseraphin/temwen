package jsonl

import (
	"strings"
	"testing"
)

type record struct {
	ID    string `json:"id"`
	Inner struct {
		N int `json:"n"`
	} `json:"inner"`
}

func TestDecode(t *testing.T) {
	tests := []struct {
		name    string
		line    string
		wantErr string
	}{
		{"valid", `{"id": "a", "inner": {"n": 1}}`, ""},
		{"unknown top-level field", `{"id": "a", "n": 1}`, `unknown field "n"`},
		{"unknown nested field", `{"id": "a", "inner": {"m": 1}}`, `unknown field "m"`},
		{"trailing comma", `{"id": "a"},`, "unexpected data after the JSON object"},
		{"two objects on one line", `{"id": "a"} {"id": "b"}`, "unexpected data after the JSON object"},
		{"not JSON", `id: a`, "invalid character"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var r record
			err := Decode([]byte(tt.line), &r)
			if tt.wantErr == "" {
				if err != nil {
					t.Fatalf("Decode returned an error: %v", err)
				}
				if r.ID != "a" || r.Inner.N != 1 {
					t.Errorf("decoded %+v, want id a and inner.n 1", r)
				}
				return
			}
			if err == nil || !strings.Contains(err.Error(), tt.wantErr) {
				t.Fatalf("expected an error containing %q, got %v", tt.wantErr, err)
			}
		})
	}
}
