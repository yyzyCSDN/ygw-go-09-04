package replack

func CommittedRounds(rounds []Round) []Round {
	result := make([]Round, 0)
	for _, round := range rounds {
		if round.Status == StatusCommitted {
			result = append(result, cloneRound(round))
		}
	}
	return result
}
