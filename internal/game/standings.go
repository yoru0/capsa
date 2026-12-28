package game

import "slices"

func (g *Game) Standings() []int {
	standings := slices.Clone(g.finished)
	if g.Over() {
		standings = append(standings, g.lastPlace())
	}
	return standings
}

func (g *Game) lastPlace() int {
	for seat := range g.players {
		if !slices.Contains(g.finished, seat) {
			return seat
		}
	}
	return -1
}
