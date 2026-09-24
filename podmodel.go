package main

import (
	"fmt"

	"charm.land/bubbles/v2/help"
	"charm.land/bubbles/v2/key"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/evertras/bubble-table/table"
	corev1 "k8s.io/api/core/v1"
)

const (
	PodNamespace     = "pod-namespace"
	PodName          = "pod-name"
	PodCpuRequest    = "pod-cpu-request"
	PodCpuLimit      = "pod-cpu-limit"
	PodMemoryRequest = "pod-memory-request"
	PodMemoryLimit   = "pod-memory-limit"
)

const podHeaderLines = 1

var podHeaderStyle = lipgloss.NewStyle().Bold(true).Padding(0, 1)

var podColumns = []table.Column{
	table.NewFlexColumn(PodNamespace, "NAMESPACE", 1).WithStyle(lipgloss.NewStyle().Align(lipgloss.Left)),
	table.NewFlexColumn(PodName, "POD", 2).WithStyle(lipgloss.NewStyle().Align(lipgloss.Left)),
	table.NewFlexColumn(PodCpuRequest, "CPU/R", 1).WithStyle(lipgloss.NewStyle().Align(lipgloss.Right)),
	table.NewFlexColumn(PodCpuLimit, "CPU/L", 1).WithStyle(lipgloss.NewStyle().Align(lipgloss.Right)),
	table.NewFlexColumn(PodMemoryRequest, "MEM/R", 1).WithStyle(lipgloss.NewStyle().Align(lipgloss.Right)),
	table.NewFlexColumn(PodMemoryLimit, "MEM/L", 1).WithStyle(lipgloss.NewStyle().Align(lipgloss.Right)),
}

// podModel lists the pods scheduled onto a single node with their CPU and memory req/limits
type podModel struct {
	node string
	t    table.Model
}

func newPodModel(n *Node) *podModel {
	m := podModel{
		node: n.Name(),
		t: newTable(table.New(podColumns)).
			WithHighlightedRow(0).
			Focused(true).
			WithKeyMap(tableKeyMap()).
			WithAdditionalFullHelpKeys(podHelpKeys()),
	}

	return m.WithPods(n)
}

// WithPods rebuilds the rows from the node's current pods.
func (m podModel) WithPods(n *Node) *podModel {
	const mebibyte = 1024 * 1024

	pods := n.Pods()
	rows := make([]table.Row, len(pods))
	for i, p := range pods {
		requests, limits := p.requested(), p.limits()
		rows[i] = table.NewRow(table.RowData{
			PodNamespace:     p.Namespace(),
			PodName:          p.Name(),
			PodCpuRequest:    resourceString(requests, corev1.ResourceCPU, "%.2f", 1),
			PodCpuLimit:      resourceString(limits, corev1.ResourceCPU, "%.2f", 1),
			PodMemoryRequest: resourceString(requests, corev1.ResourceMemory, "%.0fMi", mebibyte),
			PodMemoryLimit:   resourceString(limits, corev1.ResourceMemory, "%.0fMi", mebibyte),
		})
	}

	m.t = m.t.WithRows(rows)
	return &m
}

// Fit sizes the table to the terminal, leaving room for the header and help footer
func (m podModel) Fit(width, height, helpLines int) *podModel {
	m.t = fitTable(m.t, width, height, podHeaderLines+helpLines)
	return &m
}

// Update handles a message, returning nil once the view should close.
func (m podModel) Update(msg tea.Msg) (*podModel, tea.Cmd) {
	if press, ok := msg.(tea.KeyPressMsg); ok {
		if press.String() == "esc" && !m.t.GetIsFilterInputFocused() {
			return nil, nil // back to the node table
		}

		if isRowMoveAtBoundary(m.t, press) {
			return &m, nil
		}
	}

	var cmd tea.Cmd
	m.t, cmd = m.t.Update(msg)
	return &m, cmd
}

func (m podModel) View() string {
	return lipgloss.JoinVertical(lipgloss.Left,
		podHeaderStyle.Render(fmt.Sprintf("%s — %d pods", m.node, m.t.TotalRows())),
		m.t.View(),
	)
}

func (m podModel) HelpKeyMap() help.KeyMap {
	return m.t
}

func podHelpKeys() []key.Binding {
	return []key.Binding{
		key.NewBinding(key.WithKeys("esc"), key.WithHelp("esc", "back to nodes")),
	}
}

// formats the pod entry, uses - when the pod doesn't set requests/limits
func resourceString(list corev1.ResourceList, name corev1.ResourceName, format string, scale float64) string {
	q, ok := list[name]
	if !ok {
		return "-"
	}

	return fmt.Sprintf(format, q.AsApproximateFloat64()/scale)
}
