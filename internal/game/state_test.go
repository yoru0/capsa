package game

import (
	"slices"
	"testing"

	"github.com/yoru0/capsa/internal/combo"
	"github.com/yoru0/capsa/internal/deck"
)

func TestStateAtStart(t *testing.T) {
	g := newTestGame(t,
		hand(cd(deck.Three, deck.Hearts), cd(deck.Four, deck.Clubs)),
		hand(threeOfSpades, cd(deck.Five, deck.Spades)),
	)
	if got := g.Round(); got != 1 {
		t.Errorf("Round() = %d, want 1", got)
	}
	if got := g.Skips(); got != 0 {
		t.Errorf("Skips() = %d, want 0", got)
	}
	if got := g.ComboToBeat().Type; got != combo.None {
		t.Errorf("ComboToBeat() = %v, want None", got)
	}
	if got := g.History(); len(got) != 0 {
		t.Errorf("History() = %v, want empty", got)
	}
	if got := g.Players(); !slices.Equal(got, []string{"Player 1", "Player 2"}) {
		t.Errorf("Players() = %v, want [Player 1 Player 2]", got)
	}
	threes := g.Threes()
	if len(threes) != 2 || !slices.Equal(threes[0], hand(cd(deck.Three, deck.Hearts))) || !slices.Equal(threes[1], hand(threeOfSpades)) {
		t.Errorf("Threes() = %v, want [[3♥] [3♠]]", threes)
	}
	if got := g.Current(); got != 1 {
		t.Errorf("Current() = %d, want 1", got)
	}
}

func TestStateAfterPlayAndSkip(t *testing.T) {
	g := fourSinglesGame(t)
	mustPlay(t, g, cd(deck.Four, deck.Diamonds))
	mustSkip(t, g)

	if got := g.Skips(); got != 1 {
		t.Errorf("Skips() = %d, want 1", got)
	}
	if got := g.ComboToBeat().Power; got != cd(deck.Four, deck.Diamonds) {
		t.Errorf("ComboToBeat() power = %v, want 4♦", got)
	}
	h := g.History()
	if len(h) != 1 || h[0].Seat != 0 {
		t.Errorf("History() = %v, want the 4♦ played by Player 1", h)
	}
}

func TestCurrentIsNobodyWhenTheGameIsOver(t *testing.T) {
	if got := finishedGame(t).Current(); got != -1 {
		t.Errorf("Current() = %d, want -1", got)
	}
}

func TestStateReturnsCopies(t *testing.T) {
	g := fourSinglesGame(t)
	mustPlay(t, g, cd(deck.Four, deck.Diamonds))

	h := g.History()
	h[0].Seat = 2
	if g.History()[0].Seat != 0 {
		t.Errorf("changing History() changed the game")
	}

	threes := g.Threes()
	threes[0][0] = cd(deck.Two, deck.Spades)
	if g.Threes()[0][0] != threeOfSpades {
		t.Errorf("changing Threes() changed the game")
	}

	names := g.Players()
	names[0] = "Mallory"
	if g.Players()[0] != "Player 1" {
		t.Errorf("changing Players() changed the game")
	}
}
