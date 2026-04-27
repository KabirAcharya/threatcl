package ui

import (
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/charmbracelet/lipgloss"
	"github.com/mattn/go-isatty"
)

type Status int

const (
	StatusPass Status = iota
	StatusWarn
	StatusFail
	StatusInfo
)

type Writer struct {
	out   io.Writer
	isTTY bool
}

func New(out io.Writer) *Writer {
	tty := false
	if f, ok := out.(*os.File); ok {
		tty = isatty.IsTerminal(f.Fd()) || isatty.IsCygwinTerminal(f.Fd())
	}
	return &Writer{out: out, isTTY: tty}
}

func NewWithTTY(out io.Writer, tty bool) *Writer {
	return &Writer{out: out, isTTY: tty}
}

// IsTTY returns whether this writer targets a terminal.
func (w *Writer) IsTTY() bool {
	return w.isTTY
}

func (w *Writer) style() lipgloss.Style {
	return lipgloss.NewStyle()
}

func (w *Writer) render(s lipgloss.Style, text string) string {
	if !w.isTTY {
		return text
	}
	return s.Render(text)
}

func (w *Writer) Println(a ...interface{}) {
	fmt.Fprintln(w.out, a...)
}

func (w *Writer) Printf(format string, a ...interface{}) {
	fmt.Fprintf(w.out, format, a...)
}

// StatusBadge renders a colored status badge like "✓ VALIDATED" or "✗ FAILED"
func (w *Writer) StatusBadge(status Status, label string) string {
	icon, color := statusMeta(status)
	badge := fmt.Sprintf("%s %s", icon, strings.ToUpper(label))
	if !w.isTTY {
		return badge
	}
	return lipgloss.NewStyle().
		Bold(true).
		Foreground(color).
		Render(badge)
}

// PostureIndicator renders the signature status line:
// ✓ VALIDATED  3 threatmodels · 2 files · 0 warnings
func (w *Writer) PostureIndicator(status Status, label string, parts ...string) {
	badge := w.StatusBadge(status, label)
	detail := strings.Join(parts, " · ")

	if !w.isTTY {
		fmt.Fprintf(w.out, "%s  %s\n", badge, detail)
		return
	}

	dimDetail := lipgloss.NewStyle().
		Foreground(ColorDim).
		Render(detail)

	fmt.Fprintf(w.out, "%s  %s\n", badge, dimDetail)
}

// Header renders a styled section header
func (w *Writer) Header(title string) {
	if !w.isTTY {
		fmt.Fprintf(w.out, "\n%s\n%s\n", title, strings.Repeat("─", len(title)))
		return
	}
	styled := lipgloss.NewStyle().
		Bold(true).
		Foreground(ColorPrimary).
		Render(title)

	rule := lipgloss.NewStyle().
		Foreground(ColorBorder).
		Render(strings.Repeat("─", lipgloss.Width(title)))

	fmt.Fprintf(w.out, "\n%s\n%s\n", styled, rule)
}

// SubHeader renders a lighter section sub-header
func (w *Writer) SubHeader(title string) {
	if !w.isTTY {
		fmt.Fprintf(w.out, "\n%s\n", title)
		return
	}
	styled := lipgloss.NewStyle().
		Bold(true).
		Foreground(ColorFg).
		Render(title)
	fmt.Fprintf(w.out, "\n%s\n", styled)
}

// Success prints a success message with a green checkmark
func (w *Writer) Success(msg string) {
	icon := "✓"
	if !w.isTTY {
		fmt.Fprintf(w.out, "%s %s\n", icon, msg)
		return
	}
	styledIcon := lipgloss.NewStyle().
		Bold(true).
		Foreground(ColorPass).
		Render(icon)
	fmt.Fprintf(w.out, "%s %s\n", styledIcon, msg)
}

// Error prints an error message with a red cross
func (w *Writer) Error(msg string) {
	icon := "✗"
	if !w.isTTY {
		fmt.Fprintf(w.out, "%s %s\n", icon, msg)
		return
	}
	styledIcon := lipgloss.NewStyle().
		Bold(true).
		Foreground(ColorFail).
		Render(icon)
	styledMsg := lipgloss.NewStyle().
		Foreground(ColorFail).
		Render(msg)
	fmt.Fprintf(w.out, "%s %s\n", styledIcon, styledMsg)
}

// Warning prints a warning message with an amber indicator
func (w *Writer) Warning(msg string) {
	icon := "⚠"
	if !w.isTTY {
		fmt.Fprintf(w.out, "%s %s\n", icon, msg)
		return
	}
	styledIcon := lipgloss.NewStyle().
		Bold(true).
		Foreground(ColorWarn).
		Render(icon)
	fmt.Fprintf(w.out, "%s %s\n", styledIcon, msg)
}

// Info prints an informational message with a cyan indicator
func (w *Writer) Info(msg string) {
	icon := "›"
	if !w.isTTY {
		fmt.Fprintf(w.out, "%s %s\n", icon, msg)
		return
	}
	styledIcon := lipgloss.NewStyle().
		Foreground(ColorPrimary).
		Render(icon)
	fmt.Fprintf(w.out, "%s %s\n", styledIcon, msg)
}

// KeyValue prints a formatted key: value pair
func (w *Writer) KeyValue(key, value string, keyWidth int) {
	if keyWidth == 0 {
		keyWidth = len(key) + 2
	}
	padded := fmt.Sprintf("%-*s", keyWidth, key+":")

	if !w.isTTY {
		fmt.Fprintf(w.out, "  %s %s\n", padded, value)
		return
	}

	styledKey := lipgloss.NewStyle().
		Foreground(ColorDim).
		Render(padded)

	fmt.Fprintf(w.out, "  %s %s\n", styledKey, value)
}

// Dim renders text in dim gray
func (w *Writer) Dim(text string) string {
	if !w.isTTY {
		return text
	}
	return lipgloss.NewStyle().
		Foreground(ColorDim).
		Render(text)
}

// Bold renders text in bold
func (w *Writer) Bold(text string) string {
	if !w.isTTY {
		return text
	}
	return lipgloss.NewStyle().
		Bold(true).
		Render(text)
}

// Primary renders text in the primary color
func (w *Writer) Primary(text string) string {
	if !w.isTTY {
		return text
	}
	return lipgloss.NewStyle().
		Foreground(ColorPrimary).
		Render(text)
}

func statusMeta(s Status) (icon string, color lipgloss.Color) {
	switch s {
	case StatusPass:
		return "✓", ColorPass
	case StatusWarn:
		return "⚠", ColorWarn
	case StatusFail:
		return "✗", ColorFail
	case StatusInfo:
		return "›", ColorPrimary
	default:
		return "·", ColorDim
	}
}
