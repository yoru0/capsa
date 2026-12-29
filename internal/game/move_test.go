package game

import (
	"errors"
	"fmt"
	"reflect"
	"slices"
	"testing"

	"github.com/yoru0/capsa/internal/combo"
	"github.com/yoru0/capsa/internal/deck"
	"github.com/yoru0/capsa/internal/player"
)

var threeOfSpades = deck.Card{Rank: deck.Three, Suit: deck.Spades}

func cd(r deck.Rank, s deck.Suit) deck.Card {
	return deck.Card{Rank: r, Suit: s}
}

func hand(cards ...deck.Card) deck.Deck {
	return deck.Deck(cards)
}

func newTestGame(t *testing.T, hands ...deck.Deck) *Game {
	t.Helper()
	players := make(player.Players, len(hands))
	for i, h := range hands {
		players[i] = player.Player{Name: fmt.Sprintf("Player %d", i+1), Hand: h}
	}
	return New(players)
}

func playCards(t *testing.T, g *Game, cards ...deck.Card) (Move, error) {
	t.Helper()
	var picks []int
	for _, want := range cards {
		found := false
		for i, c := range g.currentPlayer().Hand {
			if c == want {
				picks = append(picks, i)
				found = true
				break
			}
		}
		if !found {
			t.Fatalf("%s does not hold %v: %v", g.currentPlayer().Name, want, g.currentPlayer().Hand)
		}
	}
	return g.Play(g.current, picks)
}

func mustPlay(t *testing.T, g *Game, cards ...deck.Card) Move {
	t.Helper()
	m, err := playCards(t, g, cards...)
	if err != nil {
		t.Fatalf("%s playing %v: %v", g.currentPlayer().Name, cards, err)
	}
	return m
}

func mustSkip(t *testing.T, g *Game) {
	t.Helper()
	if err := g.Skip(g.current); err != nil {
		t.Fatalf("%s skipping: %v", g.currentPlayer().Name, err)
	}
}

func assertCurrent(t *testing.T, g *Game, want string) {
	t.Helper()
	if got := g.currentPlayer().Name; got != want {
		t.Fatalf("current player = %s, want %s", got, want)
	}
}

func assertFreshRound(t *testing.T, g *Game, round int) {
	t.Helper()
	if g.round != round {
		t.Errorf("round = %d, want %d", g.round, round)
	}
	if g.comboToBeat.Type != combo.None {
		t.Errorf("combo to beat = %v, want none", g.comboToBeat.Type)
	}
	if g.skips() != 0 {
		t.Errorf("skips = %d, want 0", g.skips())
	}
	for i, s := range g.skipped {
		if s {
			t.Errorf("%s still marked as skipped", g.players[i].Name)
		}
	}
}

func fourSinglesGame(t *testing.T) *Game {
	return newTestGame(t,
		hand(threeOfSpades, cd(deck.Four, deck.Diamonds), cd(deck.Nine, deck.Diamonds), cd(deck.Nine, deck.Clubs)),
		hand(cd(deck.Five, deck.Diamonds), cd(deck.Two, deck.Spades)),
		hand(cd(deck.Six, deck.Diamonds), cd(deck.Jack, deck.Spades)),
		hand(cd(deck.Seven, deck.Diamonds), cd(deck.Eight, deck.Spades)),
	)
}

func TestNewLowestCardHolderLeads(t *testing.T) {
	g := newTestGame(t,
		hand(threeOfSpades, cd(deck.Four, deck.Clubs)),
		hand(cd(deck.Five, deck.Spades)),
		hand(cd(deck.Three, deck.Diamonds), cd(deck.Ace, deck.Diamonds)),
		hand(cd(deck.Two, deck.Hearts)),
	)
	assertCurrent(t, g, "Player 3")
	want := []deck.Deck{
		hand(cd(deck.Four, deck.Clubs)),
		hand(cd(deck.Five, deck.Spades)),
		hand(cd(deck.Ace, deck.Diamonds)),
		hand(cd(deck.Two, deck.Hearts)),
	}
	for i, p := range g.players {
		if !slices.Equal(p.Hand, want[i]) {
			t.Errorf("%s holds %v, want %v", p.Name, p.Hand, want[i])
		}
	}
	if g.round != 1 || g.Over() {
		t.Errorf("round = %d, over = %v; want round 1 and not over", g.round, g.Over())
	}
}

func TestLeaderCannotSkip(t *testing.T) {
	g := fourSinglesGame(t)
	if err := g.Skip(g.current); !errors.Is(err, ErrCannotSkip) {
		t.Fatalf("Skip() = %v, want ErrCannotSkip", err)
	}
	assertCurrent(t, g, "Player 1")
	if g.skips() != 0 || g.skipped[0] {
		t.Errorf("refused skip was counted")
	}
}

func TestLeaderPlaysAnyCombo(t *testing.T) {
	g := fourSinglesGame(t)
	m := mustPlay(t, g, cd(deck.Nine, deck.Diamonds), cd(deck.Nine, deck.Clubs))
	if m.Combo.Type != combo.Pair || g.comboToBeat.Type != combo.Pair {
		t.Fatalf("played %v, combo to beat %v; want Pair", m.Combo.Type, g.comboToBeat.Type)
	}
	if len(g.players[0].Hand) != 1 {
		t.Errorf("Player 1 hand = %v, want one card left", g.players[0].Hand)
	}
	if len(g.history) != 1 || g.history[0].Seat != 0 {
		t.Errorf("history = %v, want the pair played by Player 1", g.history)
	}
}

func TestNotAPlayableCombo(t *testing.T) {
	g := fourSinglesGame(t)
	if _, err := playCards(t, g, cd(deck.Four, deck.Diamonds), cd(deck.Nine, deck.Diamonds)); !errors.Is(err, ErrNotACombo) {
		t.Fatalf("Play() = %v, want ErrNotACombo", err)
	}
	assertCurrent(t, g, "Player 1")
	if len(g.players[0].Hand) != 3 {
		t.Errorf("hand changed after a refused play: %v", g.players[0].Hand)
	}
}

func TestStrongerComboAccepted(t *testing.T) {
	g := fourSinglesGame(t)
	mustPlay(t, g, cd(deck.Four, deck.Diamonds))
	mustPlay(t, g, cd(deck.Two, deck.Spades))
	if g.comboToBeat.Power != cd(deck.Two, deck.Spades) {
		t.Errorf("combo to beat = %v, want 2♠", g.comboToBeat.Power)
	}
	if len(g.players[1].Hand) != 1 {
		t.Errorf("Player 2 hand = %v, want one card left", g.players[1].Hand)
	}
}

func TestWeakerComboRefused(t *testing.T) {
	g := fourSinglesGame(t)
	mustPlay(t, g, cd(deck.Nine, deck.Diamonds))
	if _, err := playCards(t, g, cd(deck.Five, deck.Diamonds)); !errors.Is(err, ErrTooWeak) {
		t.Fatalf("Play() = %v, want ErrTooWeak", err)
	}
	assertCurrent(t, g, "Player 2")
	if len(g.players[1].Hand) != 2 {
		t.Errorf("hand changed after a refused play: %v", g.players[1].Hand)
	}
	if g.comboToBeat.Power != cd(deck.Nine, deck.Diamonds) {
		t.Errorf("combo to beat changed to %v", g.comboToBeat.Power)
	}
}

func TestFollowingPlayerSkips(t *testing.T) {
	g := fourSinglesGame(t)
	mustPlay(t, g, cd(deck.Four, deck.Diamonds))
	mustSkip(t, g)
	if g.comboToBeat.Power != cd(deck.Four, deck.Diamonds) {
		t.Errorf("combo to beat changed to %v", g.comboToBeat.Power)
	}
	if len(g.players[1].Hand) != 2 {
		t.Errorf("Player 2 lost cards by skipping: %v", g.players[1].Hand)
	}
	if !g.skipped[1] || g.skips() != 1 {
		t.Errorf("skip not recorded")
	}
	if len(g.history) != 1 {
		t.Errorf("skip added to history: %v", g.history)
	}
}

func TestNextPlayerInOrder(t *testing.T) {
	g := fourSinglesGame(t)
	mustPlay(t, g, cd(deck.Four, deck.Diamonds))
	assertCurrent(t, g, "Player 2")
	mustPlay(t, g, cd(deck.Five, deck.Diamonds))
	assertCurrent(t, g, "Player 3")
}

func TestOrderWrapsAround(t *testing.T) {
	g := fourSinglesGame(t)
	mustPlay(t, g, cd(deck.Four, deck.Diamonds))
	mustPlay(t, g, cd(deck.Five, deck.Diamonds))
	mustPlay(t, g, cd(deck.Six, deck.Diamonds))
	mustPlay(t, g, cd(deck.Seven, deck.Diamonds))
	assertCurrent(t, g, "Player 1")
}

func TestSkippedPlayersArePassedOver(t *testing.T) {
	g := fourSinglesGame(t)
	mustPlay(t, g, cd(deck.Four, deck.Diamonds))
	mustSkip(t, g)
	mustPlay(t, g, cd(deck.Six, deck.Diamonds))
	mustPlay(t, g, cd(deck.Seven, deck.Diamonds))
	mustPlay(t, g, cd(deck.Nine, deck.Diamonds))
	assertCurrent(t, g, "Player 3")
	mustPlay(t, g, cd(deck.Jack, deck.Spades))
	assertCurrent(t, g, "Player 4")
}

func TestRoundEndsWithFourPlayersIn(t *testing.T) {
	g := fourSinglesGame(t)
	mustPlay(t, g, cd(deck.Four, deck.Diamonds))
	mustSkip(t, g)
	mustSkip(t, g)
	mustSkip(t, g)
	assertFreshRound(t, g, 2)
	assertCurrent(t, g, "Player 1")
	if len(g.history) != 0 {
		t.Errorf("history not cleared: %v", g.history)
	}
}

func TestRoundContinuesWithoutEnoughSkips(t *testing.T) {
	g := fourSinglesGame(t)
	mustPlay(t, g, cd(deck.Four, deck.Diamonds))
	mustSkip(t, g)
	mustSkip(t, g)
	if g.round != 1 || g.skips() != 2 {
		t.Errorf("round = %d, skips = %d; want round 1 with 2 skips", g.round, g.skips())
	}
	assertCurrent(t, g, "Player 4")
}

func TestLastPlayerToPlayLeadsNextRound(t *testing.T) {
	g := fourSinglesGame(t)
	mustPlay(t, g, cd(deck.Four, deck.Diamonds))
	mustPlay(t, g, cd(deck.Five, deck.Diamonds))
	mustSkip(t, g)
	mustSkip(t, g)
	mustSkip(t, g)
	assertFreshRound(t, g, 2)
	assertCurrent(t, g, "Player 2")
}

func TestRoundEndsWithTwoPlayersIn(t *testing.T) {
	g := newTestGame(t,
		hand(threeOfSpades, cd(deck.Four, deck.Diamonds), cd(deck.King, deck.Diamonds), cd(deck.Ace, deck.Spades)),
		hand(cd(deck.Five, deck.Diamonds), cd(deck.Six, deck.Hearts)),
		hand(cd(deck.Six, deck.Clubs)),
		hand(cd(deck.Four, deck.Clubs)),
	)
	mustPlay(t, g, cd(deck.Four, deck.Diamonds))
	mustPlay(t, g, cd(deck.Five, deck.Diamonds))
	first := mustPlay(t, g, cd(deck.Six, deck.Clubs))
	if !first.WentOut || first.Position != 1 {
		t.Fatalf("Player 3 move = %+v, want out in position 1", first)
	}
	assertCurrent(t, g, "Player 4")
	second := mustPlay(t, g, cd(deck.Four, deck.Clubs))
	if !second.WentOut || second.Position != 2 {
		t.Fatalf("Player 4 move = %+v, want out in position 2", second)
	}
	assertCurrent(t, g, "Player 1")
	mustPlay(t, g, cd(deck.King, deck.Diamonds))
	mustSkip(t, g)
	assertFreshRound(t, g, 4)
	assertCurrent(t, g, "Player 1")
	if g.Over() {
		t.Errorf("game over with two players holding cards")
	}
}

func TestGoingOutStartsAFreshRound(t *testing.T) {
	g := newTestGame(t,
		hand(threeOfSpades, cd(deck.Nine, deck.Diamonds), cd(deck.Nine, deck.Clubs)),
		hand(cd(deck.Four, deck.Diamonds), cd(deck.Five, deck.Hearts)),
		hand(cd(deck.Six, deck.Clubs)),
		hand(cd(deck.Seven, deck.Clubs)),
	)
	m := mustPlay(t, g, cd(deck.Nine, deck.Diamonds), cd(deck.Nine, deck.Clubs))
	if !m.WentOut || m.Position != 1 || m.Combo.Type != combo.Pair {
		t.Fatalf("move = %+v, want a pair that goes out in position 1", m)
	}
	assertFreshRound(t, g, 2)
	assertCurrent(t, g, "Player 2")
	mustPlay(t, g, cd(deck.Four, deck.Diamonds))
}

func TestGameEndsWithOnePlayerLeft(t *testing.T) {
	g := newTestGame(t,
		hand(cd(deck.Eight, deck.Diamonds)),
		hand(threeOfSpades, cd(deck.Five, deck.Diamonds)),
		hand(cd(deck.Six, deck.Diamonds), cd(deck.Ten, deck.Diamonds)),
		hand(cd(deck.Seven, deck.Diamonds)),
	)
	assertCurrent(t, g, "Player 2")
	if m := mustPlay(t, g, cd(deck.Five, deck.Diamonds)); !m.WentOut || m.Position != 1 {
		t.Fatalf("Player 2 move = %+v, want out in position 1", m)
	}
	assertCurrent(t, g, "Player 3")
	mustPlay(t, g, cd(deck.Six, deck.Diamonds))
	if m := mustPlay(t, g, cd(deck.Seven, deck.Diamonds)); m.Position != 2 {
		t.Fatalf("Player 4 move = %+v, want out in position 2", m)
	}
	assertCurrent(t, g, "Player 1")
	if g.Over() {
		t.Fatalf("game over with two players holding cards")
	}
	mustPlay(t, g, cd(deck.Eight, deck.Diamonds))
	if !g.Over() {
		t.Fatalf("game not over with one player holding cards")
	}
	got := g.standings()
	want := []int{1, 3, 0, 2}
	if fmt.Sprint(got) != fmt.Sprint(want) {
		t.Errorf("standings() = %v, want %v", got, want)
	}
}

func TestChangingAMoveDoesNotChangeTheGame(t *testing.T) {
	g := fourSinglesGame(t)
	m := mustPlay(t, g, cd(deck.Four, deck.Diamonds))
	before := g.View(1)
	m.Combo.Cards[0] = cd(deck.Two, deck.Spades)
	if after := g.View(1); !reflect.DeepEqual(after, before) {
		t.Errorf("game changed:\n got %+v\nwant %+v", after, before)
	}
}
