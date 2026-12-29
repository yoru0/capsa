package terminal

import (
	"slices"
	"strings"
	"testing"

	"github.com/yoru0/capsa/internal/deck"
	"github.com/yoru0/capsa/internal/game"
	"github.com/yoru0/capsa/internal/player"
)

func lastStatus(t *testing.T, g *game.Game, choices ...string) string {
	t.Helper()
	input := "\n"
	for _, c := range choices {
		input += "\n" + c + "\n\n"
	}
	u, out := newTestUI(input + "\n")
	if err := u.playGame(g); err == nil {
		t.Fatal("game ended before the status bar under test")
	}
	var bars []string
	for line := range strings.Lines(out.String()) {
		if strings.HasPrefix(line, "Round: ") {
			bars = append(bars, strings.TrimSpace(line))
		}
	}
	if len(bars) != len(choices)+1 {
		t.Fatalf("status bar shown %d times, want %d. Output:\n%s", len(bars), len(choices)+1, out)
	}
	return bars[len(bars)-1]
}

func TestNewGameHasFourNumberedPlayers(t *testing.T) {
	var got []string
	for _, p := range newGame().View(0).Players {
		got = append(got, p.Name)
	}
	want := []string{"Player 1", "Player 2", "Player 3", "Player 4"}
	if !slices.Equal(got, want) {
		t.Errorf("players = %q, want %q", got, want)
	}
}

func TestThreesScreenMarksOnlyTheLeader(t *testing.T) {
	g := game.New(player.Players{
		{Name: "Player 1", Hand: hand(cd(deck.Four, deck.Diamonds))},
		{Name: "Player 2", Hand: hand(cd(deck.Three, deck.Diamonds), cd(deck.Five, deck.Diamonds))},
		{Name: "Player 3", Hand: hand(cd(deck.Six, deck.Diamonds))},
		{Name: "Player 4", Hand: hand(cd(deck.Three, deck.Spades), cd(deck.Seven, deck.Diamonds))},
	})
	u, out := newTestUI("")
	u.printThrees(g.View(0))
	want := "Threes in hand ~\n" +
		"->  Player 2 -- \033[31m3♦\033[0m \n" +
		"    Player 4 -- \033[36m3♠\033[0m \n\n"
	if out.String() != want {
		t.Errorf("threes screen = %q, want %q", out.String(), want)
	}
}

func TestStatusBarNamesSkippedPlayersInPlayerOrder(t *testing.T) {
	g := game.New(player.Players{
		{Name: "Player 1", Hand: hand(threeOfSpades, cd(deck.Four, deck.Diamonds), cd(deck.Eight, deck.Diamonds), cd(deck.Two, deck.Diamonds))},
		{Name: "Player 2", Hand: hand(cd(deck.Five, deck.Diamonds), cd(deck.Two, deck.Clubs))},
		{Name: "Player 3", Hand: hand(cd(deck.Six, deck.Diamonds), cd(deck.Two, deck.Hearts))},
		{Name: "Player 4", Hand: hand(cd(deck.Seven, deck.Diamonds), cd(deck.Two, deck.Spades))},
	})
	got := lastStatus(t, g, "1", "1", "", "1", "1", "")
	if want := "Skips: 2 [Player 2, Player 3]"; !strings.HasSuffix(got, want) {
		t.Errorf("status bar = %q, want it to end with %q", got, want)
	}
}

func TestStatusBarNamesNobodyAfterAPlayerGoesOut(t *testing.T) {
	g := game.New(player.Players{
		{Name: "Player 1", Hand: hand(threeOfSpades, cd(deck.Four, deck.Diamonds), cd(deck.Eight, deck.Diamonds))},
		{Name: "Player 2", Hand: hand(cd(deck.Five, deck.Diamonds), cd(deck.Two, deck.Clubs))},
		{Name: "Player 3", Hand: hand(cd(deck.Six, deck.Diamonds))},
		{Name: "Player 4", Hand: hand(cd(deck.Seven, deck.Diamonds), cd(deck.Two, deck.Spades))},
	})
	got := lastStatus(t, g, "1", "", "1")
	if want := "Skips: 0"; !strings.HasSuffix(got, want) {
		t.Errorf("status bar = %q, want it to end with %q", got, want)
	}
}

func TestStandingsNamePlayersInFinishingOrder(t *testing.T) {
	g := game.New(player.Players{
		{Name: "Bob", Hand: hand(cd(deck.Six, deck.Diamonds), cd(deck.Seven, deck.Diamonds))},
		{Name: "Carol", Hand: hand(threeOfSpades, cd(deck.Four, deck.Diamonds))},
		{Name: "Bob", Hand: hand(cd(deck.Five, deck.Diamonds))},
	})
	u, out := newTestUI("\n\n1\n\n\n1\n\n")
	if err := u.playGame(g); err != nil {
		t.Fatalf("playGame() = %v, want a finished game", err)
	}
	assertOutputContains(t, out.String(), "->  Carol -- ", "Winners:\n1. Carol\n2. Bob\n3. Bob\n")
}
