package game

import (
	"io"
	"os"
	"strings"
	"testing"

	"github.com/yoru0/capsa/internal/combo"
	"github.com/yoru0/capsa/internal/deck"
	"github.com/yoru0/capsa/internal/player"
)

func TestNewGameKeepsDiscardedThrees(t *testing.T) {
	g := NewGameWithPlayers(player.Players{
		{Name: "Player 1", Hand: deck.Deck{{Rank: deck.Four, Suit: deck.Clubs}}},
		{Name: "Player 2", Hand: deck.Deck{{Rank: deck.Three, Suit: deck.Spades}, {Rank: deck.Five, Suit: deck.Hearts}}},
	})

	if g.CurrIndex != 1 {
		t.Errorf("CurrIndex = %d, want 1 (holder of 3♠)", g.CurrIndex)
	}
	if len(g.Threes) != 2 || len(g.Threes[0]) != 0 || len(g.Threes[1]) != 1 || g.Threes[1][0] != player.ThreeOfSpades {
		t.Errorf("Threes = %v, want [[] [3♠]]", g.Threes)
	}
	if len(g.Players[1].Hand) != 1 {
		t.Errorf("Player 2 hand = %v, want only 5♥", g.Players[1].Hand)
	}
}

func TestCheckGameDetailsShowsComboToBeat(t *testing.T) {
	g := Game{
		Players: player.Players{{Name: "Player 1"}},
		ComboPlayed: combo.Combo{
			Type:  combo.Single,
			Cards: deck.Deck{{Rank: deck.Four, Suit: deck.Diamonds}},
			Power: deck.Card{Rank: deck.Four, Suit: deck.Diamonds},
		},
		ComboToBeat: combo.Combo{
			Type:  combo.Pair,
			Cards: deck.Deck{{Rank: deck.King, Suit: deck.Clubs}, {Rank: deck.King, Suit: deck.Spades}},
			Power: deck.Card{Rank: deck.King, Suit: deck.Spades},
		},
	}

	out := captureStdout(t, func() { g.CheckGameDetails(0) })

	_, toBeat, found := strings.Cut(out, `"ComboToBeat"`)
	if !found {
		t.Fatalf("output has no ComboToBeat section:\n%s", out)
	}
	if !strings.Contains(toBeat, `"Type": "Pair"`) {
		t.Errorf("ComboToBeat section should show the Pair being beaten, got:\n%s", toBeat)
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
