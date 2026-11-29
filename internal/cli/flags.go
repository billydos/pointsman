package cli

import (
	"strings"

	"github.com/billydos/pointsman/internal/i18n"
)

// flags.go — минимальный разбор аргументов GNU-стиля. Сторонние парсеры
// (pflag и построенные на нём) не подошли: их сообщения об ошибках —
// нетипизированные английские строки, несовместимые с локализацией
// сообщений CLI; собственный разбор трёх флагов дешевле обёртки над
// библиотекой, ломающей контракт.

// flagDef — спецификация флага: имя без дефиса; value true — флаг со
// значением, иначе булев.
type flagDef struct {
	name  string
	value bool
}

// parsedFlags — разобранные флаги: значения и установленные булевы.
type parsedFlags struct {
	values map[string]string
	bools  map[string]bool
}

// value возвращает значение флага и признак его присутствия.
func (pf parsedFlags) value(name string) (string, bool) {
	v, ok := pf.values[name]
	return v, ok
}

// bool сообщает, установлен ли булев флаг.
func (pf parsedFlags) bool(name string) bool {
	return pf.bools[name]
}

// Тип ошибки разбора флага: неизвестный флаг, флаг без значения,
// значение у булева флага.
const (
	errFlagUnknown = iota
	errFlagNoValue
	errFlagBoolValue
)

// flagParseError — ошибка разбора флага: исходная запись флага
// («-o», «--lang») и тип.
type flagParseError struct {
	flag string
	kind int
}

func (fp *flagParseError) Error() string {
	switch fp.kind {
	case errFlagNoValue:
		return "flag " + fp.flag + " requires a value"
	case errFlagBoolValue:
		return "boolean flag " + fp.flag + " does not take a value"
	default:
		return "unknown flag " + fp.flag
	}
}

// flagError — локализованное сообщение об ошибке разбора флага.
func flagError(lang i18n.Language, fp *flagParseError) string {
	switch fp.kind {
	case errFlagNoValue:
		return i18n.Message(lang, i18n.ErrFlagValue, fp.flag)
	case errFlagBoolValue:
		return i18n.Message(lang, i18n.ErrFlagBoolValue, fp.flag)
	default:
		return i18n.Message(lang, i18n.ErrUnknownFlag, fp.flag)
	}
}

// parseArgs разбирает аргументы: короткая и длинная записи одного имени
// (-f и --f), значение отдельным аргументом либо через «=», булевы
// флаги, «--» завершает флаги (аргументы после терминатора, включая
// дальнейшие «--», — позиционные). Флаги допускаются вперемешку с
// позиционными аргументами; при stopAtPositional разбор останавливается
// на первом позиционном аргументе (глобальные флаги — до имени команды).
func parseArgs(args []string, defs []flagDef, stopAtPositional bool) (parsedFlags, []string, *flagParseError) {
	flags := parsedFlags{
		values: make(map[string]string, len(defs)),
		bools:  make(map[string]bool, len(defs)),
	}
	withValue := make(map[string]bool, len(defs))
	for _, d := range defs {
		withValue[d.name] = d.value
	}
	var positional []string
	endOfFlags := false
	for i := 0; i < len(args); i++ {
		a := args[i]
		if endOfFlags || a == "" || a == "-" || !strings.HasPrefix(a, "-") {
			if stopAtPositional {
				return flags, append(positional, args[i:]...), nil
			}
			positional = append(positional, a)
			continue
		}
		if a == "--" {
			endOfFlags = true
			continue
		}
		body, val := a, ""
		hasVal := false
		if eq := strings.IndexByte(a, '='); eq >= 0 {
			body, val, hasVal = a[:eq], a[eq+1:], true
		}
		name := strings.TrimPrefix(strings.TrimPrefix(body, "-"), "-")
		needsValue, known := withValue[name]
		switch {
		case !known:
			return flags, nil, &flagParseError{flag: body, kind: errFlagUnknown}
		case !needsValue && hasVal:
			return flags, nil, &flagParseError{flag: body, kind: errFlagBoolValue}
		case needsValue && !hasVal:
			if i+1 >= len(args) || isFlagLike(args[i+1]) {
				return flags, nil, &flagParseError{flag: body, kind: errFlagNoValue}
			}
			i++
			val = args[i]
		}
		if needsValue {
			flags.values[name] = val
		} else {
			flags.bools[name] = true
		}
	}
	return flags, positional, nil
}

// isFlagLike сообщает, выглядит ли аргумент как флаг (для значения флага
// отдельным аргументом).
func isFlagLike(a string) bool {
	return strings.HasPrefix(a, "-") && a != "-" && a != "--"
}
