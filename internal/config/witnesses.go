package config

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"go.yaml.in/yaml/v3"

	"github.com/claytonseraphin/temwen/internal/glossary"
	"github.com/claytonseraphin/temwen/internal/kreyolrules"
)

type Date struct{ time.Time }
type Duration struct{ time.Duration }

// helper function to convert registry era date
func (d *Date) UnmarshalYAML(n *yaml.Node) error {
	t, err := time.Parse("2006-01-02", n.Value)
	if err != nil {
		return fmt.Errorf("invalid date %q, want YYYY-MM-DD: %w", n.Value, err)
	}
	d.Time = t
	return nil
}

func (d *Duration) UnmarshalYAML(n *yaml.Node) error {
	v, err := time.ParseDuration(n.Value)
	if err != nil {
		return fmt.Errorf("invalid duration %q, want e.g. 60s or 2m: %w", n.Value, err)
	}
	d.Duration = v
	return nil
}

type Registry struct {
	Witnesses    map[string]Witness `yaml:"witnesses"`
	DefaultModel string             `yaml:"default_model"`
	Models       map[string]Model   `yaml:"models"`
	Glossary     string             `yaml:"glossary"`
	KreyolRules  string             `yaml:"kreyol_rules"` // path to the rules file
	Rules        []kreyolrules.Rule `yaml:"-"`            // loaded from KreyolRules

	// JudgeModel and JudgePrompt are set together or not at all: the model
	// that grades answers when the runner is given -judge, and the path of its
	// prompt. The prompt is rendered once per witness (Witness.JudgePromptText),
	// so the judge sees the same glossary and Kreyòl rules as the witness it
	// grades.
	JudgeModel  string `yaml:"judge_model"`
	JudgePrompt string `yaml:"judge_prompt"`
}

type Era struct {
	Start Date `yaml:"start"`
	End   Date `yaml:"end"`
}

type Witness struct {
	ID          string `yaml:"-"`
	Name        string `yaml:"name"`
	Era         Era    `yaml:"era"`
	Prompt      string `yaml:"prompt"`
	SourceShelf string `yaml:"source_shelf"`
	// Handoff holds the witnesses this one hands off to, keyed by target
	// witness ID. A target may have no witness in the registry yet (w3 while
	// it is being built): the handoff still happens.
	Handoff map[string]Handoff `yaml:"handoff"`
	Voice   string             `yaml:"voice"`
	// DefaultMaxWords is this witness's spoken_length limit, used when a case
	// sets no max_words. A pointer, so an explicit 0 is an error rather than
	// "not set".
	DefaultMaxWords *int   `yaml:"default_max_words"`
	PromptText      string `yaml:"-"`
	PromptVersion   string `yaml:"-"`
	// JudgePromptText is the judge prompt rendered with this witness's
	// glossary, Kreyòl rules and handoff lines; empty when no judge is configured. JudgePromptVersion is its
	// version, e.g. "judge@3f9a0c1d2b4e": witnesses with different glossaries
	// get different judge versions.
	JudgePromptText    string `yaml:"-"`
	JudgePromptVersion string `yaml:"-"`
}

// Handoff directions: a question about a year before the era start goes to
// the earlier witness, a year at or after the era end to the later one.
const (
	Earlier = "earlier"
	Later   = "later"
)

// Handoff is one handoff target: which side of the era it covers, the era
// written after "HANDOFF:" (e.g. "1804-1915"), and the line spoken.
type Handoff struct {
	Direction string       `yaml:"direction"`
	Era       string       `yaml:"era"`
	Lines     HandoffLines `yaml:"lines"`
}

// HandoffTo returns the handoff on side dir (Earlier or Later) and its target
// witness ID. ok is false when the witness has no handoff on that side.
func (w Witness) HandoffTo(dir string) (target string, h Handoff, ok bool) {
	for id, h := range w.Handoff {
		if h.Direction == dir {
			return id, h, true
		}
	}
	return "", Handoff{}, false
}

// HandoffLines is what a witness says when it hands off, one line per
// language. A struct rather than a map, so an unknown language key is a
// registry error.
type HandoffLines struct {
	HT string `yaml:"ht"`
	FR string `yaml:"fr"`
	EN string `yaml:"en"`
}

// For returns the handoff line for lang (ht, fr or en). ok is false for an
// unknown language or an empty line.
func (h HandoffLines) For(lang string) (line string, ok bool) {
	switch lang {
	case "ht":
		line = h.HT
	case "fr":
		line = h.FR
	case "en":
		line = h.EN
	}
	return line, line != ""
}

// RenderHandoffLines renders the witness's handoff lines for a prompt's
// {{handoff_lines}}: the earlier side first, then the later one. Each side is
// a bullet naming its era and target ("Earlier era (to-1804), handing off to
// w1:"), followed by one indented bullet per language with the quoted line
// (ht, fr, en). It returns "" when the witness has no handoff.
func RenderHandoffLines(w Witness) string {
	var b strings.Builder
	for _, side := range []struct{ dir, label string }{{Earlier, "Earlier"}, {Later, "Later"}} {
		target, h, ok := w.HandoffTo(side.dir)
		if !ok {
			continue
		}
		if b.Len() > 0 {
			b.WriteString("\n")
		}
		fmt.Fprintf(&b, "- %s era (%s), handing off to %s:\n", side.label, h.Era, target)
		fmt.Fprintf(&b, "  - ht: %q\n  - fr: %q\n  - en: %q", h.Lines.HT, h.Lines.FR, h.Lines.EN)
	}
	return b.String()
}

// MaxWords returns the witness's default_max_words, or 0 when it is not set.
func (w Witness) MaxWords() int {
	if w.DefaultMaxWords == nil {
		return 0
	}
	return *w.DefaultMaxWords
}

type Model struct {
	ID          string         `yaml:"-"`
	Provider    string         `yaml:"provider"`
	URL         string         `yaml:"url"`
	Model       string         `yaml:"model"`
	APIKeyEnv   string         `yaml:"api_key_env"`
	MaxTokens   int            `yaml:"max_tokens"`
	Temperature *float64       `yaml:"temperature"`
	Timeout     Duration       `yaml:"timeout"`
	Extra       map[string]any `yaml:"extra"`
	// Cache turns prompt caching of the system prompt on or off. Anthropic
	// only; nil means on.
	Cache *bool `yaml:"cache"`
}

// CacheEnabled reports whether the system prompt is cached: on unless cache
// is set to false.
func (m Model) CacheEnabled() bool {
	return m.Cache == nil || *m.Cache
}

func ReadPrompt(path string) (string, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return "", fmt.Errorf("read prompt %s: %w", path, err)
	}
	return string(data), nil
}

// loadPrompt reads the prompt at path and fills in its placeholders:
// glossaryText replaces {{glossary}}, rulesText replaces {{kreyol_rules}} and
// handoffText replaces {{handoff_lines}}. A placeholder whose replacement is
// empty (no file configured, or a witness with no handoff) is an error.
func loadPrompt(path, glossaryText, rulesText, handoffText string) (string, error) {
	text, err := ReadPrompt(path)
	if err != nil {
		return "", err
	}
	return renderPrompt(text, glossaryText, rulesText, handoffText)
}

// renderPrompt fills in the placeholders of text; see loadPrompt.
func renderPrompt(text, glossaryText, rulesText, handoffText string) (string, error) {
	if strings.Contains(text, "{{glossary}}") {
		if glossaryText == "" {
			return "", fmt.Errorf("prompt uses {{glossary}} but no glossary is configured")
		}
		text = strings.ReplaceAll(text, "{{glossary}}", glossaryText)
	}
	if strings.Contains(text, "{{kreyol_rules}}") {
		if rulesText == "" {
			return "", fmt.Errorf("prompt uses {{kreyol_rules}} but no kreyol rules are configured")
		}
		text = strings.ReplaceAll(text, "{{kreyol_rules}}", rulesText)
	}
	if strings.Contains(text, "{{handoff_lines}}") {
		if handoffText == "" {
			return "", fmt.Errorf("prompt uses {{handoff_lines}} but the witness has no handoff")
		}
		text = strings.ReplaceAll(text, "{{handoff_lines}}", handoffText)
	}
	return text, nil
}

// promptHashLen is how many hex characters of the hash a prompt version keeps.
const promptHashLen = 12

// ComputePromptVersion returns "<prompt file name>@<short hash>", for example
// "witness-1@cc2fd71b9ef0". The hash is of the rendered prompt text.
func ComputePromptVersion(promptPath, rendered string) string {
	name := strings.TrimSuffix(filepath.Base(promptPath), filepath.Ext(promptPath))
	hashBytes := sha256.Sum256([]byte(rendered))

	return name + "@" + hex.EncodeToString(hashBytes[:])[:promptHashLen]
}

func (reg *Registry) validate() error {
	for id, w := range reg.Witnesses {
		if w.DefaultMaxWords != nil && *w.DefaultMaxWords <= 0 {
			return fmt.Errorf("witness %s: default_max_words must be greater than 0, got %d", id, *w.DefaultMaxWords)
		}

		if err := reg.validateHandoffs(id, w); err != nil {
			return err
		}
	}

	return nil
}

// validateHandoffs checks witness id's handoffs: no handoff to itself, a known
// direction with at most one target per side, an era and a line in every
// language, and an era bound on that side to route from. When the target
// witness exists, its era must lie on the side the direction says.
func (reg *Registry) validateHandoffs(id string, w Witness) error {
	seen := make(map[string]string) // direction → target
	for target, h := range w.Handoff {
		if target == id {
			return fmt.Errorf("witness %s: cannot hand off to itself", id)
		}
		switch h.Direction {
		case Earlier:
			if w.Era.Start.IsZero() {
				return fmt.Errorf("witness %s: handoff %s is earlier but the era has no start", id, target)
			}
		case Later:
			if w.Era.End.IsZero() {
				return fmt.Errorf("witness %s: handoff %s is later but the era has no end", id, target)
			}
		default:
			return fmt.Errorf("witness %s: handoff %s: direction must be %q or %q, got %q", id, target, Earlier, Later, h.Direction)
		}
		if other, ok := seen[h.Direction]; ok {
			return fmt.Errorf("witness %s: handoffs %s and %s are both %s", id, min(other, target), max(other, target), h.Direction)
		}
		seen[h.Direction] = target

		if h.Era == "" {
			return fmt.Errorf("witness %s: handoff %s: era is required", id, target)
		}
		for _, lang := range []string{"ht", "fr", "en"} {
			if _, ok := h.Lines.For(lang); !ok {
				return fmt.Errorf("witness %s: handoff %s: lines.%s is required", id, target, lang)
			}
		}

		t, ok := reg.Witnesses[target]
		if !ok {
			continue // a witness still to come, such as w3
		}
		// An era with no end runs to today, and one with no start runs from
		// the beginning, so neither can lie wholly on the other side.
		if h.Direction == Earlier && (t.Era.End.IsZero() || t.Era.End.After(w.Era.Start.Time)) {
			return fmt.Errorf("witness %s: handoff %s is earlier but %s's era ends after %s's starts", id, target, target, id)
		}
		if h.Direction == Later && (t.Era.Start.IsZero() || t.Era.Start.Before(w.Era.End.Time)) {
			return fmt.Errorf("witness %s: handoff %s is later but %s's era starts before %s's ends", id, target, target, id)
		}
	}
	return nil
}

var knownProviders = map[string]bool{
	"openai-compatible": true,
	"anthropic":         true,
}

// validateThinkingBudget checks extra.thinking.budget_tokens, if it is set.
// Thinking counts toward max_tokens, so the budget must leave room to answer.
func validateThinkingBudget(id string, m Model) error {
	thinking, ok := m.Extra["thinking"].(map[string]any)
	if !ok {
		return nil
	}
	value, ok := thinking["budget_tokens"]
	if !ok {
		return nil
	}

	var budget float64
	switch n := value.(type) {
	case int:
		budget = float64(n)
	case float64:
		budget = n
	default:
		return fmt.Errorf("model %s: thinking budget_tokens must be a number, got %T %v", id, value, value)
	}

	if float64(m.MaxTokens) <= budget {
		return fmt.Errorf("model %s: max_tokens (%d) must be greater than thinking budget_tokens (%v)", id, m.MaxTokens, value)
	}
	return nil
}

// validateJudge checks that judge_model and judge_prompt come together and that
// the judge model is defined.
func (reg *Registry) validateJudge() error {
	if reg.JudgeModel == "" && reg.JudgePrompt == "" {
		return nil
	}
	if reg.JudgeModel == "" {
		return fmt.Errorf("judge_prompt is set but judge_model is not")
	}
	if reg.JudgePrompt == "" {
		return fmt.Errorf("judge_model is set but judge_prompt is not")
	}
	if _, ok := reg.Models[reg.JudgeModel]; !ok {
		return fmt.Errorf("judge_model %q is not a defined model", reg.JudgeModel)
	}
	return nil
}

func (reg *Registry) validateModels() error {
	if _, ok := reg.Models[reg.DefaultModel]; !ok {
		return fmt.Errorf("default_model %q is not a defined model", reg.DefaultModel)
	}

	for id, m := range reg.Models {
		if !knownProviders[m.Provider] {
			return fmt.Errorf("model %s: unknown provider %q", id, m.Provider)
		}

		switch m.Provider {
		case "openai-compatible":
			if m.URL == "" {
				return fmt.Errorf("model %s: url is required for provider %q", id, m.Provider)
			}
		case "anthropic":
			if m.Model == "" {
				return fmt.Errorf("model %s: model is required for provider %q", id, m.Provider)
			}

			if m.APIKeyEnv == "" {
				return fmt.Errorf("model %s: api_key_env is required for provider %q", id, m.Provider)
			}

			if err := validateThinkingBudget(id, m); err != nil {
				return err
			}
		}

		if m.Cache != nil && m.Provider != "anthropic" {
			return fmt.Errorf("model %s: cache only applies to provider \"anthropic\"", id)
		}

		if m.MaxTokens <= 0 {
			return fmt.Errorf("model %s: max_tokens must be greater than 0, got %d", id, m.MaxTokens)
		}
	}

	return nil
}

func Load(path string) (*Registry, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read registry %s: %w", path, err)
	}

	var reg Registry
	dec := yaml.NewDecoder(bytes.NewReader(data))
	dec.KnownFields(true) // a key with no matching field is an error, not ignored
	if err := dec.Decode(&reg); err != nil {
		return nil, fmt.Errorf("decode registry %s: %w", path, err)
	}

	base := filepath.Dir(path)

	var entries []glossary.Entry
	if reg.Glossary != "" {
		known := make(map[string]bool, len(reg.Witnesses))
		for id := range reg.Witnesses {
			known[id] = true
		}
		entries, err = glossary.Load(filepath.Join(base, reg.Glossary), known)
		if err != nil {
			return nil, fmt.Errorf("load glossary: %w", err)
		}
	}

	renderedRules := ""
	if reg.KreyolRules != "" {
		rules, err := kreyolrules.Load(filepath.Join(base, reg.KreyolRules))
		if err != nil {
			return nil, fmt.Errorf("load kreyol rules: %w", err)
		}
		reg.Rules = rules
		renderedRules = kreyolrules.Render(rules)
	}

	judgeText := ""
	if reg.JudgePrompt != "" {
		judgeText, err = ReadPrompt(filepath.Join(base, reg.JudgePrompt))
		if err != nil {
			return nil, fmt.Errorf("judge: %w", err)
		}
	}

	for id, w := range reg.Witnesses {
		w.ID = id

		// Each witness gets the shared entries and its own.
		renderedGlossary := ""
		if reg.Glossary != "" {
			renderedGlossary = glossary.Render(glossary.ForWitness(entries, id))
		}

		renderedHandoffs := RenderHandoffLines(w)

		text, err := loadPrompt(filepath.Join(base, w.Prompt), renderedGlossary, renderedRules, renderedHandoffs)
		if err != nil {
			return nil, fmt.Errorf("witness %s: %w", id, err)
		}
		w.PromptText = text
		w.PromptVersion = ComputePromptVersion(w.Prompt, w.PromptText)

		if reg.JudgePrompt != "" {
			text, err := renderPrompt(judgeText, renderedGlossary, renderedRules, renderedHandoffs)
			if err != nil {
				return nil, fmt.Errorf("judge for witness %s: %w", id, err)
			}
			w.JudgePromptText = text
			w.JudgePromptVersion = ComputePromptVersion(reg.JudgePrompt, text)
		}

		reg.Witnesses[id] = w
	}

	for id, m := range reg.Models {
		m.ID = id
		reg.Models[id] = m
	}

	if err := reg.validate(); err != nil {
		return nil, err
	}

	if err := reg.validateModels(); err != nil {
		return nil, err
	}

	if err := reg.validateJudge(); err != nil {
		return nil, err
	}

	return &reg, nil
}
