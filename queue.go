package main

import "sync"

// Player is one queued player. JSON names match the public API.
type Player struct {
	Player string `json:"player"`
	Elo    int    `json:"elo"`
}

// Queue is an in-memory FIFO guarded by a mutex. It is intentionally small:
// the interesting part of this slice is the balancing function and the API.
type Queue struct {
	mu      sync.Mutex
	players []Player
}

func NewQueue() *Queue {
	return &Queue{players: make([]Player, 0)}
}

// Join appends a player and returns the new queue size. A duplicate name is
// rejected so two requests cannot create two queue entries for one player.
func (q *Queue) Join(player Player) (int, bool) {
	q.mu.Lock()
	defer q.mu.Unlock()

	for _, existing := range q.players {
		if existing.Player == player.Player {
			return len(q.players), false
		}
	}
	q.players = append(q.players, player)
	return len(q.players), true
}

// Leave removes a player by name.
func (q *Queue) Leave(name string) bool {
	q.mu.Lock()
	defer q.mu.Unlock()

	for index, player := range q.players {
		if player.Player == name {
			q.players = append(q.players[:index], q.players[index+1:]...)
			return true
		}
	}
	return false
}

// Match atomically removes up to size players from the front of the queue.
// It returns nil when fewer than two players are available, leaving the queue
// untouched so a small queue is not accidentally drained.
func (q *Queue) Match(size int) []Player {
	q.mu.Lock()
	defer q.mu.Unlock()

	if len(q.players) < 2 {
		return nil
	}
	if size < 2 {
		size = 2
	}
	if size > len(q.players) {
		size = len(q.players)
	}

	taken := make([]Player, size)
	copy(taken, q.players[:size])
	q.players = append([]Player(nil), q.players[size:]...)
	return taken
}

// Snapshot returns a copy of the queue for status responses.
func (q *Queue) Snapshot() []Player {
	q.mu.Lock()
	defer q.mu.Unlock()

	out := make([]Player, len(q.players))
	copy(out, q.players)
	return out
}

func (q *Queue) Len() int {
	q.mu.Lock()
	defer q.mu.Unlock()
	return len(q.players)
}
