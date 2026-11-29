package cli

import (
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"strings"

	"github.com/billydos/pointsman/internal/gse"
	"github.com/billydos/pointsman/internal/i18n"
)

// decodeOne — команда decode: декодирование одного файла в .gs.
func decodeOne(positional []string, flags parsedFlags, lang i18n.Language, _ io.Writer, stderr io.Writer) int {
	in := positional[0]
	if isDir(in) {
		fmt.Fprintln(stderr, i18n.Message(lang, i18n.ErrInputIsDir, in))
		return exitUsage
	}
	res, derr := gse.DecodeFile(in)
	if derr != nil {
		printFail(stderr, failReason(lang, in, derr))
		return exitFail
	}
	outPath, _ := flags.value("o") // пустой -o — имя по умолчанию ниже
	switch {
	case outPath == "":
		outPath = defaultOutput(in)
		if outPath == in {
			fmt.Fprintln(stderr, i18n.Message(lang, i18n.ErrOutputEqualsInput))
			return exitUsage
		}
	case isDir(outPath):
		outPath = filepath.Join(outPath, filepath.Base(defaultOutput(in)))
	}
	if err := writeResult(outPath, res.Data, flags.bool("f")); err != nil {
		if errors.Is(err, errExists) {
			fmt.Fprintln(stderr, i18n.Message(lang, i18n.ErrOutputExists, outPath))
		} else {
			fmt.Fprintln(stderr, i18n.Message(lang, i18n.ErrWriteOutput, outPath, err))
		}
		return exitFail
	}
	fmt.Fprintln(stderr, i18n.Message(lang, i18n.MsgDecoded, res.Info, len(res.Data), outPath))
	return exitOK
}

// errExists — маркер отказа перезаписи существующего результата.
var errExists = errors.New("output exists")

// writeResult записывает декодированные данные; существующий файл без
// force не перезаписывается (errExists), ошибка записи возвращается
// как есть.
func writeResult(path string, data []byte, force bool) error {
	if !force {
		if _, err := os.Stat(path); err == nil {
			return errExists
		}
	}
	return os.WriteFile(path, data, 0o644)
}

// defaultOutput — имя результата по умолчанию: вход без расширения
// с суффиксом .gs (foo.gse → foo.gs, b7.stream → b7.gs).
func defaultOutput(in string) string {
	return strings.TrimSuffix(in, filepath.Ext(in)) + ".gs"
}

// isDir сообщает, существует ли путь и является ли каталогом.
func isDir(path string) bool {
	fi, err := os.Stat(path)
	return err == nil && fi.IsDir()
}

// failReason — локализованное описание ошибки декодирования; неожиданные
// ошибки без MsgID отдаются сырым текстом — осознанно.
func failReason(lang i18n.Language, path string, err error) string {
	var unsupported *gse.UnsupportedModeError
	var decodeErr *gse.DecodeError
	var pathErr *fs.PathError
	switch {
	case errors.As(err, &pathErr):
		return i18n.Message(lang, i18n.ErrReadInput, path, pathErr.Err)
	case errors.Is(err, gse.ErrShort):
		return i18n.Message(lang, i18n.ErrShort)
	case errors.Is(err, gse.ErrUnwrap):
		return i18n.Message(lang, i18n.ErrUnwrap)
	case errors.As(err, &unsupported):
		return i18n.Message(lang, i18n.ErrUnsupportedMode, unsupported.Mode)
	case errors.As(err, &decodeErr):
		return i18n.Message(lang, i18n.ErrDecodeFailed, decodeErr.Info)
	default:
		return err.Error()
	}
}
