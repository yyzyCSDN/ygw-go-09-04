package replack

import (
	"errors"
	"testing"
)

// TestReplicaOffsetAdvancesMonotonically covers the forward-advance case:
// a single replica re-acknowledges the same round with a larger offset (the
// replication kept progressing, e.g. 40 -> 55). This must be accepted, must
// update the stored ack, and must advance HighestOffset rather than being
// reported as a regression.
func TestReplicaOffsetAdvancesMonotonically(t *testing.T) {
	service, tracker, _ := testService(t)
	if _, err := service.Begin("round-fwd", 5, 2); err != nil {
		t.Fatal(err)
	}

	// replica-a first confirms offset 40 in term 5.
	first, err := service.Record("round-fwd", Acknowledgement{ReplicaID: "replica-a", Term: 5, Offset: 40})
	if err != nil {
		t.Fatalf("first ack: %v", err)
	}
	if first.HighestOffset != 40 || len(first.Acks) != 1 {
		t.Fatalf("after first ack: round=%+v", first)
	}

	// replica-a advances to offset 55 in the same round/term; forward progress, not a regression.
	second, err := service.Record("round-fwd", Acknowledgement{ReplicaID: "replica-a", Term: 5, Offset: 55})
	if err != nil {
		t.Fatalf("second ack: %v", err)
	}
	if len(second.Acks) != 1 {
		t.Fatalf("replica re-added instead of updated: round=%+v", second)
	}
	if second.Acks[0].Offset != 55 {
		t.Fatalf("stored ack offset not advanced: round=%+v", second)
	}
	if second.HighestOffset != 55 {
		t.Fatalf("highest offset not advanced: round=%+v", second)
	}

	// The persisted round must reflect the advancement, not be stuck at 40.
	stored, _ := tracker.Get("round-fwd")
	if stored.HighestOffset != 55 || len(stored.Acks) != 1 || stored.Acks[0].Offset != 55 {
		t.Fatalf("stored round not advanced: round=%+v", stored)
	}
}

// TestReplicaOffsetDuplicateUpdatesAck covers the equal/flat case: a replica
// re-confirms the same offset. The ack must be refreshed (e.g. updated
// metadata/labels) without error, without re-adding the replica, and without
// changing HighestOffset.
func TestReplicaOffsetDuplicateUpdatesAck(t *testing.T) {
	service, tracker, _ := testService(t)
	if _, err := service.Begin("round-flat", 5, 2); err != nil {
		t.Fatal(err)
	}

	if _, err := service.Record("round-flat", Acknowledgement{
		ReplicaID: "replica-a", Term: 5, Offset: 40,
		Labels:   []string{"initial"},
		Metadata: &ReplicaMetadata{Zone: "zone-a"},
	}); err != nil {
		t.Fatal(err)
	}

	// Same offset re-confirmed; duplicate value should refresh the ack, not error.
	updated, err := service.Record("round-flat", Acknowledgement{
		ReplicaID: "replica-a", Term: 5, Offset: 40,
		Labels:   []string{"retry"},
		Metadata: &ReplicaMetadata{Zone: "zone-b"},
	})
	if err != nil {
		t.Fatalf("duplicate ack: %v", err)
	}
	if len(updated.Acks) != 1 {
		t.Fatalf("replica re-added on duplicate: round=%+v", updated)
	}
	if updated.HighestOffset != 40 {
		t.Fatalf("duplicate changed highest offset: round=%+v", updated)
	}
	if updated.Acks[0].Metadata.Zone != "zone-b" {
		t.Fatalf("metadata not refreshed on duplicate: round=%+v", updated)
	}
	if len(updated.Acks[0].Labels) != 1 || updated.Acks[0].Labels[0] != "retry" {
		t.Fatalf("labels not refreshed on duplicate: round=%+v", updated)
	}

	stored, _ := tracker.Get("round-flat")
	if stored.HighestOffset != 40 || stored.Acks[0].Metadata.Zone != "zone-b" {
		t.Fatalf("stored duplicate not updated: round=%+v", stored)
	}
}

// TestReplicaOffsetRegressionRejected covers the genuine-regression case: a
// replica re-acknowledges with a smaller offset (e.g. 55 -> 40). This must be
// rejected as a regression and the round must remain at the advanced offset.
func TestReplicaOffsetRegressionRejected(t *testing.T) {
	service, tracker, _ := testService(t)
	if _, err := service.Begin("round-back", 5, 2); err != nil {
		t.Fatal(err)
	}

	if _, err := service.Record("round-back", Acknowledgement{ReplicaID: "replica-a", Term: 5, Offset: 55}); err != nil {
		t.Fatal(err)
	}

	// A smaller offset from the same replica is a genuine regression.
	_, err := service.Record("round-back", Acknowledgement{ReplicaID: "replica-a", Term: 5, Offset: 40})
	if !errors.Is(err, ErrOffsetRegression) {
		t.Fatalf("expected regression error, got %v", err)
	}

	// The round must keep the advanced offset, not roll back to 40.
	stored, _ := tracker.Get("round-back")
	if stored.HighestOffset != 55 || len(stored.Acks) != 1 || stored.Acks[0].Offset != 55 {
		t.Fatalf("round rolled back on regression: round=%+v", stored)
	}
}
