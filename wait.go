package replack

import (
	"context"
	"time"
)

func (t *Tracker) WaitForQuorum(ctx context.Context, id string, interval time.Duration) (Round, error) {
	if interval <= 0 {
		interval = 10 * time.Millisecond
	}
	ticker := time.NewTicker(interval)
	defer ticker.Stop()
	for {
		round, err := t.Get(id)
		if err != nil {
			return Round{}, err
		}
		if round.Status == StatusCommitted {
			return round, nil
		}
		select {
		case <-ctx.Done():
			return Round{}, ctx.Err()
		case <-ticker.C:
		}
	}
}
