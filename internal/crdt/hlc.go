package crdt

import (
	"fmt"
	"sync"
	"time"
)

// Timestamp is a Hybrid Logical Clock (HLC) timestamp.
// Ordering is total: Wall -> Logical -> NodeID.
type Timestamp struct {
	Wall    int64  `json:"wall"`
	Logical uint32 `json:"logical"`
	NodeID  string `json:"node_id"`
}

// Compare returns -1 if t < other, 0 if equal, +1 if t > other.
func (t Timestamp) Compare(other Timestamp) int {
	if t.Wall < other.Wall {
		return -1
	}
	if t.Wall > other.Wall {
		return 1
	}
	if t.Logical < other.Logical {
		return -1
	}
	if t.Logical > other.Logical {
		return 1
	}
	if t.NodeID < other.NodeID {
		return -1
	}
	if t.NodeID > other.NodeID {
		return 1
	}
	return 0
}

// String formats the HLC timestamp compactly for UI display.
func (t Timestamp) String() string {
	return fmt.Sprintf("%d.%d@%s", t.Wall%100000, t.Logical, t.NodeID)
}

// HLC is a thread-safe Hybrid Logical Clock.
type HLC struct {
	mu      sync.Mutex
	nodeID  string
	wall    int64
	logical uint32
}

// NewHLC creates a new HLC for the given node ID.
func NewHLC(nodeID string) *HLC {
	return &HLC{
		nodeID: nodeID,
		wall:   time.Now().UnixMilli(),
	}
}

// Now generates a monotonically increasing HLC timestamp.
func (h *HLC) Now() Timestamp {
	h.mu.Lock()
	defer h.mu.Unlock()

	pt := time.Now().UnixMilli()
	if pt > h.wall {
		h.wall = pt
		h.logical = 0
	} else {
		h.logical++
	}
	return Timestamp{
		Wall:    h.wall,
		Logical: h.logical,
		NodeID:  h.nodeID,
	}
}

// Update advances the local clock upon receiving a remote timestamp.
func (h *HLC) Update(remote Timestamp) Timestamp {
	h.mu.Lock()
	defer h.mu.Unlock()

	pt := time.Now().UnixMilli()
	maxWall := h.wall
	if pt > maxWall {
		maxWall = pt
	}
	if remote.Wall > maxWall {
		maxWall = remote.Wall
	}

	switch {
	case maxWall == h.wall && maxWall == remote.Wall:
		if remote.Logical > h.logical {
			h.logical = remote.Logical + 1
		} else {
			h.logical++
		}
	case maxWall == h.wall:
		h.logical++
	case maxWall == remote.Wall:
		h.wall = remote.Wall
		h.logical = remote.Logical + 1
	default:
		h.wall = pt
		h.logical = 0
	}

	return Timestamp{
		Wall:    h.wall,
		Logical: h.logical,
		NodeID:  h.nodeID,
	}
}

// NodeID returns the local node identifier.
func (h *HLC) NodeID() string {
	return h.nodeID
}
