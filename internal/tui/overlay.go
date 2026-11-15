package tui

import (
	"strings"

	"github.com/charmbracelet/x/ansi"
	"github.com/rivo/uniseg"
)

// Overlay geometry: a modal keeps this much of the live screen showing on
// each side, and no modal is wider or taller than its own cap.
const (
	overlayMarginX = 1
	overlayMarginY = 1
	overlayMaxW    = 100
	paletteMaxH    = 18
	paletteMaxW    = 80
)

// overlayWidth is the width a modal drawn over a total-wide screen gets.
func overlayWidth(total, maxW int) int {
	return max(min(total-2*overlayMarginX, maxW), 1)
}

// overlay renders a modal's frame at the modal's own size and draws it over
// the live screen, which stays visible but dimmed.
func (m Model) overlay(box func(Model) string, maxW, maxH int) string {
	sub := m
	sub.width = overlayWidth(m.width, maxW)
	sub.height = max(min(m.height-2*overlayMarginY, maxH), 1)

	return dimOver(m.renderScreen(), box(sub), m.width, m.height, m.th)
}

// dimOver draws top centered over base in a width x height terminal, with
// every cell of base dimmed. The dimming is the faint attribute applied to
// base with its own styling stripped, so it reads the same with and without
// color.
func dimOver(base, top string, width, height int, th theme) string {
	topLines := strings.Split(top, "\n")

	topW := 0
	for _, l := range topLines {
		topW = max(topW, ansi.StringWidth(l))
	}

	const half = 2

	x := max((width-topW)/half, 0)
	y := max((height-len(topLines))/half, 0)

	baseLines := strings.Split(base, "\n")
	rows := max(len(baseLines), y+len(topLines))
	out := make([]string, 0, rows)

	for r := range rows {
		line := ""
		if r < len(baseLines) {
			line = baseLines[r]
		}

		if r < y || r >= y+len(topLines) {
			out = append(out, th.dim.Render(ansi.Strip(line)))

			continue
		}

		left, right := splitAround(line, x, x+topW)
		out = append(out, th.dim.Render(left)+padRight(topLines[r-y], topW)+th.dim.Render(right))
	}

	return strings.Join(out, "\n")
}

// splitAround returns the plain text of line left of cell from and right of
// cell to, each exactly as many cells wide as the span it covers.
func splitAround(line string, from, to int) (string, string) {
	plain := ansi.Strip(line)
	total := ansi.StringWidth(plain)

	return cells(plain, 0, from), cells(plain, to, total)
}

// cells is the text of s between cells lo and hi. A wide rune cut by either
// edge becomes blanks for the cells inside the span, so the span keeps its
// width and the modal's border does not shift.
func cells(s string, lo, hi int) string {
	var b strings.Builder

	pos := 0

	for rest := s; rest != "" && pos < hi; {
		var (
			cluster string
			w       int
		)

		cluster, rest, w, _ = uniseg.FirstGraphemeClusterInString(rest, -1)

		start, end := max(pos, lo), min(pos+w, hi)
		switch {
		case end <= start:
		case start == pos && end == pos+w:
			b.WriteString(cluster)
		default:
			b.WriteString(strings.Repeat(" ", end-start))
		}

		pos += w
	}

	b.WriteString(strings.Repeat(" ", max(hi-max(pos, lo), 0)))

	return b.String()
}
