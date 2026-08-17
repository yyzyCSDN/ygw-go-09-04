package replack

import (
	"fmt"
	"sync"
	"time"
)

type Tracker struct {
	mu     sync.RWMutex
	rounds map[string]Round
	now    func() time.Time
}

func NewTracker() *Tracker { return &Tracker{rounds: map[string]Round{}, now: time.Now} }

func (t *Tracker) Begin(id string, term int64, required int) (Round, error) {
	if id == "" || term <= 0 || required <= 0 {
		return Round{}, fmt.Errorf("%w: id, term and quorum are required", ErrInvalidRound)
	}
	t.mu.Lock()
	defer t.mu.Unlock()
	round := Round{ID: id, Term: term, Required: required, Status: StatusPending, StartedAt: t.now()}
	t.rounds[id] = cloneRound(round)
	return round, nil
}

func (t *Tracker) AddAck(roundID string, ack Acknowledgement) (Round, error) {
	t.mu.Lock()
	defer t.mu.Unlock()
	round, ok := t.rounds[roundID]
	if !ok {
		return Round{}, fmt.Errorf("%w: %s", ErrRoundNotFound, roundID)
	}
	if ack.Offset > round.HighestOffset {
		round.HighestOffset = ack.Offset
		t.rounds[roundID] = cloneRound(round)
	}
	if ack.Term != round.Term {
		return Round{}, fmt.Errorf("%w: got %d want %d", ErrTermMismatch, ack.Term, round.Term)
	}
	for index, existing := range round.Acks {
		if existing.ReplicaID == ack.ReplicaID {
			if ack.Offset < existing.Offset {
				return Round{}, fmt.Errorf("%w: %s", ErrOffsetRegression, ack.ReplicaID)
			}
			round.Acks[index] = cloneAck(ack)
			if ack.Offset > round.HighestOffset {
				round.HighestOffset = ack.Offset
			}
			if HasQuorum(round) {
				round.Status = StatusCommitted
			}
			t.rounds[roundID] = cloneRound(round)
			return cloneRound(round), nil
		}
	}
	round.Acks = append(round.Acks, cloneAck(ack))
	if ack.Offset > round.HighestOffset {
		round.HighestOffset = ack.Offset
	}
	if HasQuorum(round) {
		round.Status = StatusCommitted
	}
	t.rounds[roundID] = cloneRound(round)
	return cloneRound(round), nil
}

func (t *Tracker) Get(id string) (Round, error) {
	t.mu.RLock()
	defer t.mu.RUnlock()
	round, ok := t.rounds[id]
	if !ok {
		return Round{}, fmt.Errorf("%w: %s", ErrRoundNotFound, id)
	}
	return cloneRound(round), nil
}
func (t *Tracker) List() []Round {
	t.mu.RLock()
	defer t.mu.RUnlock()
	result := make([]Round, 0, len(t.rounds))
	for _, round := range t.rounds {
		result = append(result, cloneRound(round))
	}
	return result
}
