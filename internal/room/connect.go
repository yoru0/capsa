package room

func (r *Room) Connect(token string) (changes <-chan struct{}, disconnect func(), err error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	seat, err := r.seat(token)
	if err != nil {
		return nil, nil, err
	}
	m := r.members[seat]
	m.endConnection()
	connection := make(chan struct{}, 1)
	m.connection = connection
	r.signal()
	return connection, func() { r.disconnect(m, connection) }, nil
}

func (r *Room) disconnect(m *member, connection chan struct{}) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if m.connection != connection {
		return
	}
	m.endConnection()
	r.signal()
}

func (r *Room) signal() {
	for _, m := range r.members {
		select {
		case m.connection <- struct{}{}:
		default:
		}
	}
}

func (r *Room) host() int {
	for seat, m := range r.members {
		if m.connected() {
			return seat
		}
	}
	return 0
}

func (m *member) connected() bool {
	return m.connection != nil
}

func (m *member) endConnection() {
	if m.connected() {
		close(m.connection)
		m.connection = nil
	}
}
