package deck

import (
	"math/rand"
	"sort"
)

type Deck []Card

func NewDeck() Deck {
	var d Deck
	for i := Diamonds; i <= Spades; i++ {
		for j := Three; j <= Two; j++ {
			d = append(d, Card{Suit: i, Rank: j})
		}
	}
	return d
}

func (d Deck) ShuffleDeck() {
	rand.Shuffle(len(d), func(i, j int) { d[i], d[j] = d[j], d[i] })
}

func (d Deck) SortDeckByRankAscending() {
	sort.Slice(d, func(i, j int) bool {
		if d[i].Rank != d[j].Rank {
			return d[i].Rank < d[j].Rank
		}
		return d[i].Suit < d[j].Suit
	})
}

func (d Deck) SortDeckByRankDescending() {
	sort.Slice(d, func(i, j int) bool {
		if d[i].Rank != d[j].Rank {
			return d[i].Rank > d[j].Rank
		}
		return d[i].Suit < d[j].Suit
	})
}

func (d Deck) SortDeckBySuitAscending() {
	sort.Slice(d, func(i, j int) bool {
		if d[i].Suit != d[j].Suit {
			return d[i].Suit < d[j].Suit
		}
		return d[i].Rank < d[j].Rank
	})
}

func (d Deck) SortDeckBySuitDescending() {
	sort.Slice(d, func(i, j int) bool {
		if d[i].Suit != d[j].Suit {
			return d[i].Suit > d[j].Suit
		}
		return d[i].Rank < d[j].Rank
	})
}

func (d *Deck) DealDeck(players int) []Deck {
	hands := make([]Deck, players)
	for i, card := range *d {
		hands[i%players] = append(hands[i%players], card)
	}
	*d = (*d)[:0]
	return hands
}
