package selfupdate

import (
	"context"
	"errors"
	"path/filepath"
	"sync"
	"time"

	"github.com/velesbsdllc/agent-vbai/internal/i18n"
)

// Message — an error of this package in the person's language.
func Message(err error) string {
	var (
		noAccess *NoAccessError
		managed  *ManagedError
		sum      *ChecksumError
		fetch    *FetchError
		bad      *BadBinaryError
	)
	switch {
	case errors.Is(err, context.Canceled):
		return i18n.T("update.err.cancelled")
	case errors.Is(err, ErrDev):
		return i18n.T("update.place.dev")
	case errors.Is(err, ErrNoUserDir):
		return i18n.T("update.err.noHome")
	case errors.As(err, &managed):
		return PlaceText(managed.Place, "")
	case errors.As(err, &noAccess):
		return i18n.Tf("update.err.noAccess", noAccess.Dir)
	case errors.As(err, &sum):
		return i18n.Tf("update.err.checksum", sum.File)
	case errors.As(err, &fetch):
		return i18n.Tf("update.err.fetch", fetch.Err)
	case errors.As(err, &bad) && bad.RolledBack:
		return i18n.Tf("update.err.rolledBack", bad.Err)
	case errors.As(err, &bad):
		return i18n.Tf("update.err.badBinary", bad.Err)
	}
	return i18n.Tf("update.err.other", err)
}

// PlaceText — why the running copy is not updated here; "" when it can be.
func PlaceText(p Place, dir string) string {
	switch p {
	case PlaceStudio:
		return i18n.T("update.place.studio")
	case PlaceExtension:
		return i18n.T("update.place.extension")
	case PlaceDev:
		return i18n.T("update.place.dev")
	case PlaceNoAccess:
		return i18n.Tf("update.err.noAccess", dir)
	}
	return ""
}

// PathNote — what the person should know about PATH after an update; "" when
// the word execai starts the updated file.
func PathNote(r Result) string {
	switch {
	case r.Shadow != "":
		return i18n.Tf("update.path.shadow", r.Shadow, r.Target, filepath.Dir(r.Target))
	case r.NotOnPath:
		return i18n.Tf("update.path.missing", filepath.Dir(r.Target))
	}
	return ""
}

// Phase — what a Manager is doing.
type Phase string

const (
	PhaseIdle     Phase = "idle"
	PhaseChecking Phase = "checking"
	PhaseUpdating Phase = "updating"
	PhaseDone     Phase = "done"   // the new version is on the disk; restart
	PhaseFailed   Phase = "failed" // Err
)

// Snapshot — a Manager at one moment.
type Snapshot struct {
	Phase   Phase
	Status  Status
	Checked bool // Status.Latest is an answer of the releases
	Step    Step
	Done    int64
	Total   int64
	Err     error // of the last check or update
	Result  Result
}

// Manager runs checks and updates in the background, one at a time, for a
// window that asks how they go.
type Manager struct {
	u   *Updater
	ctx context.Context
	wg  sync.WaitGroup

	mu        sync.Mutex
	snap      Snapshot
	lastCheck time.Time
}

// recheck — how old an answer may be before Refresh asks again; after a
// failed check, retry.
const (
	recheck = 6 * time.Hour
	retry   = 10 * time.Minute
)

// NewManager — ctx ends what is under way (the panel stops).
func NewManager(ctx context.Context, u *Updater) *Manager {
	return &Manager{u: u, ctx: ctx, snap: Snapshot{Phase: PhaseIdle,
		Status: Status{Current: u.Current, OnDisk: u.Current, Target: u.target()}}}
}

// Snapshot — how things stand.
func (m *Manager) Snapshot() Snapshot {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.snap
}

// Refresh — a check, unless there is a fresh answer (force asks all the
// same). It does not disturb an update or the news of a finished one.
func (m *Manager) Refresh(force bool) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.snap.Phase == PhaseChecking || m.snap.Phase == PhaseUpdating || m.snap.Phase == PhaseDone {
		return
	}
	age := recheck
	if m.snap.Err != nil {
		age = retry
	}
	if !force && !m.lastCheck.IsZero() && time.Since(m.lastCheck) < age {
		return
	}
	m.snap.Phase, m.snap.Err = PhaseChecking, nil
	m.lastCheck = time.Now()
	m.run(func() {
		st, err := m.u.Check(m.ctx)
		m.mu.Lock()
		defer m.mu.Unlock()
		m.snap.Status, m.snap.Err, m.snap.Checked = st, err, err == nil
		m.snap.Phase = PhaseIdle
		if err != nil {
			m.snap.Phase = PhaseFailed
		}
		if err == nil && !st.Available && Newer(st.Current, st.OnDisk) {
			// Updated from a terminal or another window: only the restart
			// is left.
			m.snap.Phase = PhaseDone
			m.snap.Result = Result{From: st.Current, To: st.OnDisk, Target: st.Target}
		}
	})
}

// Start — an update (Updater.Apply). False when something is under way.
func (m *Manager) Start(toUser bool) bool {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.snap.Phase == PhaseChecking || m.snap.Phase == PhaseUpdating || m.snap.Phase == PhaseDone {
		return false
	}
	m.snap.Phase, m.snap.Err = PhaseUpdating, nil
	m.snap.Step, m.snap.Done, m.snap.Total = StepCheck, 0, 0
	m.run(func() {
		res, err := m.u.Apply(m.ctx, toUser, func(step Step, done, total int64) {
			m.mu.Lock()
			defer m.mu.Unlock()
			m.snap.Step, m.snap.Done, m.snap.Total = step, done, total
		})
		m.mu.Lock()
		defer m.mu.Unlock()
		m.snap.Err = err
		if err != nil {
			m.snap.Phase = PhaseFailed
			return
		}
		m.snap.Result, m.snap.Checked = res, true
		m.snap.Status.Latest = res.To
		m.snap.Phase = PhaseIdle
		m.snap.Status.Available = false
		if Newer(m.snap.Status.Current, res.To) || res.Changed {
			m.snap.Phase = PhaseDone
		}
	})
	return true
}

func (m *Manager) run(f func()) {
	m.wg.Add(1)
	go func() {
		defer m.wg.Done()
		f()
	}()
}

// Wait — nothing is under way any more: the process may end without leaving
// half an update behind.
func (m *Manager) Wait() { m.wg.Wait() }
