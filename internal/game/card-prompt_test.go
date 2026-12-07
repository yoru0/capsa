package game

import (
	"bufio"
	"slices"
	"strings"
	"testing"

	"github.com/yoru0/capsa/internal/combo"
	"github.com/yoru0/capsa/internal/deck"
	"github.com/yoru0/capsa/internal/design"
	"github.com/yoru0/capsa/internal/player"
)

type promptResult struct {
	game    *Game
	move    Move
	skipped bool
	output  string
}

func chooseWithInput(t *testing.T, h deck.Deck, toBeat combo.Combo, input string) promptResult {
	t.Helper()
	g := &Game{
		players: player.Players{
			{Name: "Player 1", Hand: h},
			{Name: "Player 2", Hand: hand(cd(deck.Two, deck.Spades))},
			{Name: "Player 3", Hand: hand(cd(deck.Two, deck.Hearts))},
		},
		round:       1,
		skipped:     make([]bool, 3),
		comboToBeat: toBeat,
	}
	if toBeat.Type != combo.None {
		g.history = History{{Player: "Player 3", Cards: toBeat.Cards}}
	}

	savedInput := design.Input
	design.Input = bufio.NewReader(strings.NewReader(input))
	defer func() { design.Input = savedInput }()

	res := promptResult{game: g}
	res.output = captureStdout(t, func() { res.move, res.skipped = chooseMove(g) })
	return res
}

func threeCardHand() deck.Deck {
	return hand(
		cd(deck.Four, deck.Diamonds),
		cd(deck.Five, deck.Diamonds),
		cd(deck.Ace, deck.Diamonds),
	)
}

var noComboToBeat = combo.Combo{Type: combo.None}

func singleToBeat(c deck.Card) combo.Combo {
	return combo.Combo{Type: combo.Single, Cards: deck.Deck{c}, Power: c}
}

func TestParsePicks(t *testing.T) {
	tests := []struct {
		name      string
		parts     []string
		wantPicks []int
		wantErr   string
	}{
		{"empty is skip", nil, nil, ""},
		{"one card", []string{"2"}, []int{1}, ""},
		{"several cards", []string{"3", "1"}, []int{2, 0}, ""},
		{"zero", []string{"0"}, nil, "Invalid input: 0"},
		{"past end", []string{"4"}, nil, "Invalid input: 4"},
		{"not a number", []string{"a"}, nil, "Invalid input: a"},
		{"duplicate", []string{"1", "1"}, nil, "Duplicate pick: 1"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			picks, err := parsePicks(tt.parts, 3)
			if tt.wantErr != "" {
				if err == nil || err.Error() != tt.wantErr {
					t.Fatalf("parsePicks(%v) error = %v, want %q", tt.parts, err, tt.wantErr)
				}
				return
			}
			if err != nil {
				t.Fatalf("parsePicks(%v) error = %v, want none", tt.parts, err)
			}
			if !slices.Equal(picks, tt.wantPicks) {
				t.Errorf("parsePicks(%v) = %v, want %v", tt.parts, picks, tt.wantPicks)
			}
		})
	}
}

func assertOutputContains(t *testing.T, output string, fragments ...string) {
	t.Helper()
	for _, f := range fragments {
		if !strings.Contains(output, f) {
			t.Errorf("output missing %q. Output:\n%s", f, output)
		}
	}
}

func assertHand(t *testing.T, g *Game, want ...deck.Card) {
	t.Helper()
	got := g.players[0].Hand
	if len(got) != len(want) {
		t.Fatalf("hand = %v, want %v", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("hand = %v, want %v", got, want)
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
			res := chooseWithInput(t, threeCardHand(), noComboToBeat, tt.input)
			assertOutputContains(t, res.output, tt.want, "Please enter valid numbers between 1 and 3.")
			if strings.Count(res.output, "> ") != 2 {
				t.Errorf("expected to be asked twice. Output:\n%s", res.output)
			}
			assertHand(t, res.game, cd(deck.Five, deck.Diamonds), cd(deck.Ace, deck.Diamonds))
		})
	}
}

func TestPickCardNotAPlayableCombo(t *testing.T) {
	res := chooseWithInput(t, threeCardHand(), noComboToBeat, "1 2\n1\n")
	assertOutputContains(t, res.output, "Not a playable combo.")
	if res.move.Combo.Type != combo.Single {
		t.Errorf("played %v, want the single chosen after the refusal", res.move.Combo.Type)
	}
	assertHand(t, res.game, cd(deck.Five, deck.Diamonds), cd(deck.Ace, deck.Diamonds))
}

func TestPickCardLeaderCannotSkip(t *testing.T) {
	res := chooseWithInput(t, threeCardHand(), noComboToBeat, "\n1\n")
	assertOutputContains(t, res.output, "You can't skip this turn.")
	if res.skipped {
		t.Fatalf("leader was allowed to skip")
	}
	if res.move.Combo.Type != combo.Single || res.move.Combo.Power != cd(deck.Four, deck.Diamonds) {
		t.Errorf("played %v %v, want single 4♦", res.move.Combo.Type, res.move.Combo.Power)
	}
}

func TestPickCardLeaderPlaysAnyCombo(t *testing.T) {
	h := hand(
		cd(deck.Four, deck.Diamonds),
		cd(deck.Nine, deck.Clubs),
		cd(deck.Nine, deck.Spades),
	)
	res := chooseWithInput(t, h, noComboToBeat, "2 3\n")
	if res.move.Combo.Type != combo.Pair {
		t.Fatalf("played %v, want Pair", res.move.Combo.Type)
	}
	if len(res.move.Combo.Cards) != 2 {
		t.Errorf("played cards = %v, want the two nines", res.move.Combo.Cards)
	}
	assertHand(t, res.game, cd(deck.Four, deck.Diamonds))
}

func TestPickCardStrongerComboAccepted(t *testing.T) {
	res := chooseWithInput(t, threeCardHand(), singleToBeat(cd(deck.King, deck.Spades)), "3\n")
	if res.move.Combo.Type != combo.Single || res.move.Combo.Power != cd(deck.Ace, deck.Diamonds) {
		t.Fatalf("played %v %v, want single A♦", res.move.Combo.Type, res.move.Combo.Power)
	}
	assertHand(t, res.game, cd(deck.Four, deck.Diamonds), cd(deck.Five, deck.Diamonds))
}

func TestPickCardWeakerComboRefused(t *testing.T) {
	res := chooseWithInput(t, threeCardHand(), singleToBeat(cd(deck.King, deck.Spades)), "1\n3\n")
	assertOutputContains(t, res.output, "Need a `Single` with power higher than", "K♠")
	if strings.Count(res.output, "> ") != 2 {
		t.Errorf("expected to be asked twice. Output:\n%s", res.output)
	}
	if res.move.Combo.Power != cd(deck.Ace, deck.Diamonds) {
		t.Errorf("played %v, want A♦ chosen after the refusal", res.move.Combo.Power)
	}
	assertHand(t, res.game, cd(deck.Four, deck.Diamonds), cd(deck.Five, deck.Diamonds))
}

func TestPickCardFollowingPlayerSkips(t *testing.T) {
	res := chooseWithInput(t, threeCardHand(), singleToBeat(cd(deck.King, deck.Spades)), "\n")
	if !res.skipped {
		t.Fatalf("player did not skip")
	}
	if len(res.move.Combo.Cards) != 0 {
		t.Errorf("skip returned cards %v", res.move.Combo.Cards)
	}
	assertHand(t, res.game, cd(deck.Four, deck.Diamonds), cd(deck.Five, deck.Diamonds), cd(deck.Ace, deck.Diamonds))
}

func TestPickCardPrompt(t *testing.T) {
	t.Run("leader", func(t *testing.T) {
		res := chooseWithInput(t, threeCardHand(), noComboToBeat, "1\n")
		assertOutputContains(t, res.output, "(can't skip this turn)")
	})
	t.Run("follower", func(t *testing.T) {
		res := chooseWithInput(t, threeCardHand(), singleToBeat(cd(deck.King, deck.Spades)), "\n")
		assertOutputContains(t, res.output, "press `Enter` to skip")
	})
}
