package cli

import (
	"fmt"
	"io"

	"github.com/billydos/pointsman/internal/gse"
	"github.com/billydos/pointsman/internal/i18n"
)

// infoOne — команда info: формат, режим и результат декодирования без
// записи файла; вывод — в stdout.
func infoOne(positional []string, _ parsedFlags, lang i18n.Language, stdout, stderr io.Writer) int {
	in := positional[0]
	if isDir(in) {
		fmt.Fprintln(stderr, i18n.Message(lang, i18n.ErrInputIsDir, in))
		return exitUsage
	}
	res, derr := gse.DecodeFile(in)
	format := res.Format
	switch format {
	case gse.FormatCFIL:
		format = i18n.Message(lang, i18n.ValFormatCfil)
	case gse.FormatRaw:
		format = i18n.Message(lang, i18n.ValFormatRaw)
	case "":
		format = "-"
	}
	mode := res.Info
	if mode == "" {
		mode = "-"
	}
	result := i18n.Message(lang, i18n.InfoResultOK, len(res.Data))
	if derr != nil {
		result = i18n.Message(lang, i18n.InfoResultFail, failReason(lang, in, derr))
	}
	fmt.Fprintf(stdout, "%s:\t%s\n%s:\t%s\n%s:\t%s\n%s:\t%d\n%s:\t%s\n",
		i18n.Message(lang, i18n.LblFile), in,
		i18n.Message(lang, i18n.LblFormat), format,
		i18n.Message(lang, i18n.LblMode), mode,
		i18n.Message(lang, i18n.LblSrcLen), res.SrcLen,
		i18n.Message(lang, i18n.LblResult), result)
	if derr != nil {
		return exitFail
	}
	return exitOK
}
