package tui

import "github.com/charmbracelet/lipgloss"

// Palette. Magenta (205) is the Plutus accent and marks focus and selection;
// green and red are reserved for gain and loss; the banknote hues identify
// allocation classes and appear nowhere else.
const (
	plutusColorName = "205"
	plutusColor     = lipgloss.Color(plutusColorName)

	colorText     = lipgloss.Color("252")
	colorMuted    = lipgloss.Color("244")
	colorFaint    = lipgloss.Color("240")
	colorBorder   = lipgloss.Color("238")
	colorTrack    = lipgloss.Color("242")
	colorRowFocus = lipgloss.Color("236")
	colorTick     = lipgloss.Color("255")
	colorGain     = lipgloss.Color("114")
	colorLoss     = lipgloss.Color("203")
)

// classColors gives each allocation group the ink of a Real banknote, in
// allocationGroups order; the last entry is used for "Other".
var classColors = []lipgloss.Color{
	lipgloss.Color("#3d7cc9"), // Stocks: R$ 2 blue
	lipgloss.Color("#d9772e"), // FIIs: R$ 50 orange
	lipgloss.Color("#3e9a8a"), // Fixed income: R$ 100 teal
	lipgloss.Color("#d9a62e"), // Treasure: R$ 20 yellow
	lipgloss.Color("#9b6bc2"), // International: R$ 5 purple
	lipgloss.Color("#a88c6a"), // Crypto: R$ 200 sepia
	lipgloss.Color("244"),     // Other
}

func classColor(group int) lipgloss.Color {
	if group >= 0 && group < len(classColors) {
		return classColors[group]
	}
	return classColors[len(classColors)-1]
}

var (
	textStyle     = lipgloss.NewStyle().Foreground(colorText)
	mutedStyle    = lipgloss.NewStyle().Foreground(colorMuted)
	faintStyle    = lipgloss.NewStyle().Foreground(colorFaint)
	accentStyle   = lipgloss.NewStyle().Foreground(plutusColor).Bold(true)
	strongStyle   = lipgloss.NewStyle().Foreground(colorText).Bold(true)
	positiveStyle = lipgloss.NewStyle().Foreground(colorGain)
	negativeStyle = lipgloss.NewStyle().Foreground(colorLoss)
	errorStyle    = lipgloss.NewStyle().Foreground(colorLoss)
	footerKey     = lipgloss.NewStyle().Foreground(plutusColor)
	footerDesc    = lipgloss.NewStyle().Foreground(colorMuted)
	footerSep     = lipgloss.NewStyle().Foreground(colorFaint)
)

// signedStyle colors a gain or loss; an unchanged position stays muted.
func signedStyle(value float64) lipgloss.Style {
	switch {
	case value < 0:
		return negativeStyle
	case value > 0:
		return positiveStyle
	default:
		return mutedStyle
	}
}

// focusRow renders the keyboard cursor row the same way in every list: a
// chevron, accent text and a subtle background across the panel width.
func focusRow(text string, width int) string {
	return accentStyle.Background(colorRowFocus).Render(fit(text, width))
}
