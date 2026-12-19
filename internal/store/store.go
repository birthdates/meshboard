package store

import (
	"encoding/json"
	"os"
	"path/filepath"

	"github.com/liam/meshboard/internal/crdt"
)

// SaveState atomically persists an OpsState snapshot to disk.
func SaveState(dir, filename string, state *crdt.OpsState) error {
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	data, err := json.MarshalIndent(state, "", "  ")
	if err != nil {
		return err
	}
	tmp := filepath.Join(dir, filename+".tmp")
	final := filepath.Join(dir, filename)
	if err := os.WriteFile(tmp, data, 0o644); err != nil {
		return err
	}
	return os.Rename(tmp, final)
}

// LoadState reads an OpsState snapshot from disk.
func LoadState(dir, filename string) (*crdt.OpsState, error) {
	data, err := os.ReadFile(filepath.Join(dir, filename))
	if err != nil {
		return nil, err
	}
	var state crdt.OpsState
	if err := json.Unmarshal(data, &state); err != nil {
		return nil, err
	}
	if state.Incidents == nil {
		state.Incidents = make(map[string]*crdt.Incident)
	}
	if state.Clock == nil {
		state.Clock = make(crdt.VectorClock)
	}
	return &state, nil
}
