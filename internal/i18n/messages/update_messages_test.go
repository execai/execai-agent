package messages

import (
	"strings"
	"testing"
)

// TestUpdateMessages_AllLocales — every execai update string exists in all five
// languages with the same placeholders and is translated.
func TestUpdateMessages_AllLocales(t *testing.T) {
	cats := map[string]map[string]string{
		"ru": ruUpdateMessages, "de": deUpdateMessages, "es": esUpdateMessages, "zh": zhUpdateMessages,
	}
	for k, en := range enUpdateMessages {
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
			if _, ok := enUpdateMessages[k]; !ok {
				t.Errorf("%s: %s is not in en", loc, k)
			}
		}
	}
}
