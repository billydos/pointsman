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

// batchOne — команда batch: массовое декодирование .gse по путям;
// каталоги обходятся рекурсивно, файлы-аргументы берутся как есть.
func batchOne(positional []string, flags parsedFlags, lang i18n.Language, _ io.Writer, stderr io.Writer) int {
	files, code := collectInputs(positional, lang, stderr)
	if code != exitOK {
		return code
	}
	if len(files) == 0 {
		fmt.Fprintln(stderr, i18n.Message(lang, i18n.ErrNoFiles, positional[0]))
		return exitFail
	}
	outDir, _ := flags.value("o")
	if outDir != "" {
		if err := os.MkdirAll(outDir, 0o755); err != nil {
			printFail(stderr, i18n.Message(lang, i18n.ErrWriteOutput, outDir, err))
			return exitFail
		}
	}
	force := flags.bool("f")
	decoded, failed, skipped := 0, 0, 0
	for _, f := range files {
		outPath := defaultOutput(f)
		if outDir != "" {
			outPath = filepath.Join(outDir, filepath.Base(outPath))
		} else if outPath == f {
			printFail(stderr, i18n.Message(lang, i18n.ErrOutputEqualsInput))
			failed++
			continue
		}
		if !force {
			if _, err := os.Stat(outPath); err == nil {
				fmt.Fprintln(stderr, i18n.Message(lang, i18n.MsgSkipped, outPath))
				skipped++
				continue
			}
		}
		res, derr := gse.DecodeFile(f)
		if derr != nil {
			printFail(stderr, failReason(lang, f, derr))
			failed++
			continue
		}
		if err := writeResult(outPath, res.Data, force); err != nil {
			if errors.Is(err, errExists) {
				fmt.Fprintln(stderr, i18n.Message(lang, i18n.MsgSkipped, outPath))
				skipped++
			} else {
				printFail(stderr, i18n.Message(lang, i18n.ErrWriteOutput, outPath, err))
				failed++
			}
			continue
		}
		fmt.Fprintln(stderr, i18n.Message(lang, i18n.MsgDecoded, res.Info, len(res.Data), outPath))
		decoded++
	}
	fmt.Fprintln(stderr, i18n.Message(lang, i18n.MsgBatchSummary, decoded, failed, skipped))
	if failed > 0 {
		return exitFail
	}
	return exitOK
}

// collectInputs раскрывает аргументы batch: каталоги обходятся
// рекурсивно и отдают все .gse; файлы берутся как есть.
func collectInputs(args []string, lang i18n.Language, stderr io.Writer) ([]string, int) {
	var files []string
	for _, a := range args {
		fi, err := os.Stat(a)
		if err != nil {
			printFail(stderr, i18n.Message(lang, i18n.ErrReadInput, a, err))
			return nil, exitFail
		}
		if !fi.IsDir() {
			files = append(files, a)
			continue
		}
		err = filepath.WalkDir(a, func(path string, d fs.DirEntry, err error) error {
			if err != nil {
				return err
			}
			if d.IsDir() || !strings.EqualFold(filepath.Ext(path), ".gse") {
				return nil
			}
			files = append(files, path)
			return nil
		})
		if err != nil {
			printFail(stderr, i18n.Message(lang, i18n.ErrReadInput, a, err))
			return nil, exitFail
		}
	}
	return files, exitOK
}
