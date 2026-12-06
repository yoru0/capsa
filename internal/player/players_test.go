package player

import (
	"fmt"
	"slices"
	"testing"

	"github.com/yoru0/capsa/internal/deck"
)

func TestNewPlayers(t *testing.T) {
	p := NewPlayers(4)
	if len(p) != 4 {
		t.Fatalf("got %d players, want 4", len(p))
	}
	seen := make(map[deck.Card]bool)
	for i, pl := range p {
		if want := fmt.Sprintf("Player %d", i+1); pl.Name != want {
			t.Errorf("player %d is named %q, want %q", i, pl.Name, want)
		}
		if len(pl.Hand) != 13 {
			t.Errorf("%s has %d cards, want 13", pl.Name, len(pl.Hand))
		}
		for _, card := range pl.Hand {
			if seen[card] {
				t.Errorf("card %v dealt twice", card)
			}
			seen[card] = true
		}
	}
	if len(seen) != 52 {
		t.Errorf("dealt %d distinct cards, want 52", len(seen))
	}
}

func TestNewPlayersHandsAreSorted(t *testing.T) {
	for _, pl := range NewPlayers(4) {
		for i := 1; i < len(pl.Hand); i++ {
			prev, curr := pl.Hand[i-1], pl.Hand[i]
			if curr.Rank < prev.Rank || (curr.Rank == prev.Rank && curr.Suit <= prev.Suit) {
				t.Errorf("%s hand not sorted at %d: %v", pl.Name, i, pl.Hand)
				break
			}
		}
	}
}

func TestWhoPlaysFirst(t *testing.T) {
	p := Players{
		{Name: "Player 1", Hand: deck.Deck{{Rank: deck.Three, Suit: deck.Hearts}}},
		{Name: "Player 2", Hand: deck.Deck{{Rank: deck.Four, Suit: deck.Spades}}},
		{Name: "Player 3", Hand: deck.Deck{{Rank: deck.Three, Suit: deck.Spades}}},
	}
	if got := p.WhoPlaysFirst(); got != 2 {
		t.Errorf("WhoPlaysFirst() = %d, want 2", got)
	}
}

func TestDiscardThrees(t *testing.T) {
	p := Players{
		{Name: "Player 1", Hand: deck.Deck{
			{Rank: deck.Three, Suit: deck.Diamonds},
			{Rank: deck.Three, Suit: deck.Spades},
			{Rank: deck.Nine, Suit: deck.Clubs},
		}},
		{Name: "Player 2", Hand: deck.Deck{{Rank: deck.King, Suit: deck.Hearts}}},
	}

	threes := p.DiscardThrees()

	wantThrees := []deck.Deck{
		{{Rank: deck.Three, Suit: deck.Diamonds}, {Rank: deck.Three, Suit: deck.Spades}},
		nil,
	}
	if len(threes) != len(wantThrees) {
		t.Fatalf("got threes for %d players, want %d", len(threes), len(wantThrees))
	}
	for i := range wantThrees {
		if !slices.Equal(threes[i], wantThrees[i]) {
			t.Errorf("%s discarded %v, want %v", p[i].Name, threes[i], wantThrees[i])
		}
	}
	wantHands := []deck.Deck{
		{{Rank: deck.Nine, Suit: deck.Clubs}},
		{{Rank: deck.King, Suit: deck.Hearts}},
	}
	for i := range wantHands {
		if !slices.Equal(p[i].Hand, wantHands[i]) {
			t.Errorf("%s kept %v, want %v", p[i].Name, p[i].Hand, wantHands[i])
		}
	}
}

func TestRemoveCards(t *testing.T) {
	p := Player{Hand: deck.Deck{
		{Rank: deck.Four, Suit: deck.Diamonds},
		{Rank: deck.Five, Suit: deck.Diamonds},
		{Rank: deck.Six, Suit: deck.Diamonds},
		{Rank: deck.Seven, Suit: deck.Diamonds},
	}}
	picks := []int{0, 2}

	p.RemoveCards(picks)

	want := deck.Deck{
		{Rank: deck.Five, Suit: deck.Diamonds},
		{Rank: deck.Seven, Suit: deck.Diamonds},
	}
	if !slices.Equal(p.Hand, want) {
		t.Errorf("hand = %v, want %v", p.Hand, want)
	}
	if !slices.Equal(picks, []int{0, 2}) {
		t.Errorf("RemoveCards reordered its picks to %v", picks)
	}
}
