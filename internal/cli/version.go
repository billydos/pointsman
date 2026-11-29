package cli

import (
	"fmt"
	"io"
	"runtime/debug"

	"github.com/billydos/pointsman/internal/i18n"
)

// versionOne — команда version: версия и ревизия сборки.
func versionOne(_ []string, _ parsedFlags, lang i18n.Language, stdout, _ io.Writer) int {
	fmt.Fprintln(stdout, i18n.Message(lang, i18n.MsgVersionLine, Version, revision()))
	return exitOK
}

// revision — короткая ревизия VCS из отладочной информации сборки;
// суффикс «*» — незафиксированные изменения в рабочем каталоге.
func revision() string {
	info, ok := debug.ReadBuildInfo()
	if !ok {
		return "unknown"
	}
	rev, dirty := "dev", false
	for _, s := range info.Settings {
		switch s.Key {
		case "vcs.revision":
			rev = s.Value
			if len(rev) > 7 {
				rev = rev[:7]
			}
		case "vcs.modified":
			dirty = s.Value == "true"
		}
	}
	if dirty {
		rev += "*"
	}
	return rev
}
