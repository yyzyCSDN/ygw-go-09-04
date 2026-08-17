package replack

import "strings"

type Membership struct{ replicas map[string]struct{} }

func NewMembership(replicaIDs ...string) Membership {
	membership := Membership{replicas: map[string]struct{}{}}
	for _, id := range replicaIDs {
		if strings.TrimSpace(id) != "" {
			membership.replicas[id] = struct{}{}
		}
	}
	return membership
}
func (m Membership) Contains(id string) bool { _, ok := m.replicas[id]; return ok }
func (m Membership) Size() int               { return len(m.replicas) }
