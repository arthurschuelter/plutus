package tui

import (
	"errors"
	"fmt"
	"math"
	"strconv"
	"strings"

	"github.com/arthurschuelter/plutus/internal/api/cache"
	"github.com/arthurschuelter/plutus/internal/i18n"
	"github.com/arthurschuelter/plutus/internal/portfolio"
	"github.com/charmbracelet/bubbles/cursor"
	"github.com/charmbracelet/bubbles/key"
	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
)

const (
	editInputWidth     = 24
	editValueStep      = 100.0
	editQuantityStep   = 1.0
	editMaxQuantity    = 1_000_000_000
	editInputCharLimit = 20
)

type editAssetScreen struct {
	ctx              *appContext
	keys             bindings
	asset            Asset
	input            textinput.Model
	avgInput         textinput.Model
	focus            int
	pristine         bool
	avgPristine      bool
	initialCost      float64
	saving           bool
	liquidateConfirm bool
	err              error
}

func newEditAssetScreen(ctx *appContext) *editAssetScreen {
	return &editAssetScreen{
		ctx:      ctx,
		keys:     newBindings(ctx.tr),
		input:    newEditInput(),
		avgInput: newEditInput(),
	}
}

func newEditInput() textinput.Model {
	input := textinput.New()
	input.Prompt = ""
	input.Width = editInputWidth
	input.CharLimit = editInputCharLimit
	input.Cursor.SetMode(cursor.CursorStatic)
	return input
}

func (s *editAssetScreen) Init() tea.Cmd { return nil }

func (s *editAssetScreen) setAsset(asset Asset) {
	s.asset = asset
	s.saving = false
	s.liquidateConfirm = false
	s.err = nil
	s.focus = 0
	s.pristine = true
	s.avgPristine = true
	s.input = newEditInput()
	s.avgInput = newEditInput()
	if isFixedIncome(asset.Class) {
		s.input.SetValue(fmt.Sprintf("%.2f", fixedIncomePrice(asset, s.ctx.symbols)))
		s.avgInput.SetValue(fmt.Sprintf("%.2f", fixedIncomeAveragePrice(asset)))
		s.input.CursorEnd()
		s.avgInput.CursorEnd()
	} else {
		s.input.SetValue(strconv.Itoa(asset.Quantity))
		formatted := fmt.Sprintf("%.2f", asset.TotalCost)
		s.avgInput.SetValue(formatted)
		s.initialCost, _ = strconv.ParseFloat(formatted, 64)
		s.input.CursorEnd()
		s.avgInput.CursorEnd()
	}
	_ = s.input.Focus()
}

func (s *editAssetScreen) Update(msg tea.Msg) (screenModel, tea.Cmd) {
	switch msg := msg.(type) {
	case assetUpdatedMsg:
		if msg.err != nil {
			s.saving = false
			s.liquidateConfirm = false
			s.err = msg.err
			s.focusInput()
			return s, nil
		}
		return s, tea.Batch(navigateTo(screenStocks), fetchSymbols(s.ctx.apiURL))
	case tea.WindowSizeMsg:
		return s, nil
	case tea.KeyMsg:
		if s.liquidateConfirm {
			switch msg.String() {
			case "ctrl+c":
				return s, tea.Quit
			case "esc":
				s.liquidateConfirm = false
				return s, nil
			case "enter":
				if s.saving {
					return s, nil
				}
				s.err = nil
				s.saving = true
				s.liquidateConfirm = false
				s.input.Blur()
				s.avgInput.Blur()
				return s, updateAsset(s.ctx.apiURL, s.ctx.user.ID, s.buildLiquidateUpdate())
			}
			return s, nil
		}
		switch msg.String() {
		case "esc":
			return s, navigateTo(screenStocks)
		case "ctrl+c":
			return s, tea.Quit
		case "enter":
			if s.saving {
				return s, nil
			}
			update, ok := s.buildUpdate()
			if !ok {
				return s, nil
			}
			s.err = nil
			s.saving = true
			s.input.Blur()
			s.avgInput.Blur()
			return s, updateAsset(s.ctx.apiURL, s.ctx.user.ID, update)
		case "tab", "shift+tab":
			s.toggleFocus()
			return s, nil
		case "up", "+", "=":
			s.step(1)
			return s, nil
		case "down", "-", "_":
			s.step(-1)
			return s, nil
		case "backspace", "delete":
			if s.isPristine() {
				s.clearFocused()
				return s, nil
			}
		case "ctrl+u":
			s.clearFocused()
			return s, nil
		case "l":
			if isFixedIncome(s.asset.Class) {
				if !s.saving {
					s.err = nil
					s.liquidateConfirm = true
				}
				return s, nil
			}
		}
		if s.isPristine() && msg.Type == tea.KeyRunes && len(msg.Runes) > 0 {
			text := numericRunes(string(msg.Runes))
			if text == "" {
				return s, nil
			}
			s.setFocusedValue(text)
			s.setPristine(false)
			return s, nil
		}
		if s.isPristine() && msg.Type == tea.KeySpace {
			return s, nil
		}
		s.setPristine(false)
	}

	var cmd tea.Cmd
	if s.focus == 1 {
		s.avgInput, cmd = s.avgInput.Update(msg)
	} else {
		s.input, cmd = s.input.Update(msg)
	}
	return s, cmd
}

func numericRunes(text string) string {
	var b strings.Builder
	for _, r := range text {
		if (r >= '0' && r <= '9') || r == '.' || r == ',' {
			b.WriteRune(r)
		}
	}
	return b.String()
}

func (s *editAssetScreen) isPristine() bool {
	if s.focus == 1 {
		return s.avgPristine
	}
	return s.pristine
}

func (s *editAssetScreen) setPristine(pristine bool) {
	if s.focus == 1 {
		s.avgPristine = pristine
		return
	}
	s.pristine = pristine
}

func (s *editAssetScreen) setFocusedValue(value string) {
	if s.focus == 1 {
		s.avgInput.SetValue(value)
		s.avgInput.CursorEnd()
		return
	}
	s.input.SetValue(value)
	s.input.CursorEnd()
}

func (s *editAssetScreen) clearFocused() {
	s.setFocusedValue("")
	s.setPristine(false)
}

func (s *editAssetScreen) focusInput() {
	if s.focus == 1 {
		_ = s.avgInput.Focus()
		return
	}
	_ = s.input.Focus()
}

func (s *editAssetScreen) toggleFocus() {
	if s.saving {
		return
	}
	s.input.Blur()
	s.avgInput.Blur()
	if s.focus == 0 {
		s.focus = 1
	} else {
		s.focus = 0
	}
	s.focusInput()
}

func (s *editAssetScreen) step(direction int) {
	if s.saving {
		return
	}
	s.err = nil
	s.setPristine(false)
	if isFixedIncome(s.asset.Class) {
		var current, fallback float64
		var ok bool
		if s.focus == 1 {
			current, ok = parseEditValue(s.avgInput.Value())
			fallback = fixedIncomeAveragePrice(s.asset)
		} else {
			current, ok = parseEditValue(s.input.Value())
			fallback = fixedIncomePrice(s.asset, s.ctx.symbols)
		}
		if !ok {
			current = fallback
		}
		next := current + float64(direction)*editValueStep
		if next < 0 {
			next = 0
		}
		value := fmt.Sprintf("%.2f", next)
		if s.focus == 1 {
			s.avgInput.SetValue(value)
			s.avgInput.CursorEnd()
		} else {
			s.input.SetValue(value)
			s.input.CursorEnd()
		}
		return
	}

	if s.focus == 1 {
		current, ok := parseEditValue(s.avgInput.Value())
		if !ok {
			current = s.asset.TotalCost
		}
		next := current + float64(direction)*editValueStep
		if next < 0 {
			next = 0
		}
		s.avgInput.SetValue(fmt.Sprintf("%.2f", next))
		s.avgInput.CursorEnd()
		return
	}

	current, ok := parseEditQuantity(s.input.Value())
	if !ok {
		current = s.asset.Quantity
	}
	next := float64(current) + float64(direction)*editQuantityStep
	if next < 0 {
		next = 0
	}
	s.input.SetValue(strconv.FormatInt(int64(next), 10))
	s.input.CursorEnd()
}

func (s *editAssetScreen) symbol() string {
	symbol := strings.TrimSpace(s.asset.Symbol)
	if symbol == "" {
		symbol = strings.TrimSpace(s.asset.Label)
	}
	return symbol
}

func (s *editAssetScreen) buildLiquidateUpdate() portfolio.AssetUpdate {
	return portfolio.AssetUpdate{Symbol: s.symbol(), Liquidate: true}
}

func (s *editAssetScreen) buildUpdate() (portfolio.AssetUpdate, bool) {
	symbol := s.symbol()
	if isFixedIncome(s.asset.Class) {
		price, ok := parseEditValue(s.input.Value())
		if !ok {
			s.err = errors.New(s.ctx.tr.T(i18n.EditAssetInvalidPrice))
			return portfolio.AssetUpdate{}, false
		}
		averagePrice, ok := parseEditValue(s.avgInput.Value())
		if !ok {
			s.err = errors.New(s.ctx.tr.T(i18n.EditAssetInvalidAveragePrice))
			return portfolio.AssetUpdate{}, false
		}
		return portfolio.AssetUpdate{Symbol: symbol, Price: &price, AveragePrice: &averagePrice}, true
	}
	quantity, ok := parseEditQuantity(s.input.Value())
	if !ok {
		s.err = errors.New(s.ctx.tr.T(i18n.EditAssetInvalidQuantity))
		return portfolio.AssetUpdate{}, false
	}
	totalCost, ok := parseEditValue(s.avgInput.Value())
	if !ok {
		s.err = errors.New(s.ctx.tr.T(i18n.EditAssetInvalidInvestedValue))
		return portfolio.AssetUpdate{}, false
	}
	update := portfolio.AssetUpdate{Symbol: symbol, Quantity: &quantity}
	if math.Abs(totalCost-s.initialCost) >= 0.005 {
		update.TotalCost = &totalCost
	}
	return update, true
}

func (s *editAssetScreen) View() string {
	var b strings.Builder
	b.WriteString(headerEditAsset(s.ctx.tr))
	fixed := isFixedIncome(s.asset.Class)

	fmt.Fprintf(&b, "%s (%s)\n", s.asset.Name(), translateClass(s.asset.Class))
	if fixed {
		b.WriteString("\n")
		b.WriteString(s.renderField(s.ctx.tr.T(i18n.EditAssetPrice), s.input.View(), s.focus == 0))
		b.WriteString("\n")
		b.WriteString(s.renderField(s.ctx.tr.T(i18n.EditAssetAveragePrice), s.avgInput.View(), s.focus == 1))
		b.WriteString("\n")
	} else {
		fmt.Fprintf(&b, "%s: %d\n\n", s.ctx.tr.T(i18n.EditAssetCurrentQuantity), s.asset.Quantity)
		b.WriteString(s.renderField(s.ctx.tr.T(i18n.EditAssetQuantity), s.input.View(), s.focus == 0))
		b.WriteString("\n")
		b.WriteString(s.renderField(s.ctx.tr.T(i18n.EditAssetInvestedValue), s.avgInput.View(), s.focus == 1))
		b.WriteString("\n")
	}

	switch {
	case s.saving:
		b.WriteString(s.ctx.tr.T(i18n.EditAssetSaving))
		b.WriteString("\n")
	case s.liquidateConfirm:
		b.WriteString(errorStyle.Render(s.ctx.tr.T(i18n.EditAssetLiquidatePrompt)))
		b.WriteString("\n")
		b.WriteString(subtitleStyle.Render(s.ctx.tr.T(i18n.EditAssetLiquidateHint)))
		b.WriteString("\n")
	case s.err != nil:
		b.WriteString(errorStyle.Render(s.err.Error()))
		b.WriteString("\n")
	}
	return b.String()
}

func (s *editAssetScreen) renderField(label, value string, focused bool) string {
	prefix := "  "
	if focused {
		prefix = "> "
	}
	return fmt.Sprintf("%s%s: %s", prefix, label, value)
}

func (s *editAssetScreen) ShortHelp() []key.Binding {
	tr := s.ctx.tr
	if s.liquidateConfirm {
		return []key.Binding{
			key.NewBinding(key.WithKeys("enter"), key.WithHelp("enter", tr.T(i18n.KeysConfirm))),
			key.NewBinding(key.WithKeys("esc"), key.WithHelp("esc", tr.T(i18n.KeysCancel))),
			s.keys.Quit,
		}
	}
	bindings := make([]key.Binding, 0, 6)
	bindings = append(bindings, key.NewBinding(
		key.WithKeys("tab", "shift+tab"),
		key.WithHelp("tab", tr.T(i18n.KeysSwitch)),
	))
	bindings = append(bindings,
		key.NewBinding(key.WithKeys("up", "+"), key.WithHelp("↑/+", tr.T(i18n.KeysIncrease))),
		key.NewBinding(key.WithKeys("down", "-"), key.WithHelp("↓/-", tr.T(i18n.KeysDecrease))),
		key.NewBinding(key.WithKeys("enter"), key.WithHelp("enter", tr.T(i18n.KeysSave))),
	)
	if isFixedIncome(s.asset.Class) {
		bindings = append(bindings, key.NewBinding(
			key.WithKeys("l"),
			key.WithHelp("l", tr.T(i18n.KeysLiquidate)),
		))
	}
	bindings = append(bindings, s.keys.Back)
	return bindings
}

func (s *editAssetScreen) FullHelp() [][]key.Binding {
	return [][]key.Binding{s.ShortHelp()}
}

func fixedIncomePrice(asset Asset, symbols []cache.Symbol) float64 {
	symbol := strings.ToUpper(strings.TrimSpace(asset.Symbol))
	if symbol != "" {
		for _, quote := range symbols {
			if strings.ToUpper(strings.TrimSpace(quote.Name)) == symbol {
				return quote.Price
			}
		}
	}
	return fixedIncomeAveragePrice(asset)
}

func fixedIncomeAveragePrice(asset Asset) float64 {
	if asset.Quantity > 0 {
		return asset.TotalCost / float64(asset.Quantity)
	}
	return asset.AverageCost
}

func parseEditQuantity(raw string) (int, bool) {
	normalized := strings.ReplaceAll(strings.TrimSpace(raw), ",", ".")
	value, err := strconv.ParseFloat(normalized, 64)
	if err != nil || math.IsNaN(value) || math.IsInf(value, 0) {
		return 0, false
	}
	if value < 0 || value > editMaxQuantity || math.Trunc(value) != value {
		return 0, false
	}
	return int(value), true
}

func parseEditValue(raw string) (float64, bool) {
	normalized := strings.ReplaceAll(strings.TrimSpace(raw), ",", ".")
	value, err := strconv.ParseFloat(normalized, 64)
	if err != nil || math.IsNaN(value) || math.IsInf(value, 0) || value < 0 {
		return 0, false
	}
	return math.Round(value*100) / 100, true
}

func headerEditAsset(tr *i18n.Translator) string {
	var h strings.Builder
	h.WriteString(titleStyle.Render(appName))
	h.WriteString("\n")
	h.WriteString(subtitleStyle.Render(tr.T(i18n.EditAssetSubtitle)))
	h.WriteString("\n\n")
	return h.String()
}
