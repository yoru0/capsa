package player

import (
	"bufio"
	"io"
	"os"
	"strings"
	"testing"

	"github.com/yoru0/capsa/internal/combo"
	"github.com/yoru0/capsa/internal/deck"
	"github.com/yoru0/capsa/internal/design"
)

type pickResult struct {
	played combo.Combo
	cards  deck.Deck
	output string
}

func pickWithInput(t *testing.T, p *Player, toBeat combo.Combo, input string) pickResult {
	t.Helper()

	savedInput, savedStdout := design.Input, os.Stdout
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	design.Input = bufio.NewReader(strings.NewReader(input))
	os.Stdout = w
	defer func() {
		design.Input, os.Stdout = savedInput, savedStdout
	}()

	captured := make(chan string)
	go func() {
		b, _ := io.ReadAll(r)
		captured <- string(b)
	}()

	played, cards := p.PickCard(toBeat)
	w.Close()
	return pickResult{played: played, cards: cards, output: <-captured}
}

func card(r deck.Rank, s deck.Suit) deck.Card {
	return deck.Card{Rank: r, Suit: s}
}

func threeCardHand() *Player {
	return &Player{Name: "Player 1", Hand: deck.Deck{
		card(deck.Four, deck.Diamonds),
		card(deck.Five, deck.Diamonds),
		card(deck.Ace, deck.Diamonds),
	}}
}

var noComboToBeat = combo.Combo{Type: combo.None}

func singleToBeat(c deck.Card) combo.Combo {
	return combo.Combo{Type: combo.Single, Cards: deck.Deck{c}, Power: c}
}

func assertOutputContains(t *testing.T, output string, fragments ...string) {
	t.Helper()
	for _, f := range fragments {
		if !strings.Contains(output, f) {
			t.Errorf("output missing %q. Output:\n%s", f, output)
		}
	}
}

func assertHand(t *testing.T, p *Player, want ...deck.Card) {
	t.Helper()
	if len(p.Hand) != len(want) {
		t.Fatalf("hand = %v, want %v", p.Hand, want)
	}
	for i := range want {
		if p.Hand[i] != want[i] {
			t.Fatalf("hand = %v, want %v", p.Hand, want)
		}
	}
}

func TestPickCardRejectionNamesTheBadEntry(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  string
	}{
		{"zero", "0\n1\n", "Invalid input: 0"},
		{"past end", "4\n1\n", "Invalid input: 4"},
		{"not a number", "a\n1\n", "Invalid input: a"},
		{"duplicate", "1 1\n1\n", "Duplicate pick: 1"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			p := threeCardHand()
			res := pickWithInput(t, p, noComboToBeat, tt.input)
			assertOutputContains(t, res.output, tt.want, "Please enter valid numbers between 1 and 3.")
			if strings.Count(res.output, "> ") != 2 {
				t.Errorf("expected to be asked twice. Output:\n%s", res.output)
			}
			assertHand(t, p, card(deck.Five, deck.Diamonds), card(deck.Ace, deck.Diamonds))
		})
	}
}

func TestPickCardNotAPlayableCombo(t *testing.T) {
	p := threeCardHand()
	res := pickWithInput(t, p, noComboToBeat, "1 2\n1\n")
	assertOutputContains(t, res.output, "Not a playable combo.")
	if res.played.Type != combo.Single {
		t.Errorf("played %v, want the single chosen after the refusal", res.played.Type)
	}
	assertHand(t, p, card(deck.Five, deck.Diamonds), card(deck.Ace, deck.Diamonds))
}

func TestPickCardLeaderCannotSkip(t *testing.T) {
	p := threeCardHand()
	res := pickWithInput(t, p, noComboToBeat, "\n1\n")
	assertOutputContains(t, res.output, "You can't skip this turn.")
	if res.played.Type == combo.Skip {
		t.Fatalf("leader was allowed to skip")
	}
	if res.played.Type != combo.Single || res.played.Power != card(deck.Four, deck.Diamonds) {
		t.Errorf("played %v %v, want single 4♦", res.played.Type, res.played.Power)
	}
}

func TestPickCardLeaderPlaysAnyCombo(t *testing.T) {
	p := &Player{Hand: deck.Deck{
		card(deck.Four, deck.Diamonds),
		card(deck.Nine, deck.Clubs),
		card(deck.Nine, deck.Spades),
	}}
	res := pickWithInput(t, p, noComboToBeat, "2 3\n")
	if res.played.Type != combo.Pair {
		t.Fatalf("played %v, want Pair", res.played.Type)
	}
	if len(res.cards) != 2 {
		t.Errorf("played cards = %v, want the two nines", res.cards)
	}
	assertHand(t, p, card(deck.Four, deck.Diamonds))
}

func TestPickCardStrongerComboAccepted(t *testing.T) {
	p := threeCardHand()
	res := pickWithInput(t, p, singleToBeat(card(deck.King, deck.Spades)), "3\n")
	if res.played.Type != combo.Single || res.played.Power != card(deck.Ace, deck.Diamonds) {
		t.Fatalf("played %v %v, want single A♦", res.played.Type, res.played.Power)
	}
	assertHand(t, p, card(deck.Four, deck.Diamonds), card(deck.Five, deck.Diamonds))
}

func TestPickCardWeakerComboRefused(t *testing.T) {
	p := threeCardHand()
	res := pickWithInput(t, p, singleToBeat(card(deck.King, deck.Spades)), "1\n3\n")
	assertOutputContains(t, res.output, "Need a `Single` with power higher than", "K♠")
	if strings.Count(res.output, "> ") != 2 {
		t.Errorf("expected to be asked twice. Output:\n%s", res.output)
	}
	if res.played.Power != card(deck.Ace, deck.Diamonds) {
		t.Errorf("played %v, want A♦ chosen after the refusal", res.played.Power)
	}
	assertHand(t, p, card(deck.Four, deck.Diamonds), card(deck.Five, deck.Diamonds))
}

func TestPickCardFollowingPlayerSkips(t *testing.T) {
	p := threeCardHand()
	res := pickWithInput(t, p, singleToBeat(card(deck.King, deck.Spades)), "\n")
	if res.played.Type != combo.Skip {
		t.Fatalf("played %v, want Skip", res.played.Type)
	}
	if len(res.cards) != 0 {
		t.Errorf("skip returned cards %v", res.cards)
	}
	assertHand(t, p, card(deck.Four, deck.Diamonds), card(deck.Five, deck.Diamonds), card(deck.Ace, deck.Diamonds))
}

func TestPickCardPrompt(t *testing.T) {
	t.Run("leader", func(t *testing.T) {
		res := pickWithInput(t, threeCardHand(), noComboToBeat, "1\n")
		assertOutputContains(t, res.output, "(can't skip this turn)")
	})
	t.Run("follower", func(t *testing.T) {
		res := pickWithInput(t, threeCardHand(), singleToBeat(card(deck.King, deck.Spades)), "\n")
		assertOutputContains(t, res.output, "press `Enter` to skip")
	})
}
