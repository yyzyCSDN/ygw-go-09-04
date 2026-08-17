package replack

import (
	"errors"
	"strings"
	"testing"
)

// Legacy replicas report only replica ID, term and offset. Recording their
// acknowledgements must not panic even when they push the round to quorum, and
// the audit trail must carry an explicit default zone rather than missing data.
func TestRecordLegacyAcknowledgementWithoutMetadata(t *testing.T) {
	if defaultZone == "" {
		t.Fatal("default zone must be an explicit non-empty value")
	}
	service, tracker, audit := testService(t)
	if _, err := service.Begin("round-legacy", 7, 2); err != nil {
		t.Fatal(err)
	}
	if _, err := service.Record("round-legacy", Acknowledgement{ReplicaID: "replica-a", Term: 7, Offset: 100}); err != nil {
		t.Fatalf("legacy ack must be accepted, got %v", err)
	}
	round, err := service.Record("round-legacy", Acknowledgement{ReplicaID: "replica-b", Term: 7, Offset: 105})
	if err != nil {
		t.Fatalf("legacy ack reaching quorum must not panic, got %v", err)
	}
	if round.Status != StatusCommitted || round.HighestOffset != 105 {
		t.Fatalf("round=%+v", round)
	}
	events := audit.Events()
	if len(events) != 2 {
		t.Fatalf("expected 2 audit events, got %d", len(events))
	}
	for _, event := range events {
		if !strings.Contains(event.Detail, "zone="+defaultZone) {
			t.Fatalf("legacy audit detail must carry explicit default zone %q, got %q", defaultZone, event.Detail)
		}
	}
	stored, _ := tracker.Get("round-legacy")
	if len(stored.Acks) != 2 {
		t.Fatalf("expected 2 stored acks, got %d", len(stored.Acks))
	}
	for _, ack := range stored.Acks {
		if ack.Metadata == nil || ack.Metadata.Zone != defaultZone || ack.Metadata.Version != defaultVersion {
			t.Fatalf("stored legacy ack must carry explicit default metadata, got %+v", ack.Metadata)
		}
	}
}

// A legacy ack whose metadata is present but lacks a zone still gets an explicit
// default zone without discarding the rest of the reported metadata.
func TestRecordLegacyAcknowledgementWithEmptyZoneKeepsVersion(t *testing.T) {
	service, tracker, audit := testService(t)
	if _, err := service.Begin("round-empty-zone", 3, 1); err != nil {
		t.Fatal(err)
	}
	if _, err := service.Record("round-empty-zone", Acknowledgement{ReplicaID: "replica-a", Term: 3, Offset: 9, Metadata: &ReplicaMetadata{Version: "v1"}}); err != nil {
		t.Fatalf("legacy ack with empty zone must be accepted, got %v", err)
	}
	stored, _ := tracker.Get("round-empty-zone")
	if len(stored.Acks) != 1 {
		t.Fatalf("expected 1 stored ack, got %d", len(stored.Acks))
	}
	meta := stored.Acks[0].Metadata
	if meta == nil || meta.Zone != defaultZone || meta.Version != "v1" {
		t.Fatalf("expected default zone and preserved version, got %+v", meta)
	}
	if event := audit.Events()[0]; !strings.Contains(event.Detail, "zone="+defaultZone) {
		t.Fatalf("audit detail must carry default zone, got %q", event.Detail)
	}
}

// New replicas that report regional metadata must keep it verbatim; the default
// must never overwrite a zone the replica actually reported.
func TestRecordNewAcknowledgementPreservesZone(t *testing.T) {
	service, tracker, audit := testService(t)
	if _, err := service.Begin("round-new", 5, 1); err != nil {
		t.Fatal(err)
	}
	round, err := service.Record("round-new", Acknowledgement{ReplicaID: "replica-a", Term: 5, Offset: 42, Metadata: &ReplicaMetadata{Zone: "zone-a", Version: "v2"}})
	if err != nil {
		t.Fatal(err)
	}
	if round.Status != StatusCommitted {
		t.Fatalf("round=%+v", round)
	}
	events := audit.Events()
	if len(events) != 1 || !strings.Contains(events[0].Detail, "zone=zone-a") {
		t.Fatalf("new ack audit detail must preserve reported zone, got %+v", events)
	}
	stored, _ := tracker.Get("round-new")
	if len(stored.Acks) != 1 {
		t.Fatalf("expected 1 stored ack, got %d", len(stored.Acks))
	}
	meta := stored.Acks[0].Metadata
	if meta == nil || meta.Zone != "zone-a" || meta.Version != "v2" {
		t.Fatalf("new ack must preserve reported metadata, got %+v", meta)
	}
}

// Legacy acks (no metadata) must still be subject to membership, term and
// offset validation; compatibility never weakens those checks.
func TestLegacyAcknowledgementKeepsStrictValidation(t *testing.T) {
	service, _, _ := testService(t)
	if _, err := service.Begin("round-strict", 4, 2); err != nil {
		t.Fatal(err)
	}
	if _, err := service.Record("round-strict", Acknowledgement{ReplicaID: "outsider", Term: 4, Offset: 1}); !errors.Is(err, ErrReplicaUnknown) {
		t.Fatalf("expected ErrReplicaUnknown for legacy non-member, got %v", err)
	}
	if _, err := service.Record("round-strict", Acknowledgement{ReplicaID: "replica-a", Term: 99, Offset: 1}); !errors.Is(err, ErrTermMismatch) {
		t.Fatalf("expected ErrTermMismatch for legacy ack, got %v", err)
	}
	if _, err := service.Record("round-strict", Acknowledgement{ReplicaID: "replica-a", Term: 4, Offset: 50}); err != nil {
		t.Fatalf("first legacy ack must be accepted, got %v", err)
	}
	if _, err := service.Record("round-strict", Acknowledgement{ReplicaID: "replica-a", Term: 4, Offset: 10}); !errors.Is(err, ErrOffsetRegression) {
		t.Fatalf("expected ErrOffsetRegression for legacy ack, got %v", err)
	}
}
