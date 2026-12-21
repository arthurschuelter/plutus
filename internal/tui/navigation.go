package tui

import tea "github.com/charmbracelet/bubbletea"

type screenID int

const (
	screenUser screenID = iota
	screenProfile
	screenMainMenu
	screenStocks
	screenEditAsset
	screenAllocation
	screenAllocationDetail
)

var screenOrder = []screenID{
	screenUser,
	screenProfile,
	screenMainMenu,
	screenStocks,
	screenEditAsset,
	screenAllocation,
	screenAllocationDetail,
}

type navigateMsg struct {
	to       screenID
	group    int
	asset    Asset
	hasAsset bool
}

// groupSetter is implemented by screens that need a selection carried over
// from the previous screen.
type groupSetter interface {
	setGroup(group int)
}

// assetSetter is implemented by screens that edit a specific asset.
type assetSetter interface {
	setAsset(asset Asset)
}

func navigateTo(to screenID) tea.Cmd {
	return func() tea.Msg { return navigateMsg{to: to} }
}

func navigateToGroup(to screenID, group int) tea.Cmd {
	return func() tea.Msg { return navigateMsg{to: to, group: group} }
}

func navigateToAsset(to screenID, asset Asset) tea.Cmd {
	return func() tea.Msg { return navigateMsg{to: to, asset: asset, hasAsset: true} }
}
