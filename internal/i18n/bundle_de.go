package i18n

// messageFormatsDe — vollständige Locale de; Vollständigkeit gegenüber
// en ist durch den Test gesichert.

var messageFormatsDe = map[string]string{
	MsgToolSummary:  "pointsman — Offline-Dekoder für Trainz-.gse-Skripte in .gs-Quellen",
	MsgVersionLine:  "pointsman %s (%s)",
	MsgRevisionLine: "pointsman %s",

	LblUsage:    "Verwendung",
	LblCommands: "Befehle",
	LblFlags:    "Optionen",
	LblFile:     "Datei",
	LblFormat:   "Format",
	LblMode:     "Modus",
	LblSrcLen:   "Quelltextlänge",
	LblResult:   "Ergebnis",

	ValFormatCfil: "CFIL-Container + XOR32",
	ValFormatRaw:  "Rohdatenstrom (.gs/CDP-Blob)",

	CmdDecodeDesc:   "eine Datei in eine .gs-Quelldatei dekodieren",
	CmdDecodeUsage:  "decode <Eingabe> [-o Ausgabe] [-f]",
	CmdBatchDesc:    "alle .gse unter den Pfaden dekodieren (Verzeichnisse werden rekursiv durchlaufen)",
	CmdBatchUsage:   "batch <Pfad>... [-o Verzeichnis] [-f]",
	CmdInfoDesc:     "Format und Modus einer Datei anzeigen, ohne Ausgabe zu schreiben",
	CmdInfoUsage:    "info <Eingabe>",
	CmdVersionDesc:  "Version und Revision ausgeben",
	CmdVersionUsage: "version",
	CmdHelpDesc:     "Hilfe zu einem Befehl oder zu allen Befehlen anzeigen",
	CmdHelpUsage:    "help [Befehl]",

	FlagLang:   "Sprache der Meldungen: en, ru, de (Standard en; Umgebungsvariable POINTSMAN_LANG)",
	FlagOutput: "Ausgabedatei oder -verzeichnis (Standard: Eingabe mit .gs)",
	FlagOutDir: "Ausgabeverzeichnis für alle Ergebnisse (Standard: neben jeder Eingabe)",
	FlagForce:  "vorhandene Ausgabedatei überschreiben",

	ErrInputRequired:     "Eingabedatei erforderlich",
	ErrPathRequired:      "mindestens ein Pfad erforderlich",
	ErrInputIsDir:        "%s ist ein Verzeichnis; batch verwenden",
	ErrOutputEqualsInput: "Ausgabepfad entspricht der Eingabe; -o angeben",
	ErrOutputExists:      "%s existiert; zum Überschreiben -f angeben",
	ErrReadInput:         "%s ist nicht lesbar: %v",
	ErrWriteOutput:       "%s ist nicht schreibbar: %v",
	ErrUnknownCommand:    "unbekannter Befehl %s",
	ErrUnknownFlag:       "unbekanntes Flag %s",
	ErrFlagValue:         "Flag %s erfordert einen Wert",
	ErrFlagBoolValue:     "boolesches Flag %s nimmt keinen Wert",
	ErrUnexpectedArg:     "unerwartetes Argument %s",
	ErrUnknownLang:       "unbekannte Sprache %s (en, ru, de)",
	ErrNoFiles:           "keine .gse-Dateien unter %s gefunden",
	ErrShort:             "Datenstrom zu kurz",
	ErrUnwrap:            "CFIL konnte nicht entpackt werden",
	ErrUnsupportedMode:   "nicht unterstützter Modus %#04x",
	ErrDecodeFailed:      "Dekodieren fehlgeschlagen: %s",
	HintHelp:             "Hilfe mit 'pointsman help'",

	MsgDecoded:      "OK [%s]: %d B → %s",
	MsgSkipped:      "ÜBERSPRUNGEN %s",
	MsgBatchSummary: "dekodiert %d, fehlgeschlagen %d, übersprungen %d",
	InfoResultOK:    "OK, %d B",
	InfoResultFail:  "FAIL: %s",
}
