// Package cli — команды утилиты pointsman: глобальные флаги, выбор языка
// сообщений (по умолчанию en; флаг -lang, переменная окружения
// POINTSMAN_LANG) и диспетчеризация команд.
package cli

import (
	"fmt"
	"io"
	"os"

	"github.com/billydos/pointsman/internal/i18n"
)

// Version — версия утилиты; в локальной сборке пуста, и version
// показывает только ревизию. Релиз заполняет её через -ldflags -X.
var Version = ""

// Коды возврата: 0 — успех, 1 — сбой операции, 2 — ошибка использования.
const (
	exitOK    = 0
	exitFail  = 1
	exitUsage = 2
)

// globalFlagLang — имя глобального флага языка.
const globalFlagLang = "lang"

// globalDefs — глобальные флаги: разбираются до имени команды.
var globalDefs = []flagDef{
	{name: globalFlagLang, value: true},
	{name: "h"},
	{name: "help"},
}

// commandOrder — порядок команд для справки.
var commandOrder = []string{"decode", "batch", "info", "version", "help"}

// commandRegistry — реестр команд утилиты. Строится при вызове:
// обработчик help печатает справку из реестра, и статическая переменная
// давала бы цикл инициализации.
func commandRegistry() map[string]commandSpec {
	return map[string]commandSpec{
		"decode": {
			cmd:     "decode",
			usage:   i18n.CmdDecodeUsage,
			defs:    []flagDef{{name: "o", value: true}, {name: "f"}},
			minArgs: 1, maxArgs: 1,
			missing: i18n.ErrInputRequired,
			run:     decodeOne,
		},
		"batch": {
			cmd:     "batch",
			usage:   i18n.CmdBatchUsage,
			defs:    []flagDef{{name: "o", value: true}, {name: "f"}},
			minArgs: 1, maxArgs: -1,
			missing: i18n.ErrPathRequired,
			run:     batchOne,
		},
		"info": {
			cmd:     "info",
			usage:   i18n.CmdInfoUsage,
			minArgs: 1, maxArgs: 1,
			missing: i18n.ErrInputRequired,
			run:     infoOne,
		},
		"version": {
			cmd:     "version",
			usage:   i18n.CmdVersionUsage,
			minArgs: 0, maxArgs: 0,
			run: versionOne,
		},
		"help": {
			cmd:     "help",
			usage:   i18n.CmdHelpUsage,
			minArgs: 0, maxArgs: 1,
			run: helpOne,
		},
	}
}

// commandSpec — декларация команды: MsgID строки использования, флаги,
// допустимое число позиционных аргументов (maxArgs < 0 — без
// ограничения), MsgID ошибки нехватки аргументов и обработчик.
type commandSpec struct {
	cmd     string
	usage   string
	defs    []flagDef
	minArgs int
	maxArgs int
	missing string
	run     func(positional []string, flags parsedFlags, lang i18n.Language, stdout, stderr io.Writer) int
}

// Run выполняет команду по аргументам командной строки и возвращает код
// возврата процесса.
func Run(args []string, stdout, stderr io.Writer) int {
	lang, rest, help, code := parseGlobal(args, stderr)
	if code != exitOK {
		return code
	}
	if help {
		printHelp(stdout, lang)
		return exitOK
	}
	var cmd string
	if len(rest) > 0 {
		cmd, rest = rest[0], rest[1:]
	}
	spec, known := commandRegistry()[cmd]
	switch {
	case cmd == "":
		printHelp(stdout, lang)
		return exitUsage
	case !known:
		fmt.Fprintln(stderr, i18n.Message(lang, i18n.ErrUnknownCommand, cmd))
		fmt.Fprintln(stderr, i18n.Message(lang, i18n.HintHelp))
		return exitUsage
	}
	return dispatchCommand(spec, rest, lang, stdout, stderr)
}

// parseGlobal разбирает глобальные флаги до имени команды: -lang
// (значение отдельным аргументом либо через «=»), -h/--help. Флаг -lang
// сильнее переменной POINTSMAN_LANG: переменная проверяется, только если
// флаг не задан — сломанное окружение лечится явным флагом.
func parseGlobal(args []string, stderr io.Writer) (lang i18n.Language, rest []string, help bool, code int) {
	flags, positional, ferr := parseArgs(args, globalDefs, true)
	if ferr != nil {
		fmt.Fprintln(stderr, flagError(i18n.En, ferr))
		fmt.Fprintln(stderr, i18n.Message(i18n.En, i18n.HintHelp))
		return i18n.En, nil, false, exitUsage
	}
	help = flags.bool("h") || flags.bool("help")
	if v, ok := flags.value(globalFlagLang); ok {
		l, valid := i18n.ParseLanguage(v)
		if !valid {
			fmt.Fprintln(stderr, i18n.Message(i18n.En, i18n.ErrUnknownLang, v))
			return i18n.En, nil, false, exitUsage
		}
		return l, positional, help, exitOK
	}
	if v, ok := os.LookupEnv("POINTSMAN_LANG"); ok && v != "" {
		l, valid := i18n.ParseLanguage(v)
		if !valid {
			fmt.Fprintln(stderr, i18n.Message(i18n.En, i18n.ErrUnknownLang, v))
			return i18n.En, nil, false, exitUsage
		}
		return l, positional, help, exitOK
	}
	return i18n.En, positional, help, exitOK
}

// dispatchCommand разбирает аргументы команды (флаги допускаются до и
// после позиционных аргументов, «--» завершает флаги), обрабатывает
// -h/--help, контролирует число позиционных аргументов и вызывает
// обработчик команды.
func dispatchCommand(spec commandSpec, args []string, lang i18n.Language, stdout, stderr io.Writer) int {
	defs := append(append([]flagDef{}, spec.defs...), flagDef{name: "h"}, flagDef{name: "help"})
	flags, positional, ferr := parseArgs(args, defs, false)
	if ferr != nil {
		fmt.Fprintln(stderr, flagError(lang, ferr))
		printUsageHint(stderr, lang, spec.cmd)
		return exitUsage
	}
	if flags.bool("h") || flags.bool("help") {
		printCommandHelp(stdout, lang, spec.cmd)
		return exitOK
	}
	if len(positional) < spec.minArgs {
		fmt.Fprintln(stderr, i18n.Message(lang, spec.missing))
		printUsageHint(stderr, lang, spec.cmd)
		return exitUsage
	}
	if spec.maxArgs >= 0 && len(positional) > spec.maxArgs {
		fmt.Fprintln(stderr, i18n.Message(lang, i18n.ErrUnexpectedArg, positional[spec.maxArgs]))
		printUsageHint(stderr, lang, spec.cmd)
		return exitUsage
	}
	return spec.run(positional, flags, lang, stdout, stderr)
}

// printFail выводит строку сбоя с префиксом FAIL:.
func printFail(w io.Writer, msg string) {
	fmt.Fprintln(w, "FAIL: "+msg)
}
