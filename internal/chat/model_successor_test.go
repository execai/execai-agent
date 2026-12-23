package chat

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/charmbracelet/bubbles/textarea"

	"github.com/velesbsdllc/agent-vbai/internal/config"
	"github.com/velesbsdllc/agent-vbai/internal/i18n"
	"github.com/velesbsdllc/agent-vbai/internal/tools"
)

// The ExecAI picker after 2026-12-22: Opus 5.6 primary, Sonnet 5.6 beside it.
const pickerDec22 = `[{"id":"claude-opus-5-6","provider":"anthropic","display_name":"Claude Opus 5.6","is_primary":true,"show_in_picker":true},
	{"id":"claude-sonnet-5-6","provider":"anthropic","display_name":"Claude Sonnet 5.6","show_in_picker":true},
	{"id":"claude-sonnet-5-5","provider":"anthropic","display_name":"Claude Sonnet 5.5","show_in_picker":false}]`

// bootWith starts the terminal chat against a models_public answering
// status and body, with cfg saved as the person's config.json.
func bootWith(t *testing.T, cfg *config.Config, status int, body string) (*tuiModel, string) {
	t.Helper()
	dir := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", dir)
	t.Setenv("HOME", dir)
	t.Chdir(t.TempDir())
	api := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(status)
		_, _ = w.Write([]byte(body))
	}))
	t.Cleanup(api.Close)
	cfg.APIBase = api.URL
	if err := config.Save(cfg); err != nil {
		t.Fatal(err)
	}
	m := newTestModel()
	m.subs.Subscriptions = nil
	m.cfg = cfg
	m.creds = &config.Credentials{Token: "tok", AgentID: "agent-1"}
	m.registry = tools.Default(t.TempDir())
	m.textarea = textarea.New()
	if err := m.bootAfterLogin(); err != nil {
		t.Fatal(err)
	}
	return m, dir
}

func systemHints(m *tuiModel) []string {
	var out []string
	for _, s := range m.uiSegments {
		if s.kind == "system_hint" {
			out = append(out, s.body)
		}
	}
	return out
}

// Whoever worked on Sonnet 5.5 keeps a Sonnet: 5.6, said once, recorded as
// their own choice — not the catalog's primary Opus 5.6.
func TestBoot_GoneModelGoesToItsSuccessor(t *testing.T) {
	defer i18n.SetLocale("en")
	i18n.SetLocale("ru")
	m, dir := bootWith(t, &config.Config{SelectedModelID: "claude-sonnet-5-5"}, http.StatusOK, pickerDec22)
	if m.current.ID != "claude-sonnet-5-6" {
		t.Fatalf("current %s, want claude-sonnet-5-6", m.current.ID)
	}
	want := "ℹ Модель Claude Sonnet 5.5 больше недоступна, выбрана Claude Sonnet 5.6."
	if h := systemHints(m); len(h) != 1 || h[0] != want {
		t.Errorf("hints %q, want one %q", h, want)
	}
	raw := readConfigJSON(t, dir)
	if string(raw["selected_model_id"]) != `"claude-sonnet-5-6"` || raw["model_auto"] != nil {
		t.Errorf("config %s: the successor of the person's choice is theirs", mustJSON(raw))
	}

	// The next start finds it saved: nothing to say, nothing to write.
	cfg, err := config.Load()
	if err != nil {
		t.Fatal(err)
	}
	m2 := newTestModel()
	m2.subs.Subscriptions = nil
	m2.cfg = cfg
	m2.creds = m.creds
	m2.registry = m.registry
	m2.textarea = textarea.New()
	if err := m2.bootAfterLogin(); err != nil {
		t.Fatal(err)
	}
	if h := systemHints(m2); len(h) != 0 || m2.current.ID != "claude-sonnet-5-6" {
		t.Errorf("second start: hints %q, current %s", h, m2.current.ID)
	}
}

// A saved model the catalog has is not touched.
func TestBoot_PresentModelIsKept(t *testing.T) {
	m, dir := bootWith(t, &config.Config{SelectedModelID: "claude-sonnet-5-6"}, http.StatusOK, pickerDec22)
	if m.current.ID != "claude-sonnet-5-6" || len(systemHints(m)) != 0 {
		t.Errorf("current %s, hints %q", m.current.ID, systemHints(m))
	}
	if raw := readConfigJSON(t, dir); string(raw["selected_model_id"]) != `"claude-sonnet-5-6"` || raw["model_auto"] != nil {
		t.Errorf("config %s", mustJSON(raw))
	}
}

// No answer, or an empty list: the catalog could not be asked — the model
// is not gone, the config stays as it was and nothing is said about it.
func TestBoot_NoCatalogRewritesNothing(t *testing.T) {
	for _, c := range []struct {
		name   string
		status int
		body   string
	}{
		{"network error", http.StatusBadGateway, "down"},
		{"empty list", http.StatusOK, "[]"},
	} {
		t.Run(c.name, func(t *testing.T) {
			m, dir := bootWith(t, &config.Config{SelectedModelID: "claude-sonnet-5-5"}, c.status, c.body)
			raw := readConfigJSON(t, dir)
			if string(raw["selected_model_id"]) != `"claude-sonnet-5-5"` || raw["model_auto"] != nil {
				t.Errorf("config rewritten: %s", mustJSON(raw))
			}
			for _, h := range systemHints(m) {
				if strings.Contains(h, "claude-sonnet-5-5") || strings.Contains(h, "Sonnet 5.5") {
					t.Errorf("told the model is gone: %q", h)
				}
			}
		})
	}
}

// With a subscription active the saved model is that source's: the ExecAI
// catalog does not judge it (no notice, no rewrite), and it survives the
// start instead of falling back to the source's primary model.
func TestBoot_SubscriptionModelIsNotJudgedByExecAI(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", dir)
	t.Setenv("HOME", dir)
	t.Chdir(t.TempDir())
	api := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(pickerDec22))
	}))
	defer api.Close()
	// claude-haiku-4-5 left the ExecAI catalog long ago; on a person's own
	// Anthropic key it is a model like any other.
	cfg := &config.Config{APIBase: api.URL, SelectedModelID: "claude-haiku-4-5"}
	if err := config.Save(cfg); err != nil {
		t.Fatal(err)
	}
	m := newTestModel()
	if err := m.subs.Activate("anthropic"); err != nil {
		t.Fatal(err)
	}
	m.cfg = cfg
	m.creds = &config.Credentials{Token: "tok", AgentID: "agent-1"}
	m.registry = tools.Default(t.TempDir())
	m.textarea = textarea.New()
	if err := m.bootAfterLogin(); err != nil {
		t.Fatal(err)
	}
	if m.current.ID != "claude-haiku-4-5" || m.current.Provider != "anthropic" {
		t.Errorf("current %s/%s, want the subscription's claude-haiku-4-5", m.current.Provider, m.current.ID)
	}
	if h := systemHints(m); len(h) != 0 {
		t.Errorf("hints %q", h)
	}
	if raw := readConfigJSON(t, dir); string(raw["selected_model_id"]) != `"claude-haiku-4-5"` {
		t.Errorf("config rewritten: %s", mustJSON(raw))
	}
}
