package cli

import (
	"fmt"
	"io"
	"runtime/debug"

	"github.com/billydos/pointsman/internal/i18n"
)

// versionOne — команда version: версия и ревизия сборки. У локальной
// сборки версии нет, и выводится только ревизия.
func versionOne(_ []string, _ parsedFlags, lang i18n.Language, stdout, _ io.Writer) int {
	rev := revision()
	if Version == "" {
		fmt.Fprintln(stdout, i18n.Message(lang, i18n.MsgRevisionLine, rev))
		return exitOK
	}
	fmt.Fprintln(stdout, i18n.Message(lang, i18n.MsgVersionLine, Version, rev))
	return exitOK
}

// revision — первые 8 символов ревизии VCS из отладочной информации
// сборки; суффикс «*» — незафиксированные изменения в рабочем каталоге.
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
			if len(rev) > 8 {
				rev = rev[:8]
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
