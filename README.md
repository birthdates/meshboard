# meshboard

[![CI](https://github.com/liam/meshboard/actions/workflows/ci.yml/badge.svg)](https://github.com/liam/meshboard/actions/workflows/ci.yml)
[![License: GPL v3](https://img.shields.io/badge/License-GPLv3-blue.svg)](LICENSE)

**meshboard** is a local-first, CRDT-backed terminal incident coordination and ops suite built in Go with [Bubble Tea](https://github.com/charmbracelet/bubbletea) and [Lip Gloss](https://github.com/charmbracelet/lipgloss).

It lets you inspect and mutate a multi-region incident board across 3 simulated peer nodes (`us-east-1`, `eu-west-1`, `ap-south-1`), **partition nodes to simulate network splits**, make conflicting concurrent edits, and **heal the mesh to watch deterministic CRDT convergence** happen live.

---

## Why I built this

Most incident dashboards assume a single always-available central database. In real distributed outages, the control plane is often the first thing to degrade. **meshboard** explores how local-first state replication—using Hybrid Logical Clocks (HLC), LWW-Registers, Observed-Remove Sets (OR-Sets), and PN-Counters—keeps engineering teams coordinated even across partitions, right inside a fast, zero-CGO terminal UI.

## Features

| Feature | Details |
| :--- | :--- |
| **CRDT Engine (`internal/crdt`)** | From-scratch Hybrid Logical Clock (`HLC`), `LWWRegister[T]`, `ORSet` (add-wins semantics), `PNCounter`, `VectorClock`, and deterministic SHA-256 state `Digest()` |
| **Multi-Node Mesh (`internal/cluster`)** | 3 preloaded peer replicas with live partition (`p`) and heal/gossip (`g`) controls, plus transparent conflict-resolution logging |
| **Interactive TUI (`internal/tui`)** | Responsive Bubble Tea dashboard with keyboard navigation, mouse wheel support, inline incident creator, `?` help overlay, and live inspector |
| **Undo / Redo** | Per-node state snapshot stack (`u` / `r`) for local mutations |
| **Theme Support** | 4 built-in palettes (`Tokyo Night`, `Catppuccin Mocha`, `Gruvbox Dark`, `Nord`) cycled live with `t` |
| **Local Persistence (`internal/store`)** | Atomic JSON snapshot saving (`w`) with zero CGO dependencies |

## Quick Start

```bash
git clone https://github.com/liam/meshboard.git
cd meshboard
make run
```

Or run directly with Go:

```bash
go run ./cmd/meshboard
```

## Keyboard Shortcuts

| Key | Action |
| :--- | :--- |
| `j` / `k` / `↑` / `↓` | Move selection (also mouse wheel) |
| `1` / `2` / `3` / `Tab` | Switch active CRDT peer node |
| `n` | Create a new incident on the active node |
| `s` | Cycle incident status (`open` → `investigating` → `mitigated` → `resolved`) |
| `v` | Cycle incident severity (`SEV1` → `SEV2` → `SEV3`) |
| `+` / `-` | Increment / decrement PN-Counter acks |
| `p` | Partition or heal the active node |
| `g` | Trigger manual gossip anti-entropy sync |
| `u` / `r` | Undo / redo last local mutation |
| `t` | Cycle UI theme |
| `w` | Save active node CRDT snapshot to disk |
| `?` | Toggle help overlay |
| `q` / `Ctrl+C` | Quit |

## Benchmarks

Measured with `make bench` (`go test -bench=. -benchmem ./internal/crdt`) on **macOS arm64 (Apple M1)**:

```text
BenchmarkOpsStateMerge-8   	  344218	      3844 ns/op	     304 B/op	       3 allocs/op
```

## License

Licensed under the [GNU General Public License v3.0](LICENSE).
