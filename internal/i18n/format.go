package i18n

import (
	"fmt"
	"strconv"
	"strings"
)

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

// FormatQuantity formats a number of units: whole amounts without decimals,
// fractional ones (Tesouro titles, crypto) with up to eight decimals and no
// trailing zeros, using the locale's separators.
func (t *Translator) FormatQuantity(value float64) string {
	format, ok := numberFormats[t.locale]
	if !ok {
		format = numberFormats[LocaleEN]
	}
	formatted := strings.TrimRight(strings.TrimRight(strconv.FormatFloat(value, 'f', 8, 64), "0"), ".")
	if formatted == "-0" {
		formatted = "0"
	}
	whole, fraction, _ := strings.Cut(formatted, ".")
	sign := ""
	if strings.HasPrefix(whole, "-") {
		sign, whole = "-", whole[1:]
	}
	var b strings.Builder
	b.WriteString(sign)
	for i, r := range whole {
		if i > 0 && (len(whole)-i)%3 == 0 {
			b.WriteString(format.thousands)
		}
		b.WriteRune(r)
	}
	if fraction != "" {
		b.WriteString(format.decimal + fraction)
	}
	return b.String()
}
