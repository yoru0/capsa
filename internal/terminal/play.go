package terminal

import (
	"fmt"
	"slices"

	"github.com/yoru0/capsa/internal/deck"
	"github.com/yoru0/capsa/internal/game"
	"github.com/yoru0/capsa/internal/player"
)

const rule = "──────────────────────────────────────────────────────────────────────────────────────────────────"

func (u *ui) play() error {
	g := game.New(player.Deal(4))
	u.printThrees(g.Players(), g.Threes())
	if err := u.pressEnterToContinue(); err != nil {
		return err
	}
	var skipped []string

	for !g.Over() {
		p := g.Current()
		if err := u.passTo(p.Name); err != nil {
			return err
		}
		u.detailBar(g, skipped)
		fmt.Fprintf(u.out, "%s [%d] ~\n", p.Name, len(p.Hand))
		u.printHand(p.Hand)

		m, didSkip, err := u.chooseMove(g)
		if err != nil {
			return err
		}
		if didSkip {
			skipped = append(skipped, p.Name)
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

		if didSkip && g.Skips() == 0 {
			skipped = nil
		}
	}
	u.printStandings(g.Players(), g.Standings())
	return nil
}

func (u *ui) printThrees(names []string, threes []deck.Deck) {
	fmt.Fprintln(u.out, "Threes in hand ~")
	for i, t := range threes {
		if len(t) == 0 {
			continue
		}
		marker := "    "
		if slices.Contains(t, player.ThreeOfSpades) {
			marker = "->  "
		}
		fmt.Fprintf(u.out, "%s%s -- ", marker, names[i])
		u.printCards(t)
		fmt.Fprintln(u.out)
	}
	fmt.Fprintln(u.out)
}

func (u *ui) detailBar(g *game.Game, skipped []string) {
	fmt.Fprintln(u.out, rule)
	fmt.Fprintf(u.out, "Round: %-15d Skips: %d ", g.Round(), g.Skips())

	if len(skipped) > 0 {
		fmt.Fprint(u.out, "[")
		for i := range skipped {
			if i == len(skipped)-1 {
				fmt.Fprintf(u.out, "%s]", skipped[i])
			} else {
				fmt.Fprintf(u.out, "%s, ", skipped[i])
			}
		}
	}

	fmt.Fprintln(u.out)
	if h := g.History(); len(h) > 0 {
		u.printHistory(g.Players(), h)
	}

	fmt.Fprintf(u.out, "%s\n\n", rule)
}

func (u *ui) printHistory(names []string, h game.History) {
	fmt.Fprintln(u.out, "\nHistory:")
	for i, r := range h {
		marker := "    "
		if i == len(h)-1 {
			marker = "->  "
		}
		fmt.Fprintf(u.out, "%s%s -- ", marker, names[r.Seat])
		u.printCards(r.Cards)
		fmt.Fprintln(u.out)
	}
}

func (u *ui) printStandings(names []string, standings []int) {
	fmt.Fprintln(u.out, rule)
	fmt.Fprintln(u.out, "Winners:")
	for i, seat := range standings {
		fmt.Fprintf(u.out, "%d. %s\n", i+1, names[seat])
	}
	fmt.Fprintf(u.out, "%s\n\n", rule)
}
