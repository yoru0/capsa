package terminal

import (
	"testing"

	"github.com/yoru0/capsa/internal/deck"
)

func TestCardText(t *testing.T) {
	tests := []struct {
		name  string
		card  deck.Card
		width int
		want  string
	}{
		{"diamonds are red", cd(deck.Four, deck.Diamonds), 0, "\033[31m4♦\033[0m"},
		{"hearts are red", cd(deck.King, deck.Hearts), 0, "\033[31mK♥\033[0m"},
		{"clubs are cyan", cd(deck.Ace, deck.Clubs), 0, "\033[36mA♣\033[0m"},
		{"spades are cyan", cd(deck.Two, deck.Spades), 0, "\033[36m2♠\033[0m"},
		{"padded inside the color", cd(deck.Four, deck.Diamonds), 3, "\033[31m4♦ \033[0m"},
		{"ten fills the width", cd(deck.Ten, deck.Spades), 3, "\033[36m10♠\033[0m"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := cardText(tt.card, tt.width); got != tt.want {
				t.Errorf("cardText(%v, %d) = %q, want %q", tt.card, tt.width, got, tt.want)
			}
		})
	}
}

func TestPrintHand(t *testing.T) {
	u, out := newTestUI("")
	u.printHand(hand(cd(deck.Four, deck.Diamonds), cd(deck.Ten, deck.Spades)))
	want := "1: \033[31m4♦ \033[0m  2: \033[36m10♠\033[0m  \n"
	if out.String() != want {
		t.Errorf("printHand = %q, want %q", out.String(), want)
	}
}
