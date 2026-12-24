package uiwindow

import (
	"os"
	"testing"
)

func TestLook(t *testing.T) {
	dir := t.TempDir()
	if l := LoadLook(dir); l != (Look{}) {
		t.Errorf("nothing chosen: %+v", l)
	}
	want := Look{Skin: "beseda", Theme: "light", Side: "off"}
	if err := SaveLook(dir, want); err != nil {
		t.Fatal(err)
	}
	if l := LoadLook(dir); l != want {
		t.Errorf("%+v", l)
	}
	if keys := Keys(dir); len(keys) != 0 {
		t.Errorf("taken for a folder: %v", keys)
	}
	_ = os.WriteFile(lookFile(dir), []byte(`{"skin":`), 0o600)
	if l := LoadLook(dir); l != (Look{}) {
		t.Errorf("a broken file: %+v", l)
	}
}
