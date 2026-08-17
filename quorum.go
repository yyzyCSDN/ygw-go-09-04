package replack

func HasQuorum(round Round) bool { return len(round.Acks) >= round.Required }
