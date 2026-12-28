package terminal

import (
	"errors"
	"fmt"
	"slices"
	"strconv"
	"strings"

	"github.com/yoru0/capsa/internal/combo"
	"github.com/yoru0/capsa/internal/game"
)

func (u *ui) chooseMove(g *game.Game, v game.View) (game.Move, bool, error) {
	for {
		if v.ComboToBeat.Type == combo.None {
			fmt.Fprintln(u.out, "Choose your cards to play (can't skip this turn).")
		} else {
			fmt.Fprintln(u.out, "Choose your cards to play or press `Enter` to skip.")
		}
		fmt.Fprint(u.out, "> ")

		line, err := u.readLine()
		if err != nil {
			return game.Move{}, false, err
		}
		picks, err := parsePicks(strings.Fields(line), len(v.Hand))
		if err != nil {
			fmt.Fprintln(u.out, err)
			fmt.Fprintf(u.out, "Please enter valid numbers between 1 and %d.\n\n", len(v.Hand))
			continue
		}

		if len(picks) == 0 {
			err := g.Skip(v.Seat)
			switch {
			case err == nil:
				return game.Move{}, true, nil
			case errors.Is(err, game.ErrCannotSkip):
				fmt.Fprintf(u.out, "You can't skip this turn.\n\n")
			default:
				fmt.Fprintf(u.out, "%v\n\n", err)
			}
			continue
		}

		m, err := g.Play(v.Seat, picks)
		switch {
		case err == nil:
			return m, false, nil
		case errors.Is(err, game.ErrNotACombo):
			fmt.Fprintf(u.out, "Not a playable combo.\n\n")
		case errors.Is(err, game.ErrTooWeak):
			u.needStrongerCards(v.ComboToBeat)
			fmt.Fprintln(u.out)
		default:
			fmt.Fprintf(u.out, "%v\n\n", err)
		}
	}
}

func (u *ui) needStrongerCards(toBeat combo.Combo) {
	switch len(toBeat.Cards) {
	case 1, 2, 3:
		fmt.Fprintf(u.out, "Need a `%s` with power higher than ", toBeat.Type)
	case 5:
		fmt.Fprintf(u.out, "Need a combo stronger than `%s` or cards higher than ", toBeat.Type)
	default:
		return
	}
	u.printCards(toBeat.Cards)
	fmt.Fprintln(u.out)
}

func parsePicks(parts []string, handSize int) ([]int, error) {
	var picks []int
	for _, part := range parts {
		num, err := strconv.Atoi(part)
		if err != nil || num < 1 || num > handSize {
			return nil, fmt.Errorf("Invalid input: %s", part)
		}
		if slices.Contains(picks, num-1) {
			return nil, fmt.Errorf("Duplicate pick: %d", num)
		}
		picks = append(picks, num-1)
	}
	return picks, nil
}
