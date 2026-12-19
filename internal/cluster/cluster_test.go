package cluster

import "testing"

func TestPartitionAndHealConverges(t *testing.T) {
	c := NewDemoCluster()
	if !c.IsConverged() {
		t.Fatal("expected demo cluster to start converged")
	}

	// Partition node 0, edit locally, confirm divergence
	c.SelectNode(0)
	if !c.TogglePartition() {
		t.Fatal("expected node 0 to be partitioned")
	}
	id := c.CreateIncident("Partitioned alert", "SEV1", "billing")
	if c.IsConverged() {
		t.Fatal("expected cluster to diverge while partitioned")
	}

	// Heal node 0 and verify deterministic convergence
	if c.TogglePartition() {
		t.Fatal("expected node 0 to be healed")
	}
	if !c.IsConverged() {
		t.Fatal("expected cluster to converge after healing")
	}
	for _, n := range c.Nodes {
		if _, ok := n.State.Incidents[id]; !ok {
			t.Fatalf("expected node %s to receive %s after heal", n.ID, id)
		}
	}
}

func TestUndoRedo(t *testing.T) {
	c := NewDemoCluster()
	before := len(c.ActiveNode().State.ActiveIncidents())
	c.CreateIncident("Temporary incident", "SEV3", "docs")
	if got := len(c.ActiveNode().State.ActiveIncidents()); got != before+1 {
		t.Fatalf("expected %d incidents, got %d", before+1, got)
	}
	if !c.Undo() {
		t.Fatal("expected Undo to succeed")
	}
	if got := len(c.ActiveNode().State.ActiveIncidents()); got != before {
		t.Fatalf("expected %d incidents after undo, got %d", before, got)
	}
	if !c.Redo() {
		t.Fatal("expected Redo to succeed")
	}
	if got := len(c.ActiveNode().State.ActiveIncidents()); got != before+1 {
		t.Fatalf("expected %d incidents after redo, got %d", before+1, got)
	}
}
