package crdt

import (
	"fmt"
	"testing"
)

func TestHLCCausalOrdering(t *testing.T) {
	a := NewHLC("node-a")
	b := NewHLC("node-b")

	t1 := a.Now()
	t2 := b.Update(t1)
	if t2.Compare(t1) <= 0 {
		t.Fatalf("expected t2 (%s) > t1 (%s)", t2, t1)
	}
}

func TestLWWRegisterMerge(t *testing.T) {
	a := NewHLC("a")
	b := NewHLC("b")

	t1 := a.Now()
	t2 := b.Update(t1)

	r1 := NewLWW("old", t1)
	r2 := NewLWW("new", t2)

	if !r1.Merge(r2) {
		t.Fatal("expected merge to update r1")
	}
	if r1.Value != "new" {
		t.Fatalf("got %q, want %q", r1.Value, "new")
	}
	if r1.Merge(NewLWW("stale", t1)) {
		t.Fatal("expected stale write to be rejected")
	}
}

func TestORSetConcurrentAddRemove(t *testing.T) {
	s1 := NewORSet()
	s2 := NewORSet()

	s1.Add("kafka", "dot-1")
	s2.Merge(s1)

	// s1 removes "kafka", s2 concurrently re-adds with a new dot
	s1.Remove("kafka")
	s2.Add("kafka", "dot-2")

	s1.Merge(s2)
	s2.Merge(s1)

	if !s1.Contains("kafka") || !s2.Contains("kafka") {
		t.Fatal("expected add-wins convergence for concurrent add/remove")
	}
}

func TestPNCounterConvergence(t *testing.T) {
	c1 := NewPNCounter()
	c2 := NewPNCounter()

	c1.Add("a", 5)
	c2.Add("b", 3)
	c2.Add("b", -1)

	c1.Merge(c2)
	c2.Merge(c1)

	if c1.Value() != 7 || c2.Value() != 7 {
		t.Fatalf("expected both counters to equal 7, got %d and %d", c1.Value(), c2.Value())
	}
}

func TestOpsStateDigestConvergence(t *testing.T) {
	aClock := NewHLC("a")
	bClock := NewHLC("b")
	s1 := NewOpsState()
	s2 := NewOpsState()

	ts := aClock.Now()
	s1.Incidents["INC-1"] = &Incident{
		ID:        "INC-1",
		Title:     NewLWW("DB failover", ts),
		Severity:  NewLWW("SEV1", ts),
		Status:    NewLWW("open", ts),
		Service:   NewLWW("postgres", ts),
		Owner:     NewLWW("maya", ts),
		Note:      NewLWW("Primary down", ts),
		Tags:      NewORSet(),
		ImpactAck: NewPNCounter(),
		Deleted:   NewLWW(false, ts),
	}
	s2.Merge(s1)

	// Concurrent divergent edits
	s1.Incidents["INC-1"].Status.Set("investigating", aClock.Now())
	s2.Incidents["INC-1"].ImpactAck.Add("b", 2)
	s2.Incidents["INC-1"].Tags.Add("urgent", bClock.Now().String())

	if s1.Digest() == s2.Digest() {
		t.Fatal("expected digests to diverge before merge")
	}

	s1.Merge(s2)
	s2.Merge(s1)

	if s1.Digest() != s2.Digest() {
		t.Fatalf("expected digests to converge after merge: %s != %s", s1.Digest(), s2.Digest())
	}
}

func BenchmarkOpsStateMerge(b *testing.B) {
	c1 := NewHLC("n1")
	c2 := NewHLC("n2")
	s1 := NewOpsState()
	s2 := NewOpsState()

	for i := 0; i < 50; i++ {
		id := fmt.Sprintf("INC-%d", i)
		ts := c1.Now()
		s1.Incidents[id] = &Incident{
			ID:        id,
			Title:     NewLWW("Synthetic alert", ts),
			Severity:  NewLWW("SEV2", ts),
			Status:    NewLWW("open", ts),
			Service:   NewLWW("api", ts),
			Owner:     NewLWW("on-call", ts),
			Note:      NewLWW("bench", ts),
			Tags:      NewORSet(),
			ImpactAck: NewPNCounter(),
			Deleted:   NewLWW(false, ts),
		}
	}
	s2.Merge(s1)

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		s2.Incidents["INC-0"].ImpactAck.Add("n2", 1)
		s2.Incidents["INC-0"].Status.Set("investigating", c2.Now())
		s1.Merge(s2)
	}
}
