package terminal

import (
	"errors"
	"io"
	"slices"
	"strings"
	"testing"

	"github.com/yoru0/capsa/internal/combo"
	"github.com/yoru0/capsa/internal/deck"
	"github.com/yoru0/capsa/internal/game"
	"github.com/yoru0/capsa/internal/player"
)

type promptResult struct {
	move    game.Move
	skipped bool
	output  string
	err     error
}

func leadingGame(h deck.Deck) *game.Game {
	return game.New(player.Players{
		{Name: "Player 1", Hand: append(hand(player.ThreeOfSpades), h...)},
		{Name: "Player 2", Hand: hand(cd(deck.Two, deck.Spades))},
		{Name: "Player 3", Hand: hand(cd(deck.Two, deck.Hearts))},
	})
}

func followingGame(t *testing.T, h deck.Deck, toBeat deck.Card) *game.Game {
	t.Helper()
	g := game.New(player.Players{
		{Name: "Player 1", Hand: h},
		{Name: "Player 2", Hand: hand(cd(deck.Two, deck.Spades))},
		{Name: "Player 3", Hand: hand(player.ThreeOfSpades, toBeat, cd(deck.Two, deck.Hearts))},
	})
	if _, err := g.Play(2, []int{0}); err != nil {
		t.Fatalf("Player 3 playing %v: %v", toBeat, err)
	}
	return g
}

func chooseWithInput(g *game.Game, input string) promptResult {
	u, out := newTestUI(input)
	var res promptResult
	res.move, res.skipped, res.err = u.chooseMove(g, g.View(g.Current()))
	res.output = out.String()
	return res
}

func threeCardHand() deck.Deck {
	return hand(
		cd(deck.Four, deck.Diamonds),
		cd(deck.Five, deck.Diamonds),
		cd(deck.Ace, deck.Diamonds),
	)
}

func assertPlayed(t *testing.T, res promptResult, want ...deck.Card) {
	t.Helper()
	if res.err != nil {
		t.Fatalf("error = %v, want %v played", res.err, want)
	}
	if res.skipped {
		t.Fatalf("skipped, want %v played", want)
	}
	if !slices.Equal(res.move.Combo.Cards, want) {
		t.Fatalf("played %v, want %v", res.move.Combo.Cards, want)
	}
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
			res := chooseWithInput(leadingGame(threeCardHand()), tt.input)
			assertOutputContains(t, res.output, tt.want, "Please enter valid numbers between 1 and 3.")
			if strings.Count(res.output, "> ") != 2 {
				t.Errorf("expected to be asked twice. Output:\n%s", res.output)
			}
			assertPlayed(t, res, cd(deck.Four, deck.Diamonds))
		})
	}
}

func TestPickCardNotAPlayableCombo(t *testing.T) {
	res := chooseWithInput(leadingGame(threeCardHand()), "1 2\n1\n")
	assertOutputContains(t, res.output, "Not a playable combo.")
	assertPlayed(t, res, cd(deck.Four, deck.Diamonds))
}

func TestPickCardLeaderCannotSkip(t *testing.T) {
	res := chooseWithInput(leadingGame(threeCardHand()), "\n1\n")
	assertOutputContains(t, res.output, "You can't skip this turn.")
	assertPlayed(t, res, cd(deck.Four, deck.Diamonds))
}

func TestPickCardLeaderPlaysAnyCombo(t *testing.T) {
	h := hand(
		cd(deck.Four, deck.Diamonds),
		cd(deck.Nine, deck.Clubs),
		cd(deck.Nine, deck.Spades),
	)
	res := chooseWithInput(leadingGame(h), "2 3\n")
	if res.move.Combo.Type != combo.Pair {
		t.Fatalf("played %v, want Pair", res.move.Combo.Type)
	}
	assertPlayed(t, res, cd(deck.Nine, deck.Clubs), cd(deck.Nine, deck.Spades))
}

func TestPickCardStrongerComboAccepted(t *testing.T) {
	g := followingGame(t, threeCardHand(), cd(deck.King, deck.Spades))
	res := chooseWithInput(g, "3\n")
	assertPlayed(t, res, cd(deck.Ace, deck.Diamonds))
}

func TestPickCardWeakerComboRefused(t *testing.T) {
	g := followingGame(t, threeCardHand(), cd(deck.King, deck.Spades))
	res := chooseWithInput(g, "1\n3\n")
	assertOutputContains(t, res.output, "Need a `Single` with power higher than", "K♠")
	if strings.Count(res.output, "> ") != 2 {
		t.Errorf("expected to be asked twice. Output:\n%s", res.output)
	}
	assertPlayed(t, res, cd(deck.Ace, deck.Diamonds))
}

func TestPickCardFollowingPlayerSkips(t *testing.T) {
	g := followingGame(t, threeCardHand(), cd(deck.King, deck.Spades))
	res := chooseWithInput(g, "\n")
	if !res.skipped {
		t.Fatalf("player did not skip")
	}
	if len(res.move.Combo.Cards) != 0 {
		t.Errorf("skip returned cards %v", res.move.Combo.Cards)
	}
	if !g.View(0).Players[0].Skipped {
		t.Error("player was not marked as skipped")
	}
}

func TestPickCardPrompt(t *testing.T) {
	t.Run("leader", func(t *testing.T) {
		res := chooseWithInput(leadingGame(threeCardHand()), "1\n")
		assertOutputContains(t, res.output, "(can't skip this turn)")
	})
	t.Run("follower", func(t *testing.T) {
		g := followingGame(t, threeCardHand(), cd(deck.King, deck.Spades))
		res := chooseWithInput(g, "\n")
		assertOutputContains(t, res.output, "press `Enter` to skip")
	})
}

func TestUnexpectedRefusalIsShown(t *testing.T) {
	tests := []struct {
		name  string
		input string
	}{
		{"play", "1\n"},
		{"skip", "\n"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			g := followingGame(t, threeCardHand(), cd(deck.King, deck.Spades))
			u, out := newTestUI(tt.input)
			_, skipped, err := u.chooseMove(g, g.View(1))
			if !errors.Is(err, io.EOF) || skipped {
				t.Errorf("skipped = %v, error = %v; want no move and %v", skipped, err, io.EOF)
			}
			assertOutputContains(t, out.String(), game.ErrNotYourTurn.Error())
			if n := strings.Count(out.String(), "> "); n != 2 {
				t.Errorf("asked %d times, want 2. Output:\n%s", n, out)
			}
			if strings.Contains(out.String(), "You can't skip") {
				t.Errorf("wrong reason shown. Output:\n%s", out)
			}
		})
	}
}
