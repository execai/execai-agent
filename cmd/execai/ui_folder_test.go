package main

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/velesbsdllc/agent-vbai/internal/uiserve"
	"github.com/velesbsdllc/agent-vbai/internal/uiwindow"
)

// folderPost — what the page sends when a folder is chosen.
func folderPost(t *testing.T, client *http.Client, base, dir, mode string) (int, string) {
	t.Helper()
	b, _ := json.Marshal(map[string]string{"path": dir, "mode": mode})
	req, _ := http.NewRequest("POST", base+"folder", strings.NewReader(string(b)))
	req.Header.Set("Origin", strings.TrimSuffix(base, "/"))
	req.Header.Set("Content-Type", "application/json")
	resp, err := client.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(resp.Body)
	return resp.StatusCode, string(body)
}

// isolated — the saved chats of the person who runs the tests stay out.
func isolated(t *testing.T, r *uiRig) {
	t.Setenv("HOME", r.deps.home)
	t.Setenv("XDG_CONFIG_HOME", filepath.Join(r.deps.home, "xdg"))
	t.Setenv("AppData", filepath.Join(r.deps.home, "xdg"))
}

func realDir(t *testing.T) string {
	t.Helper()
	dir, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	return dir
}

func restartOf(t *testing.T, done chan error) *uiRestart {
	t.Helper()
	var again *uiRestart
	if err := finished(t, done); !errors.As(err, &again) {
		t.Fatalf("ended with %v", err)
	}
	return again
}

// "Open here": the panel ends with everything let go and starts again in
// the chosen folder, shown the way it was.
func TestUI_FolderHere(t *testing.T) {
	r := newUIRig(t)
	isolated(t, r)
	other := realDir(t)
	done, _ := r.run(uiFlags{window: true})
	r.wait("the window", func() bool { return r.nStarts() == 1 })
	client, base := r.windowComesUp(0)
	if code, body := folderPost(t, client, base, other, "here"); code != 200 || !strings.Contains(body, "moving") {
		t.Fatalf("%d %s", code, body)
	}
	again := restartOf(t, done)
	if again.exe != "/usr/local/bin/execai" || !reflect.DeepEqual(again.args, []string{"ui", "--cwd", other, "--window"}) {
		t.Errorf("starts again as %s %q", again.exe, again.args)
	}
	if !r.startN(0).proc.wasStopped() {
		t.Error("the old window stays")
	}
	if _, running := r.state(); running {
		t.Error("the old folder is still held")
	}
}

// "Open in a new window": one more process, and this panel goes on; asked
// again, the folder's own panel is shown and no second one is started.
func TestUI_FolderBeside(t *testing.T) {
	r := newUIRig(t)
	isolated(t, r)
	other := realDir(t)
	type spawned struct {
		exe, dir string
		args     []string
	}
	var spawns []spawned
	second := r.deps
	r.deps.spawn = func(exe string, args []string, dir string) (uiwindow.Proc, error) {
		r.mu.Lock()
		spawns = append(spawns, spawned{exe, dir, args})
		r.mu.Unlock()
		p := newUIProc()
		ctx, cancel := context.WithCancel(context.Background())
		ended := make(chan struct{})
		go func() {
			defer close(ended)
			p.end(runUI(ctx, r.out, r.cfg, uiFlags{cwd: dir}, second))
		}()
		t.Cleanup(func() { cancel(); <-ended })
		return selfProc{p}, nil
	}
	done, _ := r.run(uiFlags{})
	r.wait("the window", func() bool { return r.nStarts() == 1 })
	client, base := r.windowComesUp(0)
	if code, body := folderPost(t, client, base, other, "new"); code != 200 || !strings.Contains(body, "started") {
		t.Fatalf("%d %s", code, body)
	}
	if len(spawns) != 1 || spawns[0].dir != other || !reflect.DeepEqual(spawns[0].args, []string{"ui", "--cwd", other}) {
		t.Fatalf("started %+v", spawns)
	}
	r.wait("the second window", func() bool { return r.nStarts() == 2 })
	// Its window fetches the page.
	resp, err := http.Get(r.keyURL(1))
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()

	for i, mode := range []string{"new", "here"} {
		r.mu.Lock()
		r.onStart = func(p *uiProc) { p.end(nil) } // a running browser takes the request over
		r.mu.Unlock()
		code, body := folderPost(t, client, base, other, mode)
		if code != 200 || !strings.Contains(body, `"shown"`) {
			t.Fatalf("%s, the folder is open: %d %s", mode, code, body)
		}
		if len(spawns) != 1 || r.nStarts() != 3+i {
			t.Errorf("%s: %d panels started, %d windows", mode, len(spawns), r.nStarts())
		}
	}
	stillRunning(t, done, 50*time.Millisecond)

	open := map[string]bool{}
	for _, f := range uiRecent(r.deps.configDir) {
		open[f.Path] = f.Open
	}
	if !open[other] || !open[r.dir] {
		t.Errorf("the folders used before: %v", open)
	}
}

// selfProc — a "process" that runs in the test itself, with its pid.
type selfProc struct{ *uiProc }

func (selfProc) Pid() int { return os.Getpid() }

func TestUI_FolderBeside_DoesNotStart(t *testing.T) {
	r := newUIRig(t)
	isolated(t, r)
	r.deps.spawn = func(string, []string, string) (uiwindow.Proc, error) {
		p := newUIProc()
		p.end(errors.New("exit status 1"))
		return p, nil
	}
	done, _ := r.run(uiFlags{})
	r.wait("the window", func() bool { return r.nStarts() == 1 })
	client, base := r.windowComesUp(0)
	if code, body := folderPost(t, client, base, realDir(t), "new"); code != http.StatusUnprocessableEntity || !strings.Contains(body, "did not start") {
		t.Errorf("%d %s", code, body)
	}
	stillRunning(t, done, 50*time.Millisecond)
}

// With nothing to show a window on there is no second window to offer.
func TestUI_Folder_NoOpen(t *testing.T) {
	r := newUIRig(t)
	p := &uiPanel{d: r.deps, show: showNone}
	if o := p.folders(uiFlags{noOpen: true}, false, false); o == nil || o.Start != nil {
		t.Errorf("%+v", o)
	}
	r.deps.exe = func() (string, error) { return "", errors.New("no path") }
	p.d = r.deps
	if p.folders(uiFlags{}, false, false) != nil {
		t.Error("the choice without a program to start")
	}
}

// The shortcut before any project: the window with the choice, no agent, no
// project folder made up; the chosen folder is what starts.
func TestUI_LastWithNoFolder_Choice(t *testing.T) {
	r := newUIRig(t)
	isolated(t, r)
	project := r.dir
	r.dir = uiFirstDir(r.deps.configDir) // what state() looks at
	done, _ := r.run(uiFlags{last: true})
	r.wait("the window", func() bool { return r.nStarts() == 1 })
	client, base := r.windowComesUp(0)
	resp, err := client.Get(base)
	if err != nil {
		t.Fatal(err)
	}
	page, _ := io.ReadAll(resp.Body)
	resp.Body.Close()
	if !strings.Contains(string(page), `"first":true`) {
		t.Error("the window does not show the choice")
	}
	r.mu.Lock()
	if r.ides != 0 || len(r.notices) != 0 {
		t.Errorf("%d agents, notifications %q", r.ides, r.notices)
	}
	r.mu.Unlock()
	if code, _ := folderPost(t, client, base, r.deps.home, "here"); code != http.StatusUnprocessableEntity {
		t.Errorf("the home folder: %d", code)
	}
	if code, body := folderPost(t, client, base, project, "here"); code != 200 {
		t.Fatalf("%d %s", code, body)
	}
	if again := restartOf(t, done); again.args[2] != project {
		t.Errorf("starts as %q", again.args)
	}
	if last := uiwindow.LastDir(r.deps.configDir); last != "" {
		t.Errorf("the last folder is %q", last)
	}
	if _, err := os.Stat(uiFirstDir(r.deps.configDir)); err == nil {
		t.Error("a folder was made for the choice")
	}
}

func TestUI_ShowFolder_NotOpen(t *testing.T) {
	r := newUIRig(t)
	if how, _ := uiShowFolder(r.out, r.dir, showAuto, r.deps); how != uiserve.FolderNotOpen {
		t.Errorf("%v", how)
	}
}
