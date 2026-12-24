package llm

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"reflect"
	"testing"

	"github.com/velesbsdllc/agent-vbai/internal/config"
	"github.com/velesbsdllc/agent-vbai/internal/i18n"
	_ "github.com/velesbsdllc/agent-vbai/internal/i18n/messages"
)

// The ExecAI picker after 2026-12-22 (billing models.go, show_in_picker),
// in the order FetchModels sorts it: primary first.
func catalogDec22() []Model {
	return []Model{
		{ID: "claude-opus-5-6", Provider: "anthropic", Name: "Claude Opus 5.6", IsPrimary: true, InputCents: 400, OutputCents: 2000},
		{ID: "MiniMax-M3", Provider: "openrouter", Name: "MiniMax M3", IsPrimary: true, InputCents: 30, OutputCents: 120},
		{ID: "kimi-k3", Provider: "openrouter", Name: "Kimi K3", IsPrimary: true, InputCents: 210, OutputCents: 1095},
		{ID: "claude-fable-5-2", Provider: "anthropic", Name: "Claude Fable 5.2", InputCents: 800, OutputCents: 4000},
		{ID: "claude-haiku-5-5", Provider: "anthropic", Name: "Claude Haiku 5.5", InputCents: 10, OutputCents: 50},
		{ID: "claude-sonnet-5-6", Provider: "anthropic", Name: "Claude Sonnet 5.6", InputCents: 200, OutputCents: 1000},
		{ID: "MiniMax-M4", Provider: "openrouter", Name: "MiniMax M4", InputCents: 80, OutputCents: 310},
		{ID: "deepseek-v4-flash", Provider: "openrouter", Name: "DeepSeek V4 Flash", InputCents: 14, OutputCents: 28},
		{ID: "deepseek-v4-pro", Provider: "openrouter", Name: "DeepSeek V4 Pro", InputCents: 44, OutputCents: 87},
		{ID: "gemini-3.8-flash", Provider: "openrouter", Name: "Gemini 3.8 Flash"},
		{ID: "gemini-4-argon", Provider: "openrouter", Name: "Gemini 4 Argon"},
		{ID: "glm-5.3-flash", Provider: "openrouter", Name: "GLM 5.3 Flash", InputCents: 15, OutputCents: 50},
		{ID: "glm-5.4", Provider: "openrouter", Name: "GLM 5.4", InputCents: 140, OutputCents: 440},
		{ID: "gpt-6-luna", Provider: "openrouter", Name: "GPT-6 Luna"},
		{ID: "gpt-6.2-astra", Provider: "openrouter", Name: "GPT-6.2 Astra"},
		{ID: "gpt-6.2-sol", Provider: "openrouter", Name: "GPT-6.2 Sol"},
		{ID: "grok-4.7", Provider: "openrouter", Name: "Grok 4.7"},
		{ID: "kimi-k2.7-code", Provider: "openrouter", Name: "Kimi K2.7"},
		{ID: "qwen4-max", Provider: "openrouter", Name: "Qwen 4 Max"},
	}
}

func without(ms []Model, id string) []Model {
	out := make([]Model, 0, len(ms))
	for _, m := range ms {
		if m.ID != id {
			out = append(out, m)
		}
	}
	return out
}

func TestParseModelID(t *testing.T) {
	cases := []struct {
		id   string
		want modelLine
		ok   bool
	}{
		{"claude-sonnet-5-5", modelLine{"claude-sonnet", []int{5, 5}, ""}, true},
		{"claude-opus-5", modelLine{"claude-opus", []int{5}, ""}, true},
		{"claude-fable-5.1", modelLine{"claude-fable", []int{5, 1}, ""}, true},
		{"glm-5.3-flash", modelLine{"glm", []int{5, 3}, "flash"}, true},
		{"glm-5.4", modelLine{"glm", []int{5, 4}, ""}, true},
		{"glm-4.6v", modelLine{"glm", []int{4, 6}, "v"}, true},
		{"glm-5v-turbo", modelLine{"glm", []int{5}, "v-turbo"}, true},
		{"gpt-6.2-sol", modelLine{"gpt", []int{6, 2}, "sol"}, true},
		{"gpt-6-2", modelLine{"gpt", []int{6, 2}, ""}, true},
		{"gpt-5-mini", modelLine{"gpt", []int{5}, "mini"}, true},
		{"gpt-4o-2024-08-06", modelLine{"gpt", []int{4}, "o"}, true},
		{"qwen3.8-max", modelLine{"qwen", []int{3, 8}, "max"}, true},
		{"qwen4-max", modelLine{"qwen", []int{4}, "max"}, true},
		{"kimi-k2.7-code", modelLine{"kimi-k", []int{2, 7}, "code"}, true},
		{"kimi-k3", modelLine{"kimi-k", []int{3}, ""}, true},
		{"MiniMax-M3", modelLine{"minimax-m", []int{3}, ""}, true},
		{"deepseek-v4-flash", modelLine{"deepseek-v", []int{4}, "flash"}, true},
		{"gemini-3.1-flash-lite", modelLine{"gemini", []int{3, 1}, "flash-lite"}, true},
		{"anthropic/claude-sonnet-4.5", modelLine{"claude-sonnet", []int{4, 5}, ""}, true},
		{"claude-3-5-sonnet-20241022", modelLine{"claude", []int{3, 5}, "sonnet"}, true},
		{"qwen2.5:7b", modelLine{"qwen", []int{2, 5}, "tag:7b"}, true},
		{"sonnet", modelLine{}, false},
		{"qwen-max", modelLine{}, false},
		{"web_search", modelLine{}, false},
		{"", modelLine{}, false},
	}
	for _, c := range cases {
		got, ok := parseModelID(c.id)
		if ok != c.ok || (ok && !reflect.DeepEqual(got, c.want)) {
			t.Errorf("parseModelID(%q) = %+v %v, want %+v %v", c.id, got, ok, c.want, c.ok)
		}
	}
}

// The rule of the successor, against the live picker of 2026-12-22.
func TestResolve_Successor(t *testing.T) {
	live := catalogDec22()
	cases := []struct {
		name      string
		models    []Model
		saved     string
		want      string // "" — no model at all
		gone      bool
		successor bool
	}{
		{"sonnet 5.5 stays a sonnet", live, "claude-sonnet-5-5", "claude-sonnet-5-6", true, true},
		{"opus 5.5 → opus 5.6", live, "claude-opus-5-5", "claude-opus-5-6", true, true},
		{"opus 5 → opus 5.6", live, "claude-opus-5", "claude-opus-5-6", true, true},
		{"sonnet 5 → sonnet 5.6", live, "claude-sonnet-5", "claude-sonnet-5-6", true, true},
		{"sonnet 4.6 → sonnet 5.6", live, "claude-sonnet-4-6", "claude-sonnet-5-6", true, true},
		{"haiku 4.5 → haiku 5.5", live, "claude-haiku-4-5", "claude-haiku-5-5", true, true},
		{"fable 5.1 (dot) → fable 5-2 (dash)", live, "claude-fable-5.1", "claude-fable-5-2", true, true},
		{"glm 5.3 → glm 5.4", live, "glm-5.3", "glm-5.4", true, true},
		{"gpt 6.1 sol → gpt 6.2 sol, not astra", live, "gpt-6.1-sol", "gpt-6.2-sol", true, true},
		{"gpt 6 astra → gpt 6.2 astra", live, "gpt-6-astra", "gpt-6.2-astra", true, true},
		{"qwen 3.8 max → qwen 4 max", live, "qwen3.8-max", "qwen4-max", true, true},
		{"grok 4.6 → grok 4.7", live, "grok-4.6", "grok-4.7", true, true},
		{"kimi k2.6 → kimi k3, not k2.7-code", live, "kimi-k2.6", "kimi-k3", true, true},
		{"minimax m2 → the newest, m4", live, "MiniMax-M2", "MiniMax-M4", true, true},
		{"deepseek v3 flash stays flash", live, "deepseek-v3-flash", "deepseek-v4-flash", true, true},
		{"glm 5.2 flash → glm 5.3 flash, never glm 5.4", live, "glm-5.2-flash", "glm-5.3-flash", true, true},
		{"flash with no flash left: the default, not glm 5.4", without(live, "glm-5.3-flash"), "glm-5.3-flash", "claude-opus-5-6", true, false},
		{"vendor prefix", live, "anthropic/claude-sonnet-4.5", "claude-sonnet-5-6", true, true},
		{"the model is there: unchanged", live, "claude-sonnet-5-6", "claude-sonnet-5-6", false, false},
		{"a cheap one is there: unchanged", live, "glm-5.3-flash", "glm-5.3-flash", false, false},
		{"the family is gone: PickDefault", live, "mistral-large-3", "glm-5.3-flash", true, false},
		{"bare gpt 5.5 has no bare successor: PickDefault", live, "gpt-5.5", "glm-5.3-flash", true, false},
		{"gpt 5 mini has no mini: PickDefault", live, "gpt-5-mini", "glm-5.3-flash", true, false},
		{"no version in the ID: PickDefault", live, "sonnet", "glm-5.3-flash", true, false},
		{"nothing saved: PickDefault, nothing gone", live, "", "glm-5.3-flash", false, false},
		{"nothing saved, no glm flash: the primary one", without(live, "glm-5.3-flash"), "", "claude-opus-5-6", false, false},
		{"empty list: no model", nil, "claude-sonnet-5-5", "", false, false},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			ch := Resolve(c.models, c.saved, nil)
			got := ""
			if ch.Model != nil {
				got = ch.Model.ID
			}
			if got != c.want || ch.Gone != c.gone || ch.Successor != c.successor {
				t.Errorf("Resolve(%q) = %q gone=%v successor=%v, want %q gone=%v successor=%v",
					c.saved, got, ch.Gone, ch.Successor, c.want, c.gone, c.successor)
			}
			if (ch.Notice() != "") != c.gone {
				t.Errorf("notice %q for gone=%v", ch.Notice(), c.gone)
			}
		})
	}
}

// Sonnet never becomes Opus: not even when Sonnet's whole line is gone
// and Opus is the only Claude left — that is the default's business, and
// the person is told.
func TestResolve_SonnetNeverBecomesOpusByLine(t *testing.T) {
	live := []Model{
		{ID: "claude-opus-5-6", Name: "Claude Opus 5.6", IsPrimary: true},
		{ID: "claude-opus-5-5", Name: "Claude Opus 5.5"},
	}
	for _, saved := range []string{"claude-sonnet-5-5", "claude-sonnet-5", "claude-sonnet-4-6"} {
		if s := Successor(saved, live, nil); s != nil {
			t.Errorf("%s: successor %s", saved, s.ID)
		}
	}
}

// Prices, when the catalog seen before gives the old one, refuse a
// successor far dearer than the gone model; a generation step stays in.
func TestSuccessor_PriceGuard(t *testing.T) {
	prev := []Model{
		{ID: "acme-1-mini", Name: "Acme 1 Mini", InputCents: 10, OutputCents: 40},
		{ID: "MiniMax-M3", Name: "MiniMax M3", InputCents: 30, OutputCents: 120},
	}
	dear := []Model{{ID: "acme-2-mini", InputCents: 400, OutputCents: 2000}, {ID: "x-1", IsPrimary: true}}
	if s := Successor("acme-1-mini", dear, prev); s != nil {
		t.Errorf("a 48× dearer successor was taken: %s", s.ID)
	}
	if s := Successor("acme-1-mini", dear, nil); s == nil || s.ID != "acme-2-mini" {
		t.Errorf("without the old price the line decides: %v", s)
	}
	m4 := []Model{{ID: "MiniMax-M4", InputCents: 80, OutputCents: 310}}
	if s := Successor("MiniMax-M3", m4, prev); s == nil || s.ID != "MiniMax-M4" {
		t.Errorf("M3 → M4 (2.6×) refused: %v", s)
	}
}

// The notice names both models as the person knows them, in their language.
func TestChoice_Notice(t *testing.T) {
	defer i18n.SetLocale("en")
	i18n.SetLocale("ru")
	live := catalogDec22()
	ch := Resolve(live, "claude-sonnet-5-5", nil)
	if got, want := ch.Notice(), "ℹ Модель Claude Sonnet 5.5 больше недоступна, выбрана Claude Sonnet 5.6."; got != want {
		t.Errorf("notice %q, want %q", got, want)
	}
	// The name from the catalog seen before wins over the derived one.
	ch = Resolve(live, "claude-sonnet-5-5", []Model{{ID: "claude-sonnet-5-5", Name: "Claude Sonnet 5.5 (old)"}})
	if ch.SavedName != "Claude Sonnet 5.5 (old)" {
		t.Errorf("name %q", ch.SavedName)
	}
	ch = Resolve(live, "mistral-large-3", nil)
	if got, want := ch.Notice(), "ℹ Модель mistral-large-3 больше недоступна, выбрана модель по умолчанию — GLM 5.3 Flash."; got != want {
		t.Errorf("default notice %q, want %q", got, want)
	}
	if n := Resolve(live, "claude-sonnet-5-6", nil).Notice(); n != "" {
		t.Errorf("a model that is there: notice %q", n)
	}
	if n := Resolve(live, "", nil).Notice(); n != "" {
		t.Errorf("nothing saved: notice %q", n)
	}
}

func TestSavedName_FromTheSuccessor(t *testing.T) {
	live := catalogDec22()
	cases := map[string]string{
		"claude-opus-5":    "Claude Opus 5",
		"kimi-k2.6":        "Kimi K2.6",
		"gpt-6.1-sol":      "GPT-6.1 Sol",
		"qwen3.8-max":      "Qwen 3.8 Max",
		"claude-fable-5.1": "Claude Fable 5.1",
		"gpt-6-astra":      "GPT-6 Astra",
	}
	for id, want := range cases {
		if got := Resolve(live, id, nil).SavedName; got != want {
			t.Errorf("%s: name %q, want %q", id, got, want)
		}
	}
	// No standalone version in the successor's name: the ID, not a guess.
	odd := []Model{{ID: "acme-2", Name: "Acme Two"}}
	if got := Resolve(odd, "acme-1", nil).SavedName; got != "acme-1" {
		t.Errorf("name %q", got)
	}
}

// A successor keeps whose choice it was; the default is the agent's pick.
func TestChoice_Record(t *testing.T) {
	live := catalogDec22()
	mine := &config.Config{SelectedModelID: "claude-sonnet-5-5"}
	if !Resolve(live, mine.SelectedModelID, nil).Record(mine) ||
		mine.SelectedModelID != "claude-sonnet-5-6" || mine.ModelAuto != "" {
		t.Errorf("the person's choice: %+v", mine)
	}
	auto := &config.Config{SelectedModelID: "claude-opus-5-5", ModelAuto: "claude-opus-5-5"}
	if !Resolve(live, auto.SelectedModelID, nil).Record(auto) ||
		auto.SelectedModelID != "claude-opus-5-6" || auto.ModelAuto != "claude-opus-5-6" {
		t.Errorf("the agent's pick: %+v", auto)
	}
	gone := &config.Config{SelectedModelID: "mistral-large-3"}
	if !Resolve(live, gone.SelectedModelID, nil).Record(gone) ||
		gone.SelectedModelID != "glm-5.3-flash" || gone.ModelAuto != "glm-5.3-flash" {
		t.Errorf("the default instead: %+v", gone)
	}
	kept := &config.Config{SelectedModelID: "claude-sonnet-5-6"}
	if Resolve(live, kept.SelectedModelID, nil).Record(kept) || kept.ModelAuto != "" {
		t.Errorf("a model that is there was rewritten: %+v", kept)
	}
	if Resolve(nil, "claude-sonnet-5-5", nil).Record(mine) {
		t.Error("an empty list rewrote the config")
	}
}

// The cache keeps the catalog seen before (with prices) for the next
// start, and a failed or empty answer is not a live list.
func TestFetchModelsCached_PreviousAndLive(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", dir)
	t.Setenv("HOME", dir)
	body := `[{"id":"claude-sonnet-5-5","provider":"anthropic","display_name":"Claude Sonnet 5.5","show_in_picker":true,"input_usd_per_mln_cents":200,"output_usd_per_mln_cents":1000}]`
	status := http.StatusOK
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(status)
		_, _ = w.Write([]byte(body))
	}))
	defer srv.Close()

	first := FetchModelsCached(srv.URL, "tok")
	if !first.Live() || first.Previous != nil || first.Models[0].OutputCents != 1000 {
		t.Fatalf("first fetch: live=%v previous=%v models=%+v", first.Live(), first.Previous, first.Models)
	}
	body = `[{"id":"claude-sonnet-5-6","provider":"anthropic","display_name":"Claude Sonnet 5.6","show_in_picker":true}]`
	second := FetchModelsCached(srv.URL, "tok")
	if !second.Live() || len(second.Previous) != 1 || second.Previous[0].Name != "Claude Sonnet 5.5" ||
		second.Previous[0].InputCents != 200 {
		t.Fatalf("second fetch: previous %+v", second.Previous)
	}

	body = `[]`
	if r := FetchModelsCached(srv.URL, "tok"); r.Live() {
		t.Errorf("an empty list counted as live: %+v", r)
	}
	status = http.StatusBadGateway
	if r := FetchModelsCached(srv.URL, "tok"); r.Live() || !r.FromCache {
		t.Errorf("a failed fetch counted as live: %+v", r)
	}
	// The cache written is the visible list, prices included.
	data, err := os.ReadFile(filepath.Join(dir, "execai", "models_cache.json"))
	if err != nil {
		t.Fatal(err)
	}
	var f cacheFile
	if err := json.Unmarshal(data, &f); err != nil || len(f.Models) != 1 || f.Models[0].ID != "claude-sonnet-5-6" {
		t.Errorf("cache %s", data)
	}
}
