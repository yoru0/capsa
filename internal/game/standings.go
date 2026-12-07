package game

import "slices"

func (g *Game) Standings() []string {
	return append(slices.Clone(g.finished), g.lastPlace())
}

func (g *Game) lastPlace() string {
	for _, name := range g.players.Names() {
		if !slices.Contains(g.finished, name) {
			return name
		}
	}
	return ""
}
