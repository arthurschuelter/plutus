// Package i18n provides lightweight localization for the Plutus TUI.
package i18n

import (
	"fmt"
	"os"
	"strings"
)

// Locale identifies a supported language.
type Locale string

const (
	LocaleEN   Locale = "en"
	LocalePTBR Locale = "pt-BR"
)

// Key identifies a translatable string.
type Key string

const (
	MainMenuSubtitle             Key = "main_menu.subtitle"
	StocksName                   Key = "stocks.name"
	MainMenuQuit                 Key = "main_menu.quit"
	StocksSubtitle               Key = "stocks.subtitle"
	StocksColumnAsset            Key = "stocks.column.asset"
	StocksColumnClass            Key = "stocks.column.class"
	StocksColumnQty              Key = "stocks.column.qty"
	StocksColumnAvgPrice         Key = "stocks.column.avg_price"
	StocksColumnPrice            Key = "stocks.column.price"
	StocksColumnVariation        Key = "stocks.column.variation"
	StocksLoading                Key = "stocks.loading"
	StocksEmpty                  Key = "stocks.empty"
	StocksTotal                  Key = "stocks.total"
	StocksFixedIncome            Key = "stocks.fixed_income"
	AllocationName               Key = "allocation.name"
	AllocationSubtitle           Key = "allocation.subtitle"
	AllocationTotal              Key = "allocation.total"
	AllocationTarget             Key = "allocation.target"
	UserSubtitle                 Key = "user.subtitle"
	UserName                     Key = "user.name"
	UsersLoading                 Key = "user.loading"
	UsersEmpty                   Key = "user.empty"
	ProfileSubtitle              Key = "profile.subtitle"
	ProfileName                  Key = "profile.name"
	MainMenuUser                 Key = "main_menu.user"
	ProfileConservative          Key = "profile.conservative"
	ProfileBalanced              Key = "profile.balanced"
	ProfileAggressive            Key = "profile.aggressive"
	MainMenuProfile              Key = "main_menu.profile"
	AllocationDetailSubtitle     Key = "allocation.detail.subtitle"
	AllocationColumnValue        Key = "allocation.column.value"
	AllocationColumnShare        Key = "allocation.column.share"
	AllocationEmpty              Key = "allocation.empty"
	AllocationGroupStocks        Key = "allocation.group.stocks"
	AllocationGroupFIIs          Key = "allocation.group.fiis"
	AllocationGroupFixedIncome   Key = "allocation.group.fixed_income"
	AllocationGroupInternational Key = "allocation.group.international"
	AllocationGroupETFs          Key = "allocation.group.etfs"
	AllocationGroupOther         Key = "allocation.group.other"
	KeysUp                       Key = "keys.up"
	KeysDown                     Key = "keys.down"
	KeysOpen                     Key = "keys.open"
	KeysQuit                     Key = "keys.quit"
	KeysBack                     Key = "keys.back"
	KeysReload                   Key = "keys.reload"
)

var messages = map[Locale]map[Key]string{
	LocaleEN: {
		MainMenuSubtitle:             "Portfolio navigator",
		StocksName:                   "Stocks",
		MainMenuQuit:                 "Quit",
		StocksSubtitle:               "Listing all stocks",
		StocksColumnAsset:            "Asset",
		StocksColumnClass:            "Class",
		StocksColumnQty:              "Qty",
		StocksColumnAvgPrice:         "Avg Price",
		StocksColumnPrice:            "Price",
		StocksColumnVariation:        "Variation (R$ / %)",
		StocksLoading:                "Loading symbols...",
		StocksEmpty:                  "No assets to display.",
		StocksTotal:                  "Total",
		StocksFixedIncome:            "Fixed Income",
		AllocationName:               "Allocation",
		AllocationSubtitle:           "Portfolio allocation by class",
		AllocationTotal:              "Total",
		AllocationTarget:             "Target",
		UserSubtitle:                 "Choose a user",
		UserName:                     "User",
		UsersLoading:                 "Loading users...",
		UsersEmpty:                   "No users found.",
		ProfileSubtitle:              "Choose an investor profile",
		ProfileName:                  "Profile",
		MainMenuUser:                 "Switch user",
		ProfileConservative:          "Conservative",
		ProfileBalanced:              "Balanced",
		ProfileAggressive:            "Aggressive",
		MainMenuProfile:              "Switch profile",
		AllocationDetailSubtitle:     "Assets in group",
		AllocationColumnValue:        "Value",
		AllocationColumnShare:        "Share",
		AllocationEmpty:              "No assets to display.",
		AllocationGroupStocks:        "Stocks",
		AllocationGroupFIIs:          "FIIs",
		AllocationGroupFixedIncome:   "Fixed Income",
		AllocationGroupInternational: "International",
		AllocationGroupETFs:          "ETFs",
		AllocationGroupOther:         "Other",
		KeysUp:                       "up",
		KeysDown:                     "down",
		KeysOpen:                     "open",
		KeysQuit:                     "quit",
		KeysBack:                     "back",
		KeysReload:                   "reload",
	},
	LocalePTBR: {
		MainMenuSubtitle:             "Navegador de portfólio",
		StocksName:                   "Ações",
		MainMenuQuit:                 "Sair",
		StocksSubtitle:               "Listando todas as ações",
		StocksColumnAsset:            "Ativo",
		StocksColumnClass:            "Classe",
		StocksColumnQty:              "Qtd",
		StocksColumnAvgPrice:         "Preço Médio",
		StocksColumnPrice:            "Preço",
		StocksColumnVariation:        "Variação (R$ / %)",
		StocksLoading:                "Carregando cotações...",
		StocksEmpty:                  "Nenhum ativo para exibir.",
		StocksTotal:                  "Total",
		StocksFixedIncome:            "Renda Fixa",
		AllocationName:               "Alocação",
		AllocationSubtitle:           "Alocação do portfólio por classe",
		AllocationTotal:              "Total",
		AllocationTarget:             "Meta",
		UserSubtitle:                 "Escolha um usuário",
		UserName:                     "Usuário",
		UsersLoading:                 "Carregando usuários...",
		UsersEmpty:                   "Nenhum usuário encontrado.",
		ProfileSubtitle:              "Escolha um perfil de investidor",
		ProfileName:                  "Perfil",
		MainMenuUser:                 "Trocar usuário",
		ProfileConservative:          "Conservador",
		ProfileBalanced:              "Moderado",
		ProfileAggressive:            "Arrojado",
		MainMenuProfile:              "Trocar perfil",
		AllocationDetailSubtitle:     "Ativos do grupo",
		AllocationColumnValue:        "Valor",
		AllocationColumnShare:        "Participação",
		AllocationEmpty:              "Nenhum ativo para exibir.",
		AllocationGroupStocks:        "Ações",
		AllocationGroupFIIs:          "FIIs",
		AllocationGroupFixedIncome:   "Renda Fixa",
		AllocationGroupInternational: "Internacional", //nolint:misspell // Portuguese
		AllocationGroupETFs:          "ETFs",
		AllocationGroupOther:         "Outros",
		KeysUp:                       "cima",
		KeysDown:                     "baixo",
		KeysOpen:                     "abrir",
		KeysQuit:                     "sair",
		KeysBack:                     "voltar",
		KeysReload:                   "recarregar",
	},
}

type numberFormat struct {
	thousands string
	decimal   string
}

var numberFormats = map[Locale]numberFormat{
	LocaleEN:   {thousands: ",", decimal: "."},
	LocalePTBR: {thousands: ".", decimal: ","},
}

// Translator resolves localized strings and formats values for a locale.
type Translator struct {
	locale Locale
}

// New creates a Translator for the given locale, falling back to English.
func New(locale Locale) *Translator {
	if _, ok := messages[locale]; !ok {
		locale = LocaleEN
	}
	return &Translator{locale: locale}
}

// Locale returns the active locale.
func (t *Translator) Locale() Locale {
	return t.locale
}

// T returns the translation for key in the active locale.
func (t *Translator) T(key Key) string {
	if t != nil {
		if msg, ok := messages[t.locale][key]; ok {
			return msg
		}
	}
	if msg, ok := messages[LocaleEN][key]; ok {
		return msg
	}
	return string(key)
}

// FormatNumber formats a value with two decimals using locale separators.
func (t *Translator) FormatNumber(value float64) string {
	format, ok := numberFormats[t.locale]
	if !ok {
		format = numberFormats[LocaleEN]
	}

	formatted := fmt.Sprintf("%.2f", value)
	sign := ""
	if strings.HasPrefix(formatted, "-") {
		sign = "-"
		formatted = formatted[1:]
	}

	parts := strings.SplitN(formatted, ".", 2)
	var b strings.Builder
	b.WriteString(sign)
	for i, r := range parts[0] {
		if i > 0 && (len(parts[0])-i)%3 == 0 {
			b.WriteString(format.thousands)
		}
		b.WriteRune(r)
	}
	b.WriteString(format.decimal)
	b.WriteString(parts[1])
	return b.String()
}

func ParseLocale(tag string) (Locale, bool) {
	normalized := strings.ToLower(strings.TrimSpace(tag))
	normalized = strings.ReplaceAll(normalized, "_", "-")
	switch {
	case normalized == "pt" || strings.HasPrefix(normalized, "pt-"):
		return LocalePTBR, true
	case normalized == "en" || strings.HasPrefix(normalized, "en-"):
		return LocaleEN, true
	default:
		return "", false
	}
}

func DetectLocale() Locale {
	for _, name := range []string{"LC_ALL", "LC_MESSAGES", "LANG"} {
		value := strings.TrimSpace(os.Getenv(name))
		if value == "" {
			continue
		}
		if locale, ok := ParseLocale(value); ok {
			return locale
		}
		return LocaleEN
	}
	return LocaleEN
}

func Resolve(tag string) Locale {
	if strings.TrimSpace(tag) != "" {
		if locale, ok := ParseLocale(tag); ok {
			return locale
		}
	}
	return DetectLocale()
}
