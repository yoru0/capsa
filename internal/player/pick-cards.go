package player

import (
	"fmt"
	"sort"
	"strconv"
)

func (p *Player) RemovePlayedCards(picks []int) {
	sort.Sort(sort.Reverse(sort.IntSlice(picks)))
	for _, i := range picks {
		if i >= 0 && i < len(p.Hand) {
			p.Hand = append(p.Hand[:i], p.Hand[i+1:]...)
		}
	}
}

func (p *Player) ParsePicks(parts []string) ([]int, bool) {
	var picks []int
	seen := make(map[int]bool)

	for _, part := range parts {
		num, err := strconv.Atoi(part)
		if err != nil || num < 1 || num > len(p.Hand) {
			fmt.Println("Invalid input:", part)
			return picks, false
		}

		index := num - 1
		if seen[index] {
			fmt.Printf("Duplicate pick: %d\n", num)
			return picks, false
		}
		seen[index] = true
		picks = append(picks, index)
	}
	return picks, true
}
