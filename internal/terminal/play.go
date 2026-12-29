package terminal

import (
	"fmt"
	"strings"

	"github.com/yoru0/capsa/internal/game"
	"github.com/yoru0/capsa/internal/player"
)

const rule = "──────────────────────────────────────────────────────────────────────────────────────────────────"

func (u *ui) play() error {
	return u.playGame(newGame())
}

func (u *ui) playGame(g *game.Game) error {
	u.printThrees(g.View(0))
	if err := u.pressEnterToContinue(); err != nil {
		return err
	}

	for !g.Over() {
		v := g.View(g.Current())
		name := v.Players[v.Seat].Name
		if err := u.passTo(name); err != nil {
			return err
		}
		u.detailBar(v)
		fmt.Fprintf(u.out, "%s [%d] ~\n", name, len(v.Hand))
		u.printHand(v.Hand)

		m, didSkip, err := u.chooseMove(g, v)
		if err != nil {
			return err
		}
		if didSkip {
			fmt.Fprintf(u.out, "You skipped.\n\n")
		} else {
			fmt.Fprint(u.out, "You played: ")
			u.printCards(m.Combo.Cards)
			fmt.Fprintf(u.out, "[%s]\n\n", m.Combo.Type)
		}

		if m.WentOut {
			fmt.Fprintf(u.out, "You win! Position: %d\n\n", m.Position)
		}

		if err := u.pressEnterToContinue(); err != nil {
			return err
		}
	}
	u.printStandings(g.View(0))
	return nil
}

func (u *ui) printThrees(v game.View) {
	fmt.Fprintln(u.out, "Threes in hand ~")
	for seat, p := range v.Players {
		if len(p.Threes) == 0 {
			continue
		}
		marker := "    "
		if seat == v.Current {
			marker = "->  "
		}
		fmt.Fprintf(u.out, "%s%s -- ", marker, p.Name)
		u.printCards(p.Threes)
		fmt.Fprintln(u.out)
	}
	fmt.Fprintln(u.out)
}

func (u *ui) detailBar(v game.View) {
	var skipped []string
	for _, p := range v.Players {
		if p.Skipped {
			skipped = append(skipped, p.Name)
		}
	}

	fmt.Fprintln(u.out, rule)
	fmt.Fprintf(u.out, "Round: %-15d Skips: %d ", v.Round, len(skipped))
	if len(skipped) > 0 {
		fmt.Fprintf(u.out, "[%s]", strings.Join(skipped, ", "))
	}

	fmt.Fprintln(u.out)
	if len(v.History) > 0 {
		u.printHistory(v)
	}

	fmt.Fprintf(u.out, "%s\n\n", rule)
}

func (u *ui) printHistory(v game.View) {
	fmt.Fprintln(u.out, "\nHistory:")
	for i, r := range v.History {
		marker := "    "
		if i == len(v.History)-1 {
			marker = "->  "
		}
		fmt.Fprintf(u.out, "%s%s -- ", marker, v.Players[r.Seat].Name)
		u.printCards(r.Cards)
		fmt.Fprintln(u.out)
	}
}

func (u *ui) printStandings(v game.View) {
	fmt.Fprintln(u.out, rule)
	fmt.Fprintln(u.out, "Winners:")
	for i, seat := range v.Standings {
		fmt.Fprintf(u.out, "%d. %s\n", i+1, v.Players[seat].Name)
	}
	fmt.Fprintf(u.out, "%s\n\n", rule)
}

func newGame() *game.Game {
	return game.New(player.Deal([]string{"Player 1", "Player 2", "Player 3", "Player 4"}))
}
