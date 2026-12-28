package game

import (
	"fmt"
	"testing"

	"github.com/yoru0/capsa/internal/deck"
)

func nameBob(g *Game, seats ...int) {
	for _, seat := range seats {
		g.players[seat].Name = "Bob"
	}
}

func TestRoundWinnerWhoSharesANameLeads(t *testing.T) {
	g := fourSinglesGame(t)
	nameBob(g, 0, 2)
	mustPlay(t, g, cd(deck.Four, deck.Diamonds))
	mustSkip(t, g)
	mustPlay(t, g, cd(deck.Six, deck.Diamonds))
	mustSkip(t, g)
	mustSkip(t, g)
	assertFreshRound(t, g, 2)
	if g.current != 2 {
		t.Errorf("current = %d, want 2", g.current)
	}
}

func TestStandingsWithASharedName(t *testing.T) {
	g := newTestGame(t,
		hand(threeOfSpades, cd(deck.Four, deck.Diamonds)),
		hand(cd(deck.Five, deck.Diamonds)),
		hand(cd(deck.Six, deck.Diamonds), cd(deck.Seven, deck.Diamonds)),
	)
	nameBob(g, 0, 2)
	mustPlay(t, g, cd(deck.Four, deck.Diamonds))
	mustPlay(t, g, cd(deck.Five, deck.Diamonds))
	if got, want := fmt.Sprint(g.Standings()), "[0 1 2]"; got != want {
		t.Errorf("Standings() = %s, want %s", got, want)
	}
}
