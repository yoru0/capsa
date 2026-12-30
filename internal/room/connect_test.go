package room

import (
	"errors"
	"reflect"
	"testing"
)

func TestJoinedPlayerShowsAsDisconnected(t *testing.T) {
	_, r, tokens := openRoom(t, "Ana", "Budi")
	mustConnect(t, r, tokens[0])
	for _, token := range tokens {
		assertConnected(t, mustState(t, r, token), true, false)
	}
}

func TestDisconnectingInTheLobbyKeepsTheSeat(t *testing.T) {
	_, r, tokens := openRoom(t, "Ana", "Budi", "Citra")
	mustConnect(t, r, tokens[0])
	_, disconnect := mustConnect(t, r, tokens[1])
	assertConnected(t, mustState(t, r, tokens[0]), true, true, false)
	disconnect()
	for _, token := range tokens {
		s := mustState(t, r, token)
		assertConnected(t, s, true, false, false)
		assertNames(t, s, "Ana", "Budi", "Citra")
	}
}

func TestHostIsTheLowestConnectedSeat(t *testing.T) {
	_, r, tokens := openRoom(t, "Ana", "Budi", "Citra")
	_, disconnect := mustConnect(t, r, tokens[0])
	mustConnect(t, r, tokens[1])
	mustConnect(t, r, tokens[2])
	assertHost(t, r, tokens[2], 0)
	disconnect()
	assertHost(t, r, tokens[2], 1)
	mustConnect(t, r, tokens[0])
	assertHost(t, r, tokens[2], 0)
}

func TestFirstSeatIsHostWhenNobodyIsConnected(t *testing.T) {
	_, r, tokens := openRoom(t, "Ana", "Budi")
	assertHost(t, r, tokens[1], 0)
	_, disconnect := mustConnect(t, r, tokens[1])
	assertHost(t, r, tokens[1], 1)
	disconnect()
	assertHost(t, r, tokens[1], 0)
}

func TestSignalRightAfterConnecting(t *testing.T) {
	_, r, tokens := openRoom(t, "Ana")
	changes, _ := mustConnect(t, r, tokens[0])
	assertSignal(t, "Ana", changes, "changed")
	assertSignal(t, "Ana", changes, "nothing")
}

func TestEveryoneIsToldAboutJoinsAndConnections(t *testing.T) {
	rs, r, tokens := openRoom(t, "Ana", "Budi")
	ana, _ := mustConnect(t, r, tokens[0])
	budi, _ := mustConnect(t, r, tokens[1])
	readSignal(ana)
	readSignal(budi)

	citraToken := mustJoin(t, rs, r.code, "Citra")
	assertSignal(t, "Ana after the join", ana, "changed")
	assertSignal(t, "Budi after the join", budi, "changed")

	_, disconnect := mustConnect(t, r, citraToken)
	assertSignal(t, "Ana after the connect", ana, "changed")
	assertSignal(t, "Budi after the connect", budi, "changed")

	disconnect()
	assertSignal(t, "Ana after the disconnect", ana, "changed")
	assertSignal(t, "Budi after the disconnect", budi, "changed")
}

func TestNobodyIsToldAboutARefusedAction(t *testing.T) {
	rs, r, tokens := openRoom(t, "Ana")
	ana, _ := mustConnect(t, r, tokens[0])
	assertSignal(t, "Ana after connecting", ana, "changed")
	if _, err := rs.Join(r.code, ""); !errors.Is(err, ErrInvalidName) {
		t.Fatalf("Join() = %v, want ErrInvalidName", err)
	}
	if _, _, err := r.Connect("nope"); !errors.Is(err, ErrUnknownToken) {
		t.Fatalf("Connect() = %v, want ErrUnknownToken", err)
	}
	assertSignal(t, "Ana after refused actions", ana, "nothing")
}

func TestUnreadChangesAreToldOnce(t *testing.T) {
	rs, r, tokens := openRoom(t, "Ana", "Budi")
	ana, _ := mustConnect(t, r, tokens[0])
	for range 10 {
		_, disconnect := mustConnect(t, r, tokens[1])
		disconnect()
	}
	mustJoin(t, rs, r.code, "Citra")
	assertSignal(t, "Ana", ana, "changed")
	assertSignal(t, "Ana", ana, "nothing")
	s := mustState(t, r, tokens[0])
	assertNames(t, s, "Ana", "Budi", "Citra")
	assertConnected(t, s, true, false, false)
}

func TestSecondConnectionReplacesTheFirst(t *testing.T) {
	_, r, tokens := openRoom(t, "Ana")
	first, disconnectFirst := mustConnect(t, r, tokens[0])
	readSignal(first)
	second, disconnectSecond := mustConnect(t, r, tokens[0])
	assertSignal(t, "the first connection", first, "ended")
	assertSignal(t, "the second connection", second, "changed")

	disconnectFirst()
	assertConnected(t, mustState(t, r, tokens[0]), true)
	assertSignal(t, "the second connection", second, "nothing")

	disconnectSecond()
	assertConnected(t, mustState(t, r, tokens[0]), false)
	assertSignal(t, "the second connection", second, "ended")
	disconnectSecond()
	assertConnected(t, mustState(t, r, tokens[0]), false)
}

func TestLobbyState(t *testing.T) {
	_, r, tokens := openRoom(t, "Ana", "Budi")
	mustConnect(t, r, tokens[0])
	got := mustState(t, r, tokens[1])
	want := State{
		Code:    r.code,
		Seat:    1,
		Host:    0,
		Players: []Player{{Name: "Ana", Connected: true}, {Name: "Budi"}},
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("State() = %+v, want %+v", got, want)
	}
}

func TestConnectRefusesUnknownToken(t *testing.T) {
	_, r, _ := openRoom(t, "Ana")
	changes, disconnect, err := r.Connect("nope")
	if !errors.Is(err, ErrUnknownToken) || changes != nil || disconnect != nil {
		t.Errorf("Connect() = %v, %v, want no connection and ErrUnknownToken", changes, err)
	}
}
