package game

import (
	"testing"

	"github.com/yoru0/capsa/internal/deck"
	"github.com/yoru0/capsa/internal/player"
)

func TestNewKeepsDiscardedThrees(t *testing.T) {
	g := New(player.Players{
		{Name: "Player 1", Hand: deck.Deck{{Rank: deck.Four, Suit: deck.Clubs}}},
		{Name: "Player 2", Hand: deck.Deck{{Rank: deck.Three, Suit: deck.Spades}, {Rank: deck.Five, Suit: deck.Hearts}}},
	})

	if g.current != 1 {
		t.Errorf("current = %d, want 1 (holder of the lowest card)", g.current)
	}
	if len(g.threes) != 2 || len(g.threes[0]) != 0 || len(g.threes[1]) != 1 || g.threes[1][0] != threeOfSpades {
		t.Errorf("Threes = %v, want [[] [3♠]]", g.threes)
	}
	if len(g.players[1].Hand) != 1 {
		t.Errorf("Player 2 hand = %v, want only 5♥", g.players[1].Hand)
	}
}

func TestCurrentIsTheOpeningSeat(t *testing.T) {
	g := newTestGame(t,
		hand(cd(deck.Three, deck.Hearts), cd(deck.Four, deck.Clubs)),
		hand(cd(deck.Three, deck.Diamonds), cd(deck.Five, deck.Spades)),
	)
	if got := g.Current(); got != 1 {
		t.Errorf("Current() = %d, want 1", got)
	}
	assertPublicState(t, g, View{
		Players: []PlayerView{
			{Name: "Player 1", Cards: 1, Threes: hand(cd(deck.Three, deck.Hearts))},
			{Name: "Player 2", Cards: 1, Threes: hand(cd(deck.Three, deck.Diamonds))},
		},
		Current: 1,
		Round:   1,
	})
}

func TestCurrentIsNobodyWhenTheGameIsOver(t *testing.T) {
	if got := finishedGame(t).Current(); got != -1 {
		t.Errorf("Current() = %d, want -1", got)
	}
}
