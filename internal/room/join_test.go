package room

import (
	"errors"
	"testing"
)

func TestJoinTakesTheNextSeat(t *testing.T) {
	rs := NewRooms()
	code, ana := mustCreate(t, rs, "Ana")
	budi := mustJoin(t, rs, code, "Budi")
	if budi == "" || budi == ana {
		t.Errorf("Budi's token = %q, want one different from Ana's", budi)
	}
	s := mustState(t, mustFind(t, rs, code), budi)
	if s.Seat != 1 {
		t.Errorf("seat = %d, want 1", s.Seat)
	}
	assertNames(t, s, "Ana", "Budi")
}

func TestJoinWithLowerCaseCode(t *testing.T) {
	rs := NewRooms()
	drawCodes(rs, "KTRW")
	_, ana := mustCreate(t, rs, "Ana")
	mustJoin(t, rs, "ktrw", "Budi")
	assertNames(t, mustState(t, mustFind(t, rs, "KTRW"), ana), "Ana", "Budi")
}

func TestJoinUnderASharedName(t *testing.T) {
	rs := NewRooms()
	code, first := mustCreate(t, rs, "Bob")
	second := mustJoin(t, rs, code, "Bob")
	r := mustFind(t, rs, code)
	if first == second {
		t.Error("both players have the same token")
	}
	if a, b := mustState(t, r, first).Seat, mustState(t, r, second).Seat; a != 0 || b != 1 {
		t.Errorf("seats = %d, %d, want 0, 1", a, b)
	}
	assertNames(t, mustState(t, r, first), "Bob", "Bob")
}

func TestJoinAcceptsNames(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  string
	}{
		{"spaces around", "  Budi  ", "Budi"},
		{"20 characters that are not English", "臺灣大富翁撲克牌高手玩家王小明一二三四五", "臺灣大富翁撲克牌高手玩家王小明一二三四五"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rs := NewRooms()
			code, ana := mustCreate(t, rs, "Ana")
			mustJoin(t, rs, code, tt.input)
			assertNames(t, mustState(t, mustFind(t, rs, code), ana), "Ana", tt.want)
		})
	}
}

func TestJoinUnknownCode(t *testing.T) {
	rs := NewRooms()
	drawCodes(rs, "KTRW")
	mustCreate(t, rs, "Ana")
	for _, name := range []string{"Budi", ""} {
		if _, err := rs.Join("BCDF", name); !errors.Is(err, ErrRoomNotFound) {
			t.Errorf("Join(%q) = %v, want ErrRoomNotFound", name, err)
		}
	}
}

func TestJoinFullRoom(t *testing.T) {
	rs := NewRooms()
	code, ana := mustCreate(t, rs, "Ana")
	for _, name := range []string{"Budi", "Citra", "Dewi"} {
		mustJoin(t, rs, code, name)
	}
	for _, name := range []string{"Eka", ""} {
		if _, err := rs.Join(code, name); !errors.Is(err, ErrRoomFull) {
			t.Errorf("Join(%q) = %v, want ErrRoomFull", name, err)
		}
	}
	assertNames(t, mustState(t, mustFind(t, rs, code), ana), "Ana", "Budi", "Citra", "Dewi")
}

func TestJoinRefusesNamesThatAreNotAllowed(t *testing.T) {
	for _, tt := range badNames {
		t.Run(tt.name, func(t *testing.T) {
			rs := NewRooms()
			code, ana := mustCreate(t, rs, "Ana")
			if token, err := rs.Join(code, tt.input); !errors.Is(err, ErrInvalidName) || token != "" {
				t.Errorf("Join(%q) = %q, %v, want no token and ErrInvalidName", tt.input, token, err)
			}
			assertNames(t, mustState(t, mustFind(t, rs, code), ana), "Ana")
		})
	}
}
