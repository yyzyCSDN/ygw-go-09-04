package replack

func (s *Service) RecordBatch(roundID string, acks []Acknowledgement) (Round, error) {
	var round Round
	var err error
	for _, ack := range acks {
		round, err = s.Record(roundID, ack)
		if err != nil {
			return Round{}, err
		}
	}
	return round, nil
}
