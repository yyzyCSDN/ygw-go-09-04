package replack

import (
	"fmt"
	"time"
)

type Service struct {
	tracker    *Tracker
	membership Membership
	audit      *AuditLog
	now        func() time.Time
}

func NewService(tracker *Tracker, membership Membership, audit *AuditLog) (*Service, error) {
	if tracker == nil || audit == nil || membership.Size() == 0 {
		return nil, fmt.Errorf("ack dependencies are required")
	}
	return &Service{tracker: tracker, membership: membership, audit: audit, now: time.Now}, nil
}

func (s *Service) Begin(id string, term int64, required int) (Round, error) {
	if required > s.membership.Size() {
		return Round{}, fmt.Errorf("%w: quorum exceeds membership", ErrInvalidRound)
	}
	return s.tracker.Begin(id, term, required)
}

func (s *Service) Record(roundID string, ack Acknowledgement) (Round, error) {
	if !s.membership.Contains(ack.ReplicaID) {
		return Round{}, fmt.Errorf("%w: %s", ErrReplicaUnknown, ack.ReplicaID)
	}
	if ack.ReceivedAt.IsZero() {
		ack.ReceivedAt = s.now()
	}
	round, err := s.tracker.AddAck(roundID, ack)
	if err != nil {
		return Round{}, err
	}
	s.audit.Record(AuditEvent{RoundID: roundID, ReplicaID: ack.ReplicaID, Detail: AckDetail(ack), At: s.now()})
	return round, nil
}
