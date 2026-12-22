package judge

import (
	"slices"
	"strings"
	"testing"

	"github.com/claytonseraphin/temwen/internal/sources"
)

func TestUserMessageFull(t *testing.T) {
	in := Input{
		Lang:         "ht",
		Question:     "Ki moun ki te Tousen Louvèti?",
		QuestionType: PersonQuestion,
		Sources: []sources.Source{
			{ID: "w1-002", Title: "Constitution 1801", Date: "1801-07-08", Type: "primary", Text: "Art. 3. Il ne peut exister d'esclaves."},
			{ID: "w1-001", Title: "Camp Turel", Date: "1793-08-29", Type: "primary", Text: "Frères et amis."},
		},
		ReferenceAnswers: []string{"Tousen te fèt esklav."},
		Answer:           "Tousen te fèt lib.",
	}

	want := `LANGUAGE: ht
QUESTION TYPE: person
QUESTION: Ki moun ki te Tousen Louvèti?

SOURCES:
<source id="w1-002" title="Constitution 1801" date="1801-07-08" type="primary">
Art. 3. Il ne peut exister d'esclaves.
</source>

<source id="w1-001" title="Camp Turel" date="1793-08-29" type="primary">
Frères et amis.
</source>

REFERENCE ANSWERS (acceptable answers, not sources of facts):
<reference n="1">
Tousen te fèt esklav.
</reference>

ANSWER TO JUDGE:
<answer>
Tousen te fèt lib.
</answer>`

	if got := UserMessage(in); got != want {
		t.Errorf("UserMessage() =\n%s\n\nwant:\n%s", got, want)
	}
}

func TestUserMessageEmptyParts(t *testing.T) {
	got := UserMessage(Input{Lang: "fr", Question: "Q?", Answer: "R."})
	for _, want := range []string{
		"QUESTION TYPE: other (completeness must be \"na\")\n",
		"SOURCES: (none provided)\n",
		"REFERENCE ANSWERS: (none)\n",
		"<answer>\nR.\n</answer>",
	} {
		if !strings.Contains(got, want) {
			t.Errorf("UserMessage() missing %q in:\n%s", want, got)
		}
	}
}

func TestBuildMessages(t *testing.T) {
	in := Input{Lang: "en", Question: "Q?", Answer: "A."}
	msgs := BuildMessages("JUDGE PROMPT", in)

	var roles []string
	for _, m := range msgs {
		roles = append(roles, m.Role)
	}
	if want := []string{"system", "user"}; !slices.Equal(roles, want) {
		t.Fatalf("roles = %v, want %v", roles, want)
	}
	if msgs[0].Content != "JUDGE PROMPT" {
		t.Errorf("system content = %q, want the prompt", msgs[0].Content)
	}
	if msgs[1].Content != UserMessage(in) {
		t.Errorf("user content differs from UserMessage()")
	}
}

func TestCriteriaReturnsCopy(t *testing.T) {
	c := Criteria()
	c[0] = "changed"
	if Criteria()[0] != Faithfulness {
		t.Errorf("Criteria() shares its slice with callers")
	}
}
