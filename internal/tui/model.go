package tui

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/liam/meshboard/internal/cluster"
	"github.com/liam/meshboard/internal/crdt"
	"github.com/liam/meshboard/internal/store"
)

// Model is the root Bubble Tea model for meshboard.
type Model struct {
	cluster    *cluster.Cluster
	themeIdx   int
	cursor     int
	width      int
	height     int
	showHelp   bool
	creating   bool
	titleInput textinput.Model
	toast      string
	dataDir    string
}

// NewModel initializes the TUI model.
func NewModel(c *cluster.Cluster, dataDir string) Model {
	ti := textinput.New()
	ti.Placeholder = "Incident title (e.g. API gateway 5xx spike)"
	ti.CharLimit = 80
	ti.Width = 48

	return Model{
		cluster:    c,
		titleInput: ti,
		dataDir:    dataDir,
	}
}

func (m Model) Init() tea.Cmd {
	return nil
}

func (m Model) theme() Theme {
	return Themes[m.themeIdx%len(Themes)]
}

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
		return m, nil

	case tea.MouseMsg:
		if m.showHelp || m.creating {
			return m, nil
		}
		incidents := m.cluster.ActiveNode().State.ActiveIncidents()
		switch msg.Button {
		case tea.MouseButtonWheelDown:
			if m.cursor < len(incidents)-1 {
				m.cursor++
			}
		case tea.MouseButtonWheelUp:
			if m.cursor > 0 {
				m.cursor--
			}
		}
		return m, nil

	case tea.KeyMsg:
		if m.creating {
			switch msg.String() {
			case "esc":
				m.creating = false
				m.titleInput.Blur()
				return m, nil
			case "enter":
				title := strings.TrimSpace(m.titleInput.Value())
				if title != "" {
					id := m.cluster.CreateIncident(title, "SEV2", "core-api")
					m.toast = fmt.Sprintf("Created %s on %s", id, m.cluster.ActiveNode().ID)
				}
				m.titleInput.SetValue("")
				m.creating = false
				m.titleInput.Blur()
				return m, nil
			default:
				var cmd tea.Cmd
				m.titleInput, cmd = m.titleInput.Update(msg)
				return m, cmd
			}
		}

		incidents := m.cluster.ActiveNode().State.ActiveIncidents()
		switch msg.String() {
		case "ctrl+c", "q":
			if m.showHelp {
				m.showHelp = false
				return m, nil
			}
			return m, tea.Quit
		case "?":
			m.showHelp = !m.showHelp
		case "j", "down":
			if m.cursor < len(incidents)-1 {
				m.cursor++
			}
		case "k", "up":
			if m.cursor > 0 {
				m.cursor--
			}
		case "1", "2", "3":
			idx := int(msg.String()[0] - '1')
			m.cluster.SelectNode(idx)
			m.toast = fmt.Sprintf("Switched to node %s", m.cluster.ActiveNode().ID)
		case "tab":
			next := (m.cluster.Active + 1) % len(m.cluster.Nodes)
			m.cluster.SelectNode(next)
			m.toast = fmt.Sprintf("Switched to node %s", m.cluster.ActiveNode().ID)
		case "n":
			m.creating = true
			m.titleInput.Focus()
			return m, textinput.Blink
		case "s":
			if len(incidents) > 0 {
				inc := incidents[m.cursor]
				m.cluster.CycleStatus(inc.ID)
				m.toast = fmt.Sprintf("Updated status for %s", inc.ID)
			}
		case "v":
			if len(incidents) > 0 {
				inc := incidents[m.cursor]
				m.cluster.CycleSeverity(inc.ID)
				m.toast = fmt.Sprintf("Updated severity for %s", inc.ID)
			}
		case "+", "=":
			if len(incidents) > 0 {
				inc := incidents[m.cursor]
				m.cluster.AckIncident(inc.ID, 1)
				m.toast = fmt.Sprintf("Acked %s (+1)", inc.ID)
			}
		case "-":
			if len(incidents) > 0 {
				inc := incidents[m.cursor]
				m.cluster.AckIncident(inc.ID, -1)
				m.toast = fmt.Sprintf("Un-acked %s (-1)", inc.ID)
			}
		case "p":
			part := m.cluster.TogglePartition()
			if part {
				m.toast = fmt.Sprintf("Partitioned %s", m.cluster.ActiveNode().ID)
			} else {
				m.toast = fmt.Sprintf("Healed %s & synced", m.cluster.ActiveNode().ID)
			}
		case "g":
			n := m.cluster.SyncAll()
			m.toast = fmt.Sprintf("Gossip sync complete (%d field merges)", n)
		case "u":
			if m.cluster.Undo() {
				m.toast = "Undid last local edit"
			} else {
				m.toast = "Nothing to undo"
			}
		case "r":
			if m.cluster.Redo() {
				m.toast = "Redid edit"
			} else {
				m.toast = "Nothing to redo"
			}
		case "t":
			m.themeIdx = (m.themeIdx + 1) % len(Themes)
			m.toast = fmt.Sprintf("Theme: %s", m.theme().Name)
		case "w":
			n := m.cluster.ActiveNode()
			if err := store.SaveState(m.dataDir, n.ID+".json", n.State); err != nil {
				m.toast = fmt.Sprintf("Save failed: %v", err)
			} else {
				m.toast = fmt.Sprintf("Saved snapshot %s/%s.json", m.dataDir, n.ID)
			}
		}
		if m.cursor >= len(incidents) && len(incidents) > 0 {
			m.cursor = len(incidents) - 1
		}
	}
	return m, nil
}

func (m Model) View() string {
	th := m.theme()
	w := m.width
	if w <= 0 {
		w = 100
	}

	if m.showHelp {
		return m.renderHelp(th)
	}

	var b strings.Builder

	// Header
	headerStyle := lipgloss.NewStyle().
		Bold(true).
		Foreground(th.Primary).
		Padding(0, 1)
	badge := lipgloss.NewStyle().Bold(true).Padding(0, 1).Foreground(th.BgPanel).Background(th.Success).Render("CONVERGED")
	if !m.cluster.IsConverged() {
		badge = lipgloss.NewStyle().Bold(true).Padding(0, 1).Foreground(th.BgPanel).Background(th.Warning).Render("DIVERGED")
	}
	b.WriteString(headerStyle.Render("MESHBOARD  ·  Local-First CRDT Incident Ops Suite"))
	b.WriteString("  " + badge)
	b.WriteString(lipgloss.NewStyle().Foreground(th.Muted).Render(fmt.Sprintf("   theme: %s", th.Name)))
	b.WriteString("\n")

	// Cluster peer bar
	var peers []string
	for i, n := range m.cluster.Nodes {
		statusDot := lipgloss.NewStyle().Foreground(th.Success).Render("●")
		statusTxt := "ONLINE"
		if n.Partitioned {
			statusDot = lipgloss.NewStyle().Foreground(th.Danger).Render("○")
			statusTxt = "PARTITIONED"
		}
		label := fmt.Sprintf("%s %d:%s (%s) %s [%s]", statusDot, i+1, n.ID, n.Region, statusTxt, n.State.Digest()[:6])
		box := lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(th.Border).
			Padding(0, 1)
		if i == m.cluster.Active {
			box = box.BorderForeground(th.Primary).Bold(true)
		}
		peers = append(peers, box.Render(label))
	}
	b.WriteString(lipgloss.JoinHorizontal(lipgloss.Top, peers...))
	b.WriteString("\n")

	// New incident input modal if active
	if m.creating {
		modal := lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(th.Accent).
			Padding(0, 2).
			Render("New Incident Title (Enter to create, Esc to cancel):\n" + m.titleInput.View())
		b.WriteString("\n" + modal + "\n")
	}

	// Main two-pane body
	active := m.cluster.ActiveNode()
	incidents := active.State.ActiveIncidents()
	leftW := w*58/100 - 2
	rightW := w - leftW - 6
	if leftW < 40 {
		leftW = 40
	}
	if rightW < 28 {
		rightW = 28
	}

	var rows []string
	rows = append(rows, lipgloss.NewStyle().Bold(true).Foreground(th.Secondary).Render(
		fmt.Sprintf("%-8s %-5s %-14s %-4s %s", "ID", "SEV", "STATUS", "ACK", "TITLE"),
	))
	for i, inc := range incidents {
		sevColor := th.Accent
		switch inc.Severity.Value {
		case "SEV1":
			sevColor = th.Danger
		case "SEV2":
			sevColor = th.Warning
		}
		title := inc.Title.Value
		maxTitle := leftW - 38
		if maxTitle < 12 {
			maxTitle = 12
		}
		if len(title) > maxTitle {
			title = title[:maxTitle-1] + "…"
		}
		line := fmt.Sprintf("%-8s %s %-14s %-4d %s",
			inc.ID,
			lipgloss.NewStyle().Foreground(sevColor).Bold(true).Render(fmt.Sprintf("%-5s", inc.Severity.Value)),
			inc.Status.Value,
			inc.ImpactAck.Value(),
			title,
		)
		if i == m.cursor {
			line = lipgloss.NewStyle().Background(th.Border).Foreground(th.Text).Bold(true).Width(leftW - 2).Render(line)
		}
		rows = append(rows, line)
	}
	if len(incidents) == 0 {
		rows = append(rows, lipgloss.NewStyle().Foreground(th.Muted).Render("No incidents. Press 'n' to create one."))
	}
	leftPane := lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(th.Border).
		Width(leftW).
		Padding(0, 1).
		Render(strings.Join(rows, "\n"))

	// Right inspector pane
	var insp string
	if len(incidents) > 0 && m.cursor < len(incidents) {
		inc := incidents[m.cursor]
		insp = m.renderInspector(inc, th)
	} else {
		insp = lipgloss.NewStyle().Foreground(th.Muted).Render("Select an incident to inspect its CRDT state.")
	}
	rightPane := lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(th.Border).
		Width(rightW).
		Padding(0, 1).
		Render(insp)

	b.WriteString(lipgloss.JoinHorizontal(lipgloss.Top, leftPane, " ", rightPane))
	b.WriteString("\n")

	// Live CRDT sync log
	logStart := len(m.cluster.Log) - 5
	if logStart < 0 {
		logStart = 0
	}
	var logLines []string
	logLines = append(logLines, lipgloss.NewStyle().Bold(true).Foreground(th.Primary).Render("CRDT SYNC & CONFLICT LOG"))
	for _, entry := range m.cluster.Log[logStart:] {
		color := th.Muted
		switch entry.Kind {
		case "merge":
			color = th.Accent
		case "partition":
			color = th.Danger
		case "heal":
			color = th.Success
		case "edit":
			color = th.Text
		}
		logLines = append(logLines, lipgloss.NewStyle().Foreground(color).Render(
			fmt.Sprintf("%s  %s", entry.Time.Format("15:04:05"), entry.Message),
		))
	}
	logBox := lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(th.Border).
		Width(leftW + rightW + 3).
		Padding(0, 1).
		Render(strings.Join(logLines, "\n"))
	b.WriteString(logBox + "\n")

	// Footer
	footer := "j/k move · n new · s status · v sev · +/- ack · p partition/heal · g gossip · u/r undo/redo · 1-3 node · t theme · w save · ? help · q quit"
	if m.toast != "" {
		footer = lipgloss.NewStyle().Foreground(th.Success).Bold(true).Render(m.toast) + "   " + lipgloss.NewStyle().Foreground(th.Muted).Render("| "+footer)
	} else {
		footer = lipgloss.NewStyle().Foreground(th.Muted).Render(footer)
	}
	b.WriteString(" " + footer + "\n")
	return b.String()
}

func (m Model) renderInspector(inc *crdt.Incident, th Theme) string {
	tags := strings.Join(inc.Tags.Values(), ", ")
	if tags == "" {
		tags = "(none)"
	}
	lines := []string{
		lipgloss.NewStyle().Bold(true).Foreground(th.Secondary).Render(inc.ID + "  CRDT INSPECTOR"),
		fmt.Sprintf("Title:    %s", inc.Title.Value),
		fmt.Sprintf("  HLC:    %s", lipgloss.NewStyle().Foreground(th.Muted).Render(inc.Title.TS.String())),
		fmt.Sprintf("Service:  %s  |  Owner: %s", inc.Service.Value, inc.Owner.Value),
		fmt.Sprintf("Status:   %s  (%s)", inc.Status.Value, inc.Status.TS.NodeID),
		fmt.Sprintf("Severity: %s  (%s)", inc.Severity.Value, inc.Severity.TS.NodeID),
		fmt.Sprintf("Tags:     %s  [OR-Set]", tags),
		fmt.Sprintf("Acks:     %d  [PN-Counter]", inc.ImpactAck.Value()),
		lipgloss.NewStyle().Foreground(th.Muted).Render("Note: " + inc.Note.Value),
	}
	return strings.Join(lines, "\n")
}

func (m Model) renderHelp(th Theme) string {
	body := `MESHBOARD — KEYBOARD SHORTCUTS

  j / k / ↑ / ↓   Move incident selection (also mouse wheel)
  1 / 2 / 3 / Tab Switch active CRDT peer node
  n               Create a new incident on the active node
  s               Cycle incident status (open → investigating → mitigated → resolved)
  v               Cycle incident severity (SEV1 → SEV2 → SEV3)
  + / -           Increment / decrement PN-Counter acks
  p               Toggle network partition on active node (isolate or heal & sync)
  g               Trigger manual gossip anti-entropy sync across all peers
  u / r           Undo / Redo last local mutation on active node
  t               Cycle UI theme (Tokyo Night, Catppuccin Mocha, Gruvbox, Nord)
  w               Save active node CRDT snapshot to disk
  ?               Toggle this help overlay
  q / Ctrl+C      Quit

Press '?' or 'q' to return to the dashboard.`
	return lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(th.Primary).
		Padding(1, 3).
		Foreground(th.Text).
		Render(body)
}
