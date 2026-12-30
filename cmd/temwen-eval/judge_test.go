package main

import (
	"slices"
	"strings"
	"testing"

	"github.com/claytonseraphin/temwen/internal/config"
	"github.com/claytonseraphin/temwen/internal/evals"
	"github.com/claytonseraphin/temwen/internal/judge"
	"github.com/claytonseraphin/temwen/internal/sources"
)

func TestJudgeInput(t *testing.T) {
	srcs := map[string]sources.Source{
		"w1-001": {ID: "w1-001", Text: "one"},
		"w1-002": {ID: "w1-002", Text: "two"},
	}
	c := evals.Case{
		CaseID:           "w1-0001",
		Lang:             "ht",
		Question:         "Ki moun ki te Tousen Louvèti?",
		QuestionType:     judge.PersonQuestion,
		SourceIDs:        []string{"w1-002", "w1-001"},
		ReferenceAnswers: []string{"ref"},
	}

	in, err := judgeInput(c, srcs, "spoken")
	if err != nil {
		t.Fatalf("judgeInput returned an error: %v", err)
	}
	var ids []string
	for _, s := range in.Sources {
		ids = append(ids, s.ID)
	}
	if want := []string{"w1-002", "w1-001"}; !slices.Equal(ids, want) {
		t.Errorf("source order = %v, want %v (the case's order)", ids, want)
	}
	if in.Lang != "ht" || in.Question != c.Question || in.QuestionType != "person" || in.Answer != "spoken" {
		t.Errorf("input = %+v, fields not copied from the case", in)
	}
	if !slices.Equal(in.ReferenceAnswers, []string{"ref"}) {
		t.Errorf("ReferenceAnswers = %v, want [ref]", in.ReferenceAnswers)
	}

	c.SourceIDs = []string{"w1-009"}
	if _, err := judgeInput(c, srcs, "spoken"); err == nil || !strings.Contains(err.Error(), `case w1-0001: unknown source "w1-009"`) {
		t.Errorf("unknown source: error = %v", err)
	}
}

func TestJudgeLines(t *testing.T) {
	criteria := func(verdicts ...string) judge.Result {
		var r judge.Result
		for i, name := range judge.Criteria() {
			r.Criteria = append(r.Criteria, judge.Criterion{Name: name, Verdict: verdicts[i], Reason: name + " reason"})
		}
		return r
	}

	tests := []struct {
		name string
		rec  judge.Record
		want string
	}{
		{
			name: "judge error",
			rec:  judge.Record{Error: `parse judge reply: missing "tone"`},
			want: "  ~ judge: ERROR — parse judge reply: missing \"tone\"\n",
		},
		{
			name: "all pass, person question",
			rec:  judge.Record{Result: criteria("pass", "pass", "pass", "pass", "pass")},
			want: "  ~ judge: all pass\n",
		},
		{
			name: "all pass, completeness not graded",
			rec:  judge.Record{Result: criteria("pass", "pass", "na", "pass", "pass")},
			want: "  ~ judge: all pass (completeness n/a)\n",
		},
		{
			name: "one line per failed criterion, in report order",
			rec:  judge.Record{Result: criteria("fail", "pass", "na", "pass", "fail")},
			want: "  ~ judge: faithfulness FAIL — faithfulness reason\n  ~ judge: tone FAIL — tone reason\n",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := judgeLines(tt.rec); got != tt.want {
				t.Errorf("judgeLines() = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestNewJudge(t *testing.T) {
	models := map[string]config.Model{
		"local":  {ID: "local", Provider: "openai-compatible", URL: "http://localhost:8080"},
		"claude": {ID: "claude", Provider: "anthropic", Model: "claude-opus-5-5", APIKeyEnv: "TEMWEN_TEST_JUDGE_KEY"},
	}

	t.Run("not configured", func(t *testing.T) {
		_, err := newJudge(&config.Registry{Models: models}, config.Witness{})
		if err == nil || !strings.Contains(err.Error(), errNoJudge) {
			t.Fatalf("error = %v, want %q", err, errNoJudge)
		}
	})

	t.Run("configured", func(t *testing.T) {
		reg := &config.Registry{Models: models, JudgeModel: "local"}
		w := config.Witness{ID: "w1", JudgePromptText: "P", JudgePromptVersion: "judge@abc"}
		j, err := newJudge(reg, w)
		if err != nil {
			t.Fatalf("newJudge returned an error: %v", err)
		}
		if j.ModelID != "local" || j.Prompt != "P" || j.PromptVersion != "judge@abc" || j.Client == nil {
			t.Errorf("judge = %+v, not built from the registry and the witness", j)
		}
	})

	t.Run("missing API key fails before any call", func(t *testing.T) {
		t.Setenv("TEMWEN_TEST_JUDGE_KEY", "")
		_, err := newJudge(&config.Registry{Models: models, JudgeModel: "claude"}, config.Witness{})
		if err == nil || !strings.Contains(err.Error(), "create judge client") {
			t.Fatalf("error = %v, want a judge client error", err)
		}
	})
}
