package ide

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/velesbsdllc/agent-vbai/internal/config"
	"github.com/velesbsdllc/agent-vbai/internal/i18n"
)

// runOnCatalog starts Run over pipes against a models_public answering
// status and body, with cfg saved as config.json.
func runOnCatalog(t *testing.T, cfg *config.Config, status int, body string) (io.WriteCloser, *syncBuf) {
	t.Helper()
	dir := isolateIDE(t)
	t.Chdir(dir)
	t.Setenv("EXECAI_IDE_INBOX", "off")
	api := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/billing-vbai/models_public" {
			w.WriteHeader(status)
			_, _ = w.Write([]byte(body))
			return
		}
		w.WriteHeader(http.StatusNotFound)
	}))
	t.Cleanup(api.Close)
	cfg.APIBase = api.URL
	cfg.Locale = "ru"
	if err := config.Save(cfg); err != nil {
		t.Fatal(err)
	}
	inR, inW := io.Pipe()
	out := &syncBuf{}
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})
	go func() {
		defer close(done)
		_ = Run(ctx, cfg, Options{Cwd: dir, In: inR, Out: out, SyncNotices: NewSyncNotices(0)})
	}()
	t.Cleanup(func() {
		cancel()
		_ = inW.Close()
		select {
		case <-done:
		case <-time.After(10 * time.Second):
			t.Error("Run did not return")
		}
		i18n.SetLocale("en")
	})
	return inW, out
}

const pickerDec22 = `[{"id":"claude-opus-5-6","provider":"anthropic","display_name":"Claude Opus 5.6","is_primary":true,"show_in_picker":true},
	{"id":"claude-sonnet-5-6","provider":"anthropic","display_name":"Claude Sonnet 5.6","show_in_picker":true}]`

// The panel starts on Sonnet 5.6 for whoever worked on Sonnet 5.5, says so
// once after the answer to its first command, and the choice is saved.
func TestRun_GoneModelGoesToItsSuccessor(t *testing.T) {
	in, out := runOnCatalog(t, &config.Config{SelectedModelID: "claude-sonnet-5-5"}, http.StatusOK, pickerDec22)
	ready := out.waitEvent(t, func(o Out) bool { return o.Type == "ready" })
	if ready.Model != "Claude Sonnet 5.6" {
		t.Errorf("ready model %q, want Claude Sonnet 5.6", ready.Model)
	}
	send(t, in, `{"type":"command","name":"resume_last"}`)
	want := "ℹ Модель Claude Sonnet 5.5 больше недоступна, выбрана Claude Sonnet 5.6."
	out.waitEvent(t, isNotice(want))
	cfg, err := config.Load()
	if err != nil {
		t.Fatal(err)
	}
	if cfg.SelectedModelID != "claude-sonnet-5-6" || cfg.ModelAuto != "" {
		t.Errorf("saved %q (auto %q)", cfg.SelectedModelID, cfg.ModelAuto)
	}
}

// The catalog not answering does not take the person's model away.
func TestRun_NoCatalogKeepsTheSavedModel(t *testing.T) {
	in, out := runOnCatalog(t, &config.Config{SelectedModelID: "claude-sonnet-5-5"}, http.StatusBadGateway, "down")
	out.waitEvent(t, func(o Out) bool { return o.Type == "ready" })
	send(t, in, `{"type":"command","name":"resume_last"}`)
	out.waitEvent(t, isNotice(i18n.T("ide.resume.none")))
	cfg, err := config.Load()
	if err != nil {
		t.Fatal(err)
	}
	if cfg.SelectedModelID != "claude-sonnet-5-5" || cfg.ModelAuto != "" {
		t.Errorf("saved %q (auto %q): rewritten while the catalog was down", cfg.SelectedModelID, cfg.ModelAuto)
	}
}
