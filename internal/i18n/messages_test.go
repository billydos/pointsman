package i18n

import "testing"

// TestBundleCompleteness — полнота локалей: каждый MsgID канонического
// каталога en обязан иметь непустой формат во всех языках реестра,
// лишних ключей и пустых форматов быть не должно.
func TestBundleCompleteness(t *testing.T) {
	for _, l := range languageOrder {
		for id, f := range messageFormats[l] {
			if f == "" {
				t.Errorf("%s: пустой формат %s", l, id)
			}
			if _, ok := messageFormatsEn[id]; !ok {
				t.Errorf("%s: лишний ключ %s", l, id)
			}
		}
		for _, id := range MessageIDs() {
			if !HasMessage(l, id) {
				t.Errorf("%s: отсутствует %s", l, id)
			}
		}
	}
}

// TestMessageFallback — неизвестный язык откатывается на en, неизвестный
// MsgID возвращается сам.
func TestMessageFallback(t *testing.T) {
	if got := Message("fr", MsgToolSummary); got != messageFormatsEn[MsgToolSummary] {
		t.Fatalf("fr: ожидался fallback на en, получено %q", got)
	}
	if got := Message(En, "no_such_msgid"); got != "no_such_msgid" {
		t.Fatalf("ожидался сам MsgID, получено %q", got)
	}
}

// TestMessageFormat — подстановка аргументов в формат локали.
func TestMessageFormat(t *testing.T) {
	if got := Message(Ru, MsgDecoded, "raw", 100, "out.gs"); got != "OK [raw]: 100 Б → out.gs" {
		t.Fatalf("ru: %q", got)
	}
	if got := Message(De, InfoResultOK, 7); got != "OK, 7 B" {
		t.Fatalf("de: %q", got)
	}
}

// TestParseLanguage — точный код, регистр, базовый подтег, мусор.
func TestParseLanguage(t *testing.T) {
	for _, tc := range []struct {
		in   string
		want Language
		ok   bool
	}{
		{"en", En, true},
		{"EN", En, true},
		{"en-US", En, true},
		{"ru", Ru, true},
		{"de", De, true},
		{" de ", De, true},
		{"fr", "", false},
		{"", "", false},
	} {
		got, ok := ParseLanguage(tc.in)
		if got != tc.want || ok != tc.ok {
			t.Errorf("ParseLanguage(%q) = %q, %v; want %q, %v", tc.in, got, ok, tc.want, tc.ok)
		}
	}
}
