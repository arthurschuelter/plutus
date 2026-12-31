package tui

import (
	"errors"
	"fmt"
	"strings"

	"github.com/arthurschuelter/plutus/internal/i18n"
	"github.com/arthurschuelter/plutus/internal/portfolio"
	"github.com/charmbracelet/bubbles/cursor"
	"github.com/charmbracelet/bubbles/key"
	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
)

const (
	addSymbolLimit     = 40
	addMaxSuggestions  = 5
	addSuggestionWidth = 22
)

type addField int

const (
	fieldSymbol addField = iota
	fieldQuantity
	fieldTotal
	fieldType
	fieldExposure
)

// addAssetScreen records a purchase: an asset, how many units and the total
// paid. While the symbol is typed it suggests assets the API already knows;
// a symbol it does not know needs a type, so the API can create the asset.
type addAssetScreen struct {
	ctx      *appContext
	keys     bindings
	symbol   textinput.Model
	quantity textinput.Model
	total    textinput.Model
	focus    addField
	known    []portfolio.KnownAsset
	pick     int
	typeIdx  int
	expIdx   int
	saving   bool
	err      error
}

func newAddAssetScreen(ctx *appContext) *addAssetScreen {
	s := &addAssetScreen{
		ctx:      ctx,
		keys:     newBindings(ctx.tr),
		symbol:   newEditInput(),
		quantity: newEditInput(),
		total:    newEditInput(),
	}
	s.symbol.CharLimit = addSymbolLimit
	s.symbol.Cursor.SetMode(cursor.CursorStatic)
	return s
}

func (s *addAssetScreen) Init() tea.Cmd { return nil }

func (s *addAssetScreen) Title() string { return s.ctx.tr.T(i18n.AddAssetName) }

// open starts a blank form and loads the known assets for suggestions.
func (s *addAssetScreen) open() tea.Cmd {
	s.symbol.SetValue("")
	s.quantity.SetValue("")
	s.total.SetValue("")
	s.pick, s.typeIdx, s.expIdx = 0, 0, 0
	s.saving, s.err = false, nil
	s.setFocus(fieldSymbol)
	return fetchKnownAssets(s.ctx.apiURL)
}

func (s *addAssetScreen) Update(msg tea.Msg) (screenModel, tea.Cmd) {
	switch msg := msg.(type) {
	case knownAssetsMsg:
		// Without suggestions the form still works; any symbol can be typed.
		if msg.err == nil {
			s.known = msg.assets
		}
		return s, nil
	case assetAddedMsg:
		if !s.saving {
			return s, nil
		}
		s.saving = false
		if msg.err != nil {
			s.err = msg.err
			return s, nil
		}
		return s, tea.Batch(navigateTo(screenStocks), fetchSymbols(s.ctx.apiURL))
	case tea.KeyMsg:
		return s, s.handleKey(msg)
	}
	return s, nil
}

func (s *addAssetScreen) handleKey(msg tea.KeyMsg) tea.Cmd {
	if msg.String() == "ctrl+c" {
		return tea.Quit
	}
	if s.saving {
		return nil
	}
	suggestions := s.suggestions()
	onSymbol := s.focus == fieldSymbol
	switch msg.String() {
	case "esc":
		return navigateTo(screenStocks)
	case "enter":
		if onSymbol {
			s.acceptPick(suggestions)
			s.move(1)
			return nil
		}
		return s.submit()
	case "tab":
		if onSymbol {
			s.acceptPick(suggestions)
		}
		s.move(1)
		return nil
	case "shift+tab":
		s.move(-1)
		return nil
	case "up", "down":
		step := 1
		if msg.String() == "up" {
			step = -1
		}
		if onSymbol && len(suggestions) > 0 {
			s.pick = (s.pick + step + len(suggestions)) % len(suggestions)
			return nil
		}
		s.move(step)
		return nil
	case "left", "right":
		step := 1
		if msg.String() == "left" {
			step = -1
		}
		switch s.focus {
		case fieldType:
			n := len(portfolio.AssetTypes)
			s.typeIdx = (s.typeIdx + step + n) % n
			return nil
		case fieldExposure:
			n := len(allocationGroups)
			s.expIdx = (s.expIdx + step + n) % n
			return nil
		}
	}

	s.err = nil
	var cmd tea.Cmd
	switch s.focus {
	case fieldSymbol:
		s.symbol, cmd = s.symbol.Update(msg)
		s.pick = 0
	case fieldQuantity, fieldTotal:
		if msg.Type == tea.KeyRunes {
			msg.Runes = []rune(numericRunes(string(msg.Runes)))
			if len(msg.Runes) == 0 {
				return nil
			}
		}
		input := s.input(s.focus)
		*input, cmd = input.Update(msg)
	}
	return cmd
}

// fields lists the form's fields in order; the type is asked only for an
// asset the API does not know.
func (s *addAssetScreen) fields() []addField {
	fields := []addField{fieldSymbol, fieldQuantity, fieldTotal}
	if s.isNew() {
		fields = append(fields, fieldType)
		if s.newETF() {
			fields = append(fields, fieldExposure)
		}
	}
	return fields
}

func (s *addAssetScreen) move(step int) {
	fields := s.fields()
	at := 0
	for i, f := range fields {
		if f == s.focus {
			at = i
		}
	}
	s.setFocus(fields[(at+step+len(fields))%len(fields)])
}

func (s *addAssetScreen) setFocus(field addField) {
	s.focus = field
	s.symbol.Blur()
	s.quantity.Blur()
	s.total.Blur()
	if input := s.input(field); input != nil {
		_ = input.Focus()
	}
}

func (s *addAssetScreen) input(field addField) *textinput.Model {
	switch field {
	case fieldSymbol:
		return &s.symbol
	case fieldQuantity:
		return &s.quantity
	case fieldTotal:
		return &s.total
	default:
		return nil
	}
}

// match returns the known asset whose symbol is the one typed.
func (s *addAssetScreen) match() (portfolio.KnownAsset, bool) {
	want := portfolio.PriceKey(s.symbol.Value())
	if want == "" {
		return portfolio.KnownAsset{}, false
	}
	for _, asset := range s.known {
		if portfolio.PriceKey(asset.Symbol) == want {
			return asset, true
		}
	}
	return portfolio.KnownAsset{}, false
}

// newETF reports whether the purchase creates an ETF, which needs to say
// what it holds so it counts toward the right allocation group.
func (s *addAssetScreen) newETF() bool {
	return s.isNew() && portfolio.AssetTypes[s.typeIdx] == string(portfolio.ClassETF)
}

func (s *addAssetScreen) isNew() bool {
	_, known := s.match()
	return !known && portfolio.PriceKey(s.symbol.Value()) != ""
}

// showsNewAsset is isNew once no suggestion is on offer: while a typed prefix
// still matches known assets, the user is more likely picking one of them.
func (s *addAssetScreen) showsNewAsset() bool {
	return s.isNew() && (s.focus != fieldSymbol || len(s.suggestions()) == 0)
}

// suggestions are the known assets that fit what was typed: symbols that
// start with it first, then symbols that contain it. With nothing typed, the
// first known assets are offered.
func (s *addAssetScreen) suggestions() []portfolio.KnownAsset {
	query := portfolio.PriceKey(s.symbol.Value())
	var prefix, contains []portfolio.KnownAsset
	for _, asset := range s.known {
		symbol := portfolio.PriceKey(asset.Symbol)
		switch {
		case strings.HasPrefix(symbol, query):
			prefix = append(prefix, asset)
		case strings.Contains(symbol, query):
			contains = append(contains, asset)
		}
	}
	all := append(prefix, contains...)
	return all[:min(len(all), addMaxSuggestions)]
}

func (s *addAssetScreen) acceptPick(suggestions []portfolio.KnownAsset) {
	if len(suggestions) == 0 {
		return
	}
	s.symbol.SetValue(suggestions[clamp(s.pick, 0, len(suggestions)-1)].Symbol)
	s.symbol.CursorEnd()
	s.pick = 0
}

// purchase builds the request from the form, or reports what is missing.
func (s *addAssetScreen) purchase() (portfolio.AssetPurchase, error) {
	tr := s.ctx.tr
	symbol := strings.TrimSpace(s.symbol.Value())
	if symbol == "" {
		return portfolio.AssetPurchase{}, errors.New(tr.T(i18n.AddAssetInvalidSymbol))
	}
	quantity, ok := parseEditQuantity(s.quantity.Value())
	if !ok || quantity <= 0 {
		return portfolio.AssetPurchase{}, errors.New(tr.T(i18n.AddAssetInvalidQuantity))
	}
	total, ok := parseEditValue(s.total.Value())
	if !ok || total <= 0 {
		return portfolio.AssetPurchase{}, errors.New(tr.T(i18n.AddAssetInvalidTotal))
	}
	p := portfolio.AssetPurchase{Symbol: symbol, Quantity: quantity, TotalCost: total}
	if s.isNew() {
		p.Type = portfolio.AssetTypes[s.typeIdx]
		if s.newETF() {
			p.Exposure = allocationGroups[s.expIdx].targetKey
		}
	}
	return p, nil
}

func (s *addAssetScreen) submit() tea.Cmd {
	p, err := s.purchase()
	if err != nil {
		s.err = err
		return nil
	}
	s.err = nil
	s.saving = true
	return addAsset(s.ctx.apiURL, s.ctx.user.ID, p)
}

func (s *addAssetScreen) View() string {
	tr := s.ctx.tr
	var b strings.Builder
	b.WriteString(s.field(tr.T(i18n.AddAssetSymbol), s.symbol.View(), fieldSymbol) + "\n")
	if s.focus == fieldSymbol {
		b.WriteString(s.suggestionLines())
	}
	if s.showsNewAsset() {
		b.WriteString(mutedStyle.Render("    "+tr.T(i18n.AddAssetNew)) + "\n")
	}
	b.WriteString("\n")
	b.WriteString(s.field(tr.T(i18n.AddAssetQuantity), s.quantity.View(), fieldQuantity) + "\n")
	b.WriteString(s.field(tr.T(i18n.AddAssetTotal), s.total.View(), fieldTotal) + "\n")
	if s.showsNewAsset() {
		b.WriteString(s.field(tr.T(i18n.AddAssetType), s.choice(portfolio.AssetTypes[s.typeIdx], fieldType), fieldType) + "\n")
		if s.newETF() {
			b.WriteString(s.field(tr.T(i18n.AddAssetExposure), s.choice(tr.T(allocationGroups[s.expIdx].key), fieldExposure), fieldExposure) + "\n")
		}
	}
	if line := s.priceLine(); line != "" {
		b.WriteString("\n" + line + "\n")
	}
	switch {
	case s.saving:
		b.WriteString("\n" + mutedStyle.Render(tr.T(i18n.AddAssetSaving)) + "\n")
	case s.err != nil:
		b.WriteString("\n" + errorText(s.ctx, s.err) + "\n")
	}
	return b.String()
}

// choice renders a value picked with ←/→, with arrows while focused.
func (s *addAssetScreen) choice(value string, field addField) string {
	if s.focus == field {
		return accentStyle.Render("‹ ") + strongStyle.Render(value) + accentStyle.Render(" ›")
	}
	return textStyle.Render(value)
}

func (s *addAssetScreen) field(label, value string, field addField) string {
	if s.focus == field {
		return accentStyle.Render("› "+label+": ") + value
	}
	return mutedStyle.Render("  "+label+": ") + value
}

// suggestionLines lists the matching known assets with their class, latest
// price and how much of each the user already holds.
func (s *addAssetScreen) suggestionLines() string {
	tr := s.ctx.tr
	var b strings.Builder
	for i, asset := range s.suggestions() {
		marker, style := "    ", textStyle
		if i == s.pick {
			marker, style = accentStyle.Render("  › "), accentStyle
		}
		line := style.Render(fit(asset.Symbol, addSuggestionWidth)) +
			mutedStyle.Render(fit(classBadge(asset.Class, asset.Exposure), 9))
		if asset.Price > 0 {
			line += mutedStyle.Render(fit("R$ "+tr.FormatNumber(asset.Price), 14))
		}
		if held := s.held(asset.Symbol); held > 0 {
			line += faintStyle.Render(fmt.Sprintf("%s %d", tr.T(i18n.AddAssetHeld), held))
		}
		b.WriteString(marker + line + "\n")
	}
	return b.String()
}

// held is how many units of symbol the user already owns.
func (s *addAssetScreen) held(symbol string) int {
	want := portfolio.PriceKey(symbol)
	for _, asset := range s.ctx.assets {
		if portfolio.PriceKey(asset.Symbol) == want {
			return asset.Quantity
		}
	}
	return 0
}

// priceLine shows the unit price being paid next to the latest known price.
func (s *addAssetScreen) priceLine() string {
	tr := s.ctx.tr
	quantity, okQty := parseEditQuantity(s.quantity.Value())
	total, okTotal := parseEditValue(s.total.Value())
	if !okQty || !okTotal || quantity <= 0 || total <= 0 {
		return ""
	}
	line := mutedStyle.Render(tr.T(i18n.AddAssetUnitPrice)+" ") +
		textStyle.Render("R$ "+tr.FormatNumber(total/float64(quantity)))
	if asset, ok := s.match(); ok && asset.Price > 0 {
		line += mutedStyle.Render(" · " + tr.T(i18n.AddAssetMarket) + " R$ " + tr.FormatNumber(asset.Price))
	}
	return line
}

func (s *addAssetScreen) ShortHelp() []key.Binding {
	tr := s.ctx.tr
	enter := key.NewBinding(key.WithKeys("enter"), key.WithHelp("enter", tr.T(i18n.KeysSave)))
	bindings := []key.Binding{
		key.NewBinding(key.WithKeys("tab"), key.WithHelp("tab", tr.T(i18n.KeysNextField))),
	}
	switch s.focus {
	case fieldSymbol:
		enter = key.NewBinding(key.WithKeys("enter"), key.WithHelp("enter", tr.T(i18n.KeysPick)))
		bindings = append(bindings, key.NewBinding(key.WithKeys("up", "down"), key.WithHelp("↑/↓", tr.T(i18n.KeysPick))))
	case fieldType, fieldExposure:
		bindings = append(bindings, key.NewBinding(key.WithKeys("left", "right"), key.WithHelp("←/→", tr.T(i18n.KeysChangeType))))
	}
	return append(bindings, enter, s.keys.Back)
}

func (s *addAssetScreen) FullHelp() [][]key.Binding {
	return [][]key.Binding{s.ShortHelp()}
}
