package uiserve

import (
	"bytes"
	_ "embed"
	"encoding/json"
	"io"
	"mime"
	"net/http"
	"slices"

	"github.com/velesbsdllc/agent-vbai/internal/uiwindow"
)

// The look, the theme and the sidebar of the window in the windows of other
// folders. The panel keeps them in the browser's storage, and that is
// separate for every folder; look.js puts the last choice there before the
// panel's own script reads it, and tells of changes:
//
//	POST /look  {"skin", "theme", "side"}  what is chosen now; "" — nothing
//
// It wants the session and this origin, as everything that acts here, and
// takes only the values the panel knows.

//go:embed assets/look.js
var lookScript string

// What the panel knows (the script in the head of panel-browser.*.html).
var (
	lookSkins  = []string{"verstak", "beseda", "teletype"}
	lookThemes = []string{"light", "dark", "system"}
	lookSides  = []string{"on", "off"}
)

// LookOptions — where the last choice is kept.
type LookOptions struct {
	Load func() uiwindow.Look
	Save func(uiwindow.Look) error
}

func lookKnown(l uiwindow.Look) bool {
	ok := func(list []string, v string) bool { return v == "" || slices.Contains(list, v) }
	return ok(lookSkins, l.Skin) && ok(lookThemes, l.Theme) && ok(lookSides, l.Side)
}

// withLook puts look.js ahead of every other script of the page.
func (s *Server) withLook(raw []byte) []byte {
	l := s.opts.Look.Load()
	if !lookKnown(l) {
		l = uiwindow.Look{} // the file was edited, or is of another version
	}
	i := bytes.Index(raw, []byte("<script"))
	if i < 0 {
		return raw
	}
	b, _ := json.Marshal(map[string]string{"skin": l.Skin, "theme": l.Theme, "side": l.Side})
	head := `<script nonce="{{NONCE}}">window.execaiLook=` + string(b) + ";\n" + lookScript + "</script>\n"
	return slices.Concat(raw[:i], []byte(head), raw[i:])
}

func (s *Server) handleLook(w http.ResponseWriter, r *http.Request) {
	if s.opts.Look == nil {
		http.NotFound(w, r)
		return
	}
	if r.Method != http.MethodPost {
		w.Header().Set("Allow", "POST")
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	if !s.authed(r) || !s.originOK(r, true) {
		http.Error(w, "forbidden", http.StatusForbidden)
		return
	}
	if mt, _, _ := mime.ParseMediaType(r.Header.Get("Content-Type")); mt != "application/json" {
		http.Error(w, "want application/json", http.StatusUnsupportedMediaType)
		return
	}
	var l uiwindow.Look
	body, err := io.ReadAll(http.MaxBytesReader(w, r.Body, 1024))
	if err != nil || json.Unmarshal(body, &l) != nil || !lookKnown(l) {
		http.Error(w, "bad look", http.StatusBadRequest)
		return
	}
	if err := s.opts.Look.Save(l); err != nil {
		http.Error(w, "could not save", http.StatusInternalServerError)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
