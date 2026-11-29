// Command pointsman декодирует скрипты Trainz `.gse` в исходники `.gs`.
// Декодированный текст пишется в файл (по умолчанию — имя входа с .gs),
// статус — в stderr. Сообщения: en (по умолчанию), ru, de; справка —
// `pointsman help`.
package main

import (
	"os"

	"github.com/billydos/pointsman/internal/cli"
)

func main() {
	os.Exit(cli.Run(os.Args[1:], os.Stdout, os.Stderr))
}
