package game

import (
	"io"
	"os"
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
		t.Errorf("current = %d, want 1 (holder of 3♠)", g.current)
	}
	if len(g.threes) != 2 || len(g.threes[0]) != 0 || len(g.threes[1]) != 1 || g.threes[1][0] != player.ThreeOfSpades {
		t.Errorf("Threes = %v, want [[] [3♠]]", g.threes)
	}
	if len(g.players[1].Hand) != 1 {
		t.Errorf("Player 2 hand = %v, want only 5♥", g.players[1].Hand)
	}
}

func captureStdout(t *testing.T, f func()) string {
	t.Helper()
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	orig := os.Stdout
	os.Stdout = w
	f()
	os.Stdout = orig
	w.Close()
	out, err := io.ReadAll(r)
	if err != nil {
		t.Fatal(err)
	}
	return string(out)
}
