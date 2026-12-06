package combo

import (
	"slices"

	"github.com/yoru0/capsa/internal/deck"
)

type Type int

const (
	None Type = iota
	Skip
	Single
	Pair
	Triple
	Straight
	Flush
	FullHouse
	FourOfAKind
	StraightFlush
)

func (t Type) String() string {
	switch t {
	case None:
		return "None"
	case Skip:
		return "Skip"
	case Single:
		return "Single"
	case Pair:
		return "Pair"
	case Triple:
		return "Triple"
	case Straight:
		return "Straight"
	case Flush:
		return "Flush"
	case FullHouse:
		return "Full House"
	case FourOfAKind:
		return "Four of a Kind"
	case StraightFlush:
		return "Straight Flush"
	default:
		return "Unknown"
	}
}

type Combo struct {
	Type  Type
	Cards deck.Deck
	Power deck.Card
}

func New(cards deck.Deck) (Combo, bool) {
	cards = slices.Clone(cards)
	cards.SortByRank()

	switch len(cards) {
	case 0:
		return Combo{Type: Skip, Cards: cards}, true
	case 1:
		return Combo{Type: Single, Cards: cards, Power: cards[0]}, true
	case 2:
		if isPair(cards) {
			return Combo{Type: Pair, Cards: cards, Power: cards[1]}, true
		}
	case 3:
		if isTriple(cards) {
			return Combo{Type: Triple, Cards: cards, Power: cards[2]}, true
		}
	case 5:
		switch {
		case isStraightFlush(cards):
			return Combo{Type: StraightFlush, Cards: cards, Power: cards[4]}, true
		case isFourOfAKind(cards):
			return Combo{Type: FourOfAKind, Cards: cards, Power: cards[3]}, true
		case isFullHouse(cards):
			return Combo{Type: FullHouse, Cards: cards, Power: cards[2]}, true
		case isFlush(cards):
			return Combo{Type: Flush, Cards: cards, Power: cards[4]}, true
		case isStraight(cards):
			return Combo{Type: Straight, Cards: cards, Power: cards[4]}, true
		}
	}
	return Combo{Type: None}, false
}
