package kreyolrules

import (
	"reflect"
	"strings"
	"testing"
)

const yearRule = `{"avoid_regex": "\\bnan (1[0-9]{3})\\b", "prefer": ["an $1"], "display": "Write \"an 1801\", not \"nan 1801\"", "auto_fix": true}`

func loadRules(t *testing.T, content string) []Rule {
	t.Helper()
	rules, err := Load(writeRules(t, content))
	if err != nil {
		t.Fatalf("Load returned an error: %v", err)
	}
	return rules
}

func TestRegexRule(t *testing.T) {
	rules := loadRules(t, yearRule)

	tests := []struct {
		name        string
		text        string
		want        string
		wantFound   []string
		wantApplied []string
	}{
		{"year kept", "Li te gouvène nan 1801.", "Li te gouvène an 1801.", []string{"nan 1801"}, []string{"nan 1801→an 1801"}},
		{"capital kept", "Nan 1794, li rejwenn yo.", "An 1794, li rejwenn yo.", []string{"Nan 1794"}, []string{"Nan 1794→An 1794"}},
		{"decade is untouched", "Nan ane 1770 yo, li te lib.", "Nan ane 1770 yo, li te lib.", nil, nil},
		{"each distinct match listed once", "nan 1801, nan 1802, nan 1801", "an 1801, an 1802, an 1801", []string{"nan 1801", "nan 1802"}, []string{"nan 1801→an 1801", "nan 1802→an 1802"}},
		{"accented letter before is part of the word", "ènan 1801", "ènan 1801", nil, nil},
		{"accented letter after is part of the word", "nan 1801è", "nan 1801è", nil, nil},
		{"empty text", "", "", nil, nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, applied := ApplyAutoFix(tt.text, rules)
			if got != tt.want || !reflect.DeepEqual(applied, tt.wantApplied) {
				t.Errorf("ApplyAutoFix() = %q, %q; want %q, %q", got, applied, tt.want, tt.wantApplied)
			}
			if found := rules[0].FindRegex(tt.text); !reflect.DeepEqual(found, tt.wantFound) {
				t.Errorf("FindRegex() = %q, want %q", found, tt.wantFound)
			}
		})
	}
}

func TestRegexRuleWithoutAutoFix(t *testing.T) {
	rules := loadRules(t, strings.Replace(yearRule, `"auto_fix": true`, `"auto_fix": false`, 1))
	if got, applied := ApplyAutoFix("nan 1801", rules); got != "nan 1801" || applied != nil {
		t.Errorf("ApplyAutoFix() = %q, %q; want the text unchanged", got, applied)
	}
}

func TestRenderRegexRule(t *testing.T) {
	const want = `Write "an 1801", not "nan 1801".`
	withPeriod := strings.Replace(yearRule, `nan 1801\""`, `nan 1801\"."`, 1)
	for _, rule := range []string{yearRule, withPeriod} {
		if got := Render(loadRules(t, rule)); got != want {
			t.Errorf("Render() = %q, want %q", got, want)
		}
	}
}

func TestLoadRegexErrors(t *testing.T) {
	const valid = `{"avoid": "Angle", "prefer": ["Anglè"]}` + "\n"

	tests := []struct {
		name    string
		rule    string
		wantErr string
	}{
		{"invalid regex", `{"avoid_regex": "nan (1", "prefer": ["an"], "display": "d"}`, "line 2: invalid avoid_regex"},
		{"both avoid and avoid_regex", `{"avoid": "a", "avoid_regex": "b", "prefer": ["c"], "display": "d"}`, "line 2: avoid and avoid_regex cannot both be set"},
		{"missing display", `{"avoid_regex": "a", "prefer": ["b"]}`, "line 2: display is required with avoid_regex"},
		{"display on a literal rule", `{"avoid": "a", "prefer": ["b"], "display": "d"}`, "line 2: display is only for avoid_regex rules"},
		{"missing prefer", `{"avoid_regex": "a", "display": "d"}`, "line 2: avoid_regex and prefer are required"},
		{"unknown group number", `{"avoid_regex": "nan (1801)", "prefer": ["an $2"], "display": "d"}`, `line 2: prefer uses group "2"`},
		{"letters stuck to a group number", `{"avoid_regex": "(1801) la", "prefer": ["$1an"], "display": "d"}`, `line 2: prefer uses group "1an"`},
		{"duplicate", yearRule + "\n" + yearRule, "line 3: duplicate avoid_regex"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := Load(writeRules(t, valid+tt.rule))
			if err == nil || !strings.Contains(err.Error(), tt.wantErr) {
				t.Fatalf("expected an error containing %q, got %v", tt.wantErr, err)
			}
		})
	}
}
