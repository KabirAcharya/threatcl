package ui

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/lipgloss"
	"github.com/mattn/go-runewidth"
)

// Table renders a styled table with colored headers and aligned columns.
func (w *Writer) Table(headers []string, rows [][]string) {
	if len(headers) == 0 {
		return
	}

	// Calculate column widths
	widths := make([]int, len(headers))
	for i, h := range headers {
		widths[i] = runewidth.StringWidth(h)
	}
	for _, row := range rows {
		for i, cell := range row {
			if i < len(widths) {
				cw := runewidth.StringWidth(cell)
				if cw > widths[i] {
					widths[i] = cw
				}
			}
		}
	}

	// Add padding
	for i := range widths {
		widths[i] += 2
	}

	// Render header
	headerCells := make([]string, len(headers))
	for i, h := range headers {
		padded := padRight(h, widths[i])
		if w.isTTY {
			headerCells[i] = lipgloss.NewStyle().
				Bold(true).
				Foreground(ColorPrimary).
				Render(padded)
		} else {
			headerCells[i] = padded
		}
	}
	fmt.Fprintln(w.out, strings.Join(headerCells, ""))

	// Render separator
	sepParts := make([]string, len(headers))
	for i := range headers {
		sep := strings.Repeat("─", widths[i])
		if w.isTTY {
			sepParts[i] = lipgloss.NewStyle().
				Foreground(ColorBorder).
				Render(sep)
		} else {
			sepParts[i] = sep
		}
	}
	fmt.Fprintln(w.out, strings.Join(sepParts, ""))

	// Render rows
	for _, row := range rows {
		cells := make([]string, len(headers))
		for i := range headers {
			val := ""
			if i < len(row) {
				val = row[i]
			}
			padded := padRight(val, widths[i])

			if w.isTTY && i == 0 {
				// First column slightly dimmed (usually an index or ID)
				cells[i] = lipgloss.NewStyle().
					Foreground(ColorDim).
					Render(padded)
			} else {
				cells[i] = padded
			}
		}
		fmt.Fprintln(w.out, strings.Join(cells, ""))
	}
}

func padRight(s string, width int) string {
	sw := runewidth.StringWidth(s)
	if sw >= width {
		return s
	}
	return s + strings.Repeat(" ", width-sw)
}
