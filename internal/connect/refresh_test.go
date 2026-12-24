package connect

import (
	"testing"
	"time"

	"github.com/velesbsdllc/agent-vbai/internal/subscriptions"
)

// fakeCLI replaces the probes of the local CLIs for one test: build is what
// CLIFingerprint reports, the list is what Fetch answers; calls counts the
// fetches. The store lives in a private config directory.
type fakeCLI struct {
	build string
	list  []ModelMeta
	calls int
}

func withFakeCLI(t *testing.T) *fakeCLI {
	t.Helper()
	dir := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", dir)
	t.Setenv("HOME", dir)
	f := &fakeCLI{}
	prevFetch, prevFP := Fetch, CLIFingerprint
	Fetch = func(sub subscriptions.Subscription) ([]ModelMeta, int) {
		f.calls++
		if len(f.list) == 0 {
			return nil, 0
		}
		return f.list, 200
	}
	CLIFingerprint = func(provider string) string {
		if isCLI(provider) {
			return f.build
		}
		return ""
	}
	t.Cleanup(func() {
		Fetch, CLIFingerprint = prevFetch, prevFP
		refreshFailed.Range(func(k, _ any) bool { refreshFailed.Delete(k); return true })
	})
	return f
}

// What Claude Code 2.1.233 and 2.1.356 answer to initialize (live, 23.12).
var (
	claudeOld = []ModelMeta{
		{ID: "", Name: "Default (recommended)", Description: "Opus 5 with 1M context · Best for everyday, complex tasks", Default: true},
		{ID: "opus[1m]", Name: "Opus (1M context)", Description: "Opus 5 with 1M context · Best for everyday, complex tasks"},
		{ID: "sonnet", Name: "Sonnet", Description: "Sonnet 5 · Efficient for routine tasks"},
	}
	claudeNew = []ModelMeta{
		{ID: "", Name: "Default (recommended)", Description: "Opus 5.6 · For complex work and everyday tasks", Default: true},
		{ID: "opus", Name: "Opus", Description: "Opus 5.6 · For complex work and everyday tasks"},
		{ID: "sonnet", Name: "Sonnet", Description: "Sonnet 5.6 · Most efficient for simpler tasks"},
	}
)

func saveClaude(t *testing.T, list []ModelMeta, at time.Time, from string) {
	t.Helper()
	sub := subscriptions.Subscription{Provider: subscriptions.SourceClaudeCLI, ConnectedAt: at}
	sub.SetModels(list, at)
	sub.ModelsFrom = from
	st := &subscriptions.Store{Active: subscriptions.SourceClaudeCLI,
		Subscriptions: map[string]subscriptions.Subscription{sub.Provider: sub}}
	if err := st.Save(); err != nil {
		t.Fatal(err)
	}
}

func loadClaude(t *testing.T) subscriptions.Subscription {
	t.Helper()
	st, err := subscriptions.Load()
	if err != nil {
		t.Fatal(err)
	}
	return st.Subscriptions[subscriptions.SourceClaudeCLI]
}

// The delegated CLIs are asked more often than HTTP sources: a list of the
// day before a release must not be trusted for a whole day.
func TestStale_CLIListsAgeFaster(t *testing.T) {
	at := time.Now().Add(-7 * time.Hour)
	for provider, want := range map[string]bool{
		subscriptions.SourceClaudeCLI: true, subscriptions.SourceCodexCLI: true,
		subscriptions.SourceZAI: false, subscriptions.SourceOpenRouter: false,
	} {
		s := subscriptions.Subscription{Provider: provider}
		s.SetModels([]ModelMeta{{ID: "m"}}, at)
		if got := Stale(s); got != want {
			t.Errorf("%s, список семичасовой давности: Stale=%v, ожидалось %v", provider, got, want)
		}
	}
}

// A list asked from an older Claude Code is outdated as soon as a newer one
// is installed, however fresh it is; a list from before the mark existed is
// asked once more. HTTP sources carry no mark.
func TestOutdated_CLIBuildChanged(t *testing.T) {
	f := withFakeCLI(t)
	f.build = "2.1.356 /home/u/.cursor/extensions/anthropic.claude-code-2.1.356-linux-x64/resources/native-binary/claude"
	s := subscriptions.Subscription{Provider: subscriptions.SourceClaudeCLI}
	s.SetModels(claudeOld, time.Now())

	s.ModelsFrom = "2.1.233 /home/u/.vscode/extensions/anthropic.claude-code-2.1.233-linux-x64/resources/native-binary/claude"
	if !Outdated(s) {
		t.Error("список от 2.1.233 при установленном 2.1.356 должен перезапроситься")
	}
	s.ModelsFrom = ""
	if !Outdated(s) {
		t.Error("список без отметки сборки (старый агент) должен перезапроситься один раз")
	}
	s.ModelsFrom = f.build
	if Outdated(s) {
		t.Error("свежий список от той же сборки не устарел")
	}

	z := subscriptions.Subscription{Provider: subscriptions.SourceZAI}
	z.SetModels([]ModelMeta{{ID: "glm-5.3"}}, time.Now())
	if Outdated(z) {
		t.Error("у HTTP-источника отметки сборки нет, свежий список не устарел")
	}
}

// The case from 23.12: the store holds the list of Claude Code 2.1.233 asked
// an hour ago, Cursor has updated its copy to 2.1.356. The background check
// asks again, stores Opus 5.6 and the mark of the new build, and the next
// check does not start claude.
func TestRefreshIfOutdated_NewClaudeBuild(t *testing.T) {
	f := withFakeCLI(t)
	saveClaude(t, claudeOld, time.Now().Add(-time.Hour), "2.1.233 /old/claude")
	f.build, f.list = "2.1.356 /new/claude", claudeNew

	if !RefreshIfOutdated(subscriptions.SourceClaudeCLI) {
		t.Fatal("обновление не записало список")
	}
	got := loadClaude(t)
	if got.ModelsFrom != "2.1.356 /new/claude" || len(got.Models) != 3 || got.Models[1].ID != "opus" ||
		got.Models[1].Description != "Opus 5.6 · For complex work and everyday tasks" {
		t.Errorf("записано: from=%q models=%+v", got.ModelsFrom, got.Models)
	}
	if RefreshIfOutdated(subscriptions.SourceClaudeCLI) || f.calls != 1 {
		t.Errorf("второй проверке нечего делать, а claude спрошен %d раз", f.calls)
	}
}

// A CLI that does not answer is not started again on every menu click.
func TestRefreshIfOutdated_FailureIsNotRetriedAtOnce(t *testing.T) {
	f := withFakeCLI(t)
	saveClaude(t, claudeOld, time.Now().Add(-time.Hour), "2.1.233 /old/claude")
	f.build = "2.1.356 /new/claude" // f.list empty: the new build does not answer

	if RefreshIfOutdated(subscriptions.SourceClaudeCLI) || RefreshIfOutdated(subscriptions.SourceClaudeCLI) {
		t.Fatal("неответивший CLI не может дать свежий список")
	}
	if f.calls != 1 {
		t.Errorf("после неудачи claude запущен %d раз, ожидался 1", f.calls)
	}
	if got := loadClaude(t); got.ModelsFrom != "2.1.233 /old/claude" || len(got.Models) != 3 {
		t.Errorf("старый список должен остаться: %+v", got)
	}
}
