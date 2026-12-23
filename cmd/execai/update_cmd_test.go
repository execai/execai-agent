//go:build !windows

package main

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/velesbsdllc/agent-vbai/internal/i18n"
	"github.com/velesbsdllc/agent-vbai/internal/selfupdate"
)

// fakeUpdater — execai R7.1 in <home>/<dir> and a release R7.2.
func fakeUpdater(t *testing.T, dir string) *selfupdate.Updater {
	t.Helper()
	home, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	exe := filepath.Join(home, dir, "execai")
	if err := os.MkdirAll(filepath.Dir(exe), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(exe, []byte("R7.1"), 0o755); err != nil {
		t.Fatal(err)
	}
	var pack bytes.Buffer
	gz := gzip.NewWriter(&pack)
	w := tar.NewWriter(gz)
	_ = w.WriteHeader(&tar.Header{Name: "execai-linux-amd64", Mode: 0o755, Size: 4, Typeflag: tar.TypeReg})
	_, _ = io.WriteString(w, "R7.2")
	_ = w.Close()
	_ = gz.Close()
	sum := sha256.Sum256(pack.Bytes())
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/VERSION.txt":
			_, _ = io.WriteString(w, "R7.2")
		case "/SHA256SUMS":
			_, _ = io.WriteString(w, hex.EncodeToString(sum[:])+"  execai-linux-amd64.tar.gz\n")
		case "/execai-linux-amd64.tar.gz":
			_, _ = w.Write(pack.Bytes())
		default:
			http.NotFound(w, r)
		}
	}))
	t.Cleanup(ts.Close)
	return &selfupdate.Updater{Current: "R7.1", Exe: exe, GOOS: "linux", GOARCH: "amd64", Home: home,
		PathEnv: filepath.Dir(exe), Client: ts.Client(), Stall: 5 * time.Second,
		Sources: []selfupdate.Source{{Name: "one", VersionURL: ts.URL + "/VERSION.txt", Base: ts.URL + "/"}},
		Probe: func(_ context.Context, p string) (string, error) {
			b, err := os.ReadFile(p)
			return string(b), err
		}}
}

func english(t *testing.T) {
	prev := i18n.Locale()
	i18n.SetLocale("en")
	t.Cleanup(func() { i18n.SetLocale(prev) })
}

func TestUpdateCommand(t *testing.T) {
	english(t)
	ctx := context.Background()
	u := fakeUpdater(t, ".local/bin")
	var out bytes.Buffer
	if err := updateCheck(ctx, &out, u); err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"R7.1", "R7.2", u.Exe, "execai update"} {
		if !strings.Contains(out.String(), want) {
			t.Errorf("--check does not say %q:\n%s", want, out.String())
		}
	}
	if b, _ := os.ReadFile(u.Exe); string(b) != "R7.1" {
		t.Fatal("--check changed the file")
	}
	out.Reset()
	if err := updateRun(ctx, &out, u, false, true); err != nil {
		t.Fatal(err)
	}
	if b, _ := os.ReadFile(u.Exe); string(b) != "R7.2" {
		t.Errorf("the file is %q", b)
	}
	if s := out.String(); !strings.Contains(s, "100%") || !strings.Contains(s, "R7.2 is installed: "+u.Exe) || strings.Contains(s, "PATH") {
		t.Errorf("output:\n%s", s)
	}
}

// No rights: the command names the folder and the way without sudo, and the
// way works.
func TestUpdateCommand_NoAccess(t *testing.T) {
	if os.Geteuid() == 0 {
		t.Skip("root may write anywhere")
	}
	english(t)
	u := fakeUpdater(t, "system")
	dir := filepath.Dir(u.Exe)
	_ = os.Chmod(dir, 0o555)
	t.Cleanup(func() { _ = os.Chmod(dir, 0o755) })
	own := filepath.Join(u.Home, ".local", "bin", "execai")
	var out bytes.Buffer
	err := updateRun(context.Background(), &out, u, false, false)
	if err == nil {
		t.Fatal("no error")
	}
	for _, want := range []string{dir, own, "execai update --user"} {
		if !strings.Contains(err.Error(), want) {
			t.Errorf("the error does not name %q: %v", want, err)
		}
	}
	if err := updateRun(context.Background(), &out, u, true, false); err != nil {
		t.Fatal(err)
	}
	if b, _ := os.ReadFile(own); string(b) != "R7.2" {
		t.Errorf("%s is %q", own, b)
	}
	if !strings.Contains(out.String(), "another copy: "+u.Exe) {
		t.Errorf("nothing about the copy PATH leads to:\n%s", out.String())
	}
}

func TestUIFlags_Again(t *testing.T) {
	for want, f := range map[string]uiFlags{
		"ui --cwd /p":                       {last: true},
		"ui --cwd /p --window --port 1234":  {window: true, port: 1234, cwd: "."},
		"ui --cwd /p --browser":             {browser: true},
		"ui --cwd /p --no-open --port 5678": {noOpen: true, port: 5678},
	} {
		if got := f.again("/p"); !reflect.DeepEqual(got, strings.Fields(want)) {
			t.Errorf("%q, want %q", got, want)
		}
	}
}

// The button in the window: the update, then the restart — the panel ends
// with everything it holds let go, and names the program that takes over.
func TestUI_UpdateAndRestart(t *testing.T) {
	r := newUIRig(t)
	r.deps.updater = fakeUpdater(t, ".local/bin")
	done, _ := r.run(uiFlags{})
	r.wait("the window", func() bool { return r.nStarts() == 1 })
	client, base := r.windowComesUp(0)
	post := func(body string) int {
		req, _ := http.NewRequest("POST", base+"update", strings.NewReader(body))
		req.Header.Set("Origin", strings.TrimSuffix(base, "/"))
		req.Header.Set("Content-Type", "application/json")
		resp, err := client.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		resp.Body.Close()
		return resp.StatusCode
	}
	if code := post(`{"action":"update"}`); code != http.StatusOK {
		t.Fatalf("update: %d", code)
	}
	r.wait("the restart to be accepted", func() bool { return post(`{"action":"restart"}`) == http.StatusOK })
	var again *uiRestart
	select {
	case err := <-done:
		if !errors.As(err, &again) {
			t.Fatalf("ended with %v", err)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("the panel did not stop")
	}
	if again.exe != r.deps.updater.Exe || !reflect.DeepEqual(again.args, []string{"ui", "--cwd", r.dir}) {
		t.Errorf("starts again as %s %q", again.exe, again.args)
	}
	if b, _ := os.ReadFile(again.exe); string(b) != "R7.2" {
		t.Errorf("the file is %q", b)
	}
	if _, running := r.state(); running {
		t.Error("the folder is still held")
	}
}
