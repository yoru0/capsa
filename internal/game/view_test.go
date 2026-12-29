package game

import (
	"fmt"
	"reflect"
	"slices"
	"testing"

	"github.com/yoru0/capsa/internal/combo"
	"github.com/yoru0/capsa/internal/deck"
	"github.com/yoru0/capsa/internal/player"
)

func cardsIn(v reflect.Value) []deck.Card {
	if c, ok := v.Interface().(deck.Card); ok {
		return []deck.Card{c}
	}
	var cards []deck.Card
	switch v.Kind() {
	case reflect.Struct:
		for i := range v.NumField() {
			cards = append(cards, cardsIn(v.Field(i))...)
		}
	case reflect.Slice:
		for i := range v.Len() {
			cards = append(cards, cardsIn(v.Index(i))...)
		}
	}
	return cards
}

func assertOtherHandsHidden(t *testing.T, g *Game) {
	t.Helper()
	for seat := range g.players {
		v := g.View(seat)
		if len(v.Players) != len(g.players) {
			t.Fatalf("View(%d).Players has %d entries, want %d", seat, len(v.Players), len(g.players))
		}
		shown := cardsIn(reflect.ValueOf(v))
		for other, p := range g.players {
			if got := v.Players[other].Cards; got != len(p.Hand) {
				t.Errorf("View(%d).Players[%d].Cards = %d, want %d", seat, other, got, len(p.Hand))
			}
			if other == seat {
				continue
			}
			for _, c := range p.Hand {
				if slices.Contains(shown, c) {
					t.Errorf("View(%d) shows %v from seat %d's hand", seat, c, other)
				}
			}
		}
	}
}

func assertPublicState(t *testing.T, g *Game, want View) {
	t.Helper()
	for seat := range g.players {
		got := g.View(seat)
		got.Seat, got.Hand = 0, nil
		if fmt.Sprintf("%+v", got) != fmt.Sprintf("%+v", want) {
			t.Errorf("public state in View(%d):\n got %+v\nwant %+v", seat, got, want)
		}
	}
}

func assertLastPlay(t *testing.T, g *Game, seat int, cards ...deck.Card) {
	t.Helper()
	for viewer := range g.players {
		v := g.View(viewer)
		if v.LastPlay.Seat != seat || !slices.Equal(v.LastPlay.Cards, cards) {
			t.Errorf("View(%d).LastPlay = %+v, want %v by seat %d", viewer, v.LastPlay, cards, seat)
		}
		if v.ComboToBeat.Type != combo.None || len(v.History) != 0 {
			t.Errorf("View(%d) = %v to beat with history %v, want a fresh round", viewer, v.ComboToBeat, v.History)
		}
	}
}

func assertStandings(t *testing.T, g *Game, want ...int) {
	t.Helper()
	for seat := range g.players {
		if got := g.View(seat).Standings; !slices.Equal(got, want) {
			t.Errorf("View(%d).Standings = %v, want %v", seat, got, want)
		}
	}
}

func goingOutGame(t *testing.T) *Game {
	return newTestGame(t,
		hand(threeOfSpades, cd(deck.Nine, deck.Diamonds), cd(deck.Nine, deck.Clubs)),
		hand(cd(deck.Four, deck.Diamonds), cd(deck.Five, deck.Hearts)),
		hand(cd(deck.Six, deck.Clubs), cd(deck.Six, deck.Hearts)),
	)
}

func TestViewShowsOwnSeatAndHand(t *testing.T) {
	g := fourSinglesGame(t)
	want := hand(cd(deck.Five, deck.Diamonds), cd(deck.Two, deck.Spades))
	if v := g.View(1); v.Seat != 1 || !slices.Equal(v.Hand, want) {
		t.Errorf("View(1) = seat %d holding %v, want seat 1 holding %v", v.Seat, v.Hand, want)
	}
}

func TestViewHidesOtherHands(t *testing.T) {
	t.Run("at the start", func(t *testing.T) {
		assertOtherHandsHidden(t, fourSinglesGame(t))
	})
	t.Run("during a round", func(t *testing.T) {
		g := fourSinglesGame(t)
		mustPlay(t, g, cd(deck.Four, deck.Diamonds))
		mustSkip(t, g)
		assertOtherHandsHidden(t, g)
	})
	t.Run("after the end", func(t *testing.T) {
		assertOtherHandsHidden(t, finishedGame(t))
	})
}

func TestViewHidesLeftoverCards(t *testing.T) {
	players := player.Deal([]string{"Ana", "Budi"})
	var dealt deck.Deck
	for _, p := range players {
		dealt = append(dealt, p.Hand...)
	}
	g := New(players)
	if _, err := g.Play(g.current, []int{0}); err != nil {
		t.Fatalf("Play() = %v, want a played single", err)
	}
	for seat := range g.players {
		for _, c := range cardsIn(reflect.ValueOf(g.View(seat))) {
			if !slices.Contains(dealt, c) {
				t.Errorf("View(%d) shows %v, which was left over", seat, c)
			}
		}
	}
}

func TestViewPublicStateAtStart(t *testing.T) {
	assertPublicState(t, fourSinglesGame(t), View{
		Players: []PlayerView{
			{Name: "Player 1", Cards: 3, Threes: hand(threeOfSpades)},
			{Name: "Player 2", Cards: 2},
			{Name: "Player 3", Cards: 2},
			{Name: "Player 4", Cards: 2},
		},
		Round: 1,
	})
}

func TestViewPublicStateDuringARound(t *testing.T) {
	g := fourSinglesGame(t)
	mustPlay(t, g, cd(deck.Four, deck.Diamonds))
	mustSkip(t, g)
	four := hand(cd(deck.Four, deck.Diamonds))
	assertPublicState(t, g, View{
		Players: []PlayerView{
			{Name: "Player 1", Cards: 2, Threes: hand(threeOfSpades)},
			{Name: "Player 2", Cards: 2, Skipped: true},
			{Name: "Player 3", Cards: 2},
			{Name: "Player 4", Cards: 2},
		},
		Current:     2,
		Round:       1,
		ComboToBeat: combo.Combo{Type: combo.Single, Cards: four, Power: four[0]},
		History:     History{{Seat: 0, Cards: four}},
		LastPlay:    Record{Seat: 0, Cards: four},
	})
}

func TestViewKeepsShowingThrees(t *testing.T) {
	g := fourSinglesGame(t)
	mustPlay(t, g, cd(deck.Four, deck.Diamonds))
	mustPlay(t, g, cd(deck.Five, deck.Diamonds))
	for seat := range g.players {
		v := g.View(seat)
		if len(v.Players) == 0 || !slices.Equal(v.Players[0].Threes, hand(threeOfSpades)) {
			t.Errorf("View(%d).Players = %+v, want 3♠ discarded by seat 0", seat, v.Players)
		}
	}
}

func TestViewKeepsLastPlayAfterAPlayerGoesOut(t *testing.T) {
	g := goingOutGame(t)
	mustPlay(t, g, cd(deck.Nine, deck.Diamonds), cd(deck.Nine, deck.Clubs))
	assertLastPlay(t, g, 0, cd(deck.Nine, deck.Diamonds), cd(deck.Nine, deck.Clubs))
}

func TestViewKeepsLastPlayAfterEveryoneElseSkips(t *testing.T) {
	g := fourSinglesGame(t)
	mustPlay(t, g, cd(deck.Four, deck.Diamonds))
	mustPlay(t, g, cd(deck.Five, deck.Diamonds))
	mustSkip(t, g)
	mustSkip(t, g)
	mustSkip(t, g)
	assertLastPlay(t, g, 1, cd(deck.Five, deck.Diamonds))
}

func TestViewStandings(t *testing.T) {
	g := newTestGame(t,
		hand(cd(deck.Eight, deck.Diamonds)),
		hand(threeOfSpades, cd(deck.Five, deck.Diamonds)),
		hand(cd(deck.Six, deck.Diamonds), cd(deck.Ten, deck.Diamonds)),
		hand(cd(deck.Seven, deck.Diamonds)),
	)
	assertStandings(t, g)
	mustPlay(t, g, cd(deck.Five, deck.Diamonds))
	assertStandings(t, g, 1)
	mustPlay(t, g, cd(deck.Six, deck.Diamonds))
	mustPlay(t, g, cd(deck.Seven, deck.Diamonds))
	assertStandings(t, g, 1, 3)
	mustPlay(t, g, cd(deck.Eight, deck.Diamonds))
	assertStandings(t, g, 1, 3, 0, 2)
}

func TestViewWhenTheGameIsOver(t *testing.T) {
	g := finishedGame(t)
	assertStandings(t, g, 0, 1, 2)
	for seat := range g.players {
		if v := g.View(seat); !v.Over || v.Current != -1 {
			t.Errorf("View(%d) = over %v with current %d, want over with current -1", seat, v.Over, v.Current)
		}
	}
}

func TestChangingAViewDoesNotChangeTheGame(t *testing.T) {
	midGame := func() *Game {
		g := goingOutGame(t)
		mustPlay(t, g, cd(deck.Nine, deck.Diamonds), cd(deck.Nine, deck.Clubs))
		mustPlay(t, g, cd(deck.Four, deck.Diamonds))
		return g
	}
	changed, untouched := midGame(), midGame()
	fake := cd(deck.Two, deck.Spades)

	v := changed.View(1)
	if len(v.Hand) == 0 || len(v.Players) == 0 || len(v.History) == 0 || len(v.Standings) == 0 {
		t.Fatalf("View(1) = %+v, want every slice filled", v)
	}
	v.Hand[0] = fake
	v.Players[0].Threes[0] = fake
	v.Players[0].Name = "Mallory"
	v.ComboToBeat.Cards[0] = fake
	v.History[0].Cards[0] = fake
	v.History[0].Seat = 2
	v.LastPlay.Cards[0] = fake
	v.Standings[0] = 2

	if !reflect.DeepEqual(changed, untouched) {
		t.Errorf("game changed:\n got %+v\nwant %+v", changed, untouched)
	}
	for seat := range changed.players {
		if got, want := changed.View(seat), untouched.View(seat); !reflect.DeepEqual(got, want) {
			t.Errorf("View(%d) changed:\n got %+v\nwant %+v", seat, got, want)
		}
	}
}

func TestViewOfAMissingSeatPanics(t *testing.T) {
	for _, seat := range []int{-1, 4} {
		t.Run(fmt.Sprint(seat), func(t *testing.T) {
			defer func() {
				if recover() == nil {
					t.Errorf("View(%d) did not panic", seat)
				}
			}()
			fourSinglesGame(t).View(seat)
		})
	}
}
