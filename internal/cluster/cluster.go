package cluster

import (
	"fmt"
	"sync"
	"time"

	"github.com/liam/meshboard/internal/crdt"
)

// Node represents a local-first peer replica in the mesh.
type Node struct {
	ID          string
	Region      string
	State       *crdt.OpsState
	Clock       *crdt.HLC
	Partitioned bool
	LastSync    time.Time
	SyncCount   int
}

// LogEntry represents an entry in the live CRDT sync / conflict-resolution log.
type LogEntry struct {
	Time    time.Time
	Message string
	Kind    string // "sync", "merge", "partition", "heal", "edit", "undo"
}

// Cluster manages a mesh of peer nodes with real CRDT state synchronization.
type Cluster struct {
	mu      sync.RWMutex
	Nodes   []*Node
	Active  int
	Log     []LogEntry
	undoBuf []*crdt.OpsState
	redoBuf []*crdt.OpsState
	nextID  int
}

// NewDemoCluster creates a 3-node cluster preloaded with realistic ops incidents.
func NewDemoCluster() *Cluster {
	c := &Cluster{
		Nodes: []*Node{
			{ID: "us-east-1", Region: "Virginia", State: crdt.NewOpsState(), Clock: crdt.NewHLC("us-east-1"), LastSync: time.Now()},
			{ID: "eu-west-1", Region: "Dublin", State: crdt.NewOpsState(), Clock: crdt.NewHLC("eu-west-1"), LastSync: time.Now()},
			{ID: "ap-south-1", Region: "Mumbai", State: crdt.NewOpsState(), Clock: crdt.NewHLC("ap-south-1"), LastSync: time.Now()},
		},
		nextID: 105,
	}

	primary := c.Nodes[0]
	seeds := []struct {
		id, title, sev, status, service, owner, note string
		tags                                         []string
		acks                                         int64
	}{
		{"INC-101", "Elevated p99 latency on checkout-api", "SEV1", "investigating", "checkout-api", "maya", "Connection pool saturation observed after v2.14 rollout.", []string{"latency", "postgres", "payments"}, 7},
		{"INC-102", "Kafka consumer lag spike in EU", "SEV2", "mitigated", "event-bus", "devon", "Scaled consumer group from 12 to 24 partitions.", []string{"kafka", "eu-west"}, 4},
		{"INC-103", "TLS cert rotation warning on edge-gw", "SEV3", "open", "edge-gateway", "priya", "Cert expires in 14 days; ACME renewal backoff active.", []string{"tls", "security"}, 2},
		{"INC-104", "Redis cache hit ratio drop (68%)", "SEV2", "investigating", "session-cache", "liam", "Suspecting eviction storm from oversized cart payloads.", []string{"redis", "cache"}, 5},
	}

	for _, s := range seeds {
		ts := primary.Clock.Now()
		inc := &crdt.Incident{
			ID:        s.id,
			Title:     crdt.NewLWW(s.title, ts),
			Severity:  crdt.NewLWW(s.sev, ts),
			Status:    crdt.NewLWW(s.status, ts),
			Service:   crdt.NewLWW(s.service, ts),
			Owner:     crdt.NewLWW(s.owner, ts),
			Note:      crdt.NewLWW(s.note, ts),
			Tags:      crdt.NewORSet(),
			ImpactAck: crdt.NewPNCounter(),
			Deleted:   crdt.NewLWW(false, ts),
		}
		for _, t := range s.tags {
			inc.Tags.Add(t, primary.Clock.Now().String())
		}
		inc.ImpactAck.Add(primary.ID, s.acks)
		primary.State.Incidents[s.id] = inc
		primary.State.Clock.Tick(primary.ID)
	}

	c.syncAllLocked()
	c.appendLog("edit", "Initialized 3-node mesh (us-east-1, eu-west-1, ap-south-1) with 4 incidents")
	return c
}

// ActiveNode returns the currently selected node.
func (c *Cluster) ActiveNode() *Node {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.Nodes[c.Active]
}

// SelectNode switches the active node index.
func (c *Cluster) SelectNode(idx int) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if idx >= 0 && idx < len(c.Nodes) {
		c.Active = idx
		c.undoBuf = nil
		c.redoBuf = nil
	}
}

func (c *Cluster) pushUndo(n *Node) {
	c.undoBuf = append(c.undoBuf, n.State.Clone())
	if len(c.undoBuf) > 30 {
		c.undoBuf = c.undoBuf[1:]
	}
	c.redoBuf = nil
}

// Undo reverts the last local edit on the active node.
func (c *Cluster) Undo() bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	if len(c.undoBuf) == 0 {
		return false
	}
	n := c.Nodes[c.Active]
	c.redoBuf = append(c.redoBuf, n.State.Clone())
	n.State = c.undoBuf[len(c.undoBuf)-1]
	c.undoBuf = c.undoBuf[:len(c.undoBuf)-1]
	c.appendLog("undo", fmt.Sprintf("[%s] reverted last local mutation", n.ID))
	return true
}

// Redo reapplies a previously undone mutation on the active node.
func (c *Cluster) Redo() bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	if len(c.redoBuf) == 0 {
		return false
	}
	n := c.Nodes[c.Active]
	c.undoBuf = append(c.undoBuf, n.State.Clone())
	n.State = c.redoBuf[len(c.redoBuf)-1]
	c.redoBuf = c.redoBuf[:len(c.redoBuf)-1]
	c.appendLog("undo", fmt.Sprintf("[%s] reapplied mutation", n.ID))
	return true
}

// CreateIncident adds a new incident on the active node.
func (c *Cluster) CreateIncident(title, severity, service string) string {
	c.mu.Lock()
	defer c.mu.Unlock()
	n := c.Nodes[c.Active]
	c.pushUndo(n)

	id := fmt.Sprintf("INC-%d", c.nextID)
	c.nextID++
	ts := n.Clock.Now()
	inc := &crdt.Incident{
		ID:        id,
		Title:     crdt.NewLWW(title, ts),
		Severity:  crdt.NewLWW(severity, ts),
		Status:    crdt.NewLWW("open", ts),
		Service:   crdt.NewLWW(service, ts),
		Owner:     crdt.NewLWW("on-call", ts),
		Note:      crdt.NewLWW("Created locally via meshboard TUI.", ts),
		Tags:      crdt.NewORSet(),
		ImpactAck: crdt.NewPNCounter(),
		Deleted:   crdt.NewLWW(false, ts),
	}
	inc.Tags.Add("triage", n.Clock.Now().String())
	inc.ImpactAck.Add(n.ID, 1)
	n.State.Incidents[id] = inc
	n.State.Clock.Tick(n.ID)
	c.appendLog("edit", fmt.Sprintf("[%s] created %s (%s)", n.ID, id, severity))

	if !n.Partitioned {
		c.syncAllLocked()
	}
	return id
}

// CycleStatus cycles an incident's status on the active node.
func (c *Cluster) CycleStatus(id string) {
	c.mu.Lock()
	defer c.mu.Unlock()
	n := c.Nodes[c.Active]
	inc, ok := n.State.Incidents[id]
	if !ok {
		return
	}
	c.pushUndo(n)
	order := []string{"open", "investigating", "mitigated", "resolved"}
	next := "open"
	for i, s := range order {
		if inc.Status.Value == s {
			next = order[(i+1)%len(order)]
			break
		}
	}
	inc.Status.Set(next, n.Clock.Now())
	n.State.Clock.Tick(n.ID)
	c.appendLog("edit", fmt.Sprintf("[%s] %s status -> %s", n.ID, id, next))
	if !n.Partitioned {
		c.syncAllLocked()
	}
}

// CycleSeverity cycles an incident's severity on the active node.
func (c *Cluster) CycleSeverity(id string) {
	c.mu.Lock()
	defer c.mu.Unlock()
	n := c.Nodes[c.Active]
	inc, ok := n.State.Incidents[id]
	if !ok {
		return
	}
	c.pushUndo(n)
	next := "SEV2"
	switch inc.Severity.Value {
	case "SEV1":
		next = "SEV2"
	case "SEV2":
		next = "SEV3"
	default:
		next = "SEV1"
	}
	inc.Severity.Set(next, n.Clock.Now())
	n.State.Clock.Tick(n.ID)
	c.appendLog("edit", fmt.Sprintf("[%s] %s severity -> %s", n.ID, id, next))
	if !n.Partitioned {
		c.syncAllLocked()
	}
}

// AckIncident increments the CRDT PN-Counter on an incident.
func (c *Cluster) AckIncident(id string, delta int64) {
	c.mu.Lock()
	defer c.mu.Unlock()
	n := c.Nodes[c.Active]
	inc, ok := n.State.Incidents[id]
	if !ok {
		return
	}
	c.pushUndo(n)
	inc.ImpactAck.Add(n.ID, delta)
	n.State.Clock.Tick(n.ID)
	c.appendLog("edit", fmt.Sprintf("[%s] %s ack %+d (total %d)", n.ID, id, delta, inc.ImpactAck.Value()))
	if !n.Partitioned {
		c.syncAllLocked()
	}
}

// TogglePartition partitions or heals the active node.
func (c *Cluster) TogglePartition() bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	n := c.Nodes[c.Active]
	n.Partitioned = !n.Partitioned
	if n.Partitioned {
		c.appendLog("partition", fmt.Sprintf("[%s] NETWORK PARTITIONED (local edits isolated)", n.ID))
	} else {
		c.appendLog("heal", fmt.Sprintf("[%s] PARTITION HEALED — gossip sync triggered", n.ID))
		c.syncAllLocked()
	}
	return n.Partitioned
}

// SyncAll performs a full gossip anti-entropy round among all connected nodes.
func (c *Cluster) SyncAll() int {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.syncAllLocked()
}

func (c *Cluster) syncAllLocked() int {
	merges := 0
	now := time.Now()
	for i := 0; i < len(c.Nodes); i++ {
		if c.Nodes[i].Partitioned {
			continue
		}
		for j := 0; j < len(c.Nodes); j++ {
			if i == j || c.Nodes[j].Partitioned {
				continue
			}
			events := c.Nodes[i].State.Merge(c.Nodes[j].State)
			if len(events) > 0 {
				merges += len(events)
				c.Nodes[i].LastSync = now
				c.Nodes[i].SyncCount++
				for _, ev := range events {
					c.appendLog("merge", fmt.Sprintf("%s ← %s: %s.%s = %q", c.Nodes[i].ID, ev.FromNode, ev.IncidentID, ev.Field, ev.Winner))
				}
			}
		}
	}
	return merges
}

// IsConverged reports whether all non-partitioned nodes share the same state digest.
func (c *Cluster) IsConverged() bool {
	c.mu.RLock()
	defer c.mu.RUnlock()
	var ref string
	for _, n := range c.Nodes {
		d := n.State.Digest()
		if ref == "" {
			ref = d
		} else if ref != d {
			return false
		}
	}
	return true
}

func (c *Cluster) appendLog(kind, msg string) {
	c.Log = append(c.Log, LogEntry{
		Time:    time.Now(),
		Message: msg,
		Kind:    kind,
	})
	if len(c.Log) > 50 {
		c.Log = c.Log[len(c.Log)-50:]
	}
}
