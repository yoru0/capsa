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

func (u *ui) chooseMove(g *game.Game) (game.Move, bool, error) {
	for {
		toBeat := g.ComboToBeat()
		if toBeat.Type == combo.None {
			fmt.Fprintln(u.out, "Choose your cards to play (can't skip this turn).")
		} else {
			fmt.Fprintln(u.out, "Choose your cards to play or press `Enter` to skip.")
		}
		fmt.Fprint(u.out, "> ")

		line, err := u.readLine()
		if err != nil {
			return game.Move{}, false, err
		}
		handSize := len(g.Current().Hand)
		picks, err := parsePicks(strings.Fields(line), handSize)
		if err != nil {
			fmt.Fprintln(u.out, err)
			fmt.Fprintf(u.out, "Please enter valid numbers between 1 and %d.\n\n", handSize)
			continue
		}

		if len(picks) == 0 {
			if err := g.Skip(); err != nil {
				fmt.Fprintf(u.out, "You can't skip this turn.\n\n")
				continue
			}
			return game.Move{}, true, nil
		}

		m, err := g.Play(picks)
		switch {
		case errors.Is(err, game.ErrNotACombo):
			fmt.Fprintf(u.out, "Not a playable combo.\n\n")
			continue
		case errors.Is(err, game.ErrTooWeak):
			u.needStrongerCards(toBeat)
			fmt.Fprintln(u.out)
			continue
		}
		return m, false, nil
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
