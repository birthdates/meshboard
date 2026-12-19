package crdt

import (
	"sort"
)

// LWWRegister is a Last-Write-Wins Register keyed by HLC Timestamp.
type LWWRegister[T any] struct {
	Value T         `json:"value"`
	TS    Timestamp `json:"ts"`
}

// NewLWW creates a new LWWRegister.
func NewLWW[T any](val T, ts Timestamp) LWWRegister[T] {
	return LWWRegister[T]{Value: val, TS: ts}
}

// Set updates the register if ts >= current TS. Returns true if updated.
func (r *LWWRegister[T]) Set(val T, ts Timestamp) bool {
	if ts.Compare(r.TS) >= 0 {
		r.Value = val
		r.TS = ts
		return true
	}
	return false
}

// Merge merges another LWWRegister into r. Returns true if r changed.
func (r *LWWRegister[T]) Merge(other LWWRegister[T]) bool {
	if other.TS.Compare(r.TS) > 0 {
		r.Value = other.Value
		r.TS = other.TS
		return true
	}
	return false
}

// ORSet is an Observed-Remove Set supporting concurrent add/remove without losing adds.
type ORSet struct {
	Adds    map[string]map[string]struct{} `json:"adds"`
	Removes map[string]map[string]struct{} `json:"removes"`
}

// NewORSet creates an empty ORSet.
func NewORSet() ORSet {
	return ORSet{
		Adds:    make(map[string]map[string]struct{}),
		Removes: make(map[string]map[string]struct{}),
	}
}

// Add inserts an element tagged with a unique dot (e.g., HLC string).
func (s *ORSet) Add(elem, dot string) {
	if s.Adds == nil {
		s.Adds = make(map[string]map[string]struct{})
	}
	if _, ok := s.Adds[elem]; !ok {
		s.Adds[elem] = make(map[string]struct{})
	}
	s.Adds[elem][dot] = struct{}{}
}

// Remove tombstones all currently observed dots for an element.
func (s *ORSet) Remove(elem string) {
	if s.Adds == nil {
		return
	}
	dots, ok := s.Adds[elem]
	if !ok {
		return
	}
	if s.Removes == nil {
		s.Removes = make(map[string]map[string]struct{})
	}
	if _, ok := s.Removes[elem]; !ok {
		s.Removes[elem] = make(map[string]struct{})
	}
	for dot := range dots {
		s.Removes[elem][dot] = struct{}{}
	}
}

// Contains reports whether elem is currently in the set.
func (s ORSet) Contains(elem string) bool {
	dots := s.Adds[elem]
	if len(dots) == 0 {
		return false
	}
	rem := s.Removes[elem]
	for dot := range dots {
		if _, removed := rem[dot]; !removed {
			return true
		}
	}
	return false
}

// Values returns all active elements sorted alphabetically.
func (s ORSet) Values() []string {
	var out []string
	for elem := range s.Adds {
		if s.Contains(elem) {
			out = append(out, elem)
		}
	}
	sort.Strings(out)
	return out
}

// Merge merges another ORSet into s. Returns true if s changed.
func (s *ORSet) Merge(other ORSet) bool {
	changed := false
	if s.Adds == nil {
		s.Adds = make(map[string]map[string]struct{})
	}
	if s.Removes == nil {
		s.Removes = make(map[string]map[string]struct{})
	}
	for elem, dots := range other.Adds {
		if _, ok := s.Adds[elem]; !ok {
			s.Adds[elem] = make(map[string]struct{})
		}
		for dot := range dots {
			if _, exists := s.Adds[elem][dot]; !exists {
				s.Adds[elem][dot] = struct{}{}
				changed = true
			}
		}
	}
	for elem, dots := range other.Removes {
		if _, ok := s.Removes[elem]; !ok {
			s.Removes[elem] = make(map[string]struct{})
		}
		for dot := range dots {
			if _, exists := s.Removes[elem][dot]; !exists {
				s.Removes[elem][dot] = struct{}{}
				changed = true
			}
		}
	}
	return changed
}

// Clone deep-copies the ORSet.
func (s ORSet) Clone() ORSet {
	cp := NewORSet()
	cp.Merge(s)
	return cp
}

// PNCounter is a Positive-Negative state-based CRDT counter.
type PNCounter struct {
	Inc map[string]int64 `json:"inc"`
	Dec map[string]int64 `json:"dec"`
}

// NewPNCounter creates an empty PNCounter.
func NewPNCounter() PNCounter {
	return PNCounter{
		Inc: make(map[string]int64),
		Dec: make(map[string]int64),
	}
}

// Add increments (delta > 0) or decrements (delta < 0) for nodeID.
func (c *PNCounter) Add(nodeID string, delta int64) {
	if c.Inc == nil {
		c.Inc = make(map[string]int64)
	}
	if c.Dec == nil {
		c.Dec = make(map[string]int64)
	}
	if delta >= 0 {
		c.Inc[nodeID] += delta
	} else {
		c.Dec[nodeID] += -delta
	}
}

// Value returns the current counter sum.
func (c PNCounter) Value() int64 {
	var total int64
	for _, v := range c.Inc {
		total += v
	}
	for _, v := range c.Dec {
		total -= v
	}
	return total
}

// Merge merges another PNCounter by taking pointwise maxima.
func (c *PNCounter) Merge(other PNCounter) bool {
	changed := false
	if c.Inc == nil {
		c.Inc = make(map[string]int64)
	}
	if c.Dec == nil {
		c.Dec = make(map[string]int64)
	}
	for node, v := range other.Inc {
		if v > c.Inc[node] {
			c.Inc[node] = v
			changed = true
		}
	}
	for node, v := range other.Dec {
		if v > c.Dec[node] {
			c.Dec[node] = v
			changed = true
		}
	}
	return changed
}

// Clone deep-copies the PNCounter.
func (c PNCounter) Clone() PNCounter {
	cp := NewPNCounter()
	cp.Merge(c)
	return cp
}

// VectorClock tracks causal knowledge per node.
type VectorClock map[string]uint64

// Tick increments the clock for nodeID.
func (vc VectorClock) Tick(nodeID string) {
	vc[nodeID]++
}

// Merge merges another VectorClock by pointwise maximum.
func (vc VectorClock) Merge(other VectorClock) bool {
	changed := false
	for node, v := range other {
		if v > vc[node] {
			vc[node] = v
			changed = true
		}
	}
	return changed
}

// Clone returns a copy of the VectorClock.
func (vc VectorClock) Clone() VectorClock {
	cp := make(VectorClock, len(vc))
	for k, v := range vc {
		cp[k] = v
	}
	return cp
}
