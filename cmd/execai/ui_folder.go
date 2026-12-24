package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"path/filepath"
	"sort"
	"time"

	"github.com/velesbsdllc/agent-vbai/internal/i18n"
	"github.com/velesbsdllc/agent-vbai/internal/sessions"
	"github.com/velesbsdllc/agent-vbai/internal/uiserve"
	"github.com/velesbsdllc/agent-vbai/internal/uiwindow"
)

// The choice of the project folder in the window (uiserve/folder.go is its
// page and its checks): this panel goes to another folder, or another panel
// starts beside it.

// uiSpawnWait — how long a panel started beside this one may take to say
// where it listens.
const uiSpawnWait = 10 * time.Second

// uiRecentChats — how many of the last chats are looked at for folders.
const uiRecentChats = 60

// uiFirstDir — what stands for the folder while none is chosen: it gives the
// window of the choice its lock, its port and its profile, like any
// project's. There is no such folder, and nothing is put there.
func uiFirstDir(configDir string) string { return filepath.Join(configDir, "ui", "choose") }

// uiNoAgent — behind the choice of the first folder there is no agent.
func uiNoAgent(ctx context.Context, _ io.Reader, _ io.Writer) error {
	<-ctx.Done()
	return nil
}

// folders — what the page may do about folders; nil when this program cannot
// tell its own path, and so cannot start again.
func (p *uiPanel) folders(f uiFlags, first, noScreen bool) *uiserve.FolderOptions {
	exe, err := p.d.exe()
	if err != nil {
		return nil
	}
	o := &uiserve.FolderOptions{
		Home:   p.d.home,
		First:  first,
		Recent: func() []uiserve.RecentFolder { return uiRecent(p.d.configDir) },
		Show: func(dir string) (uiserve.FolderShown, string) {
			show := showAuto
			if noScreen {
				show = showNone
			}
			return uiShowFolder(p.out, dir, show, p.d)
		},
		Move: func(dir string) { p.move(exe, dir) },
		Left: p.cancel,
	}
	// A panel started from here has no terminal to print a link in, so it
	// must have a window or a tab to show.
	if p.show != showNone && !first {
		args := uiFlags{window: f.window, browser: f.browser}
		o.Start = func(dir string) error { return uiStartBeside(exe, args.again(dir), dir, p.d) }
	}
	return o
}

// move — the page chose another folder: the panel ends as on Ctrl+C and
// starts again there.
func (p *uiPanel) move(exe, dir string) {
	fmt.Fprintln(p.out, i18n.Tf("folder.moving", dir))
	p.mu.Lock()
	p.again, p.moveTo = exe, dir
	p.mu.Unlock()
	p.cancel()
}

// uiShowFolder puts the panel of dir in front, if one runs.
func uiShowFolder(out io.Writer, dir string, show uiShow, d uiDeps) (uiserve.FolderShown, string) {
	inst, held, err := uiwindow.Acquire(d.configDir, dir)
	if err != nil {
		return uiserve.FolderNotOpen, ""
	}
	defer inst.Release()
	if held {
		return uiserve.FolderNotOpen, ""
	}
	st, running := uiHolder(inst, d)
	if !running {
		if inst.Retry() {
			return uiserve.FolderNotOpen, ""
		}
		return uiserve.FolderStarting, ""
	}
	return uiShowOpen(out, inst, st, show, d), uiStable(st.Port)
}

// uiStartBeside starts a panel for dir and waits until it says where it
// listens; one that ends before that has failed.
func uiStartBeside(exe string, args []string, dir string, d uiDeps) error {
	inst, _, err := uiwindow.Acquire(d.configDir, dir)
	if err != nil {
		return err
	}
	// Only the state is read from here on, and that needs no lock.
	inst.Release()
	proc, err := d.spawn(exe, args, dir)
	if err != nil {
		return errors.New(i18n.Tf("folder.err.start", dir))
	}
	ended := make(chan error, 1)
	go func() { ended <- proc.Wait() }()
	deadline := time.After(uiSpawnWait)
	tick := time.NewTicker(50 * time.Millisecond)
	defer tick.Stop()
	for {
		select {
		case err := <-ended:
			if err != nil {
				return errors.New(i18n.Tf("folder.err.start", dir))
			}
			return nil // it found the folder's panel open by then, and showed it
		case <-deadline:
			return nil // slow, but it runs
		case <-tick.C:
			if st, err := inst.Read(); err == nil && st.PID == proc.Pid() && st.Port != 0 {
				return nil
			}
		}
	}
}

// uiRecent — the folders used before: where panels ran (the state files) and
// where chats were held (the saved sessions), the last one first. Nothing is
// written down for this.
func uiRecent(configDir string) []uiserve.RecentFolder {
	type folder struct {
		uiserve.RecentFolder
		last time.Time
	}
	var all []folder
	at := map[string]int{}
	for _, f := range uiwindow.Recent(configDir) {
		at[f.Cwd] = len(all)
		all = append(all, folder{uiserve.RecentFolder{Path: f.Cwd, Open: f.Open}, f.Last})
	}
	for _, s := range sessions.RecentDirs(uiRecentChats) {
		if i, ok := at[s.CWD]; ok {
			if s.Last.After(all[i].last) {
				all[i].last = s.Last
			}
			continue
		}
		all = append(all, folder{uiserve.RecentFolder{Path: s.CWD}, s.Last})
	}
	sort.SliceStable(all, func(a, b int) bool { return all[a].last.After(all[b].last) })
	out := make([]uiserve.RecentFolder, len(all))
	for i, f := range all {
		out[i] = f.RecentFolder
	}
	return out
}
