package messages

import (
	"strings"
	"testing"
)

// TestFolderMessages_AllLocales — every string of the folder choice exists in all five
// languages with the same placeholders and is translated.
func TestFolderMessages_AllLocales(t *testing.T) {
	cats := map[string]map[string]string{
		"ru": ruFolderMessages, "de": deFolderMessages, "es": esFolderMessages, "zh": zhFolderMessages,
	}
	for k, en := range enFolderMessages {
		for loc, cat := range cats {
			v, ok := cat[k]
			if !ok || strings.TrimSpace(v) == "" {
				t.Errorf("%s: %s missing", loc, k)
				continue
			}
			if verbs(v) != verbs(en) {
				t.Errorf("%s: %s placeholders %q, en %q", loc, k, verbs(v), verbs(en))
			}
			if v == en {
				t.Errorf("%s: %s is the English text", loc, k)
			}
		}
	}
	for loc, cat := range cats {
		for k := range cat {
			if _, ok := enFolderMessages[k]; !ok {
				t.Errorf("%s: %s is not in en", loc, k)
			}
		}
	}
}
