package cli

import (
	"fmt"
	"io"

	"github.com/billydos/pointsman/internal/i18n"
)

// helpOne — команда help: справка по команде либо общий экран.
func helpOne(positional []string, _ parsedFlags, lang i18n.Language, stdout, stderr io.Writer) int {
	if len(positional) == 0 {
		printHelp(stdout, lang)
		return exitOK
	}
	cmd := positional[0]
	if _, ok := commandRegistry()[cmd]; !ok {
		fmt.Fprintln(stderr, i18n.Message(lang, i18n.ErrUnknownCommand, cmd))
		fmt.Fprintln(stderr, i18n.Message(lang, i18n.HintHelp))
		return exitUsage
	}
	printCommandHelp(stdout, lang, cmd)
	return exitOK
}

// printHelp — общий экран справки: описание, команды, глобальные флаги.
func printHelp(w io.Writer, lang i18n.Language) {
	fmt.Fprintf(w, "%s\n\n", i18n.Message(lang, i18n.MsgToolSummary))
	fmt.Fprintf(w, "%s: pointsman [-lang en|ru|de] <command> [arguments]\n\n", i18n.Message(lang, i18n.LblUsage))
	fmt.Fprintf(w, "%s:\n", i18n.Message(lang, i18n.LblCommands))
	rows := make([][2]string, 0, len(commandOrder))
	width := 0
	for _, cmd := range commandOrder {
		usage, desc, _, _ := commandInfo(lang, cmd)
		rows = append(rows, [2]string{usage, desc})
		if len(usage) > width {
			width = len(usage)
		}
	}
	for _, r := range rows {
		fmt.Fprintf(w, "  %-*s    %s\n", width, r[0], r[1])
	}
	fmt.Fprintf(w, "\n%s:\n", i18n.Message(lang, i18n.LblFlags))
	fmt.Fprintf(w, "  -%-6s %s\n", globalFlagLang, i18n.Message(lang, i18n.FlagLang))
}

// printCommandHelp — справка по одной команде: строка использования,
// описание и флаги команды.
func printCommandHelp(w io.Writer, lang i18n.Language, cmd string) {
	usage, desc, flags, _ := commandInfo(lang, cmd)
	fmt.Fprintf(w, "%s: pointsman %s\n\n", i18n.Message(lang, i18n.LblUsage), usage)
	fmt.Fprintf(w, "%s\n", desc)
	if len(flags) > 0 {
		fmt.Fprintf(w, "\n%s:\n", i18n.Message(lang, i18n.LblFlags))
		for _, f := range flags {
			fmt.Fprintf(w, "  -%s    %s\n", f[0], f[1])
		}
	}
}

// printUsageHint выводит строку использования команды после ошибки.
func printUsageHint(stderr io.Writer, lang i18n.Language, cmd string) {
	if spec, ok := commandRegistry()[cmd]; ok {
		fmt.Fprintln(stderr, usageLine(lang, spec.usage))
	}
}

// commandInfo — метаданные команды для справки: строка использования
// (из реестра), описание и флаги (имя, сообщение). Последнее значение
// false — команда неизвестна.
func commandInfo(lang i18n.Language, cmd string) (usage, desc string, flags [][2]string, ok bool) {
	spec, known := commandRegistry()[cmd]
	if !known {
		return "", "", nil, false
	}
	usage = i18n.Message(lang, spec.usage)
	switch cmd {
	case "decode":
		return usage, i18n.Message(lang, i18n.CmdDecodeDesc),
			[][2]string{
				{"o", i18n.Message(lang, i18n.FlagOutput)},
				{"f", i18n.Message(lang, i18n.FlagForce)},
			}, true
	case "batch":
		return usage, i18n.Message(lang, i18n.CmdBatchDesc),
			[][2]string{
				{"o", i18n.Message(lang, i18n.FlagOutDir)},
				{"f", i18n.Message(lang, i18n.FlagForce)},
			}, true
	case "info":
		return usage, i18n.Message(lang, i18n.CmdInfoDesc), nil, true
	case "version":
		return usage, i18n.Message(lang, i18n.CmdVersionDesc), nil, true
	case "help":
		return usage, i18n.Message(lang, i18n.CmdHelpDesc), nil, true
	}
	return "", "", nil, false
}

// usageLine — строка использования команды для сообщений об ошибке.
func usageLine(lang i18n.Language, usageID string) string {
	return fmt.Sprintf("%s: pointsman %s", i18n.Message(lang, i18n.LblUsage), i18n.Message(lang, usageID))
}
