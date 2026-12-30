package tui

import (
	"strings"

	"github.com/charmbracelet/lipgloss"
)

const (
	sidebarWidth     = 20
	sidebarWideWidth = 24
	wideLayoutWidth  = 110
	minFrameWidth    = 40
	minFrameHeight   = 8
)

// panel draws a rounded box of exactly width x height cells with the title set
// into the top border. Focused panels take the accent color, like the active
// pane in lazygit. Body lines are clipped to the box; ANSI styling is kept.
func panel(title, body string, width, height int, focused bool) string {
	width = max(width, 8)
	height = max(height, 3)
	innerW := width - 4
	innerH := height - 2

	borderColor, titleStyle := colorBorder, mutedStyle.Bold(true)
	if focused {
		borderColor, titleStyle = plutusColor, accentStyle
	}
	edge := lipgloss.NewStyle().Foreground(borderColor)

	title = truncate(title, max(1, width-6))
	top := edge.Render("╭─") + " " + titleStyle.Render(title) + " " +
		edge.Render(strings.Repeat("─", max(0, width-5-lipgloss.Width(title)))+"╮")

	lines := strings.Split(strings.TrimRight(body, "\n"), "\n")
	out := make([]string, 0, height)
	out = append(out, top)
	for i := 0; i < innerH; i++ {
		line := ""
		if i < len(lines) {
			line = lines[i]
		}
		out = append(out, edge.Render("│")+" "+fit(line, innerW)+" "+edge.Render("│"))
	}
	out = append(out, edge.Render("╰"+strings.Repeat("─", width-2)+"╯"))
	return strings.Join(out, "\n")
}

// fit clips a styled line to width cells and pads it with spaces to exactly
// that width.
func fit(line string, width int) string {
	if width <= 0 {
		return ""
	}
	if lipgloss.Width(line) > width {
		line = lipgloss.NewStyle().Inline(true).MaxWidth(width).Render(line)
	}
	return line + strings.Repeat(" ", max(0, width-lipgloss.Width(line)))
}

// padLeft right-aligns a styled value in width cells.
func padLeft(value string, width int) string {
	return strings.Repeat(" ", max(0, width-lipgloss.Width(value))) + value
}

// layout holds the frame dimensions shared by every screen.
type layout struct {
	width, height  int // whole terminal
	sidebar        int // sidebar panel width
	main           int // content area width
	body           int // panel height (terminal minus footer)
	mainInner      int // usable columns inside a content panel
	mainInnerLines int // usable rows inside a full-height content panel
}

func frameLayout(ctx *appContext) layout {
	w := max(ctx.width, minFrameWidth)
	h := max(ctx.height, minFrameHeight)
	side := sidebarWidth
	if w >= wideLayoutWidth {
		side = sidebarWideWidth
	}
	l := layout{width: w, height: h, sidebar: side, main: w - side, body: h - 1}
	l.mainInner = l.main - 4
	l.mainInnerLines = l.body - 2
	return l
}

// pinBottom pads body lines so footer lands on the last rows of a panel with
// height inner lines. When the body is too tall, the footer still shows and
// the body is clipped.
func pinBottom(body []string, height int, footer ...string) string {
	room := max(0, height-len(footer))
	if len(body) > room {
		body = body[:room]
	}
	lines := make([]string, 0, height)
	lines = append(lines, body...)
	for len(lines) < room {
		lines = append(lines, "")
	}
	lines = append(lines, footer...)
	return strings.Join(lines, "\n")
}
