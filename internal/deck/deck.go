package deck

import (
	"cmp"
	"math/rand"
	"slices"
)

type Deck []Card

func NewDeck() Deck {
	var d Deck
	for s := Diamonds; s <= Spades; s++ {
		for r := Three; r <= Two; r++ {
			d = append(d, Card{Suit: s, Rank: r})
		}
	}
	return d
}

func (d Deck) Shuffle() {
	rand.Shuffle(len(d), func(i, j int) { d[i], d[j] = d[j], d[i] })
}

func (d Deck) SortByRank() {
	slices.SortFunc(d, func(a, b Card) int {
		return cmp.Or(cmp.Compare(a.Rank, b.Rank), cmp.Compare(a.Suit, b.Suit))
	})
}

func (d Deck) SortByRankDescending() {
	slices.SortFunc(d, func(a, b Card) int {
		return cmp.Or(cmp.Compare(b.Rank, a.Rank), cmp.Compare(a.Suit, b.Suit))
	})
}

func (d Deck) SortBySuit() {
	slices.SortFunc(d, func(a, b Card) int {
		return cmp.Or(cmp.Compare(a.Suit, b.Suit), cmp.Compare(a.Rank, b.Rank))
	})
}

func (d Deck) SortBySuitDescending() {
	slices.SortFunc(d, func(a, b Card) int {
		return cmp.Or(cmp.Compare(b.Suit, a.Suit), cmp.Compare(a.Rank, b.Rank))
	})
}

func (d *Deck) Deal(players int) []Deck {
	hands := make([]Deck, players)
	for i, card := range *d {
		hands[i%players] = append(hands[i%players], card)
	}
	*d = (*d)[:0]
	return hands
}
