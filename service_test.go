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

// TestRejectedConfirmationLeavesRoundUntouched guards the rejection path: a
// confirmation that is refused (term mismatch here) must not mutate the round's
// HighestOffset, ack list, quorum status, or the audit log. Legitimate updates
// applied afterwards must still follow the original rules.
func TestRejectedConfirmationLeavesRoundUntouched(t *testing.T) {
	service, tracker, audit := testService(t)
	if _, err := service.Begin("round-3", 7, 2); err != nil {
		t.Fatal(err)
	}
	// Legitimate ack from replica-a in term 7.
	if _, err := service.Record("round-3", Acknowledgement{ReplicaID: "replica-a", Term: 7, Offset: 100}); err != nil {
		t.Fatal(err)
	}
	before, _ := tracker.Get("round-3")
	// replica-b mistakenly reports term 8 / offset 999 — must be rejected.
	_, err := service.Record("round-3", Acknowledgement{ReplicaID: "replica-b", Term: 8, Offset: 999})
	if !errors.Is(err, ErrTermMismatch) {
		t.Fatalf("expected term mismatch, got %v", err)
	}
	stored, _ := tracker.Get("round-3")
	if stored.HighestOffset != before.HighestOffset {
		t.Fatalf("HighestOffset changed on rejected ack: got %d want %d", stored.HighestOffset, before.HighestOffset)
	}
	if stored.HighestOffset != 100 {
		t.Fatalf("HighestOffset must remain 100, got %d", stored.HighestOffset)
	}
	if len(stored.Acks) != len(before.Acks) {
		t.Fatalf("ack list changed on rejected ack: got %d want %d", len(stored.Acks), len(before.Acks))
	}
	if len(stored.Acks) != 1 || stored.Acks[0].ReplicaID != "replica-a" {
		t.Fatalf("ack list contents changed on rejected ack: %+v", stored.Acks)
	}
	if stored.Status != before.Status {
		t.Fatalf("status changed on rejected ack: got %s want %s", stored.Status, before.Status)
	}
	if stored.Status != StatusPending {
		t.Fatalf("status must remain pending, got %s", stored.Status)
	}
	// The rejected confirmation must not be audited.
	if len(audit.Events()) != 1 {
		t.Fatalf("audit log changed on rejected ack: got %d events want 1", len(audit.Events()))
	}
	// A subsequent legitimate ack from replica-b must still reach quorum.
	round, err := service.Record("round-3", Acknowledgement{ReplicaID: "replica-b", Term: 7, Offset: 105})
	if err != nil {
		t.Fatal(err)
	}
	if round.Status != StatusCommitted {
		t.Fatalf("legitimate update did not commit after rejection: %s", round.Status)
	}
	if round.HighestOffset != 105 {
		t.Fatalf("legitimate update did not advance HighestOffset: got %d want 105", round.HighestOffset)
	}
}

// TestRejectedOffsetRegressionLeavesRoundUntouched covers the other rejection
// path: a regressing offset for a known replica must not mutate the round.
func TestRejectedOffsetRegressionLeavesRoundUntouched(t *testing.T) {
	service, tracker, audit := testService(t)
	if _, err := service.Begin("round-4", 5, 2); err != nil {
		t.Fatal(err)
	}
	if _, err := service.Record("round-4", Acknowledgement{ReplicaID: "replica-a", Term: 5, Offset: 100}); err != nil {
		t.Fatal(err)
	}
	before, _ := tracker.Get("round-4")
	// replica-a regresses its own offset — must be rejected.
	_, err := service.Record("round-4", Acknowledgement{ReplicaID: "replica-a", Term: 5, Offset: 50})
	if !errors.Is(err, ErrOffsetRegression) {
		t.Fatalf("expected offset regression, got %v", err)
	}
	stored, _ := tracker.Get("round-4")
	if stored.HighestOffset != before.HighestOffset {
		t.Fatalf("HighestOffset changed on regressed ack: got %d want %d", stored.HighestOffset, before.HighestOffset)
	}
	if len(stored.Acks) != len(before.Acks) {
		t.Fatalf("ack list changed on regressed ack: got %d want %d", len(stored.Acks), len(before.Acks))
	}
	if stored.Acks[0].Offset != 100 {
		t.Fatalf("existing ack offset changed on regressed ack: got %d want 100", stored.Acks[0].Offset)
	}
	if stored.Status != StatusPending {
		t.Fatalf("status changed on regressed ack: got %s", stored.Status)
	}
	if len(audit.Events()) != 1 {
		t.Fatalf("audit log changed on regressed ack: got %d events want 1", len(audit.Events()))
	}
}
