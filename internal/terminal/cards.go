package terminal

import (
	"fmt"

	"github.com/yoru0/capsa/internal/deck"
)

const (
	red   = "\033[31m"
	cyan  = "\033[36m"
	reset = "\033[0m"
)

func cardText(c deck.Card, width int) string {
	return fmt.Sprintf("%s%-*s%s", suitColor(c.Suit), width, c.Rank.String()+c.Suit.String(), reset)
}

func suitColor(s deck.Suit) string {
	if s == deck.Diamonds || s == deck.Hearts {
		return red
	}
	return cyan
}

func (u *ui) printCards(cards deck.Deck) {
	for _, c := range cards {
		fmt.Fprint(u.out, cardText(c, 0)+" ")
	}
}

func (u *ui) printHand(h deck.Deck) {
	for i, c := range h {
		fmt.Fprintf(u.out, "%d: %s  ", i+1, cardText(c, 3))
	}
	fmt.Fprintln(u.out)
}
