package sessions

import (
	"bufio"
	"encoding/json"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"
)

// Dir — a folder chats were held in.
type Dir struct {
	CWD  string
	Last time.Time
}

// RecentDirs — the folders of the last n saved chats, the latest first, each
// once. Only the head of each file is read: "cwd" is written before the
// messages, and those run to megabytes. A folder may be gone, or be of
// another computer.
func RecentDirs(n int) []Dir {
	d, err := dir()
	if err != nil {
		return nil
	}
	entries, err := os.ReadDir(d)
	if err != nil {
		return nil
	}
	type file struct {
		path string
		mod  time.Time
	}
	var files []file
	for _, e := range entries {
		if !strings.HasSuffix(e.Name(), ".json") {
			continue
		}
		if fi, err := e.Info(); err == nil {
			files = append(files, file{filepath.Join(d, e.Name()), fi.ModTime()})
		}
	}
	sort.Slice(files, func(i, j int) bool { return files[i].mod.After(files[j].mod) })
	if len(files) > n {
		files = files[:n]
	}
	var out []Dir
	seen := map[string]bool{}
	for _, f := range files {
		if cwd := cwdOf(f.path); cwd != "" && !seen[cwd] {
			seen[cwd] = true
			out = append(out, Dir{CWD: cwd, Last: f.mod})
		}
	}
	return out
}

// cwdOf reads a session file up to its "cwd".
func cwdOf(path string) string {
	f, err := os.Open(path)
	if err != nil {
		return ""
	}
	defer f.Close()
	dec := json.NewDecoder(bufio.NewReader(f))
	if t, err := dec.Token(); err != nil || t != json.Delim('{') {
		return ""
	}
	for dec.More() {
		key, err := dec.Token()
		if err != nil || key == "messages" {
			return ""
		}
		var v any
		if dec.Decode(&v) != nil {
			return ""
		}
		if key == "cwd" {
			s, _ := v.(string)
			return s
		}
	}
	return ""
}
