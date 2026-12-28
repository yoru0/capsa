package game

import (
	"errors"
	"fmt"
	"testing"

	"github.com/yoru0/capsa/internal/deck"
)

func nameBob(g *Game, seats ...int) {
	for _, seat := range seats {
		g.players[seat].Name = "Bob"
	}
}

func TestRoundWinnerWhoSharesANameLeads(t *testing.T) {
	g := fourSinglesGame(t)
	nameBob(g, 0, 2)
	mustPlay(t, g, cd(deck.Four, deck.Diamonds))
	mustSkip(t, g)
	mustPlay(t, g, cd(deck.Six, deck.Diamonds))
	mustSkip(t, g)
	mustSkip(t, g)
	assertFreshRound(t, g, 2)
	if g.current != 2 {
		t.Errorf("current = %d, want 2", g.current)
	}
}

func TestStandingsWithASharedName(t *testing.T) {
	g := newTestGame(t,
		hand(threeOfSpades, cd(deck.Four, deck.Diamonds)),
		hand(cd(deck.Five, deck.Diamonds)),
		hand(cd(deck.Six, deck.Diamonds), cd(deck.Seven, deck.Diamonds)),
	)
	nameBob(g, 0, 2)
	mustPlay(t, g, cd(deck.Four, deck.Diamonds))
	mustPlay(t, g, cd(deck.Five, deck.Diamonds))
	if got, want := fmt.Sprint(g.Standings()), "[0 1 2]"; got != want {
		t.Errorf("Standings() = %s, want %s", got, want)
	}
}

func TestMoveOutOfTurnRefused(t *testing.T) {
	following := func(t *testing.T) *Game {
		g := fourSinglesGame(t)
		mustPlay(t, g, cd(deck.Four, deck.Diamonds))
		return g
	}
	play := func(seat int, picks ...int) func(*Game) error {
		return func(g *Game) error {
			_, err := g.Play(seat, picks)
			return err
		}
	}
	skip := func(seat int) func(*Game) error {
		return func(g *Game) error { return g.Skip(seat) }
	}
	tests := []struct {
		name string
		game func(*testing.T) *Game
		move func(*Game) error
		want error
	}{
		{"play", fourSinglesGame, play(1, 0), ErrNotYourTurn},
		{"play that is not a combo", fourSinglesGame, play(1, 0, 1), ErrNotYourTurn},
		{"play with an invalid pick", fourSinglesGame, play(1, 9), ErrNotYourTurn},
		{"play from seat -1", fourSinglesGame, play(-1, 0), ErrNotYourTurn},
		{"play from seat 4", fourSinglesGame, play(4, 0), ErrNotYourTurn},
		{"skip", following, skip(2), ErrNotYourTurn},
		{"skip while another player leads", fourSinglesGame, skip(1), ErrNotYourTurn},
		{"skip from seat -1", following, skip(-1), ErrNotYourTurn},
		{"skip from seat 4", following, skip(4), ErrNotYourTurn},
		{"play after the end", finishedGame, play(2, 0), ErrGameOver},
		{"skip after the end", finishedGame, skip(2), ErrGameOver},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			g := tt.game(t)
			before := snapshot(g)
			if err := tt.move(g); !errors.Is(err, tt.want) {
				t.Errorf("error = %v, want %v", err, tt.want)
			}
			assertUnchanged(t, g, before)
		})
	}
}
