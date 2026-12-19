package crdt

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"sort"
)

// Incident is a CRDT-backed operational incident record.
type Incident struct {
	ID        string              `json:"id"`
	Title     LWWRegister[string] `json:"title"`
	Severity  LWWRegister[string] `json:"severity"` // SEV1, SEV2, SEV3
	Status    LWWRegister[string] `json:"status"`   // open, investigating, mitigated, resolved
	Service   LWWRegister[string] `json:"service"`
	Owner     LWWRegister[string] `json:"owner"`
	Note      LWWRegister[string] `json:"note"`
	Tags      ORSet               `json:"tags"`
	ImpactAck PNCounter           `json:"impact_ack"`
	Deleted   LWWRegister[bool]   `json:"deleted"`
}

// MergeEvent records a conflict resolution or state convergence event.
type MergeEvent struct {
	IncidentID string    `json:"incident_id"`
	Field      string    `json:"field"`
	Winner     string    `json:"winner"`
	FromNode   string    `json:"from_node"`
	TS         Timestamp `json:"ts"`
}

// OpsState is the replicated CRDT document for a cluster node.
type OpsState struct {
	Incidents map[string]*Incident `json:"incidents"`
	Clock     VectorClock          `json:"clock"`
}

// NewOpsState initializes an empty OpsState.
func NewOpsState() *OpsState {
	return &OpsState{
		Incidents: make(map[string]*Incident),
		Clock:     make(VectorClock),
	}
}

// Clone returns a deep copy of the OpsState.
func (s *OpsState) Clone() *OpsState {
	cp := NewOpsState()
	cp.Clock = s.Clock.Clone()
	for id, inc := range s.Incidents {
		incCopy := *inc
		incCopy.Tags = inc.Tags.Clone()
		incCopy.ImpactAck = inc.ImpactAck.Clone()
		cp.Incidents[id] = &incCopy
	}
	return cp
}

// ActiveIncidents returns non-deleted incidents sorted by ID.
func (s *OpsState) ActiveIncidents() []*Incident {
	out := make([]*Incident, 0, len(s.Incidents))
	for _, inc := range s.Incidents {
		if !inc.Deleted.Value {
			out = append(out, inc)
		}
	}
	sort.Slice(out, func(i, j int) bool {
		return out[i].ID < out[j].ID
	})
	return out
}

// Merge merges a remote OpsState into s and returns any field-level merge events.
func (s *OpsState) Merge(remote *OpsState) []MergeEvent {
	var events []MergeEvent
	s.Clock.Merge(remote.Clock)

	for id, rInc := range remote.Incidents {
		lInc, exists := s.Incidents[id]
		if !exists {
			incCopy := *rInc
			incCopy.Tags = rInc.Tags.Clone()
			incCopy.ImpactAck = rInc.ImpactAck.Clone()
			s.Incidents[id] = &incCopy
			events = append(events, MergeEvent{
				IncidentID: id,
				Field:      "incident",
				Winner:     rInc.Title.Value,
				FromNode:   rInc.Title.TS.NodeID,
				TS:         rInc.Title.TS,
			})
			continue
		}

		if lInc.Title.Merge(rInc.Title) {
			events = append(events, MergeEvent{id, "title", rInc.Title.Value, rInc.Title.TS.NodeID, rInc.Title.TS})
		}
		if lInc.Severity.Merge(rInc.Severity) {
			events = append(events, MergeEvent{id, "severity", rInc.Severity.Value, rInc.Severity.TS.NodeID, rInc.Severity.TS})
		}
		if lInc.Status.Merge(rInc.Status) {
			events = append(events, MergeEvent{id, "status", rInc.Status.Value, rInc.Status.TS.NodeID, rInc.Status.TS})
		}
		if lInc.Service.Merge(rInc.Service) {
			events = append(events, MergeEvent{id, "service", rInc.Service.Value, rInc.Service.TS.NodeID, rInc.Service.TS})
		}
		if lInc.Owner.Merge(rInc.Owner) {
			events = append(events, MergeEvent{id, "owner", rInc.Owner.Value, rInc.Owner.TS.NodeID, rInc.Owner.TS})
		}
		if lInc.Note.Merge(rInc.Note) {
			events = append(events, MergeEvent{id, "note", rInc.Note.Value, rInc.Note.TS.NodeID, rInc.Note.TS})
		}
		if lInc.Tags.Merge(rInc.Tags) {
			events = append(events, MergeEvent{id, "tags", fmt.Sprintf("%d tags", len(lInc.Tags.Values())), "or-set", rInc.Title.TS})
		}
		if lInc.ImpactAck.Merge(rInc.ImpactAck) {
			events = append(events, MergeEvent{id, "acks", fmt.Sprintf("%d", lInc.ImpactAck.Value()), "pn-counter", rInc.Title.TS})
		}
		if lInc.Deleted.Merge(rInc.Deleted) {
			events = append(events, MergeEvent{id, "deleted", fmt.Sprintf("%v", rInc.Deleted.Value), rInc.Deleted.TS.NodeID, rInc.Deleted.TS})
		}
	}
	return events
}

// Digest computes a deterministic SHA-256 prefix representing the current state.
// Two nodes with identical Digest() are guaranteed to be converged.
func (s *OpsState) Digest() string {
	ids := make([]string, 0, len(s.Incidents))
	for id := range s.Incidents {
		ids = append(ids, id)
	}
	sort.Strings(ids)

	h := sha256.New()
	for _, id := range ids {
		b, _ := json.Marshal(s.Incidents[id])
		h.Write([]byte(id))
		h.Write(b)
	}
	return hex.EncodeToString(h.Sum(nil))[:12]
}
