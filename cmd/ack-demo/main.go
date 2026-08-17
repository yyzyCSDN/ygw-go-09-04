package main

import (
	"fmt"

	replack "example.com/ygw-go-09-04"
)

func main() {
	tracker := replack.NewTracker()
	service, _ := replack.NewService(tracker, replack.NewMembership("east-1", "west-1", "archive-1"), replack.NewAuditLog())
	_, _ = service.Begin("segment-42", 9, 2)
	_, _ = service.Record("segment-42", replack.Acknowledgement{ReplicaID: "east-1", Term: 9, Offset: 4200})
	round, err := service.Record("segment-42", replack.Acknowledgement{ReplicaID: "west-1", Term: 9, Offset: 4210})
	if err != nil {
		panic(err)
	}
	fmt.Printf("round %s: %s, acks=%d, highest=%d\n", round.ID, round.Status, len(round.Acks), round.HighestOffset)
}
