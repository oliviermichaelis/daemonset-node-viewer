package main

import (
	"fmt"
	"image/color"
	"strconv"
	"strings"

	"charm.land/bubbles/v2/progress"
	"charm.land/lipgloss/v2"
)

const (
	cpuLabel    = "CPU"
	memoryLabel = "MEM"
	headerGap   = "    " // separator for header colums

)

var (
	headerStyle      = lipgloss.NewStyle().Padding(0, 1)
	headerLabelStyle = lipgloss.NewStyle().Bold(true)
	headerDimStyle   = lipgloss.NewStyle().Foreground(lipgloss.Color("240"))

	// using standard ANSI colors which uses the terminal's colors
	barGreen      = lipgloss.Color("2")
	barYellow     = lipgloss.Color("3")
	barRed        = lipgloss.Color("1")
	barTrackColor = lipgloss.Color("8")
)

// headerModel renders the cluster-wide summary above the node table.
type headerModel struct {
	cpu progress.Model
	mem progress.Model
}

func newHeaderModel() *headerModel {
	return &headerModel{
		cpu: newBar(),
		mem: newBar(),
	}
}

func newBar() progress.Model {
	b := progress.New(
		progress.WithColorFunc(barColor),
	)
	b.EmptyColor = barTrackColor
	b.PercentageStyle = headerLabelStyle
	return b
}

func barColor(_, position float64) color.Color {
	switch {
	case position < 0.25:
		return barGreen
	case position < 0.5:
		return barYellow
	default:
		return barRed
	}
}

func (h *headerModel) SetWidth(width int) *headerModel {
	const percentWidth = 5  // 28.0% is 5 chars for example
	const barLabelWidth = 4 // for CPU / MEM label
	const padding = 2       // the horizontal padding of headerStyle
	const minimumBarWidth = 8

	calculated := (width-padding-len(headerGap))/2 - barLabelWidth - percentWidth
	cells := max(calculated, minimumBarWidth)

	h.cpu.SetWidth(cells + percentWidth)
	h.mem.SetWidth(cells + percentWidth)
	return h
}

func (h headerModel) View(s clusterStats) string {
	totals := strings.Join([]string{
		stat("NODES", strconv.Itoa(s.Nodes)),
		stat(cpuLabel, fmt.Sprintf("%.2f%s", s.AllocatedCpu,
			headerDimStyle.Render(fmt.Sprintf(" / %.2f cores", s.AllocatableCpu)))),
		stat(memoryLabel, humanizeBytes(s.AllocatedMemory)+
			headerDimStyle.Render(" / "+humanizeBytes(s.AllocatableMemory))),
	}, headerGap)

	bars := strings.Join([]string{
		stat(cpuLabel, h.cpu.ViewAs(s.AvgCpuRatio)),
		stat(memoryLabel, h.mem.ViewAs(s.AvgMemoryRatio)),
	}, headerGap)

	return headerStyle.Render(lipgloss.JoinVertical(lipgloss.Left, totals, bars))
}

func stat(label, value string) string {
	return headerLabelStyle.Render(label) + " " + value
}

// humanizeBytes formats a byte count with units e.g. 24.5Gi
func humanizeBytes(b float64) string {
	units := []string{"B", "Ki", "Mi", "Gi", "Ti", "Pi"}

	i := 0
	for b >= 1024 && i < len(units)-1 {
		b /= 1024
		i++
	}

	if i == 0 {
		return fmt.Sprintf("%.0f%s", b, units[i])
	}
	return fmt.Sprintf("%.1f%s", b, units[i])
}
