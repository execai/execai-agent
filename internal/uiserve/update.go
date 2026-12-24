package uiserve

import (
	_ "embed"
	"encoding/json"
	"io"
	"mime"
	"net/http"

	"github.com/velesbsdllc/agent-vbai/internal/i18n"
	"github.com/velesbsdllc/agent-vbai/internal/selfupdate"
)

// The update of the agent from its window. The work is the one `execai
// update` does (internal/selfupdate); here are the two requests of the page
// and the part of the page itself.
//
//	GET  /update  how things stand (updateState); asks the releases when
//	              the last answer is old
//	POST /update  {"action": "check" | "update" | "update_user" | "restart"}
//
// Both want the session and this origin, as everything that acts here. The
// page chooses among these actions and nothing else: where the releases are
// and which file is replaced is not its to say.
//
// Replacing the file disturbs nobody — the panel goes on as the old version.
// The restart does: with a turn running it is refused (409) until the
// person, told so, asks again with "confirm".

//go:embed assets/update.js
var updateScript string

// updateTexts — what the script itself writes; the rest comes in the state.
var updateTexts = []string{"title", "running", "latest", "file", "check", "update", "updateUser", "restart",
	"restartNow", "later", "close", "menu", "available", "restarting", "lost"}

// updateHead — the script with its texts, in the agent's language like
// everything the agent says in the panel.
func updateHead() string {
	t := map[string]string{}
	for _, k := range updateTexts {
		t[k] = i18n.T("update.ui." + k)
	}
	b, _ := json.Marshal(t) // <, > and & come out as \u escapes
	return `<script nonce="{{NONCE}}">window.execaiUpdateTexts=` + string(b) + ";\n" + updateScript + "</script>\n"
}

type updateState struct {
	Phase     selfupdate.Phase `json:"phase"`
	Running   string           `json:"running"`
	Latest    string           `json:"latest,omitempty"`
	Target    string           `json:"target"`
	Available bool             `json:"available"`
	// CanUpdate, CanUser — the buttons that make sense now.
	CanUpdate  bool   `json:"can_update"`
	CanUser    bool   `json:"can_user"`
	UserTarget string `json:"user_target,omitempty"`
	// Percent — of the download; -1 — unknown or not downloading.
	Percent int `json:"percent"`
	// Message — the state in words; Error — what went wrong; Note — what
	// else the person should know (another copy comes first in PATH).
	Message string `json:"message"`
	Error   string `json:"error,omitempty"`
	Note    string `json:"note,omitempty"`
	// Busy — turns that a restart would cut off.
	Busy int `json:"busy"`
}

func (s *Server) updateState() updateState {
	sn := s.opts.Update.Snapshot()
	st := sn.Status
	chats, _ := s.hub.pending()
	out := updateState{Phase: sn.Phase, Running: st.Current, Latest: st.Latest, Target: st.Target,
		Available: st.Available, UserTarget: st.UserTarget, Percent: -1, Busy: len(chats)}
	if sn.Err != nil {
		out.Error = selfupdate.Message(sn.Err)
	}
	switch sn.Phase {
	case selfupdate.PhaseChecking:
		out.Message = i18n.T("update.step.check")
	case selfupdate.PhaseUpdating:
		out.Message = i18n.T("update.step." + string(sn.Step))
		if sn.Step == selfupdate.StepDownload && sn.Total > 0 {
			out.Percent = int(sn.Done * 100 / sn.Total)
		}
	case selfupdate.PhaseDone:
		out.Message = i18n.Tf("update.done", sn.Result.To, sn.Result.Target)
		out.Note = selfupdate.PathNote(sn.Result)
	default:
		if !sn.Checked {
			break
		}
		if !st.Available {
			out.Message = i18n.Tf("update.latest", st.OnDisk)
			break
		}
		out.Message = i18n.Tf("update.ui.ready", st.Latest)
		out.Note = selfupdate.PlaceText(st.Place, st.TargetDir())
		out.CanUpdate = st.Place == selfupdate.PlaceOwn
		out.CanUser = st.Place == selfupdate.PlaceNoAccess && st.UserTarget != ""
	}
	return out
}

func (s *Server) handleUpdate(w http.ResponseWriter, r *http.Request) {
	if s.opts.Update == nil {
		http.NotFound(w, r)
		return
	}
	switch r.Method {
	case http.MethodGet:
		if !s.authed(r) || !s.originOK(r, false) {
			http.Error(w, "forbidden", http.StatusForbidden)
			return
		}
		s.opts.Update.Refresh(false)
		s.writeUpdate(w, http.StatusOK)
	case http.MethodPost:
		if !s.authed(r) || !s.originOK(r, true) {
			http.Error(w, "forbidden", http.StatusForbidden)
			return
		}
		s.postUpdate(w, r)
	default:
		w.Header().Set("Allow", "GET, POST")
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
	}
}

func (s *Server) postUpdate(w http.ResponseWriter, r *http.Request) {
	if mt, _, _ := mime.ParseMediaType(r.Header.Get("Content-Type")); mt != "application/json" {
		http.Error(w, "want application/json", http.StatusUnsupportedMediaType)
		return
	}
	body, err := io.ReadAll(http.MaxBytesReader(w, r.Body, 4096))
	var msg struct {
		Action  string `json:"action"`
		Confirm bool   `json:"confirm"`
	}
	if err != nil || json.Unmarshal(body, &msg) != nil {
		http.Error(w, "bad body", http.StatusBadRequest)
		return
	}
	switch msg.Action {
	case "check":
		s.opts.Update.Refresh(true)
	case "update", "update_user":
		// Already under way (another tab): the state tells how it goes.
		s.opts.Update.Start(msg.Action == "update_user")
	case "restart":
		sn := s.opts.Update.Snapshot()
		if sn.Phase != selfupdate.PhaseDone || s.opts.OnRestart == nil {
			http.Error(w, "nothing to restart for", http.StatusConflict)
			return
		}
		if chats, _ := s.hub.pending(); len(chats) > 0 && !msg.Confirm {
			s.writeUpdate(w, http.StatusConflict)
			return
		}
		s.writeUpdate(w, http.StatusOK)
		// The answer first: the server's shutdown waits for this handler.
		s.stopOnce.Do(func() { go s.opts.OnRestart(sn.Result.Target) })
		return
	default:
		http.Error(w, "bad action", http.StatusBadRequest)
		return
	}
	s.writeUpdate(w, http.StatusOK)
}

func (s *Server) writeUpdate(w http.ResponseWriter, status int) {
	st := s.updateState()
	if status == http.StatusConflict {
		st.Note = i18n.Tf("update.ui.busy", st.Busy)
	}
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(st)
}
