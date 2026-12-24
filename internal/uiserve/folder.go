package uiserve

import (
	_ "embed"
	"encoding/json"
	"errors"
	"io"
	"io/fs"
	"mime"
	"net/http"
	"os"
	"path/filepath"
	"runtime"
	"sort"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/velesbsdllc/agent-vbai/internal/i18n"
)

// The choice of the project folder in the window.
//
//	GET  /folder?path=&hidden=1&recent=1  the subfolders of path ("" — the
//	              home folder); recent=1 adds the folders used before
//	POST /folder  {"path", "mode": "here" | "new", "confirm"}  open a folder:
//	              in place of this one, or in a window beside it
//
// Both want the session and this origin, as everything that acts here. The
// answers name folders and nothing else: no files, no contents, not even
// that a folder has files. Every path is judged here, whatever the page
// thinks of it, and none of them ever goes through a shell.
//
// "here" ends this panel and starts it in the other folder, the way an
// update restarts it — with a turn running it is refused (409) until asked
// again with "confirm". A folder whose panel is already open is shown, and
// nothing is started or ended.

//go:embed assets/folder.js
var folderScript string

var folderTexts = []string{"title", "titleFirst", "intro", "menu", "current", "up", "path", "go", "home", "recent", "drives",
	"hidden", "empty", "here", "hereNow", "new", "open", "close", "isOpen", "loading", "restarting", "lost", "list"}

const (
	// maxFolders — subfolders in one answer; the rest is reached by typing
	// the path.
	maxFolders = 500
	// maxScan — entries of one folder that are looked at: files count too.
	maxScan = 50000
	// maxRecent — folders used before in one answer.
	maxRecent = 6
	// maxPath — a longer path is not one.
	maxPath = 8192
	// maxLooks — looks at the disk at once: one that hangs on a network
	// folder that is away cannot be called back, only waited for.
	maxLooks = 8
)

// folderWait — how long the disk may take to answer. A variable for tests.
var folderWait = 10 * time.Second

// recentWait — the same for the folders used before: they are a help, and
// one on a disk that is away must not hold up the rest.
var recentWait = 2 * time.Second

// FolderShown — what came of the wish to show the panel of a folder.
type FolderShown int

const (
	FolderNotOpen  FolderShown = iota // no panel runs there
	FolderInFront                     // its window or tab is in front now
	FolderNoWindow                    // it runs without a window: Address tells where
	FolderStarting                    // it is starting this very moment
)

// FolderOptions — the choice of the folder: what execai ui does for it.
type FolderOptions struct {
	// Home — the home folder: where the choice starts, and what cannot be
	// chosen.
	Home string
	// Recent — the folders used before, the last one first; they are
	// checked here. May be nil.
	Recent func() []RecentFolder
	// Show puts the panel of a folder in front, if one runs. address — where
	// it listens, for one without a window.
	Show func(dir string) (how FolderShown, address string)
	// Move — this panel ends and starts again in dir. Called on a goroutine
	// of its own after the answer is sent.
	Move func(dir string)
	// Start opens dir in a panel of its own beside this one. Nil: there is
	// nowhere to show it.
	Start func(dir string) error
	// First — there is no project yet: the page is the choice alone, with no
	// agent behind it.
	First bool
	// Left — for First: the folder that was chosen had its panel open, and
	// that one is in front; this one has done its work.
	Left func()
}

// RecentFolder — a folder used before.
type RecentFolder struct {
	Path string
	Open bool // a panel runs there now
}

// folderHead — the script with its texts and what it needs to know.
func (s *Server) folderHead() string {
	t := map[string]string{}
	for _, k := range folderTexts {
		t[k] = i18n.T("folder.ui." + k)
	}
	b, _ := json.Marshal(struct {
		T     map[string]string `json:"t"`
		Cwd   string            `json:"cwd"`
		First bool              `json:"first"`
		New   bool              `json:"new"`
	}{t, s.opts.Cwd, s.opts.Folder.First, s.opts.Folder.Start != nil && !s.opts.Folder.First}) // <, > and & come out as \u escapes
	return `<script nonce="{{NONCE}}">window.execaiFolder=` + string(b) + ";\n" + folderScript + "</script>\n"
}

type folderEntry struct {
	Name string `json:"name"`
	Path string `json:"path"`
	Open bool   `json:"open,omitempty"`
}

type folderList struct {
	Path string `json:"path"`
	// Parent — "" at the top of the tree.
	Parent  string        `json:"parent"`
	Home    string        `json:"home"`
	Entries []folderEntry `json:"entries"`
	Roots   []string      `json:"roots,omitempty"`
	Recent  []folderEntry `json:"recent,omitempty"`
	// Refuse — why this folder cannot be the project; "" — it can.
	Refuse string `json:"refuse,omitempty"`
	// Note — what the list leaves out.
	Note string `json:"note,omitempty"`
}

// folderAnswer — the answer of POST /folder and of anything that failed.
type folderAnswer struct {
	// Result: "moving", "started", "shown", "running", "starting", "same".
	Result  string `json:"result,omitempty"`
	Message string `json:"message,omitempty"`
	Error   string `json:"error,omitempty"`
	Busy    int    `json:"busy,omitempty"`
}

func (s *Server) handleFolder(w http.ResponseWriter, r *http.Request) {
	if s.opts.Folder == nil {
		http.NotFound(w, r)
		return
	}
	switch r.Method {
	case http.MethodGet:
		if !s.authed(r) || !s.originOK(r, false) {
			http.Error(w, "forbidden", http.StatusForbidden)
			return
		}
		s.getFolder(w, r)
	case http.MethodPost:
		if !s.authed(r) || !s.originOK(r, true) {
			http.Error(w, "forbidden", http.StatusForbidden)
			return
		}
		s.postFolder(w, r)
	default:
		w.Header().Set("Allow", "GET, POST")
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
	}
}

// look runs f, which reads the disk, and waits for it no longer than d. What
// f finds comes back through a channel: one that was given up on goes on
// writing to nothing but its own result.
func look[T any](s *Server, d time.Duration, f func() T) (found T, ok bool) {
	timer := time.NewTimer(d)
	defer timer.Stop()
	select {
	case s.looks <- struct{}{}:
	case <-timer.C:
		return found, false
	}
	done := make(chan T, 1)
	go func() {
		defer func() { <-s.looks }()
		done <- f()
	}()
	select {
	case found = <-done:
		return found, true
	case <-timer.C:
		return found, false
	}
}

func (s *Server) getFolder(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	recent := make(chan []folderEntry, 1)
	if q.Get("recent") != "" && s.opts.Folder.Recent != nil {
		go func() {
			list, _ := look(s, recentWait, s.recentFolders)
			recent <- list
		}()
	} else {
		recent <- nil
	}
	type found struct {
		list folderList
		err  error
	}
	got, ok := look(s, folderWait, func() found {
		list, err := s.listFolder(q.Get("path"), q.Get("hidden") != "")
		return found{list, err}
	})
	if !ok {
		got.err = errors.New(i18n.T("folder.err.slow"))
	}
	was := <-recent
	if got.err != nil {
		writeFolder(w, http.StatusUnprocessableEntity, folderAnswer{Error: got.err.Error()})
		return
	}
	got.list.Recent = was
	writeFolder(w, http.StatusOK, got.list)
}

func (s *Server) listFolder(raw string, hidden bool) (folderList, error) {
	if strings.TrimSpace(raw) == "" {
		raw = s.opts.Folder.Home
	}
	dir, err := resolveFolder(raw, s.opts.Folder.Home)
	if err != nil {
		return folderList{}, err
	}
	out := folderList{Path: dir, Home: s.opts.Folder.Home, Entries: []folderEntry{}, Roots: roots(),
		Refuse: refuseFolder(dir, s.opts.Folder.Home)}
	if up := filepath.Dir(dir); up != dir {
		out.Parent = up
	}
	f, err := os.Open(dir)
	if err != nil {
		return folderList{}, folderErr(err, dir)
	}
	defer f.Close()
	scanned, cut := 0, false
	for !cut {
		entries, err := f.ReadDir(1000)
		for _, e := range entries {
			// A name that is not text would not come back from the page as
			// it went.
			if !utf8.ValidString(e.Name()) || !isFolder(dir, e) || !hidden && isHidden(e) {
				continue
			}
			out.Entries = append(out.Entries, folderEntry{Name: e.Name(), Path: filepath.Join(dir, e.Name())})
		}
		scanned += len(entries)
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			return folderList{}, folderErr(err, dir)
		}
		cut = scanned >= maxScan
	}
	sort.Slice(out.Entries, func(a, b int) bool {
		x, y := strings.ToLower(out.Entries[a].Name), strings.ToLower(out.Entries[b].Name)
		if x != y {
			return x < y
		}
		return out.Entries[a].Name < out.Entries[b].Name
	})
	if len(out.Entries) > maxFolders {
		out.Entries, cut = out.Entries[:maxFolders], true
	}
	if cut {
		out.Note = i18n.Tf("folder.more", len(out.Entries))
	}
	return out, nil
}

// isFolder — e is a folder or a link to one (on Windows a junction, which is
// "irregular" to Go).
func isFolder(dir string, e fs.DirEntry) bool {
	if e.IsDir() {
		return true
	}
	if e.Type()&(fs.ModeSymlink|fs.ModeIrregular) == 0 {
		return false
	}
	st, err := os.Stat(filepath.Join(dir, e.Name()))
	return err == nil && st.IsDir()
}

func isHidden(e fs.DirEntry) bool {
	return strings.HasPrefix(e.Name(), ".") || hiddenEntry(e)
}

// recentFolders — the folders used before that are still there and may be
// opened, without this one.
func (s *Server) recentFolders() []folderEntry {
	var out []folderEntry
	seen := []fs.FileInfo{}
	if st, err := os.Stat(s.opts.Cwd); err == nil {
		seen = append(seen, st)
	}
next:
	for _, f := range s.opts.Folder.Recent() {
		if len(out) == maxRecent {
			break
		}
		st, err := os.Stat(f.Path)
		if err != nil || !st.IsDir() || !filepath.IsAbs(f.Path) || refuseFolder(f.Path, s.opts.Folder.Home) != "" {
			continue
		}
		for _, was := range seen {
			if os.SameFile(was, st) {
				continue next
			}
		}
		seen = append(seen, st)
		out = append(out, folderEntry{Name: filepath.Base(f.Path), Path: f.Path, Open: f.Open})
	}
	return out
}

// resolveFolder — what the person typed or the page sent, as the real path
// of a folder that is there. The errors are for the person.
func resolveFolder(raw, home string) (string, error) {
	p := raw
	if _, err := os.Lstat(p); err != nil {
		p = strings.TrimSpace(p) // as pasted; a name may have spaces of its own
	}
	// "Copy as path" of the Windows Explorer puts the path in quotes.
	if len(p) > 1 && p[0] == '"' && p[len(p)-1] == '"' {
		p = p[1 : len(p)-1]
	}
	if p == "~" || strings.HasPrefix(p, "~/") || strings.HasPrefix(p, "~"+string(filepath.Separator)) {
		p = filepath.Join(home, p[1:])
	}
	if runtime.GOOS == "windows" {
		if len(p) == 2 && p[1] == ':' {
			p += `\` // "D:" alone is "the current folder of D:"
		}
		// Devices, not folders.
		if q := strings.ReplaceAll(p, "/", `\`); strings.HasPrefix(q, `\\.\`) || strings.HasPrefix(q, `\\?\`) {
			return "", errors.New(i18n.Tf("folder.err.notFolder", p))
		}
	}
	if len(p) > maxPath || strings.ContainsRune(p, 0) || !filepath.IsAbs(p) {
		return "", errors.New(i18n.T("folder.err.notFull"))
	}
	p = filepath.Clean(p)
	st, err := os.Stat(p)
	if err != nil {
		return "", folderErr(err, p)
	}
	if !st.IsDir() {
		return "", errors.New(i18n.Tf("folder.err.notFolder", p))
	}
	// A few Windows volumes do not say where a link leads; the folder is
	// there all the same.
	if real, err := filepath.EvalSymlinks(p); err == nil {
		p = real
	}
	return p, nil
}

func folderErr(err error, p string) error {
	switch {
	case errors.Is(err, fs.ErrNotExist):
		return errors.New(i18n.Tf("folder.err.none", p))
	case errors.Is(err, fs.ErrPermission):
		return errors.New(i18n.Tf("folder.err.noAccess", p))
	}
	return errors.New(i18n.Tf("folder.err.other", p, err))
}

// refuseFolder — why dir cannot be the project: the agent works freely
// inside the project, and the home folder, or anything it lies in, is
// everything the person has. "" — it can.
func refuseFolder(dir, home string) string {
	if filepath.Dir(dir) == dir {
		return i18n.T("folder.no.root")
	}
	st, err := os.Stat(dir)
	if err != nil || home == "" {
		return ""
	}
	if real, err := filepath.EvalSymlinks(home); err == nil {
		home = real
	}
	for p, first := home, true; ; first = false {
		// By the file, not by the name: Windows and macOS have many
		// spellings for one folder.
		if hs, err := os.Stat(p); err == nil && os.SameFile(hs, st) {
			if first {
				return i18n.T("folder.no.home")
			}
			return i18n.T("folder.no.aboveHome")
		}
		up := filepath.Dir(p)
		if up == p {
			return ""
		}
		p = up
	}
}

func (s *Server) postFolder(w http.ResponseWriter, r *http.Request) {
	if mt, _, _ := mime.ParseMediaType(r.Header.Get("Content-Type")); mt != "application/json" {
		http.Error(w, "want application/json", http.StatusUnsupportedMediaType)
		return
	}
	body, err := io.ReadAll(http.MaxBytesReader(w, r.Body, 4*maxPath))
	var msg struct {
		Path    string `json:"path"`
		Mode    string `json:"mode"`
		Confirm bool   `json:"confirm"`
	}
	if err != nil || json.Unmarshal(body, &msg) != nil {
		http.Error(w, "bad body", http.StatusBadRequest)
		return
	}
	fo := s.opts.Folder
	if msg.Mode != "here" && (msg.Mode != "new" || fo.Start == nil) {
		http.Error(w, "bad mode", http.StatusBadRequest)
		return
	}
	type judged struct {
		dir  string
		same bool // this panel's own folder
		err  error
	}
	got, ok := look(s, folderWait, func() judged {
		dir, err := s.judgeFolder(msg.Path)
		if err != nil {
			return judged{err: err}
		}
		a, aerr := os.Stat(dir)
		b, berr := os.Stat(s.opts.Cwd)
		return judged{dir: dir, same: aerr == nil && berr == nil && os.SameFile(a, b)}
	})
	if !ok {
		got.err = errors.New(i18n.T("folder.err.slow"))
	}
	if got.err != nil {
		writeFolder(w, http.StatusUnprocessableEntity, folderAnswer{Error: got.err.Error()})
		return
	}
	dir := got.dir
	if was, ok := look(s, recentWait, func() string { return s.spelledBefore(dir) }); ok && was != "" {
		dir = was
	}
	if got.same {
		writeFolder(w, http.StatusOK, folderAnswer{Result: "same", Message: i18n.T("folder.same")})
		return
	}
	switch how, address := fo.Show(dir); how {
	case FolderInFront:
		writeFolder(w, http.StatusOK, folderAnswer{Result: "shown", Message: i18n.T("folder.shown")})
		if fo.First && fo.Left != nil {
			s.stopOnce.Do(func() { go fo.Left() })
		}
		return
	case FolderNoWindow:
		writeFolder(w, http.StatusOK, folderAnswer{Result: "running", Message: i18n.Tf("folder.noWindow", address)})
		return
	case FolderStarting:
		writeFolder(w, http.StatusOK, folderAnswer{Result: "starting", Message: i18n.T("folder.starting")})
		return
	}
	if msg.Mode == "new" {
		if err := fo.Start(dir); err != nil {
			writeFolder(w, http.StatusUnprocessableEntity, folderAnswer{Error: err.Error()})
			return
		}
		writeFolder(w, http.StatusOK, folderAnswer{Result: "started", Message: i18n.Tf("folder.started", filepath.Base(dir))})
		return
	}
	if chats, _ := s.hub.pending(); len(chats) > 0 && !msg.Confirm {
		writeFolder(w, http.StatusConflict, folderAnswer{Busy: len(chats), Message: i18n.Tf("folder.busy", len(chats))})
		return
	}
	writeFolder(w, http.StatusOK, folderAnswer{Result: "moving"})
	// The answer first: the server's shutdown waits for this handler.
	s.stopOnce.Do(func() { go fo.Move(dir) })
}

// judgeFolder — raw as a folder that may be the project, or why not.
func (s *Server) judgeFolder(raw string) (string, error) {
	dir, err := resolveFolder(raw, s.opts.Folder.Home)
	if err != nil {
		return "", err
	}
	if no := refuseFolder(dir, s.opts.Folder.Home); no != "" {
		return "", errors.New(no)
	}
	// It is there, but its contents may be out of reach.
	f, err := os.Open(dir)
	if err != nil {
		return "", folderErr(err, dir)
	}
	_ = f.Close()
	return dir, nil
}

// spelledBefore — the path dir was used under before, when that was through a
// link: chats are kept by the path as it was then, and under another
// spelling the folder would come up without them. "" — not used before.
func (s *Server) spelledBefore(dir string) string {
	st, err := os.Stat(dir)
	if err != nil || s.opts.Folder.Recent == nil {
		return ""
	}
	for _, f := range s.opts.Folder.Recent() {
		if was, err := os.Stat(f.Path); err == nil && os.SameFile(was, st) && filepath.IsAbs(f.Path) {
			return f.Path
		}
	}
	return ""
}

func writeFolder(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}
