package player

import (
	"fmt"
	"slices"
	"testing"

	"github.com/yoru0/capsa/internal/deck"
)

func TestDeal(t *testing.T) {
	for n := 2; n <= 4; n++ {
		t.Run(fmt.Sprintf("%d players", n), func(t *testing.T) {
			p := Deal([]string{"Ana", "Budi", "Citra", "Dewi"}[:n])
			if len(p) != n {
				t.Fatalf("got %d players, want %d", len(p), n)
			}
			seen := make(map[deck.Card]bool)
			for _, pl := range p {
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
		})
	}
}

func TestDealKeepsNamesInOrder(t *testing.T) {
	want := []string{"Ana", "Budi", "Citra"}
	var got []string
	for _, pl := range Deal(want) {
		got = append(got, pl.Name)
	}
	if !slices.Equal(got, want) {
		t.Errorf("names = %q, want %q", got, want)
	}
}

func TestDealHandsAreSorted(t *testing.T) {
	for _, pl := range Deal([]string{"Ana", "Budi", "Citra", "Dewi"}) {
		for i := 1; i < len(pl.Hand); i++ {
			prev, curr := pl.Hand[i-1], pl.Hand[i]
			if curr.Rank < prev.Rank || (curr.Rank == prev.Rank && curr.Suit <= prev.Suit) {
				t.Errorf("%s hand not sorted at %d: %v", pl.Name, i, pl.Hand)
				break
			}
		}
	}
}

func TestFirstToPlay(t *testing.T) {
	tests := []struct {
		name  string
		hands []deck.Deck
		want  int
	}{
		{
			name: "3♦ leads in a 4-player game",
			hands: []deck.Deck{
				{{Rank: deck.Three, Suit: deck.Spades}},
				{{Rank: deck.Three, Suit: deck.Clubs}},
				{{Rank: deck.Nine, Suit: deck.Clubs}, {Rank: deck.Three, Suit: deck.Diamonds}},
				{{Rank: deck.Four, Suit: deck.Diamonds}},
			},
			want: 2,
		},
		{
			name: "3♣ leads when 3♦ is left over",
			hands: []deck.Deck{
				{{Rank: deck.Three, Suit: deck.Spades}},
				{{Rank: deck.Three, Suit: deck.Clubs}},
			},
			want: 1,
		},
		{
			name: "4♦ leads when no three was dealt",
			hands: []deck.Deck{
				{{Rank: deck.Four, Suit: deck.Hearts}},
				{{Rank: deck.Four, Suit: deck.Diamonds}},
			},
			want: 1,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			p := make(Players, len(tt.hands))
			for i, h := range tt.hands {
				p[i].Hand = h
			}
			if got := p.FirstToPlay(); got != tt.want {
				t.Errorf("FirstToPlay() = %d, want %d", got, tt.want)
			}
		})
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
