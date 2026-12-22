package judge

import (
	"slices"
	"strings"
	"testing"
)

// reply builds a judge reply with the given completeness verdict and every
// other criterion passing.
func reply(completeness string) string {
	return `{"faithfulness":{"reason":"same meaning as w1-002","verdict":"pass"},
"unsupported":{"reason":"nothing beyond the sources","verdict":"pass"},
"completeness":{"reason":"see question type","verdict":"` + completeness + `"},
"language":{"reason":"natural Kreyòl","verdict":"pass"},
"tone":{"reason":"plain storyteller voice","verdict":"pass"}}`
}

func TestParse(t *testing.T) {
	tests := []struct {
		name         string
		content      string
		questionType string
		wantVerdicts []string // in Criteria() order; nil when an error is expected
		wantErr      string   // substring of the error; "" for no error
	}{
		{
			name:         "all pass, completeness na for a non-person question",
			content:      reply("na"),
			wantVerdicts: []string{"pass", "pass", "na", "pass", "pass"},
		},
		{
			name:         "person question with completeness fail",
			content:      reply("fail"),
			questionType: PersonQuestion,
			wantVerdicts: []string{"pass", "pass", "fail", "pass", "pass"},
		},
		{
			name:         "json fence",
			content:      "```json\n" + reply("na") + "\n```",
			wantVerdicts: []string{"pass", "pass", "na", "pass", "pass"},
		},
		{
			name:         "bare fence and surrounding whitespace",
			content:      "\n```\n" + reply("na") + "\n```\n",
			wantVerdicts: []string{"pass", "pass", "na", "pass", "pass"},
		},
		{
			name:         "criteria in another order are still read",
			content:      `{"tone":{"reason":"r","verdict":"pass"},"language":{"reason":"r","verdict":"fail"},"completeness":{"reason":"r","verdict":"na"},"unsupported":{"reason":"r","verdict":"pass"},"faithfulness":{"reason":"r","verdict":"fail"}}`,
			wantVerdicts: []string{"fail", "pass", "na", "fail", "pass"},
		},
		{
			name:    "prose before the JSON",
			content: "Here is my verdict:\n" + reply("na"),
			wantErr: "parse judge reply",
		},
		{
			name:    "prose after the JSON",
			content: reply("na") + "\nHope this helps.",
			wantErr: "text after the JSON object",
		},
		{
			name:    "two objects",
			content: reply("na") + reply("na"),
			wantErr: "text after the JSON object",
		},
		{
			name:    "missing criterion",
			content: `{"faithfulness":{"reason":"r","verdict":"pass"},"unsupported":{"reason":"r","verdict":"pass"},"completeness":{"reason":"r","verdict":"na"},"language":{"reason":"r","verdict":"pass"}}`,
			wantErr: `missing "tone"`,
		},
		{
			name:    "null criterion counts as missing",
			content: strings.Replace(reply("na"), `{"reason":"plain storyteller voice","verdict":"pass"}`, "null", 1),
			wantErr: `missing "tone"`,
		},
		{
			name:    "unknown top-level field",
			content: strings.Replace(reply("na"), `{"faithfulness"`, `{"overall":"pass","faithfulness"`, 1),
			wantErr: `unknown field "overall"`,
		},
		{
			name:    "unknown field inside a criterion",
			content: strings.Replace(reply("na"), `"verdict":"pass"}`, `"verdict":"pass","score":5}`, 1),
			wantErr: `unknown field "score"`,
		},
		{
			name:    "empty reason",
			content: strings.Replace(reply("na"), `"natural Kreyòl"`, `"  "`, 1),
			wantErr: "language: empty reason",
		},
		{
			name:    "verdict outside pass and fail",
			content: strings.Replace(reply("na"), `"same meaning as w1-002","verdict":"pass"`, `"same meaning as w1-002","verdict":"partial"`, 1),
			wantErr: `faithfulness: verdict "partial"`,
		},
		{
			name:    "verdicts are lowercase only",
			content: strings.Replace(reply("na"), `"natural Kreyòl","verdict":"pass"`, `"natural Kreyòl","verdict":"PASS"`, 1),
			wantErr: `language: verdict "PASS"`,
		},
		{
			name:    "na on a criterion other than completeness",
			content: strings.Replace(reply("na"), `"plain storyteller voice","verdict":"pass"`, `"plain storyteller voice","verdict":"na"`, 1),
			wantErr: `tone: "na" is only allowed for completeness`,
		},
		{
			name:    "completeness graded on a non-person question",
			content: reply("pass"),
			wantErr: `completeness: got "pass", want "na"`,
		},
		{
			name:         "completeness na on a person question",
			content:      reply("na"),
			questionType: PersonQuestion,
			wantErr:      `completeness: got "na", want "pass" or "fail"`,
		},
		{
			name:    "empty reply",
			content: "",
			wantErr: "parse judge reply",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := Parse(tt.content, tt.questionType)
			if tt.wantErr != "" {
				if err == nil || !strings.Contains(err.Error(), tt.wantErr) {
					t.Fatalf("Parse() error = %v, want it to contain %q", err, tt.wantErr)
				}
				return
			}
			if err != nil {
				t.Fatalf("Parse() unexpected error: %v", err)
			}

			var names, verdicts []string
			for _, c := range got.Criteria {
				names = append(names, c.Name)
				verdicts = append(verdicts, c.Verdict)
				if c.Reason == "" {
					t.Errorf("%s: empty reason", c.Name)
				}
			}
			if !slices.Equal(names, Criteria()) {
				t.Errorf("names = %v, want %v", names, Criteria())
			}
			if !slices.Equal(verdicts, tt.wantVerdicts) {
				t.Errorf("verdicts = %v, want %v", verdicts, tt.wantVerdicts)
			}
		})
	}
}

func TestResultFailed(t *testing.T) {
	r := Result{Criteria: []Criterion{
		{Name: Faithfulness, Verdict: Fail, Reason: "reverses the source"},
		{Name: Unsupported, Verdict: Pass, Reason: "r"},
		{Name: Completeness, Verdict: NA, Reason: "r"},
		{Name: Tone, Verdict: Fail, Reason: "invented feelings"},
	}}
	var names []string
	for _, c := range r.Failed() {
		names = append(names, c.Name)
	}
	if want := []string{Faithfulness, Tone}; !slices.Equal(names, want) {
		t.Errorf("Failed() = %v, want %v", names, want)
	}
	if got := (Result{}).Failed(); got != nil {
		t.Errorf("Failed() of empty result = %v, want nil", got)
	}
}

func TestStripFence(t *testing.T) {
	tests := []struct {
		name, in, want string
	}{
		{"no fence", `{"a":1}`, `{"a":1}`},
		{"json fence", "```json\n{\"a\":1}\n```", `{"a":1}`},
		{"bare fence", "```\n{\"a\":1}\n```", `{"a":1}`},
		{"fence not ending its line is left alone", "```json {\"a\":1}```", "```json {\"a\":1}```"},
		{"only backticks", "``````", "``````"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := stripFence(tt.in); got != tt.want {
				t.Errorf("stripFence(%q) = %q, want %q", tt.in, got, tt.want)
			}
		})
	}
}
