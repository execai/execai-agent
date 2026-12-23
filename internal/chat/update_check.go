package chat

import (
	"context"
	"strings"
	"time"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/velesbsdllc/agent-vbai/internal/i18n"
	"github.com/velesbsdllc/agent-vbai/internal/selfupdate"
)

// updateAvailableMsg — event "a fresh version is in prod".
type updateAvailableMsg struct {
	hint string
}

// updateLatestMsg — we are on the latest version (shown briefly in status_message).
type updateLatestMsg struct{}

// checkForUpdateCmd asks the releases for the current version and compares it
// with the ACTUAL version of the running binary (agentVersion, baked in via
// -ldflags -X main.version).
//
// Previously we compared the archive SHA256SUMS with the local
// installed_arch_sha stamp written by install.sh. Problem: with two binaries
// in PATH the stamp could be new while the old one was running — and the UI
// lied "latest version" with an outdated binary.
func (m *tuiModel) checkForUpdateCmd() tea.Cmd {
	return func() tea.Msg {
		localVer := strings.TrimSpace(agentVersion)
		// dev build (no ldflags) — do not spam with updates.
		if _, ok := selfupdate.ParseVersion(localVer); !ok {
			return nil
		}
		u, err := selfupdate.New(localVer)
		if err != nil {
			return nil
		}
		ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
		defer cancel()
		remoteVer, err := u.Latest(ctx)
		if err != nil {
			return nil
		}
		if !selfupdate.Newer(localVer, remoteVer) {
			return updateLatestMsg{}
		}
		return updateAvailableMsg{hint: i18n.Tf("update.available", localVer, remoteVer)}
	}
}
