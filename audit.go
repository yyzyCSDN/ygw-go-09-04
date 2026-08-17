package replack

import (
	"fmt"
	"sync"
	"time"
)

type AuditEvent struct {
	RoundID, ReplicaID, Detail string
	At                         time.Time
}
type AuditLog struct {
	mu     sync.RWMutex
	events []AuditEvent
}

func NewAuditLog() *AuditLog { return &AuditLog{} }
func (l *AuditLog) Record(event AuditEvent) {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.events = append(l.events, event)
}
func (l *AuditLog) Events() []AuditEvent {
	l.mu.RLock()
	defer l.mu.RUnlock()
	return append([]AuditEvent(nil), l.events...)
}

func AckDetail(ack Acknowledgement) string {
	zone := defaultZone
	if ack.Metadata != nil && ack.Metadata.Zone != "" {
		zone = ack.Metadata.Zone
	}
	return fmt.Sprintf("offset=%d zone=%s", ack.Offset, zone)
}
