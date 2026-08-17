# Replication acknowledgement collector

This service manages replication rounds, validates replica membership and terms,
deduplicates acknowledgements, tracks quorum and offsets, waits with cancellation,
records audit events, handles batches, and exports round history.

Run the example with `go run ./cmd/ack-demo`.
