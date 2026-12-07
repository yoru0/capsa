package terminal

import (
	"strings"
	"testing"
)

func runMenu(input string) string {
	u, out := newTestUI(input)
	u.menu()
	return out.String()
}

func TestMenuRejectsLettersOnce(t *testing.T) {
	out := runMenu("abc\n")
	if n := strings.Count(out, "Invalid input. Please enter a number."); n != 1 {
		t.Errorf("error printed %d times for one bad line, want 1. Output:\n%s", n, out)
	}
}

func TestMenuOutOfRangeChoice(t *testing.T) {
	out := runMenu("5\n")
	if !strings.Contains(out, "Please enter 1 or 2.") {
		t.Errorf("missing out-of-range message. Output:\n%s", out)
	}
	if strings.Contains(out, "10") {
		t.Errorf("output contains a stray \"10\". Output:\n%s", out)
	}
}

func TestMenuExit(t *testing.T) {
	out := runMenu("2\n")
	if !strings.Contains(out, "Exiting") {
		t.Errorf("choosing 2 should exit. Output:\n%s", out)
	}
}
