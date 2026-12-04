package game

import (
	"errors"
	"fmt"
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
		players[i] = player.Player{Id: i, Name: fmt.Sprintf("Player %d", i+1), Hand: h}
	}
	var g *Game
	captureStdout(t, func() { g = NewGameWithPlayers(players) })
	return g
}

func playCards(t *testing.T, g *Game, cards ...deck.Card) (Move, error) {
	t.Helper()
	var picks []int
	for _, want := range cards {
		found := false
		for i, c := range g.Current().Hand {
			if c == want {
				picks = append(picks, i)
				found = true
				break
			}
		}
		if !found {
			t.Fatalf("%s does not hold %v: %v", g.Current().Name, want, g.Current().Hand)
		}
	}
	var m Move
	var err error
	captureStdout(t, func() { m, err = g.Play(picks) })
	return m, err
}

func mustPlay(t *testing.T, g *Game, cards ...deck.Card) Move {
	t.Helper()
	m, err := playCards(t, g, cards...)
	if err != nil {
		t.Fatalf("%s playing %v: %v", g.Current().Name, cards, err)
	}
	return m
}

func mustSkip(t *testing.T, g *Game) {
	t.Helper()
	if err := g.Skip(); err != nil {
		t.Fatalf("%s skipping: %v", g.Current().Name, err)
	}
}

func assertCurrent(t *testing.T, g *Game, want string) {
	t.Helper()
	if got := g.Current().Name; got != want {
		t.Fatalf("current player = %s, want %s", got, want)
	}
}

func assertFreshRound(t *testing.T, g *Game, round int) {
	t.Helper()
	if g.Round != round {
		t.Errorf("round = %d, want %d", g.Round, round)
	}
	if g.ComboToBeat.Type != combo.None {
		t.Errorf("combo to beat = %v, want none", g.ComboToBeat.Type)
	}
	if g.PlayerSkipped != 0 {
		t.Errorf("skips = %d, want 0", g.PlayerSkipped)
	}
	for _, p := range g.Players {
		if p.Skip {
			t.Errorf("%s still marked as skipped", p.Name)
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

func TestNewGameWithPlayersThreeOfSpadesHolderLeads(t *testing.T) {
	g := newTestGame(t,
		hand(cd(deck.Three, deck.Hearts), cd(deck.Four, deck.Clubs)),
		hand(cd(deck.Five, deck.Spades)),
		hand(threeOfSpades, cd(deck.Ace, deck.Diamonds)),
		hand(cd(deck.Two, deck.Hearts)),
	)
	assertCurrent(t, g, "Player 3")
	for _, p := range g.Players {
		for _, c := range p.Hand {
			if c.Rank == deck.Three {
				t.Errorf("%s still holds %v", p.Name, c)
			}
		}
	}
	if g.Round != 1 || g.Over() {
		t.Errorf("round = %d, over = %v; want round 1 and not over", g.Round, g.Over())
	}
}

func TestLeaderCannotSkip(t *testing.T) {
	g := fourSinglesGame(t)
	if err := g.Skip(); !errors.Is(err, ErrCannotSkip) {
		t.Fatalf("Skip() = %v, want ErrCannotSkip", err)
	}
	assertCurrent(t, g, "Player 1")
	if g.PlayerSkipped != 0 || g.Players[0].Skip {
		t.Errorf("refused skip was counted")
	}
}

func TestLeaderPlaysAnyCombo(t *testing.T) {
	g := fourSinglesGame(t)
	m := mustPlay(t, g, cd(deck.Nine, deck.Diamonds), cd(deck.Nine, deck.Clubs))
	if m.Combo.Type != combo.Pair || g.ComboToBeat.Type != combo.Pair {
		t.Fatalf("played %v, combo to beat %v; want Pair", m.Combo.Type, g.ComboToBeat.Type)
	}
	if len(g.Players[0].Hand) != 1 {
		t.Errorf("Player 1 hand = %v, want one card left", g.Players[0].Hand)
	}
	if len(g.PlayHistory) != 1 || g.PlayHistory[0].PlayerName != "Player 1" {
		t.Errorf("history = %v, want the pair played by Player 1", g.PlayHistory)
	}
}

func TestNotAPlayableCombo(t *testing.T) {
	g := fourSinglesGame(t)
	if _, err := playCards(t, g, cd(deck.Four, deck.Diamonds), cd(deck.Nine, deck.Diamonds)); !errors.Is(err, ErrNotACombo) {
		t.Fatalf("Play() = %v, want ErrNotACombo", err)
	}
	assertCurrent(t, g, "Player 1")
	if len(g.Players[0].Hand) != 3 {
		t.Errorf("hand changed after a refused play: %v", g.Players[0].Hand)
	}
}

func TestStrongerComboAccepted(t *testing.T) {
	g := fourSinglesGame(t)
	mustPlay(t, g, cd(deck.Four, deck.Diamonds))
	mustPlay(t, g, cd(deck.Two, deck.Spades))
	if g.ComboToBeat.Power != cd(deck.Two, deck.Spades) {
		t.Errorf("combo to beat = %v, want 2♠", g.ComboToBeat.Power)
	}
	if len(g.Players[1].Hand) != 1 {
		t.Errorf("Player 2 hand = %v, want one card left", g.Players[1].Hand)
	}
}

func TestWeakerComboRefused(t *testing.T) {
	g := fourSinglesGame(t)
	mustPlay(t, g, cd(deck.Nine, deck.Diamonds))
	if _, err := playCards(t, g, cd(deck.Five, deck.Diamonds)); !errors.Is(err, ErrTooWeak) {
		t.Fatalf("Play() = %v, want ErrTooWeak", err)
	}
	assertCurrent(t, g, "Player 2")
	if len(g.Players[1].Hand) != 2 {
		t.Errorf("hand changed after a refused play: %v", g.Players[1].Hand)
	}
	if g.ComboToBeat.Power != cd(deck.Nine, deck.Diamonds) {
		t.Errorf("combo to beat changed to %v", g.ComboToBeat.Power)
	}
}

func TestFollowingPlayerSkips(t *testing.T) {
	g := fourSinglesGame(t)
	mustPlay(t, g, cd(deck.Four, deck.Diamonds))
	mustSkip(t, g)
	if g.ComboToBeat.Power != cd(deck.Four, deck.Diamonds) {
		t.Errorf("combo to beat changed to %v", g.ComboToBeat.Power)
	}
	if len(g.Players[1].Hand) != 2 {
		t.Errorf("Player 2 lost cards by skipping: %v", g.Players[1].Hand)
	}
	if !g.Players[1].Skip || g.PlayerSkipped != 1 {
		t.Errorf("skip not recorded")
	}
	if len(g.PlayHistory) != 1 {
		t.Errorf("skip added to history: %v", g.PlayHistory)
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
	if len(g.PlayHistory) != 0 {
		t.Errorf("history not cleared: %v", g.PlayHistory)
	}
}

func TestRoundContinuesWithoutEnoughSkips(t *testing.T) {
	g := fourSinglesGame(t)
	mustPlay(t, g, cd(deck.Four, deck.Diamonds))
	mustSkip(t, g)
	mustSkip(t, g)
	if g.Round != 1 || g.PlayerSkipped != 2 {
		t.Errorf("round = %d, skips = %d; want round 1 with 2 skips", g.Round, g.PlayerSkipped)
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
	got := g.Standings()
	want := []string{"Player 2", "Player 4", "Player 1", "Player 3"}
	if fmt.Sprint(got) != fmt.Sprint(want) {
		t.Errorf("Standings() = %v, want %v", got, want)
	}
}
