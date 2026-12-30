package room

import (
	"crypto/rand"
	"errors"
	"slices"
	"sync"
)

var (
	ErrInvalidName  = errors.New("the name must be 1 to 20 printable characters")
	ErrRoomNotFound = errors.New("room not found")
	ErrUnknownToken = errors.New("unknown token")
)

type Room struct {
	mu      sync.Mutex
	code    string
	members []*member
}

type State struct {
	Code    string
	Seat    int
	Players []Player
}

type Player struct {
	Name string
}

type member struct {
	name  string
	token string
}

func (r *Room) State(token string) (State, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	seat, err := r.seat(token)
	if err != nil {
		return State{}, err
	}
	return State{
		Code:    r.code,
		Seat:    seat,
		Players: r.players(),
	}, nil
}

func newMember(name string) *member {
	return &member{name: name, token: rand.Text()}
}

func (r *Room) seat(token string) (int, error) {
	seat := slices.IndexFunc(r.members, func(m *member) bool { return m.token == token })
	if seat == -1 {
		return 0, ErrUnknownToken
	}
	return seat, nil
}

func (r *Room) players() []Player {
	players := make([]Player, len(r.members))
	for i, m := range r.members {
		players[i] = Player{Name: m.name}
	}
	return players
}
