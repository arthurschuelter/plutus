package tui

import (
	tea "github.com/charmbracelet/bubbletea"

	"github.com/arthurschuelter/plutus/internal/portfolio"
)

type screenID int

const (
	screenUser screenID = iota
	screenProfile
	screenMainMenu
	screenStocks
	screenEditAsset
	screenAllocation
	screenAllocationDetail
	screenGrowth
	screenAddAsset
	screenCustomProfile
)

var screenOrder = []screenID{
	screenUser,
	screenProfile,
	screenMainMenu,
	screenStocks,
	screenEditAsset,
	screenAllocation,
	screenAllocationDetail,
	screenGrowth,
	screenAddAsset,
	screenCustomProfile,
}

type navigateMsg struct {
	to       screenID
	group    int
	byType   bool // the selection is an asset type (group holds its index)
	asset    Asset
	hasAsset bool
}

// groupSetter is implemented by screens that need a selection carried over
// from the previous screen.
type groupSetter interface {
	setGroup(group int)
}

// originSetter is implemented by screens that return to whichever screen
// opened them.
type originSetter interface {
	setOrigin(from screenID)
}

type typeSetter interface {
	setAssetType(kind int)
}

// assetSetter is implemented by screens that edit a specific asset.
type assetSetter interface {
	setAsset(asset Asset)
}

// opener is implemented by screens that load their own data when shown.
type opener interface {
	open() tea.Cmd
}

// profileSetter is implemented by screens that display the active profile.
type profileSetter interface {
	setProfile(profile portfolio.Profile)
}

func navigateTo(to screenID) tea.Cmd {
	return func() tea.Msg { return navigateMsg{to: to} }
}

func navigateToGroup(to screenID, group int) tea.Cmd {
	return func() tea.Msg { return navigateMsg{to: to, group: group} }
}

func navigateToType(to screenID, kind int) tea.Cmd {
	return func() tea.Msg { return navigateMsg{to: to, group: kind, byType: true} }
}

func navigateToAsset(to screenID, asset Asset) tea.Cmd {
	return func() tea.Msg { return navigateMsg{to: to, asset: asset, hasAsset: true} }
}
