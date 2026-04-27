package ui

import "github.com/charmbracelet/lipgloss"

// Security-native palette
// Cyan: primary actions, informational, links
// Green: validated, secure, passing
// Amber: warnings, caution, attention
// Red: threats, failures, errors
// Dim gray: structure, metadata, secondary text
var (
	ColorPrimary = lipgloss.Color("#00BFFF")
	ColorPass    = lipgloss.Color("#00CC66")
	ColorWarn    = lipgloss.Color("#FFAA00")
	ColorFail    = lipgloss.Color("#FF3333")
	ColorDim     = lipgloss.Color("#666666")
	ColorFg      = lipgloss.Color("#CCCCCC")
	ColorBorder  = lipgloss.Color("#444444")
)
