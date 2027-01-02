package tui

import (
	"time"

	"github.com/arthurschuelter/plutus/internal/api/cache"
	"github.com/arthurschuelter/plutus/internal/i18n"
	"github.com/arthurschuelter/plutus/internal/portfolio"
	"github.com/charmbracelet/bubbles/help"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

const appName = "Plutus"

// appContext holds the state shared by every screen. Screens read from it;
// only the root Model writes to it.
type appContext struct {
	apiURL  string
	tr      *i18n.Translator
	users   []portfolio.User
	user    portfolio.User
	assets  []Asset
	symbols []cache.Symbol
	profile portfolio.Profile
	// custom is the user's own targets, used when profile is custom and
	// kept while another profile is active.
	custom  portfolio.Targets
	startup bool
	loading bool
	err     error
	pending int
	width   int
	height  int
	// history is the active user's daily snapshots, oldest first, for the
	// home trend. It stays empty until a fetch succeeds.
	history []historyPoint
	now     func() time.Time
}

// targets are the active profile's allocation targets.
func (c *appContext) targets() portfolio.Targets { return c.targetsFor(c.profile) }

// targetsFor are a profile's targets for this user. Before the user has saved
// custom targets, the custom profile previews the active profile's.
func (c *appContext) targetsFor(profile portfolio.Profile) portfolio.Targets {
	if profile == portfolio.ProfileCustom && len(c.custom) == 0 {
		return portfolio.TargetsFor(c.profile, nil)
	}
	return portfolio.TargetsFor(profile, c.custom)
}

// screenModel is a self-contained Bubble Tea sub-model for a single screen.
// Each screen owns its state, its key bindings (help.KeyMap) and its
// rendering; the root Model routes messages and composes the footer.
type screenModel interface {
	help.KeyMap
	Init() tea.Cmd
	Title() string
	Update(tea.Msg) (screenModel, tea.Cmd)
	View() string
}

// Model is the root Bubble Tea model. It owns the shared state and delegates
// input and rendering to the active screen sub-model.
type Model struct {
	ctx     *appContext
	help    help.Model
	screen  screenID
	screens map[screenID]screenModel
}

// Asset is a portfolio holding, shared with the API.
type Asset = portfolio.Asset

type assetsResponse struct {
	Assets []Asset `json:"assets"`
}

type assetsMsg struct {
	assets []Asset
	err    error
}

type assetUpdatedMsg struct {
	assets []Asset
	err    error
}

// assetAddedMsg reports the outcome of recording a purchase.
type assetAddedMsg struct {
	asset  portfolio.KnownAsset
	assets []Asset
	err    error
}

type symbolsResponse struct {
	Symbols []cache.Symbol `json:"symbols"`
}

type symbolsMsg struct {
	symbols []cache.Symbol
	err     error
}

type profileUpdatedMsg struct {
	user portfolio.User
	err  error
}

type usersResponse struct {
	Users []portfolio.User `json:"users"`
}

type userResponse struct {
	User portfolio.User `json:"user"`
}

type usersMsg struct {
	users []portfolio.User
	err   error
}

// reloadMsg asks the root model to fetch the portfolio and quotes again.
type reloadMsg struct{}

func requestReload() tea.Cmd {
	return func() tea.Msg { return reloadMsg{} }
}

func New(apiURL string, tr *i18n.Translator) Model {
	if tr == nil {
		tr = i18n.New(i18n.DetectLocale())
	}

	ctx := &appContext{
		apiURL:  apiURL,
		tr:      tr,
		profile: portfolio.ProfileBalanced,
		startup: true,
		loading: true,
		pending: 2,
		width:   80,
		height:  24,
		now:     time.Now,
	}

	m := Model{
		ctx:    ctx,
		help:   newHelp(),
		screen: screenUser,
		screens: map[screenID]screenModel{
			screenUser:             newUserScreen(ctx),
			screenProfile:          newProfileScreen(ctx),
			screenMainMenu:         newMainMenuScreen(ctx),
			screenStocks:           newStocksScreen(ctx),
			screenEditAsset:        newEditAssetScreen(ctx),
			screenAllocation:       newAllocationScreen(ctx),
			screenAllocationDetail: newAllocationDetailScreen(ctx),
			screenGrowth:           newGrowthScreen(ctx),
			screenAddAsset:         newAddAssetScreen(ctx),
			screenCustomProfile:    newCustomProfileScreen(ctx),
		},
	}
	m.help.Width = ctx.width
	return m
}

func newHelp() help.Model {
	h := help.New()
	h.ShortSeparator = "  "
	h.Styles.ShortKey = footerKey
	h.Styles.ShortDesc = footerDesc
	h.Styles.ShortSeparator = footerSep
	return h
}

func (m Model) Init() tea.Cmd {
	cmds := make([]tea.Cmd, 0, len(m.screens)+2)
	cmds = append(cmds, fetchUsers(m.ctx.apiURL), fetchSymbols(m.ctx.apiURL))
	for _, id := range screenOrder {
		cmds = append(cmds, m.screens[id].Init())
	}
	return tea.Batch(cmds...)
}

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.ctx.width = msg.Width
		m.ctx.height = msg.Height
		m.help.Width = msg.Width
		return m, m.broadcast(msg)
	case assetsMsg:
		m.finishFetch(msg.err)
		if msg.err == nil {
			m.ctx.assets = msg.assets
		}
		return m, m.broadcast(msg)
	case symbolsMsg:
		m.finishFetch(msg.err)
		if msg.err == nil {
			m.ctx.symbols = msg.symbols
		}
		return m, m.broadcast(msg)
	case assetUpdatedMsg:
		if msg.err == nil {
			m.ctx.assets = msg.assets
		}
		return m, m.broadcast(msg)
	case assetAddedMsg:
		if msg.err == nil {
			m.ctx.assets = msg.assets
		}
		return m, m.broadcast(msg)
	case profileUpdatedMsg:
		if msg.err == nil {
			profile := portfolio.NormalizeProfile(msg.user.Profile)
			msg.user.Profile = profile
			m.ctx.user = msg.user
			m.ctx.profile = profile
			m.ctx.custom = msg.user.CustomTargets
			for i := range m.ctx.users {
				if m.ctx.users[i].ID == msg.user.ID {
					m.ctx.users[i] = msg.user
					break
				}
			}
		}
		return m, m.broadcast(msg)
	case usersMsg:
		m.finishFetch(msg.err)
		if msg.err == nil {
			m.ctx.users = msg.users
		}
		return m, m.broadcast(msg)
	case historyMsg:
		// Keep the active user's history for home, then let the Growth
		// screen handle the message as before. A failed fetch leaves home
		// without a trend and never turns into an error there.
		if msg.userID == m.ctx.user.ID && msg.err == nil {
			m.ctx.history = parseHistory(msg.points)
		}
		return m, m.broadcast(msg)
	case reloadMsg:
		return m, m.reload()
	case navigateMsg:
		return m, m.navigate(msg)
	}
	return m, m.updateCurrent(msg)
}

// finishFetch records the outcome of one of the in-flight requests and clears
// the loading state once all of them have completed.
func (m *Model) finishFetch(err error) {
	if m.ctx.pending > 0 {
		m.ctx.pending--
	}
	if err != nil {
		m.ctx.err = err
	}
	if m.ctx.pending == 0 {
		m.ctx.loading = false
	}
}

// reload resets the loading state and fetches the active user's assets and
// the latest prices again; before a user is chosen it fetches the users
// instead, which retries a failed start. It never makes the API call the
// quote provider; that happens once a day at API startup, or with make
// refresh.
func (m *Model) reload() tea.Cmd {
	m.ctx.loading = true
	m.ctx.err = nil
	m.ctx.pending = 2
	if m.ctx.startup {
		return tea.Batch(fetchUsers(m.ctx.apiURL), fetchSymbols(m.ctx.apiURL))
	}
	// The history is not counted in pending: home shows without it.
	return tea.Batch(fetchAssets(m.ctx.apiURL, m.ctx.user.ID), fetchSymbols(m.ctx.apiURL),
		fetchHistory(m.ctx.apiURL, m.ctx.user.ID))
}

// navigate switches to the target screen, handing the optional selection to
// screens that accept one, and starts any load the screen needs.
func (m *Model) navigate(msg navigateMsg) tea.Cmd {
	target := m.screens[msg.to]
	if setter, ok := target.(typeSetter); ok && msg.byType {
		setter.setAssetType(msg.group)
	} else if setter, ok := target.(groupSetter); ok {
		setter.setGroup(msg.group)
	}
	if msg.hasAsset {
		if setter, ok := target.(assetSetter); ok {
			setter.setAsset(msg.asset)
		}
		if setter, ok := target.(originSetter); ok {
			setter.setOrigin(m.screen)
		}
	}
	if setter, ok := target.(profileSetter); ok {
		setter.setProfile(m.ctx.profile)
	}
	m.screen = msg.to
	if o, ok := target.(opener); ok {
		return o.open()
	}
	return nil
}

// broadcast forwards a message to every screen, for changes in shared state.
func (m Model) broadcast(msg tea.Msg) tea.Cmd {
	cmds := make([]tea.Cmd, 0, len(m.screens))
	for _, id := range screenOrder {
		var cmd tea.Cmd
		m.screens[id], cmd = m.screens[id].Update(msg)
		if cmd != nil {
			cmds = append(cmds, cmd)
		}
	}
	return tea.Batch(cmds...)
}

// updateCurrent forwards a message to the active screen only.
func (m Model) updateCurrent(msg tea.Msg) tea.Cmd {
	var cmd tea.Cmd
	m.screens[m.screen], cmd = m.screens[m.screen].Update(msg)
	return cmd
}

// View lays out the frame: a navigation sidebar beside the active screen's
// panel, with key help on the last line. Before a user is chosen the user
// picker takes the whole frame.
func (m Model) View() string {
	current := m.screens[m.screen]
	l := frameLayout(m.ctx)

	var body string
	switch {
	case m.screen == screenUser && m.ctx.startup:
		body = panel(appName+" · "+current.Title(), current.View(), l.width, l.body, true)
	default:
		menu := m.screens[screenMainMenu].(*mainMenuScreen)
		content := ""
		if m.screen == screenMainMenu {
			content = menu.frame(l)
		} else {
			content = panel(current.Title(), current.View(), l.main, l.body, true)
		}
		body = lipgloss.JoinHorizontal(lipgloss.Top, menu.sidebar(l, m.screen), content)
	}
	// No trailing newline: the frame is exactly the terminal height, and an
	// extra line would scroll the top border off screen.
	return body + "\n " + m.help.View(current)
}
