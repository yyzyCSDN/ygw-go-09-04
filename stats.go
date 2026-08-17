package replack

type Stats struct{ Pending, Committed, Acknowledgements int }

func Summarize(rounds []Round) Stats {
	var stats Stats
	for _, round := range rounds {
		if round.Status == StatusCommitted {
			stats.Committed++
		} else {
			stats.Pending++
		}
		stats.Acknowledgements += len(round.Acks)
	}
	return stats
}
