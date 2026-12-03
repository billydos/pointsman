package i18n

// messageFormatsRu — полная локаль ru; полнота против en закреплена
// тестом.

var messageFormatsRu = map[string]string{
	MsgToolSummary:  "pointsman — офлайн-декодер скриптов Trainz .gse в исходники .gs",
	MsgVersionLine:  "pointsman %s (%s)",
	MsgRevisionLine: "pointsman %s",

	LblUsage:    "использование",
	LblCommands: "команды",
	LblFlags:    "флаги",
	LblFile:     "файл",
	LblFormat:   "формат",
	LblMode:     "режим",
	LblSrcLen:   "длина исходника",
	LblResult:   "результат",

	ValFormatCfil: "контейнер CFIL + XOR32",
	ValFormatRaw:  "сырой поток (.gs/блоб CDP)",

	CmdDecodeDesc:   "декодировать файл в исходник .gs",
	CmdDecodeUsage:  "decode <вход> [-o результат] [-f]",
	CmdBatchDesc:    "декодировать все .gse по путям (каталоги обходятся рекурсивно)",
	CmdBatchUsage:   "batch <путь>... [-o каталог] [-f]",
	CmdInfoDesc:     "показать формат и режим файла без записи результата",
	CmdInfoUsage:    "info <вход>",
	CmdVersionDesc:  "показать версию и ревизию",
	CmdVersionUsage: "version",
	CmdHelpDesc:     "показать справку по команде или всем командам",
	CmdHelpUsage:    "help [команда]",

	FlagLang:   "язык сообщений: en, ru, de (по умолчанию en; переменная POINTSMAN_LANG)",
	FlagOutput: "файл или каталог результата (по умолчанию: вход с .gs)",
	FlagOutDir: "каталог всех результатов (по умолчанию: рядом с каждым входом)",
	FlagForce:  "перезаписать существующий результат",

	ErrInputRequired:     "нужен входной файл",
	ErrPathRequired:      "нужен хотя бы один путь",
	ErrInputIsDir:        "%s — каталог; используйте batch",
	ErrOutputEqualsInput: "результат совпадает со входом; нужен -o",
	ErrOutputExists:      "%s существует; для перезаписи нужен -f",
	ErrReadInput:         "не читается %s: %v",
	ErrWriteOutput:       "не пишется %s: %v",
	ErrUnknownCommand:    "неизвестная команда %s",
	ErrUnknownFlag:       "неизвестный флаг %s",
	ErrFlagValue:         "флагу %s нужно значение",
	ErrFlagBoolValue:     "булев флаг %s не принимает значение",
	ErrUnexpectedArg:     "лишний аргумент %s",
	ErrUnknownLang:       "неизвестный язык %s (en, ru, de)",
	ErrNoFiles:           "нет файлов .gse в %s",
	ErrShort:             "слишком короткий поток",
	ErrUnwrap:            "не удалось развернуть CFIL",
	ErrUnsupportedMode:   "неподдержанный режим %#04x",
	ErrDecodeFailed:      "сбой декодирования: %s",
	HintHelp:             "справка: pointsman help",

	MsgDecoded:      "OK [%s]: %d Б → %s",
	MsgSkipped:      "ПРОПУСК %s",
	MsgBatchSummary: "декодировано %d, сбоев %d, пропущено %d",
	InfoResultOK:    "OK, %d Б",
	InfoResultFail:  "FAIL: %s",
}
