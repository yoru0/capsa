package player

import (
	"fmt"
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
		if pl.Id != i {
			t.Errorf("player %d has Id %d", i, pl.Id)
		}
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

func TestRemoveThree(t *testing.T) {
	p := Players{
		{Name: "Player 1", Hand: deck.Deck{
			{Rank: deck.Three, Suit: deck.Diamonds},
			{Rank: deck.Three, Suit: deck.Spades},
			{Rank: deck.Nine, Suit: deck.Clubs},
		}},
		{Name: "Player 2", Hand: deck.Deck{{Rank: deck.King, Suit: deck.Hearts}}},
	}
	p.RemoveThree()
	for _, pl := range p {
		for _, card := range pl.Hand {
			if card.Rank == deck.Three {
				t.Errorf("%s still holds %v", pl.Name, card)
			}
		}
	}
	if len(p[0].Hand) != 1 || len(p[1].Hand) != 1 {
		t.Fatalf("hand sizes = %d, %d; want 1, 1", len(p[0].Hand), len(p[1].Hand))
	}
	if want := (deck.Card{Rank: deck.Nine, Suit: deck.Clubs}); p[0].Hand[0] != want {
		t.Errorf("Player 1 kept %v, want %v", p[0].Hand[0], want)
	}
	if want := (deck.Card{Rank: deck.King, Suit: deck.Hearts}); p[1].Hand[0] != want {
		t.Errorf("Player 2 kept %v, want %v", p[1].Hand[0], want)
	}
}

func TestThreeOfSpadesHolderLeadsAfterDiscarding(t *testing.T) {
	p := Players{
		{Id: 0, Name: "Player 1", Hand: deck.Deck{{Rank: deck.Three, Suit: deck.Hearts}, {Rank: deck.Four, Suit: deck.Clubs}}},
		{Id: 1, Name: "Player 2", Hand: deck.Deck{{Rank: deck.Five, Suit: deck.Spades}}},
		{Id: 2, Name: "Player 3", Hand: deck.Deck{{Rank: deck.Three, Suit: deck.Spades}, {Rank: deck.Ace, Suit: deck.Diamonds}}},
		{Id: 3, Name: "Player 4", Hand: deck.Deck{{Rank: deck.Two, Suit: deck.Hearts}}},
	}
	first := p.WhoPlaysFirst()
	p.RemoveThree()
	if first != 2 {
		t.Fatalf("first player = %d, want 2", first)
	}
	for _, card := range p[first].Hand {
		if card.Rank == deck.Three && card.Suit == deck.Spades {
			t.Errorf("%s still holds 3♠", p[first].Name)
		}
	}
}

func TestRemovePlayedCards(t *testing.T) {
	p := Player{Hand: deck.Deck{
		{Rank: deck.Four, Suit: deck.Diamonds},
		{Rank: deck.Five, Suit: deck.Diamonds},
		{Rank: deck.Six, Suit: deck.Diamonds},
		{Rank: deck.Seven, Suit: deck.Diamonds},
	}}
	p.RemovePlayedCards([]int{0, 2})
	want := deck.Deck{
		{Rank: deck.Five, Suit: deck.Diamonds},
		{Rank: deck.Seven, Suit: deck.Diamonds},
	}
	if len(p.Hand) != len(want) || p.Hand[0] != want[0] || p.Hand[1] != want[1] {
		t.Errorf("hand = %v, want %v", p.Hand, want)
	}
}

func TestCheckPickedCardIsValid(t *testing.T) {
	p := Player{Hand: deck.Deck{
		{Rank: deck.Four, Suit: deck.Diamonds},
		{Rank: deck.Five, Suit: deck.Diamonds},
		{Rank: deck.Six, Suit: deck.Diamonds},
	}}
	tests := []struct {
		name      string
		parts     []string
		wantValid bool
		wantPicks []int
	}{
		{"empty is skip", nil, true, nil},
		{"one card", []string{"2"}, true, []int{1}},
		{"several cards", []string{"3", "1"}, true, []int{2, 0}},
		{"zero", []string{"0"}, false, nil},
		{"past end", []string{"4"}, false, nil},
		{"not a number", []string{"a"}, false, nil},
		{"duplicate", []string{"1", "1"}, false, nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			picks, cards, valid := p.checkPickedCardIsValid(tt.parts)
			if valid != tt.wantValid {
				t.Fatalf("valid = %v, want %v", valid, tt.wantValid)
			}
			if !valid {
				return
			}
			if len(picks) != len(tt.wantPicks) {
				t.Fatalf("picks = %v, want %v", picks, tt.wantPicks)
			}
			for i := range picks {
				if picks[i] != tt.wantPicks[i] || cards[i] != p.Hand[picks[i]] {
					t.Errorf("picks = %v cards = %v, want picks %v", picks, cards, tt.wantPicks)
				}
			}
		})
	}
}
