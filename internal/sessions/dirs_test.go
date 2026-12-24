package sessions

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/velesbsdllc/agent-vbai/internal/llm"
)

func TestRecentDirs(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("XDG_CONFIG_HOME", filepath.Join(home, "cfg"))
	t.Setenv("AppData", filepath.Join(home, "cfg"))
	now := time.Now()
	for i, cwd := range []string{"/p/new", "/p/old", "/p/new", "", "/p/older"} {
		s := New("m", "p", cwd)
		s.Messages = []llm.AIMessage{{Role: "user", Content: `{"cwd":"/not/this"}`}}
		if err := s.Save(); err != nil {
			t.Fatal(err)
		}
		d, _ := dir()
		at := now.Add(-time.Duration(i) * time.Hour)
		if err := os.Chtimes(filepath.Join(d, s.ID+".json"), at, at); err != nil {
			t.Fatal(err)
		}
	}
	d, _ := dir()
	_ = os.WriteFile(filepath.Join(d, "broken.json"), []byte(`{"id":`), 0o600)
	got := RecentDirs(10)
	if len(got) != 3 || got[0].CWD != "/p/new" || got[1].CWD != "/p/old" || got[2].CWD != "/p/older" {
		t.Errorf("%+v", got)
	}
	if got := RecentDirs(2); len(got) != 1 {
		t.Errorf("of the last two files: %+v", got)
	}
}
