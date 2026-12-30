package room

import (
	"strings"
	"sync"
)

type Rooms struct {
	mu      sync.Mutex
	rooms   map[string]*Room
	newCode func() string
}

func NewRooms() *Rooms {
	return &Rooms{
		rooms:   make(map[string]*Room),
		newCode: randomCode,
	}
}

func (rs *Rooms) Create(name string) (code, token string, err error) {
	name, err = cleanName(name)
	if err != nil {
		return "", "", err
	}
	rs.mu.Lock()
	defer rs.mu.Unlock()
	code = rs.unusedCode()
	creator := newMember(name)
	rs.rooms[code] = &Room{code: code, members: []*member{creator}}
	return code, creator.token, nil
}

func (rs *Rooms) Join(code, name string) (token string, err error) {
	r, err := rs.Find(code)
	if err != nil {
		return "", err
	}
	return r.join(name)
}

func (rs *Rooms) Find(code string) (*Room, error) {
	rs.mu.Lock()
	defer rs.mu.Unlock()
	r, ok := rs.rooms[strings.ToUpper(code)]
	if !ok {
		return nil, ErrRoomNotFound
	}
	return r, nil
}

func (rs *Rooms) unusedCode() string {
	for {
		code := rs.newCode()
		if _, used := rs.rooms[code]; !used {
			return code
		}
	}
}
