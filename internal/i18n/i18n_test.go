package i18n

import "testing"

func TestParseLocale(t *testing.T) {
	tests := []struct {
		tag    string
		want   Locale
		wantOK bool
	}{
		{"pt", LocalePTBR, true},
		{"pt-BR", LocalePTBR, true},
		{"pt_BR.UTF-8", LocalePTBR, true},
		{"en", LocaleEN, true},
		{"en-US", LocaleEN, true},
		{"fr-FR", "", false},
		{"", "", false},
	}
	for _, tc := range tests {
		got, ok := ParseLocale(tc.tag)
		if got != tc.want || ok != tc.wantOK {
			t.Errorf("ParseLocale(%q) = (%q, %v), want (%q, %v)", tc.tag, got, ok, tc.want, tc.wantOK)
		}
	}
}

func TestTranslatorLookup(t *testing.T) {
	pt := New(LocalePTBR)
	if got := pt.T(StocksName); got != "Carteira" {
		t.Errorf("pt stocks = %q, want %q", got, "Carteira")
	}

	en := New(LocaleEN)
	if got := en.T(StocksName); got != "Holdings" {
		t.Errorf("en stocks = %q, want %q", got, "Holdings")
	}

	fallback := New(Locale("xx"))
	if fallback.T(KeysQuit) != "quit" {
		t.Errorf("unknown locale should fall back to English, got %q", fallback.T(KeysQuit))
	}
	if got := en.T(Key("missing.key")); got != "missing.key" {
		t.Errorf("missing key = %q, want key name", got)
	}
}

func TestFormatNumber(t *testing.T) {
	if got := New(LocaleEN).FormatNumber(1234567.891); got != "1,234,567.89" {
		t.Errorf("en number = %q", got)
	}
	if got := New(LocalePTBR).FormatNumber(1234567.891); got != "1.234.567,89" {
		t.Errorf("pt number = %q", got)
	}
	if got := New(LocalePTBR).FormatNumber(-1234.5); got != "-1.234,50" {
		t.Errorf("pt negative = %q", got)
	}
}

func TestFormatQuantity(t *testing.T) {
	en, pt := New(LocaleEN), New(LocalePTBR)
	for _, tc := range []struct {
		value  float64
		en, pt string
	}{
		{10, "10", "10"},
		{1500, "1,500", "1.500"},
		{3.42, "3.42", "3,42"},
		{0.00012345, "0.00012345", "0,00012345"},
		{2.5000, "2.5", "2,5"},
		{0, "0", "0"},
	} {
		if got := en.FormatQuantity(tc.value); got != tc.en {
			t.Errorf("en FormatQuantity(%v) = %q, want %q", tc.value, got, tc.en)
		}
		if got := pt.FormatQuantity(tc.value); got != tc.pt {
			t.Errorf("pt FormatQuantity(%v) = %q, want %q", tc.value, got, tc.pt)
		}
	}
}

func TestResolveExplicit(t *testing.T) {
	t.Setenv("LANG", "pt_BR.UTF-8")
	if got := Resolve("en"); got != LocaleEN {
		t.Errorf("Resolve(en) = %q, want en", got)
	}
	if got := Resolve(""); got != LocalePTBR {
		t.Errorf("Resolve(\"\") with LANG=pt_BR = %q, want pt-BR", got)
	}
}
