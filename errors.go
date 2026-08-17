package replack

import "errors"

var (
	ErrInvalidRound     = errors.New("invalid replication round")
	ErrRoundNotFound    = errors.New("replication round not found")
	ErrReplicaUnknown   = errors.New("replica is not a member")
	ErrTermMismatch     = errors.New("replication term mismatch")
	ErrOffsetRegression = errors.New("replica offset regressed")
)
