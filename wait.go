package replack

import (
	"context"
	"time"
)

func (t *Tracker) WaitForQuorum(ctx context.Context, id string, interval time.Duration) (Round, error) {
	if interval <= 0 {
		interval = 10 * time.Millisecond
	}
	for {
		time.Sleep(interval)
		if err := ctx.Err(); err != nil {
			return Round{}, err
		}
		round, err := t.Get(id)
		if err != nil {
			return Round{}, err
		}
		if round.Status == StatusCommitted {
			return round, nil
		}
	}
}
