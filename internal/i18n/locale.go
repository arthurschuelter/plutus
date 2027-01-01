package i18n

import (
	"os"
	"strings"
)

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
