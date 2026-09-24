package main

import (
	"charm.land/bubbles/v2/help"
	"charm.land/bubbles/v2/key"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/evertras/bubble-table/table"
)

var (
	borderColor    = lipgloss.Color("240")
	highlightColor = lipgloss.Color("7")

	tableBorder = table.Border{
		Top: "─", Bottom: "─", Left: "│", Right: "│",
		TopLeft: "╭", TopRight: "╮", BottomLeft: "╰", BottomRight: "╯",
		TopJunction: "─", BottomJunction: "─",
		LeftJunction: "├", InnerJunction: "─", RightJunction: "┤",
		InnerDivider: " ",
	}

	highlightStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("0")).
			Background(highlightColor).
		// the following two lines are a hack because otherwise the border chars would show as dark/unhighlighted spots where the grid is
		BorderForeground(borderColor).
		BorderBackground(highlightColor)

	selectedHeaderStyle = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("212"))
	columnDefs          = []struct {
		key       string
		title     string
		flex      int
		align     lipgloss.Position
		fmtString string
	}{
		{Name, "NAME", 2, lipgloss.Left, ""},
		{CpuAllocated, "CPU", 1, lipgloss.Right, "%.2f"},
		{CpuAllocatable, "CPU/A", 1, lipgloss.Right, "%.2f"},
		{CpuPercentage, "%CPU", 1, lipgloss.Right, "%.0f"},
		{MemoryAllocated, "MEM", 1, lipgloss.Right, ""},
		{MemoryAllocatable, "MEM/A", 1, lipgloss.Right, ""},
		{MemoryPercentage, "%MEM", 1, lipgloss.Right, "%.0f"},
	}
)

// nodesChangedMsg reports that the informer changed the cluster state.
type nodesChangedMsg struct{}

type nodesModel struct {
	cluster *cluster
	t       table.Model
	h       help.Model
	header  *headerModel
	stats   clusterStats

	// last known terminal size, to re-fit the tables when the help grows
	width  int
	height int

	selectedColumn int  // index into columnDefs, cycled with shift+left shift+right
	sortedColumn   int  // index into columnDefs currently sorted, -1 when unsorted
	sortDesc       bool // direction of the sort on sortedColumn

	pods *podModel // the pod list for a node
}

func (m nodesModel) columns() []table.Column {
	cols := make([]table.Column, len(columnDefs))
	for i, d := range columnDefs {
		title := d.title
		if i == m.sortedColumn {
			if m.sortDesc {
				title += " ↓"
			} else {
				title += " ↑"
			}
		}
		if i == m.selectedColumn {
			title = selectedHeaderStyle.Render(title)
		}

		cols[i] = table.NewFlexColumn(d.key, title, d.flex).
			WithStyle(lipgloss.NewStyle().Align(d.align)).
			WithFormatString(d.fmtString)
	}
	return cols
}

// sortColumns applies the current sort state to the table and redraws the headers for the direction indicator
func (m nodesModel) sortColumns() table.Model {
	t := m.t
	if m.sortDesc {
		t = t.SortByDesc(columnDefs[m.sortedColumn].key)
	} else {
		t = t.SortByAsc(columnDefs[m.sortedColumn].key)
	}
	return t.WithColumns(m.columns())
}

// refit re-sizes the tables.
// this has to run whenever the terminal or the help view resizes.
func (m nodesModel) refit() nodesModel {
	helpLines := lipgloss.Height(m.helpView())

	m.t = fitTable(m.t, m.width, m.height, helpLines+lipgloss.Height(m.headerView()))
	if m.pods != nil {
		m.pods = m.pods.Fit(m.width, m.height, helpLines)
	}
	return m
}

func (m nodesModel) headerView() string {
	return m.header.View(m.stats)
}

func (m nodesModel) helpView() string {
	if m.pods != nil {
		return m.h.View(m.pods.HelpKeyMap())
	}
	return m.h.View(m.t)
}

// rows builds the table rows from the current cluster state.
func (m nodesModel) rows() []table.Row {
	nodes := m.cluster.GetNodes()
	rows := make([]table.Row, len(nodes))
	for i, n := range nodes {
		rows[i] = table.NewRow(table.RowData{
			Name:              n.Name(),
			CpuAllocated:      n.AllocatedCpu(),
			CpuAllocatable:    n.AllocatableCpu(),
			CpuPercentage:     n.CpuRatio() * 100,
			MemoryAllocated:   n.MemoryAllocatedMi(),
			MemoryAllocatable: n.AllocatableMemoryMi(),
			MemoryPercentage:  n.MemoryRatio() * 100,
		})
	}
	return rows
}

func (m nodesModel) showPods() nodesModel {
	name, ok := m.t.HighlightedRow().Data[Name].(string)
	if !ok {
		return m
	}

	n, ok := m.cluster.GetNodeByName(name)
	if !ok {
		return m
	}

	m.pods = newPodModel(n)
	return m.refit()
}

func (m nodesModel) waitForNodeChange() tea.Cmd {
	return func() tea.Msg {
		<-m.cluster.Changed()
		return nodesChangedMsg{}
	}
}

func (m nodesModel) Init() tea.Cmd {
	return m.waitForNodeChange()
}

func isRowMoveAtBoundary(t table.Model, msg tea.KeyPressMsg) bool {
	if t.GetIsFilterInputFocused() {
		return false
	}

	keyMap := t.KeyMap()
	highlighted := t.GetHighlightedRowIndex()

	if key.Matches(msg, keyMap.RowUp) {
		return highlighted <= 0
	}
	if key.Matches(msg, keyMap.RowDown) {
		return highlighted >= t.TotalRows()-1
	}

	return false
}

func (m nodesModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	var cmd tea.Cmd

	switch msg := msg.(type) {
	case nodesChangedMsg:
		// Refresh the rows from the cluster state kept up to date by the informer
		m.t = m.t.WithRows(m.rows())
		m.stats = m.cluster.Stats()
		if m.pods != nil {
			if n, ok := m.cluster.GetNodeByName(m.pods.node); ok {
				m.pods = m.pods.WithPods(n)
			} else {
				m.pods = nil // the node is gone, so fall back to the node table
			}
		}
		return m, m.waitForNodeChange()
	case tea.WindowSizeMsg:
		//m.t.Help.SetWidth(msg.Width - 2)
		m.width = msg.Width
		m.height = msg.Height
		m.header = m.header.SetWidth(msg.Width) // refit measures the header, so size it first
		m = m.refit()

	case tea.KeyPressMsg:
		switch msg.String() {

		case "ctrl+c", "q":
			return m, tea.Quit
		case "?":
			m.h.ShowAll = !m.h.ShowAll
			m = m.refit() // the help view just changed height
			return m, nil
		}

		if m.pods == nil && !m.t.GetIsFilterInputFocused() {
			switch msg.String() {
			case "enter":
				return m.showPods(), nil
			case "shift+right":
				m.selectedColumn = (m.selectedColumn + 1) % len(columnDefs)
				m.t = m.t.WithColumns(m.columns())
				return m, nil
			case "shift+left":
				m.selectedColumn = (m.selectedColumn - 1 + len(columnDefs)) % len(columnDefs)
				m.t = m.t.WithColumns(m.columns())
				return m, nil
			case "O":
				if m.sortedColumn == m.selectedColumn {
					m.sortDesc = !m.sortDesc
				} else {
					m.sortedColumn = m.selectedColumn
					m.sortDesc = false
				}
				m.t = m.sortColumns()
				return m, nil
			}
		}

		if m.pods == nil && isRowMoveAtBoundary(m.t, msg) {
			return m, nil
		}
	}

	if m.pods != nil {
		m.pods, cmd = m.pods.Update(msg)
		if m.pods == nil {
			m = m.refit()
		}
		return m, cmd
	}

	m.t, cmd = m.t.Update(msg)
	return m, cmd
}

func (m nodesModel) View() tea.View {
	body := lipgloss.JoinVertical(lipgloss.Left,
		m.headerView(),
		m.t.View(),
	)
	if m.pods != nil {
		body = m.pods.View() // the pod view brings its own header
	}

	v := tea.NewView(lipgloss.JoinVertical(lipgloss.Left,
		body,
		m.helpView(),
	))
	v.AltScreen = true // for full screen
	return v
}

func NewNodesModel() *nodesModel {
	m := &nodesModel{
		cluster:      NewCluster(),
		h:            help.New(),
		header:       newHeaderModel(),
		sortedColumn: -1,
	}

	m.t = newTable(table.New(m.columns())).
		WithTargetWidth(500).
		WithHighlightedRow(0).
		Focused(true).
		WithKeyMap(tableKeyMap()).
		WithAdditionalFullHelpKeys(nodeHelpKeys())

	return m
}

func newTable(t table.Model) table.Model {
	return t.Border(tableBorder).
		WithBorderForeground(borderColor).
		WithBaseStyle(lipgloss.NewStyle().Align(lipgloss.Right).BorderForeground(borderColor)).
		HeaderStyle(lipgloss.NewStyle().Bold(true)).
		HighlightStyle(highlightStyle)
}

func nodeHelpKeys() []key.Binding {
	return []key.Binding{
		key.NewBinding(key.WithKeys("enter"), key.WithHelp("enter", "show pods")),
		key.NewBinding(key.WithKeys("shift+left", "shift+right"), key.WithHelp("shift+←/→", "select column")),
		key.NewBinding(key.WithKeys("O"), key.WithHelp("shift+o", "sort selected column")),
	}
}

func tableKeyMap() table.KeyMap {
	keyMap := table.DefaultKeyMap()
	keyMap.ScrollLeft.SetEnabled(false)
	keyMap.ScrollRight.SetEnabled(false)
	keyMap.RowSelectToggle.SetEnabled(false)              // rows aren't selectable, and enter lists a node's pods
	keyMap.PageDown.SetHelp("→/l/page down", "next page") // Can be removed after https://github.com/Evertras/bubble-table/pull/235 has been released
	return keyMap
}

func fitTable(t table.Model, width, height, extraLines int) table.Model {
	return t.WithTargetWidth(width).
		WithTargetHeight(max(height-extraLines, 1))
}
