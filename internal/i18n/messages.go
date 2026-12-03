package i18n

import (
	"fmt"
	"maps"
	"slices"
)

// Каталог сообщений CLI. Ключ — стабильный MsgID (константы ниже);
// значение — формат fmt с позиционными аргументами. Канонический язык —
// en: его форматы обязательны для всех MsgID (полнота закреплена
// тестом), ru и de — полные локали.

// MsgID: общие строки.
const (
	MsgToolSummary  = "tool_summary"  // однострочное описание утилиты
	MsgVersionLine  = "version_line"  // строка версии: версия, ревизия
	MsgRevisionLine = "revision_line" // строка ревизии без версии (локальная сборка)
)

// MsgID: метки вывода справки и команды info.
const (
	LblUsage    = "lbl_usage"    // заголовок строки использования
	LblCommands = "lbl_commands" // заголовок списка команд
	LblFlags    = "lbl_flags"    // заголовок списка флагов
	LblFile     = "lbl_file"     // метка «файл»
	LblFormat   = "lbl_format"   // метка «формат»
	LblMode     = "lbl_mode"     // метка «режим»
	LblSrcLen   = "lbl_srclen"   // метка «длина исходника»
	LblResult   = "lbl_result"   // метка «результат»
)

// MsgID: значения формата входного файла для info.
const (
	ValFormatCfil = "val_format_cfil"
	ValFormatRaw  = "val_format_raw"
)

// MsgID: команды — строка использования и описание.
const (
	CmdDecodeDesc   = "cmd_decode_desc"
	CmdDecodeUsage  = "cmd_decode_usage"
	CmdBatchDesc    = "cmd_batch_desc"
	CmdBatchUsage   = "cmd_batch_usage"
	CmdInfoDesc     = "cmd_info_desc"
	CmdInfoUsage    = "cmd_info_usage"
	CmdVersionDesc  = "cmd_version_desc"
	CmdVersionUsage = "cmd_version_usage"
	CmdHelpDesc     = "cmd_help_desc"
	CmdHelpUsage    = "cmd_help_usage"
)

// MsgID: описания флагов.
const (
	FlagLang   = "flag_lang"
	FlagOutput = "flag_output"
	FlagOutDir = "flag_out_dir"
	FlagForce  = "flag_force"
)

// MsgID: ошибки CLI и декодирования.
const (
	ErrInputRequired     = "err_input_required"
	ErrPathRequired      = "err_path_required"
	ErrInputIsDir        = "err_input_is_dir"
	ErrOutputEqualsInput = "err_output_equals_input"
	ErrOutputExists      = "err_output_exists"
	ErrReadInput         = "err_read_input"
	ErrWriteOutput       = "err_write_output"
	ErrUnknownCommand    = "err_unknown_command"
	ErrUnknownFlag       = "err_unknown_flag"
	ErrFlagValue         = "err_flag_value"
	ErrFlagBoolValue     = "err_flag_bool_value"
	ErrUnexpectedArg     = "err_unexpected_arg"
	ErrUnknownLang       = "err_unknown_lang"
	ErrNoFiles           = "err_no_files"
	ErrShort             = "err_short"
	ErrUnwrap            = "err_unwrap"
	ErrUnsupportedMode   = "err_unsupported_mode"
	ErrDecodeFailed      = "err_decode_failed"
	HintHelp             = "hint_help"
)

// MsgID: статусные строки.
const (
	MsgDecoded      = "msg_decoded"
	MsgSkipped      = "msg_skipped"
	MsgBatchSummary = "msg_batch_summary"
	InfoResultOK    = "info_result_ok"
	InfoResultFail  = "info_result_fail"
)

// Message — текст сообщения по языку: запрошенный язык → en (fallback) →
// сам MsgID. Аргументы args подставляются в формат через fmt.
func Message(l Language, id string, args ...any) string {
	if !l.IsValid() {
		l = En
	}
	if l != En {
		if f, ok := messageFormats[l][id]; ok && f != "" {
			return sprintf(f, args)
		}
	}
	if f, ok := messageFormatsEn[id]; ok && f != "" {
		return sprintf(f, args)
	}
	return id
}

// sprintf подставляет аргументы в формат, если они заданы.
func sprintf(f string, args []any) string {
	if len(args) == 0 {
		return f
	}
	return fmt.Sprintf(f, args...)
}

// HasMessage сообщает, есть ли формат у MsgID в языке; для тестов
// полноты бандлов, без fallback.
func HasMessage(l Language, id string) bool {
	f, ok := messageFormats[l][id]
	return ok && f != ""
}

// MessageIDs перечисляет все MsgID канонического каталога; для тестов
// полноты.
func MessageIDs() []string {
	return slices.Sorted(maps.Keys(messageFormatsEn))
}
