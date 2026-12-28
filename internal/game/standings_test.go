package game

import (
	"slices"
	"testing"

	"github.com/yoru0/capsa/internal/player"
)

func TestLastPlace(t *testing.T) {
	tests := []struct {
		name     string
		players  int
		finished []int
		want     int
	}{
		{
			name:     "four players",
			players:  4,
			finished: []int{1, 3, 0},
			want:     2,
		},
		{
			name:     "three players",
			players:  3,
			finished: []int{0, 1},
			want:     2,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			g := &Game{players: make(player.Players, tt.players), finished: tt.finished}
			if got := g.lastPlace(); got != tt.want {
				t.Errorf("lastPlace() = %d, want %d", got, tt.want)
			}
		})
	}
}

func TestStandingsListsFinishingOrderThenLoser(t *testing.T) {
	g := &Game{
		players:  make(player.Players, 4),
		finished: []int{1, 3, 0},
	}
	got := g.standings()
	want := []int{1, 3, 0, 2}
	if !slices.Equal(got, want) {
		t.Errorf("standings() = %v, want %v", got, want)
	}
}
