package game

import (
	"slices"
	"testing"

	"github.com/yoru0/capsa/internal/player"
)

func TestLastPlace(t *testing.T) {
	tests := []struct {
		name     string
		players  []string
		finished []string
		want     string
	}{
		{
			name:     "four players",
			players:  []string{"Player 1", "Player 2", "Player 3", "Player 4"},
			finished: []string{"Player 2", "Player 4", "Player 1"},
			want:     "Player 3",
		},
		{
			name:     "three players",
			players:  []string{"Player 1", "Player 2", "Player 3"},
			finished: []string{"Player 1", "Player 2"},
			want:     "Player 3",
		},
		{
			name:     "custom names",
			players:  []string{"Alice", "Bob", "Carol", "Dave"},
			finished: []string{"Alice", "Carol", "Dave"},
			want:     "Bob",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			g := &Game{Players: namedPlayers(tt.players...), finished: tt.finished}
			if got := g.lastPlace(); got != tt.want {
				t.Errorf("lastPlace() = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestStandingsListsFinishingOrderThenLoser(t *testing.T) {
	g := &Game{
		Players:  namedPlayers("Player 1", "Player 2", "Player 3", "Player 4"),
		finished: []string{"Player 2", "Player 4", "Player 1"},
	}
	got := g.Standings()
	want := []string{"Player 2", "Player 4", "Player 1", "Player 3"}
	if !slices.Equal(got, want) {
		t.Errorf("Standings() = %v, want %v", got, want)
	}
}

func namedPlayers(names ...string) player.Players {
	players := make(player.Players, len(names))
	for i, name := range names {
		players[i] = player.Player{Name: name}
	}
	return players
}
