// Package i18n хранит сообщения CLI на языках en (канонический), ru и de.
// Паттерн перенесён с github.com/billydos/components-catalog
// (internal/i18n): ключ — стабильный MsgID, значение — формат fmt;
// полнота en закреплена тестом, рендер — запрошенный язык → en → MsgID.
package i18n

import (
	"slices"
	"strings"
)

// Language — язык сообщений CLI.
type Language string

// Реестр языков бандлов: en — канонический (полнота обязательна),
// ru и de — полные локали. Расширение — новым кодом здесь и бандлом.
const (
	En Language = "en"
	Ru Language = "ru"
	De Language = "de"
)

// languageOrder — стабильный порядок реестра.
var languageOrder = []Language{En, Ru, De}

// messageFormats — реестр форматов сообщений по языкам.
var messageFormats = map[Language]map[string]string{
	En: messageFormatsEn,
	Ru: messageFormatsRu,
	De: messageFormatsDe,
}

// IsValid сообщает, есть ли бандл для языка.
func (l Language) IsValid() bool {
	return slices.Contains(languageOrder, l)
}

// String возвращает код языка.
func (l Language) String() string {
	return string(l)
}

// ParseLanguage разбирает тег языка: точное совпадение кода либо базовый
// подтег («en-US» → en); регистр и пробелы по краям не важны. Второе
// значение — успех.
func ParseLanguage(tag string) (Language, bool) {
	base, _, _ := strings.Cut(strings.TrimSpace(tag), "-")
	switch lang := Language(strings.ToLower(base)); lang {
	case En, Ru, De:
		return lang, true
	}
	return "", false
}
