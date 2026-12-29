package terminal

import (
	"bufio"
	"strings"
	"testing"

	"github.com/yoru0/capsa/internal/deck"
)

var threeOfSpades = deck.Card{Rank: deck.Three, Suit: deck.Spades}

func newTestUI(input string) (*ui, *strings.Builder) {
	var out strings.Builder
	return &ui{in: bufio.NewReader(strings.NewReader(input)), out: &out}, &out
}

func cd(r deck.Rank, s deck.Suit) deck.Card {
	return deck.Card{Rank: r, Suit: s}
}

func hand(cards ...deck.Card) deck.Deck {
	return deck.Deck(cards)
}

func assertOutputContains(t *testing.T, output string, fragments ...string) {
	t.Helper()
	for _, f := range fragments {
		if !strings.Contains(output, f) {
			t.Errorf("output missing %q. Output:\n%s", f, output)
		}
	}
}
