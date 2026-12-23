package chat

import "testing"

// Cyrillic arguments in a tool_call were cut mid-character and the terminal
// rendered the tail as garbage.
func TestTruncate_RuneSafe(t *testing.T) {
	s := "Ты — субагент, выполни задачу"
	got := truncate(s, 5)
	if want := "Ты — …"; got != want {
		t.Errorf("truncate = %q, ожидалось %q", got, want)
	}
	for _, r := range got {
		if r == '�' {
			t.Fatalf("обрезка разрезала символ: %q", got)
		}
	}
	if truncate("короткая", 100) != "короткая" {
		t.Error("короткая строка не должна меняться")
	}
}
