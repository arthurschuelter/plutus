package tui

import tea "github.com/charmbracelet/bubbletea"

type screenID int

const (
	screenUser screenID = iota
	screenProfile
	screenMainMenu
	screenStocks
	screenAllocation
	screenAllocationDetail
)

var screenOrder = []screenID{
	screenUser,
	screenProfile,
	screenMainMenu,
	screenStocks,
	screenAllocation,
	screenAllocationDetail,
}

type navigateMsg struct {
	to    screenID
	group int
}

// groupSetter is implemented by screens that need a selection carried over
// from the previous screen.
type groupSetter interface {
	setGroup(group int)
}

func navigateTo(to screenID) tea.Cmd {
	return func() tea.Msg { return navigateMsg{to: to} }
}

func navigateToGroup(to screenID, group int) tea.Cmd {
	return func() tea.Msg { return navigateMsg{to: to, group: group} }
}
