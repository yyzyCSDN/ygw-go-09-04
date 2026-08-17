package replack

import (
	"errors"
	"testing"
)

func testService(t *testing.T) (*Service, *Tracker, *AuditLog) {
	t.Helper()
	tracker := NewTracker()
	audit := NewAuditLog()
	service, err := NewService(tracker, NewMembership("replica-a", "replica-b", "replica-c"), audit)
	if err != nil {
		t.Fatal(err)
	}
	return service, tracker, audit
}

func TestCollectsUniqueAcknowledgementsToQuorum(t *testing.T) {
	service, tracker, audit := testService(t)
	if _, err := service.Begin("round-1", 7, 2); err != nil {
		t.Fatal(err)
	}
	if _, err := service.Record("round-1", Acknowledgement{ReplicaID: "replica-a", Term: 7, Offset: 100, Labels: []string{"fast"}, Metadata: &ReplicaMetadata{Zone: "zone-a"}}); err != nil {
		t.Fatal(err)
	}
	round, err := service.Record("round-1", Acknowledgement{ReplicaID: "replica-b", Term: 7, Offset: 105, Metadata: &ReplicaMetadata{Zone: "zone-b"}})
	if err != nil {
		t.Fatal(err)
	}
	if round.Status != StatusCommitted || round.HighestOffset != 105 || len(audit.Events()) != 2 {
		t.Fatalf("round=%+v", round)
	}
	stored, _ := tracker.Get("round-1")
	if stored.Status != StatusCommitted {
		t.Fatalf("stored=%+v", stored)
	}
}

func TestRejectsUnknownReplicaAndCodec(t *testing.T) {
	service, tracker, _ := testService(t)
	_, _ = service.Begin("round-2", 3, 2)
	if _, err := service.Record("round-2", Acknowledgement{ReplicaID: "outsider", Term: 3, Offset: 10}); !errors.Is(err, ErrReplicaUnknown) {
		t.Fatalf("expected membership error, got %v", err)
	}
	data, err := EncodeRounds(tracker.List())
	if err != nil {
		t.Fatal(err)
	}
	if _, err := DecodeRounds(data); err != nil {
		t.Fatal(err)
	}
}
