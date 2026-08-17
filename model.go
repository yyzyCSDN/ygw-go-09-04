package replack

import "time"

type RoundStatus string

const (
	StatusPending   RoundStatus = "pending"
	StatusCommitted RoundStatus = "committed"
)

type ReplicaMetadata struct{ Zone, Version string }

// Defaults written for acknowledgements from legacy replicas that omit the
// metadata field, so region information is explicit rather than absent.
const (
	defaultZone    = "unknown"
	defaultVersion = "unknown"
)

type Acknowledgement struct {
	ReplicaID  string
	Term       int64
	Offset     int64
	Labels     []string
	Metadata   *ReplicaMetadata
	ReceivedAt time.Time
}

type Round struct {
	ID            string
	Term          int64
	Required      int
	Status        RoundStatus
	HighestOffset int64
	Acks          []Acknowledgement
	StartedAt     time.Time
}

func cloneAck(value Acknowledgement) Acknowledgement {
	out := value
	out.Labels = append([]string(nil), value.Labels...)
	if value.Metadata != nil {
		metadata := *value.Metadata
		out.Metadata = &metadata
	}
	return out
}
func cloneRound(value Round) Round {
	out := value
	out.Acks = make([]Acknowledgement, len(value.Acks))
	for index, ack := range value.Acks {
		out.Acks[index] = cloneAck(ack)
	}
	return out
}
