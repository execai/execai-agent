package uiserve

import (
	"errors"
	"net/http"
	"strings"
	"testing"

	"github.com/velesbsdllc/agent-vbai/internal/uiwindow"
)

// The look goes from the window of one folder to that of another: a page
// says what was picked, the next page carries it ahead of the panel's script.
func TestLook_Carried(t *testing.T) {
	var kept uiwindow.Look
	var saves int
	var fail error
	h := newHarness(t, Options{Look: &LookOptions{
		Load: func() uiwindow.Look { return kept },
		Save: func(l uiwindow.Look) error {
			if fail == nil {
				kept = l
				saves++
			}
			return fail
		}}})
	post := func(body string, hdr map[string]string) int {
		t.Helper()
		all := map[string]string{"Content-Type": "application/json", "Origin": h.origin}
		for k, v := range hdr {
			all[k] = v
		}
		resp := h.req("POST", "/look", strings.NewReader(body), all)
		resp.Body.Close()
		return resp.StatusCode
	}
	good := `{"skin":"beseda","theme":"light","side":"off"}`
	if code := post(good, nil); code != http.StatusForbidden {
		t.Errorf("without the session: %d", code)
	}
	if _, page := h.body("GET", "/", nil, nil); strings.Contains(page, "execaiLook") {
		t.Error("the sign-in page tells the look")
	}
	h.login()
	for name, c := range map[string]struct {
		body string
		hdr  map[string]string
		want int
	}{
		"another origin": {good, map[string]string{"Origin": "http://evil.example"}, 403},
		"another port":   {good, map[string]string{"Origin": "http://127.0.0.1:1"}, 403},
		"no origin":      {good, map[string]string{"Origin": ""}, 403},
		"another host":   {good, map[string]string{"Host": "evil.example"}, 403},
		"a form":         {good, map[string]string{"Content-Type": "text/plain"}, 415},
		"unknown skin":   {`{"skin":"x\"></script>"}`, nil, 400},
		"unknown theme":  {`{"skin":"beseda","theme":"Dark"}`, nil, 400},
		"unknown side":   {`{"side":"left"}`, nil, 400},
		"not text":       {`{"skin":1}`, nil, 400},
		"not JSON":       {`skin`, nil, 400},
		"too long":       {`{"skin":"beseda","x":"` + strings.Repeat("a", 2000) + `"}`, nil, 400},
	} {
		if code := post(c.body, c.hdr); code != c.want {
			t.Errorf("%s: %d, want %d", name, code, c.want)
		}
	}
	if resp, _ := h.body("GET", "/look", nil, nil); resp.StatusCode != http.StatusMethodNotAllowed {
		t.Errorf("GET: %d", resp.StatusCode)
	}
	if saves != 0 {
		t.Fatalf("a refused request was kept: %+v", kept)
	}
	if code := post(good, nil); code != http.StatusNoContent || kept != (uiwindow.Look{Skin: "beseda", Theme: "light", Side: "off"}) {
		t.Fatalf("%d %+v", code, kept)
	}
	_, page := h.body("GET", "/", nil, nil)
	at := strings.Index(page, `window.execaiLook={"side":"off","skin":"beseda","theme":"light"}`)
	reads := strings.Index(page, `localStorage.getItem('execai:ui:skin')`)
	if at < 0 || reads < 0 || at > reads {
		t.Errorf("the look is at %d, the panel reads it at %d", at, reads)
	}
	// A file edited by hand puts nothing foreign into the page.
	kept = uiwindow.Look{Skin: "evil", Theme: "light"}
	if _, page := h.body("GET", "/", nil, nil); strings.Contains(page, "evil") || !strings.Contains(page, `"skin":"","theme":""`) {
		t.Error("an unknown value reached the page")
	}
	fail = errors.New("disk full")
	if code := post(good, nil); code != http.StatusInternalServerError {
		t.Errorf("not saved: %d", code)
	}
}

// The values taken here are the ones the embedded panel knows.
func TestLook_ValuesAreThePanels(t *testing.T) {
	for _, lang := range []string{"en", "ru"} {
		p := string(page(lang))
		if want := `skins = ["` + strings.Join(lookSkins, `","`) + `"]`; !strings.Contains(p, want) {
			t.Errorf("%s: the panel has other looks than %s", lang, want)
		}
		if !strings.Contains(p, `winStore('side', winSideOff ? 'off' : 'on')`) || !strings.Contains(p, `localStorage.setItem('execai:ui:' + k, v)`) {
			t.Errorf("%s: the panel keeps the look another way", lang)
		}
	}
}
