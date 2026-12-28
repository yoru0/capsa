package terminal

import (
	"bufio"
	"errors"
	"io"
	"strings"
	"testing"
	"testing/iotest"

	"github.com/yoru0/capsa/internal/deck"
)

const inputClosed = "Input closed. Game ended."

func assertGameEnded(t *testing.T, output string) {
	t.Helper()
	if !strings.HasSuffix(output, inputClosed+"\n") {
		t.Errorf("output does not end with %q. Output:\n%s", inputClosed, output)
	}
	if n := strings.Count(output, "1. New Game"); n != 1 {
		t.Errorf("menu shown %d times, want 1", n)
	}
	if strings.Contains(output, "Winners:") {
		t.Errorf("standings shown for an unfinished game. Output:\n%s", output)
	}
}

func TestInputEndsWhileLeaderChooses(t *testing.T) {
	out := runMenu("1\n\n\n")
	assertGameEnded(t, out)
	if n := strings.Count(out, "Choose your cards"); n != 1 {
		t.Errorf("asked to choose %d times, want 1", n)
	}
}

func TestInputEndsWhileFollowerChooses(t *testing.T) {
	g := followingGame(t, threeCardHand(), cd(deck.King, deck.Spades))
	res := chooseWithInput(g, "")
	if !errors.Is(res.err, io.EOF) {
		t.Errorf("error = %v, want %v", res.err, io.EOF)
	}
	if res.skipped {
		t.Error("player was made to skip")
	}
	if g.View(0).Players[0].Skipped {
		t.Error("player was marked as skipped")
	}
}

func TestInputEndsAtPassTo(t *testing.T) {
	out := runMenu("1\n\n")
	assertGameEnded(t, out)
	assertOutputContains(t, out, "Pass to")
	if strings.Contains(out, "Choose your cards") || strings.Contains(out, "] ~") {
		t.Errorf("hand shown after input ended. Output:\n%s", out)
	}
}

func TestInputEndsAtPressEnterToContinue(t *testing.T) {
	t.Run("before the first turn", func(t *testing.T) {
		out := runMenu("1\n")
		assertGameEnded(t, out)
		if strings.Contains(out, "Pass to") {
			t.Errorf("game went on after input ended. Output:\n%s", out)
		}
	})
	t.Run("after a move", func(t *testing.T) {
		out := runMenu("1\n\n\n1\n")
		assertGameEnded(t, out)
		assertOutputContains(t, out, "You played: ")
		if n := strings.Count(out, "Pass to"); n != 1 {
			t.Errorf("passed to %d players, want 1", n)
		}
	})
}

func TestUnreadableInputEndsGame(t *testing.T) {
	var out strings.Builder
	in := io.MultiReader(strings.NewReader("1\n\n\n"), iotest.ErrReader(errors.New("broken")))
	u := &ui{in: bufio.NewReader(in), out: &out}
	u.menu()
	assertGameEnded(t, out.String())
}

func TestLastLineWithoutEnterCounts(t *testing.T) {
	res := chooseWithInput(leadingGame(threeCardHand()), "1")
	assertPlayed(t, res, cd(deck.Four, deck.Diamonds))
}

func TestInputEndsAtMenu(t *testing.T) {
	out := runMenu("")
	if strings.Contains(out, inputClosed) {
		t.Errorf("menu should quit silently. Output:\n%s", out)
	}
	if n := strings.Count(out, "1. New Game"); n != 1 {
		t.Errorf("menu shown %d times, want 1", n)
	}
}
