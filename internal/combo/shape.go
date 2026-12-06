package combo

import (
	"slices"

	"github.com/yoru0/capsa/internal/deck"
)

func isPair(cards deck.Deck) bool {
	return len(cards) == 2 && cards[0].Rank == cards[1].Rank
}

func isTriple(cards deck.Deck) bool {
	return len(cards) == 3 && cards[0].Rank == cards[1].Rank && cards[1].Rank == cards[2].Rank
}

func isStraight(cards deck.Deck) bool {
	if len(cards) != 5 {
		return false
	}
	r := sortedRanks(cards)
	for i := 1; i < len(r); i++ {
		if r[i] != r[i-1]+1 {
			return false
		}
	}
	return true
}

func isFlush(cards deck.Deck) bool {
	if len(cards) != 5 {
		return false
	}
	for _, c := range cards[1:] {
		if c.Suit != cards[0].Suit {
			return false
		}
	}
	return true
}

func isFullHouse(cards deck.Deck) bool {
	if len(cards) != 5 {
		return false
	}
	r := sortedRanks(cards)
	tripleFirst := r[0] == r[2] && r[3] == r[4] && r[2] != r[3]
	pairFirst := r[0] == r[1] && r[2] == r[4] && r[1] != r[2]
	return tripleFirst || pairFirst
}

func isFourOfAKind(cards deck.Deck) bool {
	if len(cards) != 5 {
		return false
	}
	r := sortedRanks(cards)
	return r[0] == r[3] || r[1] == r[4]
}

func isStraightFlush(cards deck.Deck) bool {
	return isStraight(cards) && isFlush(cards)
}

func sortedRanks(cards deck.Deck) []deck.Rank {
	r := make([]deck.Rank, len(cards))
	for i, c := range cards {
		r[i] = c.Rank
	}
	slices.Sort(r)
	return r
}
