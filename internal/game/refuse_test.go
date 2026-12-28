package game

import (
	"errors"
	"reflect"
	"slices"
	"testing"

	"github.com/yoru0/capsa/internal/deck"
)

func snapshot(g *Game) Game {
	s := *g
	s.players = slices.Clone(g.players)
	for i := range s.players {
		s.players[i].Hand = slices.Clone(s.players[i].Hand)
	}
	s.skipped = slices.Clone(g.skipped)
	s.history = slices.Clone(g.history)
	s.finished = slices.Clone(g.finished)
	return s
}

func assertUnchanged(t *testing.T, g *Game, before Game) {
	t.Helper()
	if !reflect.DeepEqual(*g, before) {
		t.Errorf("refused move changed the game:\n got %+v\nwant %+v", *g, before)
	}
}

func TestInvalidPicksRefused(t *testing.T) {
	tests := []struct {
		name  string
		picks []int
	}{
		{"before the start", []int{-1}},
		{"past the end", []int{3}},
		{"valid then past the end", []int{0, 3}},
		{"same position twice", []int{1, 1}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			g := fourSinglesGame(t)
			before := snapshot(g)
			_, err := g.Play(g.current, tt.picks)
			if !errors.Is(err, ErrInvalidPick) {
				t.Errorf("Play(%v) = %v, want ErrInvalidPick", tt.picks, err)
			}
			assertUnchanged(t, g, before)
		})
	}
}

func TestUnplayableSizesRefused(t *testing.T) {
	tests := []struct {
		name  string
		picks []int
	}{
		{"no cards", nil},
		{"four cards", []int{0, 1, 2, 3}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			g := newTestGame(t,
				hand(threeOfSpades, cd(deck.Nine, deck.Diamonds), cd(deck.Nine, deck.Clubs), cd(deck.Nine, deck.Hearts), cd(deck.Nine, deck.Spades)),
				hand(cd(deck.Five, deck.Diamonds)),
			)
			before := snapshot(g)
			if _, err := g.Play(g.current, tt.picks); !errors.Is(err, ErrNotACombo) {
				t.Errorf("Play(%v) = %v, want ErrNotACombo", tt.picks, err)
			}
			assertUnchanged(t, g, before)
		})
	}
}

func finishedGame(t *testing.T) *Game {
	t.Helper()
	g := newTestGame(t,
		hand(threeOfSpades, cd(deck.Four, deck.Diamonds)),
		hand(cd(deck.Five, deck.Diamonds)),
		hand(cd(deck.Six, deck.Diamonds), cd(deck.Seven, deck.Diamonds)),
	)
	mustPlay(t, g, cd(deck.Four, deck.Diamonds))
	mustPlay(t, g, cd(deck.Five, deck.Diamonds))
	if !g.Over() {
		t.Fatal("game not over with one player holding cards")
	}
	return g
}

func TestPlayAfterTheEndRefused(t *testing.T) {
	for _, picks := range [][]int{{0}, {-1}, nil} {
		g := finishedGame(t)
		before := snapshot(g)
		if _, err := g.Play(g.current, picks); !errors.Is(err, ErrGameOver) {
			t.Errorf("Play(%v) = %v, want ErrGameOver", picks, err)
		}
		assertUnchanged(t, g, before)
	}
}

func TestSkipAfterTheEndRefused(t *testing.T) {
	g := finishedGame(t)
	before := snapshot(g)
	if err := g.Skip(g.current); !errors.Is(err, ErrGameOver) {
		t.Errorf("Skip() = %v, want ErrGameOver", err)
	}
	assertUnchanged(t, g, before)
}
