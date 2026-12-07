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
	cur := g.Current()
	if cur.Name != "Player 2" || !slices.Equal(cur.Hand, hand(cd(deck.Five, deck.Spades))) {
		t.Errorf("Current() = %+v, want Player 2 holding 5♠", cur)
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
	if len(h) != 1 || h[0].Player != "Player 1" {
		t.Errorf("History() = %v, want the 4♦ played by Player 1", h)
	}
}

func TestStateReturnsCopies(t *testing.T) {
	g := fourSinglesGame(t)
	mustPlay(t, g, cd(deck.Four, deck.Diamonds))

	cur := g.Current()
	cur.Hand[0] = cd(deck.Two, deck.Spades)
	cur.Name = "Mallory"
	if again := g.Current(); again.Name != "Player 2" || again.Hand[0] != cd(deck.Five, deck.Diamonds) {
		t.Errorf("changing Current() changed the game: %+v", again)
	}

	h := g.History()
	h[0].Player = "Mallory"
	if g.History()[0].Player != "Player 1" {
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
