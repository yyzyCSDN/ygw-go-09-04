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
	// Rejection checks must run before any mutation: a failed confirmation
	// must not touch HighestOffset, the ack list, or quorum status. This
	// keeps a term-mismatched or regressing ack from poisoning the round.
	if ack.Term != round.Term {
		return Round{}, fmt.Errorf("%w: got %d want %d", ErrTermMismatch, ack.Term, round.Term)
	}
	existing := -1
	for index, current := range round.Acks {
		if current.ReplicaID == ack.ReplicaID {
			existing = index
			break
		}
	}
	if existing >= 0 && ack.Offset < round.Acks[existing].Offset {
		return Round{}, fmt.Errorf("%w: %s", ErrOffsetRegression, ack.ReplicaID)
	}
	// Legitimate update: record the ack and recompute derived state. The
	// success path still follows the original rules — append (or refresh)
	// the ack, advance HighestOffset, and commit once quorum is reached.
	if existing >= 0 {
		round.Acks[existing] = cloneAck(ack)
	} else {
		round.Acks = append(round.Acks, cloneAck(ack))
	}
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
