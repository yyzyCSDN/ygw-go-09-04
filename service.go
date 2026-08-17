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
	ack = normalizeAck(ack, s.now)
	round, err := s.tracker.AddAck(roundID, ack)
	if err != nil {
		return Round{}, err
	}
	s.audit.Record(AuditEvent{RoundID: roundID, ReplicaID: ack.ReplicaID, Detail: AckDetail(ack), At: s.now()})
	return round, nil
}

// normalizeAck stamps a receive time and fills explicit default metadata for
// legacy acknowledgements that report only replica ID, term and offset. When
// regional information is absent a default is written so downstream code never
// dereferences a nil Metadata. Membership, term and offset validation stay the
// caller's and tracker's responsibility and are intentionally not relaxed here.
func normalizeAck(ack Acknowledgement, now func() time.Time) Acknowledgement {
	if ack.ReceivedAt.IsZero() {
		ack.ReceivedAt = now()
	}
	if ack.Metadata == nil {
		ack.Metadata = &ReplicaMetadata{Zone: defaultZone, Version: defaultVersion}
	} else if ack.Metadata.Zone == "" {
		metadata := *ack.Metadata
		metadata.Zone = defaultZone
		ack.Metadata = &metadata
	}
	return ack
}
