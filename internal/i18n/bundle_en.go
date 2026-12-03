package i18n

// messageFormatsEn — канонический каталог (en): полнота обязательна для
// всех MsgID и закреплена тестом; прочие локали сверяются с ним.

var messageFormatsEn = map[string]string{
	MsgToolSummary:  "pointsman — offline decoder of Trainz .gse scripts to .gs sources",
	MsgVersionLine:  "pointsman %s (%s)",
	MsgRevisionLine: "pointsman %s",

	LblUsage:    "usage",
	LblCommands: "commands",
	LblFlags:    "flags",
	LblFile:     "file",
	LblFormat:   "format",
	LblMode:     "mode",
	LblSrcLen:   "source length",
	LblResult:   "result",

	ValFormatCfil: "CFIL container + XOR32",
	ValFormatRaw:  "raw stream (.gs/CDP blob)",

	CmdDecodeDesc:   "decode a file to a .gs source file",
	CmdDecodeUsage:  "decode <input> [-o output] [-f]",
	CmdBatchDesc:    "decode every .gse under the paths (directories are walked recursively)",
	CmdBatchUsage:   "batch <path>... [-o dir] [-f]",
	CmdInfoDesc:     "show format and mode of a file without writing output",
	CmdInfoUsage:    "info <input>",
	CmdVersionDesc:  "print version and revision",
	CmdVersionUsage: "version",
	CmdHelpDesc:     "show help for a command or for all commands",
	CmdHelpUsage:    "help [command]",

	FlagLang:   "message language: en, ru, de (default en; env POINTSMAN_LANG)",
	FlagOutput: "output file or directory (default: input with .gs)",
	FlagOutDir: "output directory for all results (default: next to each input)",
	FlagForce:  "overwrite an existing output file",

	ErrInputRequired:     "input file required",
	ErrPathRequired:      "at least one path required",
	ErrInputIsDir:        "%s is a directory; use batch",
	ErrOutputEqualsInput: "output path equals input; use -o",
	ErrOutputExists:      "%s exists; use -f to overwrite",
	ErrReadInput:         "cannot read %s: %v",
	ErrWriteOutput:       "cannot write %s: %v",
	ErrUnknownCommand:    "unknown command %s",
	ErrUnknownFlag:       "unknown flag %s",
	ErrFlagValue:         "flag %s requires a value",
	ErrFlagBoolValue:     "boolean flag %s does not take a value",
	ErrUnexpectedArg:     "unexpected argument %s",
	ErrUnknownLang:       "unknown language %s (en, ru, de)",
	ErrNoFiles:           "no .gse files found under %s",
	ErrShort:             "stream too short",
	ErrUnwrap:            "CFIL unwrap failed",
	ErrUnsupportedMode:   "unsupported mode %#04x",
	ErrDecodeFailed:      "decode failed: %s",
	HintHelp:             "run 'pointsman help' for usage",

	MsgDecoded:      "OK [%s]: %d B → %s",
	MsgSkipped:      "SKIP %s",
	MsgBatchSummary: "decoded %d, failed %d, skipped %d",
	InfoResultOK:    "OK, %d B",
	InfoResultFail:  "FAIL: %s",
}
