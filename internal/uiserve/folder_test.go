package uiserve

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/velesbsdllc/agent-vbai/internal/i18n"
)

type folderRig struct {
	*harness
	home    string
	moved   chan string
	started chan string
	left    chan bool
	recent  []RecentFolder
	open    map[string]FolderShown
}

// newFolderRig — a panel in <home>/work/here with a home folder of its own.
func newFolderRig(t *testing.T, first bool) *folderRig {
	t.Helper()
	i18n.SetLocale("en")
	home, _ := filepath.EvalSymlinks(t.TempDir())
	r := &folderRig{home: home, moved: make(chan string, 4), started: make(chan string, 4), left: make(chan bool, 4), open: map[string]FolderShown{}}
	r.mkdir("work/here", "work/there/inner", "work/.hidden")
	if err := os.WriteFile(filepath.Join(home, "work", "secret-file.txt"), []byte("contents"), 0o600); err != nil {
		t.Fatal(err)
	}
	r.harness = newHarness(t, Options{Cwd: r.at("work/here"), Folder: &FolderOptions{
		Home:   home,
		First:  first,
		Recent: func() []RecentFolder { return r.recent },
		Show:   func(dir string) (FolderShown, string) { return r.open[dir], "http://127.0.0.1:1/" },
		Move:   func(dir string) { r.moved <- dir },
		Start:  func(dir string) error { r.started <- dir; return nil },
		Left:   func() { r.left <- true },
	}})
	return r
}

func (r *folderRig) at(rel string) string { return filepath.Join(r.home, filepath.FromSlash(rel)) }

func (r *folderRig) mkdir(rel ...string) {
	for _, p := range rel {
		if err := os.MkdirAll(r.at(p), 0o755); err != nil {
			panic(err)
		}
	}
}

func (r *folderRig) list(query string) (int, folderList, folderAnswer) {
	r.t.Helper()
	resp, text := r.body("GET", "/folder?"+query, nil, nil)
	var l folderList
	var a folderAnswer
	_ = json.Unmarshal([]byte(text), &l)
	_ = json.Unmarshal([]byte(text), &a)
	return resp.StatusCode, l, a
}

func (r *folderRig) look(path string) (int, folderList, folderAnswer) {
	return r.list("path=" + url.QueryEscape(path))
}

func (r *folderRig) choose(path, mode string, confirm bool) (int, folderAnswer) {
	r.t.Helper()
	b, _ := json.Marshal(map[string]any{"path": path, "mode": mode, "confirm": confirm})
	return r.post(string(b), nil)
}

func (r *folderRig) post(body string, hdr map[string]string) (int, folderAnswer) {
	r.t.Helper()
	all := map[string]string{"Content-Type": "application/json", "Origin": r.origin}
	for k, v := range hdr {
		all[k] = v
	}
	resp, text := r.body("POST", "/folder", strings.NewReader(body), all)
	var a folderAnswer
	_ = json.Unmarshal([]byte(text), &a)
	return resp.StatusCode, a
}

func (r *folderRig) nothingHappened() {
	r.t.Helper()
	select {
	case d := <-r.moved:
		r.t.Errorf("moved to %s", d)
	case d := <-r.started:
		r.t.Errorf("started in %s", d)
	case <-time.After(30 * time.Millisecond):
	}
}

func (r *folderRig) got(ch chan string, want string) {
	r.t.Helper()
	select {
	case d := <-ch:
		if d != want {
			r.t.Errorf("opened %s, want %s", d, want)
		}
	case <-time.After(5 * time.Second):
		r.t.Error("nothing was opened")
	}
}

func names(l folderList) string {
	var out []string
	for _, e := range l.Entries {
		out = append(out, e.Name)
	}
	return strings.Join(out, " ")
}

func TestFolder_Guards(t *testing.T) {
	r := newFolderRig(t, false)
	good := fmt.Sprintf(`{"path":%q,"mode":"here"}`, r.at("work/there"))
	if code, _, _ := r.list(""); code != http.StatusForbidden {
		t.Errorf("a list without the session: %d", code)
	}
	if code, _ := r.post(good, nil); code != http.StatusForbidden {
		t.Errorf("a choice without the session: %d", code)
	}
	r.login()
	for name, hdr := range map[string]map[string]string{
		"another origin":    {"Origin": "http://evil.example"},
		"another port":      {"Origin": "http://127.0.0.1:1"},
		"another host":      {"Host": "evil.example"},
		"another port site": {"Sec-Fetch-Site": "same-site"},
	} {
		resp, text := r.body("GET", "/folder", nil, hdr)
		if resp.StatusCode != http.StatusForbidden || strings.Contains(text, "work") {
			t.Errorf("GET, %s: %d %s", name, resp.StatusCode, text)
		}
		if hdr["Sec-Fetch-Site"] != "" {
			continue // POST goes by Origin
		}
		if code, _ := r.post(good, hdr); code != http.StatusForbidden {
			t.Errorf("POST, %s: %d", name, code)
		}
	}
	resp := r.req("POST", "/folder", strings.NewReader(good), map[string]string{"Content-Type": "application/json"})
	resp.Body.Close()
	if resp.StatusCode != http.StatusForbidden {
		t.Errorf("no origin: %d", resp.StatusCode)
	}
	if code, _ := r.post(good, map[string]string{"Content-Type": "text/plain"}); code != http.StatusUnsupportedMediaType {
		t.Errorf("a form: %d", code)
	}
	for _, body := range []string{`{`, `{"path":"/tmp"}`, `{"path":"/tmp","mode":"exec"}`} {
		if code, _ := r.post(body, nil); code != http.StatusBadRequest {
			t.Errorf("%s: %d", body, code)
		}
	}
	r.nothingHappened()
}

func TestFolder_List(t *testing.T) {
	r := newFolderRig(t, false)
	r.login()
	code, l, _ := r.list("")
	if code != 200 || l.Path != r.home || l.Home != r.home || names(l) != "work" || l.Refuse == "" || l.Parent != filepath.Dir(r.home) {
		t.Errorf("home: %d %+v", code, l)
	}
	if err := os.Symlink(r.at("work/there"), r.at("work/link")); err != nil {
		t.Skip("no symlinks here")
	}
	_ = os.Symlink(r.at("work/nowhere"), r.at("work/broken"))
	_ = os.Symlink(r.at("work/secret-file.txt"), r.at("work/filelink"))
	resp, text := r.body("GET", "/folder?path="+url.QueryEscape(r.at("work")), nil, nil)
	if resp.StatusCode != 200 || strings.Contains(text, "secret-file") || strings.Contains(text, "contents") || strings.Contains(text, "filelink") {
		t.Errorf("files in the answer: %s", text)
	}
	if _, l, _ = r.look(r.at("work")); names(l) != "here link there" || l.Refuse != "" || l.Note != "" {
		t.Errorf("work: %+v", l)
	}
	if _, l, _ = r.list("hidden=1&path=" + url.QueryEscape(r.at("work"))); names(l) != ".hidden here link there" {
		t.Errorf("with hidden: %s", names(l))
	}
	// A link is followed; its path is the folder's own.
	if _, l, _ = r.look(r.at("work/link")); l.Path != r.at("work/there") || names(l) != "inner" {
		t.Errorf("through a link: %+v", l)
	}
	for _, spelled := range []string{"~/work", "  " + r.at("work") + "\n", `"` + r.at("work") + `"`, r.at("work") + string(filepath.Separator)} {
		if _, l, a := r.look(spelled); l.Path != r.at("work") {
			t.Errorf("%q: %+v %+v", spelled, l, a)
		}
	}
}

func TestFolder_BadPaths(t *testing.T) {
	r := newFolderRig(t, false)
	r.login()
	bad := map[string]string{
		r.at("work/nowhere"):          "no such folder",
		r.at("work/secret-file.txt"):  "not a folder",
		"work":                        "full path",
		"../..":                       "full path",
		r.at("work") + "\x00":         "full path",
		strings.Repeat("/a", maxPath): "full path",
	}
	if runtime.GOOS != "windows" && os.Geteuid() != 0 {
		r.mkdir("work/locked")
		_ = os.Chmod(r.at("work/locked"), 0)
		t.Cleanup(func() { _ = os.Chmod(r.at("work/locked"), 0o755) })
		bad[r.at("work/locked")] = "No permission"
	}
	for path, want := range bad {
		if len(path) < 2000 { // a longer address is cut off by the server itself
			if code, _, a := r.look(path); code != http.StatusUnprocessableEntity || !strings.Contains(a.Error, want) {
				t.Errorf("list %.60q: %d %q", path, code, a.Error)
			}
		}
		for _, mode := range []string{"here", "new"} {
			if code, a := r.choose(path, mode, true); code != http.StatusUnprocessableEntity || !strings.Contains(a.Error, want) {
				t.Errorf("%s %.60q: %d %q", mode, path, code, a.Error)
			}
		}
	}
	r.nothingHappened()
}

// The home folder is not a project, however it is spelled; nor is what it
// lies in.
func TestFolder_HomeAndRootAreRefused(t *testing.T) {
	r := newFolderRig(t, false)
	r.login()
	root := filepath.VolumeName(r.home) + string(filepath.Separator)
	refused := map[string]string{
		r.home:                       "home folder itself",
		"~":                          "home folder itself",
		r.at("work/.."):              "home folder itself",
		filepath.Dir(r.home):         "your home folder lies in it",
		root:                         "top of a disk",
		r.home + "/work/../work/../": "home folder itself",
	}
	if os.Symlink(r.home, r.at("work/homelink")) == nil {
		refused[r.at("work/homelink")] = "home folder itself"
	}
	for path, want := range refused {
		for _, mode := range []string{"here", "new"} {
			if code, a := r.choose(path, mode, true); code != http.StatusUnprocessableEntity || !strings.Contains(a.Error, want) {
				t.Errorf("%s %s: %d %q", mode, path, code, a.Error)
			}
		}
	}
	r.nothingHappened()
}

func TestFolder_OpenHereAndBeside(t *testing.T) {
	r := newFolderRig(t, false)
	r.login()
	if code, a := r.choose(r.at("work/here"), "here", false); code != 200 || a.Result != "same" {
		t.Errorf("this folder: %d %+v", code, a)
	}
	r.nothingHappened()
	if code, a := r.choose(r.at("work/there"), "new", false); code != 200 || a.Result != "started" {
		t.Errorf("beside: %d %+v", code, a)
	}
	r.got(r.started, r.at("work/there"))
	if code, a := r.choose(r.at("work/there"), "here", false); code != 200 || a.Result != "moving" {
		t.Errorf("here: %d %+v", code, a)
	}
	r.got(r.moved, r.at("work/there"))
}

// A running turn is not cut off without a word; a panel beside disturbs
// nobody and asks nothing.
func TestFolder_AsksWhileATurnRuns(t *testing.T) {
	r := newFolderRig(t, false)
	r.login()
	_, _ = r.s.Out().Write([]byte(`{"type":"turn_start","chat":"a"}` + "\n"))
	if code, a := r.choose(r.at("work/there"), "here", false); code != http.StatusConflict || a.Busy != 1 || !strings.Contains(a.Message, "1") {
		t.Errorf("with a turn running: %d %+v", code, a)
	}
	r.nothingHappened()
	if code, _ := r.choose(r.at("work/there"), "new", false); code != 200 {
		t.Errorf("beside: %d", code)
	}
	r.got(r.started, r.at("work/there"))
	if code, _ := r.choose(r.at("work/there"), "here", true); code != 200 {
		t.Errorf("with a yes: %d", code)
	}
	r.got(r.moved, r.at("work/there"))
}

func TestFolder_AlreadyOpen(t *testing.T) {
	r := newFolderRig(t, false)
	r.login()
	_, _ = r.s.Out().Write([]byte(`{"type":"turn_start","chat":"a"}` + "\n")) // nothing ends, so nothing is asked
	for how, want := range map[FolderShown]string{FolderInFront: "shown", FolderNoWindow: "running", FolderStarting: "starting"} {
		r.open[r.at("work/there")] = how
		for _, mode := range []string{"here", "new"} {
			if code, a := r.choose(r.at("work/there"), mode, false); code != 200 || a.Result != want || a.Message == "" {
				t.Errorf("%s: %d %+v, want %s", mode, code, a, want)
			}
		}
	}
	r.nothingHappened()
}

func TestFolder_Recent(t *testing.T) {
	r := newFolderRig(t, false)
	r.mkdir("work/linked")
	link := r.at("work/link")
	if err := os.Symlink(r.at("work/linked"), link); err != nil {
		t.Skip("no symlinks here")
	}
	r.recent = []RecentFolder{{Path: r.at("work/here")}, {Path: r.home}, {Path: r.at("gone")}, {Path: r.at("work/there"), Open: true},
		{Path: link}, {Path: r.at("work/linked")}, {Path: "relative"}}
	r.login()
	if _, l, _ := r.list(""); l.Recent != nil {
		t.Errorf("not asked for: %+v", l.Recent)
	}
	_, l, _ := r.list("recent=1")
	if len(l.Recent) != 2 || l.Recent[0].Path != r.at("work/there") || !l.Recent[0].Open || l.Recent[1].Path != link || l.Recent[1].Open {
		t.Errorf("recent: %+v", l.Recent)
	}
	// Chats are kept by the path as it was: the folder is opened by it.
	if code, _ := r.choose(r.at("work/linked"), "here", false); code != 200 {
		t.Fatal(code)
	}
	r.got(r.moved, link)
}

func TestFolder_Many(t *testing.T) {
	r := newFolderRig(t, false)
	for i := 0; i < maxFolders+5; i++ {
		r.mkdir(fmt.Sprintf("many/d%04d", i))
	}
	r.login()
	_, l, _ := r.look(r.at("many"))
	if len(l.Entries) != maxFolders || l.Entries[0].Name != "d0000" || !strings.Contains(l.Note, fmt.Sprint(maxFolders)) {
		t.Errorf("%d entries, note %q", len(l.Entries), l.Note)
	}
}

// A disk that does not answer does not hang the page.
func TestFolder_SlowDisk(t *testing.T) {
	r := newFolderRig(t, false)
	old := recentWait
	recentWait = 20 * time.Millisecond
	block := make(chan struct{})
	t.Cleanup(func() { close(block); recentWait = old })
	r.s.opts.Folder.Recent = func() []RecentFolder { <-block; return nil }
	r.login()
	if code, l, _ := r.list("recent=1"); code != 200 || len(l.Entries) != 1 {
		t.Errorf("%d %+v", code, l)
	}
	for i := 0; i < maxLooks; i++ {
		_, _ = look(r.s, time.Millisecond, func() bool { <-block; return true })
	}
	if _, ok := look(r.s, 20*time.Millisecond, func() bool { return true }); ok {
		t.Error("one more look while all of them hang")
	}
}

// Without a project the page is the choice alone, with no agent behind it.
func TestFolder_First(t *testing.T) {
	r := newFolderRig(t, true)
	r.login()
	_, page := r.body("GET", "/", nil, nil)
	if !strings.Contains(page, `"first":true`) || strings.Contains(page, "projName") || strings.Contains(page, "folder.ui.") {
		t.Error("not the page of the first choice")
	}
	if resp := r.postIn(`{"type":"ping"}`, nil); resp.StatusCode != http.StatusNotFound {
		t.Errorf("/in without an agent: %d", resp.StatusCode)
	}
	r.open[r.at("work/there")] = FolderInFront
	if _, a := r.choose(r.at("work/there"), "here", false); a.Result != "shown" {
		t.Errorf("%+v", a)
	}
	select {
	case <-r.left:
	case <-time.After(5 * time.Second):
		t.Error("the choice stays after its folder came up")
	}
}

func TestFolder_PageHasItOnlyWhenOffered(t *testing.T) {
	h := newHarness(t, Options{})
	h.login()
	if _, page := h.body("GET", "/", nil, nil); strings.Contains(page, "execaiFolder") {
		t.Error("the script without the choice")
	}
	if resp, _ := h.body("GET", "/folder", nil, nil); resp.StatusCode != http.StatusNotFound {
		t.Errorf("/folder: %d", resp.StatusCode)
	}
}
