package deck

import "testing"

func TestNewDeck(t *testing.T) {
	d := NewDeck()
	if len(d) != 52 {
		t.Fatalf("len(NewDeck()) = %d, want 52", len(d))
	}
	seen := make(map[Card]bool)
	perSuit := make(map[Suit]int)
	perRank := make(map[Rank]int)
	for _, card := range d {
		if seen[card] {
			t.Errorf("duplicate card %v", card)
		}
		seen[card] = true
		perSuit[card.Suit]++
		perRank[card.Rank]++
	}
	for s := Diamonds; s <= Spades; s++ {
		if perSuit[s] != 13 {
			t.Errorf("suit %v has %d cards, want 13", s, perSuit[s])
		}
	}
	for r := Three; r <= Two; r++ {
		if perRank[r] != 4 {
			t.Errorf("rank %v has %d cards, want 4", r, perRank[r])
		}
	}
	if len(perSuit) != 4 || len(perRank) != 13 {
		t.Errorf("got %d suits and %d ranks, want 4 and 13", len(perSuit), len(perRank))
	}
}

func TestTwoIsTheHighestRank(t *testing.T) {
	order := []Rank{Three, Four, Five, Six, Seven, Eight, Nine, Ten, Jack, Queen, King, Ace, Two}
	for i := 1; i < len(order); i++ {
		if order[i] <= order[i-1] {
			t.Errorf("%v should rank above %v", order[i], order[i-1])
		}
	}
	if Two <= Ace {
		t.Errorf("2 should rank above A")
	}
}

func TestSpadesIsTheHighestSuit(t *testing.T) {
	d := Deck{
		{Rank: Seven, Suit: Spades},
		{Rank: Seven, Suit: Diamonds},
		{Rank: Seven, Suit: Hearts},
		{Rank: Seven, Suit: Clubs},
	}
	d.SortByRank()
	want := []string{"♦", "♣", "♥", "♠"}
	for i := range want {
		if got := d[i].Suit.String(); got != want[i] {
			t.Fatalf("suit order = %v, want %v", d, want)
		}
	}
}

func TestDeal(t *testing.T) {
	d := NewDeck()
	hands := d.Deal(4)
	if len(hands) != 4 {
		t.Fatalf("got %d hands, want 4", len(hands))
	}
	seen := make(map[Card]bool)
	for i, hand := range hands {
		if len(hand) != 13 {
			t.Errorf("hand %d has %d cards, want 13", i, len(hand))
		}
		for _, card := range hand {
			if seen[card] {
				t.Errorf("card %v dealt twice", card)
			}
			seen[card] = true
		}
	}
	if len(d) != 0 {
		t.Errorf("%d cards left in deck after dealing, want 0", len(d))
	}
}

func TestDealUnevenSplit(t *testing.T) {
	d := NewDeck()
	hands := d.Deal(3)
	want := []int{18, 17, 17}
	total := 0
	for i, hand := range hands {
		if len(hand) != want[i] {
			t.Errorf("hand %d has %d cards, want %d", i, len(hand), want[i])
		}
		total += len(hand)
	}
	if total != 52 {
		t.Errorf("dealt %d cards, want all 52", total)
	}
	if len(d) != 0 {
		t.Errorf("%d cards left in deck after dealing, want 0", len(d))
	}
}

func TestSortByRank(t *testing.T) {
	d := Deck{
		{Rank: Two, Suit: Diamonds},
		{Rank: Five, Suit: Spades},
		{Rank: Five, Suit: Diamonds},
		{Rank: Ace, Suit: Hearts},
	}
	d.SortByRank()
	want := Deck{
		{Rank: Five, Suit: Diamonds},
		{Rank: Five, Suit: Spades},
		{Rank: Ace, Suit: Hearts},
		{Rank: Two, Suit: Diamonds},
	}
	for i := range want {
		if d[i] != want[i] {
			t.Fatalf("sorted = %v, want %v", d, want)
		}
	}
}

func TestSorts(t *testing.T) {
	unsorted := func() Deck {
		return Deck{
			{Rank: Two, Suit: Diamonds},
			{Rank: Five, Suit: Spades},
			{Rank: Ace, Suit: Spades},
			{Rank: Five, Suit: Diamonds},
		}
	}
	tests := []struct {
		name string
		sort func(Deck)
		want Deck
	}{
		{
			name: "rank descending, suit ascending within a rank",
			sort: Deck.SortByRankDescending,
			want: Deck{
				{Rank: Two, Suit: Diamonds},
				{Rank: Ace, Suit: Spades},
				{Rank: Five, Suit: Diamonds},
				{Rank: Five, Suit: Spades},
			},
		},
		{
			name: "suit ascending, rank ascending within a suit",
			sort: Deck.SortBySuit,
			want: Deck{
				{Rank: Five, Suit: Diamonds},
				{Rank: Two, Suit: Diamonds},
				{Rank: Five, Suit: Spades},
				{Rank: Ace, Suit: Spades},
			},
		},
		{
			name: "suit descending, rank ascending within a suit",
			sort: Deck.SortBySuitDescending,
			want: Deck{
				{Rank: Five, Suit: Spades},
				{Rank: Ace, Suit: Spades},
				{Rank: Five, Suit: Diamonds},
				{Rank: Two, Suit: Diamonds},
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			d := unsorted()
			tt.sort(d)
			for i := range tt.want {
				if d[i] != tt.want[i] {
					t.Fatalf("sorted = %v, want %v", d, tt.want)
				}
			}
		})
	}
}

func TestStrings(t *testing.T) {
	tests := []struct {
		card Card
		want string
	}{
		{Card{Rank: Three, Suit: Spades}, "3♠"},
		{Card{Rank: Ten, Suit: Hearts}, "10♥"},
		{Card{Rank: Jack, Suit: Clubs}, "J♣"},
		{Card{Rank: Queen, Suit: Spades}, "Q♠"},
		{Card{Rank: Two, Suit: Diamonds}, "2♦"},
	}
	for _, tt := range tests {
		if got := tt.card.Rank.String() + tt.card.Suit.String(); got != tt.want {
			t.Errorf("card %v = %q, want %q", tt.card, got, tt.want)
		}
	}
}
