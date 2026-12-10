package glossary

import "testing"

func TestRender(t *testing.T) {
	tests := []struct {
		name    string
		entries []Entry
		want    string
	}{
		{
			name:    "empty list",
			entries: nil,
			want:    "",
		},
		{
			name:    "french only",
			entries: []Entry{{Kreyol: "Okap", French: "Cap-Français"}},
			want:    "Okap (Cap-Français)",
		},
		{
			name:    "english only",
			entries: []Entry{{Kreyol: "fèt esklav", English: "born into slavery"}},
			want:    "fèt esklav (born into slavery)",
		},
		{
			name:    "french and english",
			entries: []Entry{{Kreyol: "fèt esklav", French: "né esclave", English: "born into slavery"}},
			want:    "fèt esklav (né esclave / born into slavery)",
		},
		{
			name:    "no other forms: no empty parentheses",
			entries: []Entry{{Kreyol: "esklavaj"}},
			want:    "esklavaj",
		},
		{
			name: "several entries: commas between, none at the end",
			entries: []Entry{
				{Kreyol: "Tousen Louvèti", French: "Toussaint Louverture"},
				{Kreyol: "Okap", French: "Cap-Français"},
				{Kreyol: "esklavaj"},
			},
			want: "Tousen Louvèti (Toussaint Louverture), Okap (Cap-Français), esklavaj",
		},
		{
			name:    "aliases and type are not rendered",
			entries: []Entry{{Kreyol: "Okap", French: "Cap-Français", Type: "place", Aliases: []string{"Le Cap"}}},
			want:    "Okap (Cap-Français)",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := Render(tt.entries); got != tt.want {
				t.Errorf("Render() = %q\nwant         %q", got, tt.want)
			}
		})
	}
}
