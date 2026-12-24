package llm

// The saved model and the live catalog.
//
// The ExecAI catalog changes generations: on 2026-12-22 Claude Opus 5.5 and
// Claude Sonnet 5.5 left the picker for 5.6. A saved model that is gone used
// to be replaced by the catalog default (PickDefault): whoever worked on
// Sonnet 5.5 found themselves on Opus 5.6, twice the price, without a word.
// Now the newest model of the same line takes its place — same family, same
// variant — and only when the line is gone altogether does the default.
// The web chat does the same with a hand-kept map
// (execaiui-vbai src/utils/models/retiredModels.ts); here the line is read
// from the ID, so a new generation needs no release of the agent.

import (
	"strconv"
	"strings"

	"github.com/velesbsdllc/agent-vbai/internal/config"
	"github.com/velesbsdllc/agent-vbai/internal/i18n"
)

// modelLine — what an ID says about its model: the family ("claude-sonnet",
// "gpt", "kimi-k"), the version ([5 5]) and the variant ("", "flash",
// "sol", "mini", "max"). Two IDs of one line differ only in the version.
type modelLine struct {
	family  string
	version []int
	variant string
}

// parseModelID reads the line from a catalog ID. ok is false for an ID
// with no version in it ("sonnet", "qwen-max", "web_search"): such a model
// has no successor to find.
//
//	claude-sonnet-5-5  → claude-sonnet [5 5]
//	glm-5.3-flash      → glm [5 3] flash
//	qwen3.8-max        → qwen [3 8] max
//	kimi-k2.7-code     → kimi-k [2 7] code
//	gpt-4o-2024-08-06  → gpt [4] o (a date ends the ID)
func parseModelID(id string) (modelLine, bool) {
	s := strings.ToLower(strings.TrimSpace(id))
	if i := strings.LastIndex(s, "/"); i >= 0 {
		s = s[i+1:] // a vendor prefix: anthropic/claude-sonnet-4.5
	}
	tag := ""
	if i := strings.Index(s, ":"); i >= 0 {
		s, tag = s[:i], s[i+1:] // an ollama tag: a size, not a generation
	}
	tokens := strings.FieldsFunc(s, func(r rune) bool {
		return r == '-' || r == '.' || r == '_' || r == ' '
	})
	var family, variant []string
	var version []int
	inVersion := false
	for _, t := range tokens {
		prefix, digits, suffix := splitDigits(t)
		if digits == "" { // a word
			if len(version) == 0 {
				family = append(family, t)
			} else {
				inVersion = false
				variant = append(variant, t)
			}
			continue
		}
		if len(digits) >= 4 && prefix == "" && suffix == "" {
			break // a date or a build: 20250514, 260628 — not part of the line
		}
		n, _ := strconv.Atoi(digits)
		switch {
		case len(version) == 0:
			// qwen3 → qwen [3]; k3 → k [3]; 5v → [5] v
			if prefix != "" {
				family = append(family, prefix)
			}
			version = append(version, n)
			inVersion = true
		case inVersion && prefix == "":
			version = append(version, n)
		default:
			variant = append(variant, t)
			continue
		}
		if suffix != "" {
			inVersion = false
			variant = append(variant, suffix)
		}
	}
	if len(family) == 0 || len(version) == 0 {
		return modelLine{}, false
	}
	if tag != "" {
		variant = append(variant, "tag:"+tag)
	}
	return modelLine{family: strings.Join(family, "-"), version: version,
		variant: strings.Join(variant, "-")}, true
}

// splitDigits splits "qwen3" into "qwen", "3", ""; "5v" into "", "5", "v".
// A token that is not letters-digits-letters is a word (digits "").
func splitDigits(t string) (prefix, digits, suffix string) {
	i := 0
	for i < len(t) && (t[i] < '0' || t[i] > '9') {
		i++
	}
	j := i
	for j < len(t) && t[j] >= '0' && t[j] <= '9' {
		j++
	}
	if i == j {
		return t, "", ""
	}
	for k := j; k < len(t); k++ {
		if t[k] >= '0' && t[k] <= '9' {
			return t, "", "" // digits again: not a version token
		}
	}
	return t[:i], t[i:j], t[j:]
}

// newer reports whether version a is later than b: [5 6] > [5 5] > [5].
func newer(a, b []int) bool {
	for i := 0; i < len(a) || i < len(b); i++ {
		x, y := 0, 0
		if i < len(a) {
			x = a[i]
		}
		if i < len(b) {
			y = b[i]
		}
		if x != y {
			return x > y
		}
	}
	return false
}

// successorPriceCap — how many times dearer than the old model a successor
// may be when both prices are known. Generations of one line stay within
// it (MiniMax M3 → M4 ≈ 2.6×, Opus and Sonnet keep their price); a dearer
// one is another class whose name the parser misread.
const successorPriceCap = 3

// cost — the list price of a model for a rough comparison, 0 when unknown.
func cost(m Model) int64 { return m.InputCents + m.OutputCents }

// Successor is the model that takes the place of savedID when the catalog
// no longer lists it: the newest model of models of the same family and the
// same variant (claude-sonnet-5-5 → claude-sonnet-5-6, never an Opus;
// glm-5.3-flash → a newer GLM Flash, never glm-5.4). previous is the
// catalog seen before (the cache); when it gives the old model's price, a
// candidate far dearer is refused. nil — no model of that line is left, or
// savedID is in models (nothing to replace).
func Successor(savedID string, models, previous []Model) *Model {
	if savedID == "" {
		return nil
	}
	for i := range models {
		if models[i].ID == savedID {
			return nil
		}
	}
	line, ok := parseModelID(savedID)
	if !ok {
		return nil
	}
	var oldCost int64
	if old := find(previous, savedID); old != nil {
		oldCost = cost(*old)
	}
	var best *Model
	var bestLine modelLine
	for i := range models {
		cand, ok := parseModelID(models[i].ID)
		if !ok || cand.family != line.family || cand.variant != line.variant {
			continue
		}
		if c := cost(models[i]); oldCost > 0 && c > successorPriceCap*oldCost {
			continue
		}
		if best == nil || newer(cand.version, bestLine.version) {
			best, bestLine = &models[i], cand
		}
	}
	return best
}

func find(models []Model, id string) *Model {
	for i := range models {
		if models[i].ID == id {
			return &models[i]
		}
	}
	return nil
}

// Choice — the model to work on for the saved selection.
type Choice struct {
	// Model — the one to work on; nil only for an empty catalog.
	Model *Model
	// Gone — the saved model is not in the catalog, Model replaces it.
	Gone bool
	// Successor — Model continues the saved model's line; false with Gone —
	// the line is gone and Model is the catalog default.
	Successor bool
	// SavedID, SavedName — the saved model, its name as the person knew it.
	SavedID, SavedName string
}

// Resolve picks the model for the saved selection from a live catalog: the
// saved model when the catalog has it, its successor when it is gone, the
// catalog default (PickDefault) when no model of its line is left or
// nothing was saved. previous — the catalog seen before, for the old
// model's name and price; may be nil.
//
// Resolve does not know whether the catalog is live: the caller must not
// record a replacement made against the cache or the built-in stub — a
// network failure is not a model leaving the catalog.
func Resolve(models []Model, savedID string, previous []Model) Choice {
	ch := Choice{SavedID: savedID}
	if len(models) == 0 {
		return ch
	}
	if savedID != "" {
		if m := find(models, savedID); m != nil {
			ch.Model = m
			return ch
		}
		ch.Gone = true
		if s := Successor(savedID, models, previous); s != nil {
			ch.Model, ch.Successor = s, true
		}
	}
	if ch.Model == nil {
		ch.Model = PickDefault(models, "")
	}
	if ch.Gone {
		ch.SavedName = savedName(savedID, previous, ch)
	}
	return ch
}

// savedName — the gone model's name: from the catalog seen before, else
// the successor's name with the old version in it ("Claude Sonnet 5.6" →
// "Claude Sonnet 5.5"), else the ID.
func savedName(id string, previous []Model, ch Choice) string {
	if old := find(previous, id); old != nil && old.Name != "" {
		return old.Name
	}
	if ch.Successor && ch.Model != nil {
		oldLine, ok1 := parseModelID(id)
		newLine, ok2 := parseModelID(ch.Model.ID)
		if ok1 && ok2 {
			if name, ok := swapVersion(ch.Model.Name, dotted(newLine.version), dotted(oldLine.version)); ok {
				return name
			}
		}
	}
	return id
}

func dotted(v []int) string {
	parts := make([]string, len(v))
	for i, n := range v {
		parts[i] = strconv.Itoa(n)
	}
	return strings.Join(parts, ".")
}

// swapVersion replaces the one standalone occurrence of from in name with
// to: "Kimi K3" 3→2.6 is "Kimi K2.6", but "GPT-6.2" has no standalone "6".
func swapVersion(name, from, to string) (string, bool) {
	if from == "" || strings.Count(name, from) != 1 {
		return "", false
	}
	i := strings.Index(name, from)
	digitOrDot := func(b byte) bool { return b == '.' || (b >= '0' && b <= '9') }
	if i > 0 && digitOrDot(name[i-1]) {
		return "", false
	}
	if j := i + len(from); j < len(name) && digitOrDot(name[j]) {
		return "", false
	}
	return name[:i] + to + name[i+len(from):], true
}

// Notice — the line telling the person their model was replaced, "" when
// it was not.
func (c Choice) Notice() string {
	if !c.Gone || c.Model == nil {
		return ""
	}
	name := c.Model.Name
	if name == "" {
		name = c.Model.ID
	}
	if c.Successor {
		return i18n.Tf("llm.model.successor", c.SavedName, name)
	}
	return i18n.Tf("llm.model.defaultInstead", c.SavedName, name)
}

// Record writes the choice into cfg (the caller saves it) and reports
// whether cfg changed. A successor keeps whose choice it was — the same
// line, so the person's model stays theirs; the catalog default is the
// agent's own pick.
func (c Choice) Record(cfg *config.Config) bool {
	if cfg == nil || c.Model == nil || cfg.SelectedModelID == c.Model.ID {
		return false
	}
	if c.Successor {
		cfg.ReplaceModel(c.Model.ID)
	} else {
		cfg.SetAutoModel(c.Model.ID)
	}
	return true
}
