package uiwindow

import (
	"sort"
	"time"
)

// Folder — a project folder a panel was started for on this computer.
type Folder struct {
	Cwd  string
	Last time.Time // when a panel last started there
	Open bool      // a panel runs there now
}

// Recent — the folders panels were started for, the last one first. It is
// read off the state files, so there is no second list to keep; whether a
// panel runs is told by the lock, as everywhere (a state file left by a
// killed panel still names its pid).
func Recent(configDir string) []Folder {
	var out []Folder
	for _, key := range Keys(configDir) {
		in, held, err := AcquireKey(configDir, key)
		if err != nil {
			continue
		}
		st, err := in.Read()
		in.Release()
		if err != nil || st.Cwd == "" {
			continue
		}
		when := st.Started
		if when == "" {
			when = st.LastRun
		}
		last, _ := time.Parse(time.RFC3339, when)
		out = append(out, Folder{Cwd: st.Cwd, Last: last, Open: !held})
	}
	sort.SliceStable(out, func(a, b int) bool { return out[a].Last.After(out[b].Last) })
	return out
}
