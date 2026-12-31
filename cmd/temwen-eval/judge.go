package main

import (
	"errors"
	"fmt"
	"strings"

	"github.com/claytonseraphin/temwen/internal/config"
	"github.com/claytonseraphin/temwen/internal/evals"
	"github.com/claytonseraphin/temwen/internal/judge"
	"github.com/claytonseraphin/temwen/internal/llm"
	"github.com/claytonseraphin/temwen/internal/sources"
)

// errNoJudge explains what the registry needs before -judge can be used.
const errNoJudge = "-judge needs judge_model and judge_prompt in the registry"

// newJudge builds the judge configured in the registry, with the judge prompt
// rendered for witness w (its glossary). Like the witness client, it reads
// the API key here, so a missing key fails before any call.
func newJudge(reg *config.Registry, w config.Witness) (*judge.Judge, error) {
	client, modelID, err := newJudgeClient(reg)
	if err != nil {
		return nil, err
	}
	return judgeFor(client, modelID, w), nil
}

// newJudgeClient builds the client of the registry's judge model and returns
// it with the model's ID.
func newJudgeClient(reg *config.Registry) (llm.ChatModel, string, error) {
	if reg.JudgeModel == "" {
		return nil, "", errors.New(errNoJudge)
	}
	model := reg.Models[reg.JudgeModel] // Load checked that it exists
	client, err := llm.New(model)
	if err != nil {
		return nil, "", fmt.Errorf("create judge client: %w", err)
	}
	return client, model.ID, nil
}

// judgeFor returns a judge on client with the judge prompt the registry
// rendered for witness w: its glossary entries and the Kreyòl rules.
func judgeFor(client llm.ChatModel, modelID string, w config.Witness) *judge.Judge {
	return &judge.Judge{
		Client:        client,
		ModelID:       modelID,
		Prompt:        w.JudgePromptText,
		PromptVersion: w.JudgePromptVersion,
	}
}

// judgeInput builds what the judge sees for case c: the same sources the
// witness was given, in the same order, and the raw spoken answer.
func judgeInput(c evals.Case, srcs map[string]sources.Source, spoken string) (judge.Input, error) {
	provided := make([]sources.Source, 0, len(c.SourceIDs))
	for _, id := range c.SourceIDs {
		s, ok := srcs[id]
		if !ok {
			return judge.Input{}, fmt.Errorf("case %s: unknown source %q", c.CaseID, id)
		}
		provided = append(provided, s)
	}
	return judge.Input{
		Lang:             c.Lang,
		Question:         c.Question,
		QuestionType:     c.QuestionType,
		Sources:          provided,
		ReferenceAnswers: c.ReferenceAnswers,
		Answer:           spoken,
	}, nil
}

// judgeLines formats what a case's report shows for the judge: one line per
// failed criterion, one line when all pass, or one line for a judge error.
//
//	~ judge: faithfulness FAIL — "fèt esklav" reverses w1-002
//	~ judge: all pass (completeness n/a)
//	~ judge: ERROR — parse judge reply: missing "tone"
func judgeLines(rec judge.Record) string {
	if rec.Error != "" {
		return fmt.Sprintf("  ~ judge: ERROR — %s\n", rec.Error)
	}

	failed := rec.Failed()
	if len(failed) == 0 {
		var na []string
		for _, c := range rec.Criteria {
			if c.Verdict == judge.NA {
				na = append(na, c.Name)
			}
		}
		if len(na) == 0 {
			return "  ~ judge: all pass\n"
		}
		return fmt.Sprintf("  ~ judge: all pass (%s n/a)\n", strings.Join(na, ", "))
	}

	var b strings.Builder
	for _, c := range failed {
		fmt.Fprintf(&b, "  ~ judge: %s FAIL — %s\n", c.Name, c.Reason)
	}
	return b.String()
}
