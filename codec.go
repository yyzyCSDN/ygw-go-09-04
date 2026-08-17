package replack

import (
	"encoding/json"
	"fmt"
)

func EncodeRounds(rounds []Round) ([]byte, error) {
	values := make([]Round, len(rounds))
	for index, round := range rounds {
		values[index] = cloneRound(round)
	}
	data, err := json.Marshal(values)
	if err != nil {
		return nil, fmt.Errorf("encode rounds: %w", err)
	}
	return data, nil
}
func DecodeRounds(data []byte) ([]Round, error) {
	var rounds []Round
	if err := json.Unmarshal(data, &rounds); err != nil {
		return nil, fmt.Errorf("decode rounds: %w", err)
	}
	for index, round := range rounds {
		rounds[index] = cloneRound(round)
	}
	return rounds, nil
}
