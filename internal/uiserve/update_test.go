package uiserve

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/velesbsdllc/agent-vbai/internal/i18n"
	"github.com/velesbsdllc/agent-vbai/internal/selfupdate"
)

// updateRig — a panel of execai R7.1 over releases that hold latest and no
// archive: enough for everything but the update itself, which selfupdate
// tests.
func updateRig(t *testing.T, latest string) (h *harness, exe string, restarted chan string) {
	t.Helper()
	i18n.SetLocale("en")
	home, _ := filepath.EvalSymlinks(t.TempDir())
	exe = filepath.Join(home, "bin", "execai")
	if err := os.MkdirAll(filepath.Dir(exe), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(exe, []byte("R7.1"), 0o755); err != nil {
		t.Fatal(err)
	}
	rel := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/VERSION.txt" {
			_, _ = w.Write([]byte(latest))
			return
		}
		http.NotFound(w, r)
	}))
	t.Cleanup(rel.Close)
	u := &selfupdate.Updater{Current: "R7.1", Exe: exe, GOOS: "linux", GOARCH: "amd64", Home: home,
		Client: rel.Client(), Stall: time.Second,
		Sources: []selfupdate.Source{{Name: "one", VersionURL: rel.URL + "/VERSION.txt", Base: rel.URL + "/"}},
		Probe: func(_ context.Context, p string) (string, error) {
			b, err := os.ReadFile(p)
			return string(b), err
		}}
	m := selfupdate.NewManager(context.Background(), u)
	t.Cleanup(m.Wait)
	restarted = make(chan string, 4)
	h = newHarness(t, Options{Update: m, OnRestart: func(exe string) { restarted <- exe }})
	return h, exe, restarted
}

func (h *harness) update(body string, hdr map[string]string) (int, updateState) {
	h.t.Helper()
	all := map[string]string{"Content-Type": "application/json", "Origin": h.origin}
	for k, v := range hdr {
		all[k] = v
	}
	method := "POST"
	if body == "" {
		method = "GET"
	}
	resp, text := h.body(method, "/update", strings.NewReader(body), all)
	var st updateState
	_ = json.Unmarshal([]byte(text), &st)
	return resp.StatusCode, st
}

func (h *harness) updatePhase(want selfupdate.Phase) updateState {
	h.t.Helper()
	for end := time.Now().Add(5 * time.Second); time.Now().Before(end); time.Sleep(5 * time.Millisecond) {
		if _, st := h.update("", nil); st.Phase == want {
			return st
		}
	}
	h.t.Fatalf("no phase %s", want)
	return updateState{}
}

// The update is guarded as everything that acts: the session, this origin,
// this host, JSON — and only the known actions.
func TestUpdate_Guards(t *testing.T) {
	h, exe, restarted := updateRig(t, "R7.2")
	for _, body := range []string{"", `{"action":"update"}`} {
		if code, _ := h.update(body, nil); code != http.StatusForbidden {
			t.Errorf("without the session %q: %d", body, code)
		}
	}
	h.login()
	for name, c := range map[string]struct {
		body string
		hdr  map[string]string
		want int
	}{
		"another origin":     {`{"action":"update"}`, map[string]string{"Origin": "http://evil.example"}, 403},
		"another port":       {`{"action":"update"}`, map[string]string{"Origin": "http://127.0.0.1:1"}, 403},
		"another host":       {`{"action":"update"}`, map[string]string{"Host": "evil.example"}, 403},
		"a read from a site": {"", map[string]string{"Origin": "http://evil.example"}, 403},
		"a form":             {`{"action":"update"}`, map[string]string{"Content-Type": "text/plain"}, 415},
		"no action":          {`{"url":"http://evil.example/execai"}`, nil, 400},
		"unknown action":     {`{"action":"rollback"}`, nil, 400},
		"nothing to restart": {`{"action":"restart","confirm":true}`, nil, 409},
	} {
		if code, _ := h.update(c.body, c.hdr); code != c.want {
			t.Errorf("%s: %d, want %d", name, code, c.want)
		}
	}
	resp := h.req("POST", "/update", strings.NewReader(`{"action":"update"}`), map[string]string{"Content-Type": "application/json"})
	resp.Body.Close()
	if resp.StatusCode != 403 {
		t.Errorf("no origin: %d", resp.StatusCode)
	}
	if b, _ := os.ReadFile(exe); string(b) != "R7.1" || len(restarted) != 0 {
		t.Errorf("a refused request did something: %q, %d restarts", b, len(restarted))
	}
}

func TestUpdate_StateAndFailure(t *testing.T) {
	h, exe, _ := updateRig(t, "R7.2")
	h.login()
	h.update("", nil) // the first look asks the releases
	st := h.updatePhase(selfupdate.PhaseIdle)
	if st.Running != "R7.1" || st.Latest != "R7.2" || st.Target != exe || !st.Available || !st.CanUpdate || st.CanUser || st.Message == "" {
		t.Errorf("state %+v", st)
	}
	// The release has no archive; an address in the request changes nothing.
	if code, _ := h.update(`{"action":"update","url":"http://evil.example/","version":"R9.9"}`, nil); code != 200 {
		t.Fatalf("update: %d", code)
	}
	st = h.updatePhase(selfupdate.PhaseFailed)
	if st.Error == "" || strings.Contains(st.Error, "evil") || !st.CanUpdate {
		t.Errorf("after a failure %+v", st)
	}
	if b, _ := os.ReadFile(exe); string(b) != "R7.1" {
		t.Errorf("the file is %q", b)
	}
}

// A running turn is not cut off without a word: the restart is refused
// until it is asked for once more with confirm.
func TestUpdate_RestartAsksWhileATurnRuns(t *testing.T) {
	h, exe, restarted := updateRig(t, "R7.2")
	h.login()
	if err := os.WriteFile(exe, []byte("R7.2"), 0o755); err != nil { // updated from a terminal
		t.Fatal(err)
	}
	h.update("", nil)
	h.updatePhase(selfupdate.PhaseDone)
	_, _ = h.s.Out().Write([]byte(`{"type":"turn_start","chat":"a"}` + "\n"))
	code, st := h.update(`{"action":"restart"}`, nil)
	if code != http.StatusConflict || st.Busy != 1 || !strings.Contains(st.Note, "1") {
		t.Fatalf("with a turn running: %d %+v", code, st)
	}
	if len(restarted) != 0 {
		t.Fatal("restarted without a yes")
	}
	if code, _ = h.update(`{"action":"restart","confirm":true}`, nil); code != 200 {
		t.Fatalf("with a yes: %d", code)
	}
	select {
	case got := <-restarted:
		if got != exe {
			t.Errorf("restarts as %q", got)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("no restart")
	}
}

func TestUpdate_PageHasItOnlyWhenOffered(t *testing.T) {
	h, _, _ := updateRig(t, "R7.2")
	h.login()
	if _, page := h.body("GET", "/", nil, nil); !strings.Contains(page, "execaiUpdateTexts") || strings.Contains(page, `"update.ui.`) {
		t.Error("the page has no update script or its texts are missing")
	}
	h = newHarness(t, Options{})
	h.login()
	if _, page := h.body("GET", "/", nil, nil); strings.Contains(page, "execaiUpdateTexts") {
		t.Error("the update script without an updater")
	}
	if code, _ := h.update("", nil); code != http.StatusNotFound {
		t.Errorf("/update without an updater: %d", code)
	}
}
