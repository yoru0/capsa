package game

import "slices"

func (g *Game) Standings() []int {
	return append(slices.Clone(g.finished), g.lastPlace())
}

func (g *Game) lastPlace() int {
	for seat := range g.players {
		if !slices.Contains(g.finished, seat) {
			return seat
		}
	}
	return -1
}
