package ui

import (
	"fmt"
	"sort"
	"strings"

	"github.com/charmbracelet/lipgloss"
)

const bannerText = `  _   _                    _       _
 | |_| |__  _ __ ___  __ _| |_ ___| |
 | __| '_ \| '__/ _ \/ _` + "`" + ` | __/ __| |
 | |_| | | | | |  __/ (_| | || (__| |
  \__|_| |_|_|  \___|\__,_|\__\___|_|`

// Banner renders the threatcl ASCII art banner with version info.
func (w *Writer) Banner(version string) string {
	if !w.isTTY {
		return fmt.Sprintf("threatcl %s\n", version)
	}

	styled := lipgloss.NewStyle().
		Foreground(ColorPrimary).
		Bold(true).
		Render(bannerText)

	ver := lipgloss.NewStyle().
		Foreground(ColorDim).
		Render(fmt.Sprintf("  v%s", version))

	tagline := lipgloss.NewStyle().
		Foreground(ColorDim).
		Italic(true).
		Render("  Threat modeling as code")

	return fmt.Sprintf("\n%s\n%s  %s\n", styled, ver, tagline)
}

// StyledHelp renders a styled command list (banner is printed separately at startup).
func (w *Writer) StyledHelp(version string, commands map[string]string) string {
	var b strings.Builder

	// Sort command names for consistent output
	names := make([]string, 0, len(commands))
	for name := range commands {
		names = append(names, name)
	}
	sort.Strings(names)

	if !w.isTTY {
		b.WriteString("Usage: threatcl [--version] [--help] <command> [<args>]\n\n")
		b.WriteString("Commands:\n")
		for _, name := range names {
			b.WriteString(fmt.Sprintf("  %-30s %s\n", name, commands[name]))
		}
		return b.String()
	}

	usage := lipgloss.NewStyle().
		Foreground(ColorFg).
		Render("Usage: ") +
		lipgloss.NewStyle().
			Bold(true).
			Render("threatcl") +
		lipgloss.NewStyle().
			Foreground(ColorDim).
			Render(" [--version] [--help] ") +
		lipgloss.NewStyle().
			Foreground(ColorPrimary).
			Render("<command>") +
		lipgloss.NewStyle().
			Foreground(ColorDim).
			Render(" [<args>]")

	b.WriteString(usage + "\n\n")

	header := lipgloss.NewStyle().
		Bold(true).
		Foreground(ColorFg).
		Render("Commands:")
	b.WriteString(header + "\n")

	nameStyle := lipgloss.NewStyle().Foreground(ColorPrimary)
	descStyle := lipgloss.NewStyle().Foreground(ColorDim)

	for _, name := range names {
		styled := fmt.Sprintf("  %s  %s",
			nameStyle.Render(fmt.Sprintf("%-28s", name)),
			descStyle.Render(commands[name]))
		b.WriteString(styled + "\n")
	}

	return b.String()
}
