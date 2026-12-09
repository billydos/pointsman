<div align="center">

[English](CHANGELOG.md) | Deutsch | [Русский](CHANGELOG.ru.md)

</div>

# Changelog

## v0.3.0

Änderungen von v0.2.0 (Commit `7636443`, 2026-11-30) bis Commit `277ab62` (2026-12-04).

### Hinzugefügt

- Dekoder: unterstützt jetzt den einzelnen Container mit Versions-DWORD 2 (`internal/gse/gse.go`). Trainz: A New Era mit trainz-build 3.9–4.5, TRS19 mit trainz-build 4.6–5.0 sowie TRS22 / Trainz Plus mit trainz-build 5.1 und neuer schreiben diesen Container. Die Container der Versionen 1 und 2 unterscheiden sich nur im Versionsfeld. Der XOR32-Schlüssel, die Modi und die Längentabellen haben sich nicht geändert, daher dekodiert der bisherige Code das payload.
- Regression: `TestDecodeFileMagicless` prüft einzelne Container beider Versionen (1 und 2) bytengleich gegen die Referenz.

### Dokumentation und Sonstiges

- Spezifikation und README (en/ru/de): geben jetzt an, dass Trainz: A New Era und neuere Spiele Version 2 schreiben. Eine statische Analyse von `TANE.exe`, `TRS19.exe` und `TRS22.exe` bestätigt das. Allerdings wurden Dateien von A New Era selbst im Korpus nicht dekodiert. Die Dokumente präzisieren außerdem die trainz-build-Bereiche und die Namen TRS2006 und TS12 und vermerken das Fehlen von `CFIL` in den neuen Executables.

## v0.2.0

Änderungen von v0.1.0 (Commit `9866347`, 2026-11-29) bis Commit `7636443` (2026-11-30).

### Hinzugefügt

- Dekoder: unterstützt jetzt das Tokenformat der Fenster 1–2 mit Levels 1–6, also die Modi `0x11`–`0x16` / `0x21`–`0x26` (`internal/gse/tok.go`). Der Datenstrom in diesem Format besteht aus Flagwörtern mit 16-Bit-dist/len-Paaren und Raw-Läufen. TrainzUtil erzeugt diese Modi nicht, daher beruht die Unterstützung auf der Disassemblierung des Dekompressors `0x7150`.
- Dekoder: die Huffman-Parametertabelle erhält die Fenster-0-Zeile mit den Parametern shift=8, distbits=4, m2size=16. Der Kompressor erzeugt diesen Modus nicht, der Spiel-Dekoder unterstützt ihn aber.
- Regression: das Korpus erhält die Proben `lvltest_L2/L3/L5/L8.gse`, die bytengleich mit der gemeinsamen Referenz `lvltest.gs` verglichen werden. Die Proben decken die Token-Modi `0x12`/`0x13`/`0x25` und Huffman `0x28` mit per Frida-Substitution erzwungenen Levels ab. Der Test auf einen nicht unterstützten Modus ist auf `0x31` (Fenster 3) umgestellt, da `0x11` inzwischen unterstützt wird.

### Geändert

- CLI: die Modus-Zeichenfolgen in der Statuszeile und in der `info`-Ausgabe haben sich geändert. Die Zeichenfolge für den Huffman-Modus wechselt von „entropy ent=2 lvl=9 shift=14“ zu „huffman win=2 lvl=9 shift=14“. Die Änderung der Zeichenfolge spiegelt die Umbenennung des oberen Halbbytes von `mode` von entropy in Fenster (`window`). Für Fenster 1–2 mit Levels 1–6 ist die Zeichenfolge „tok win=1 lvl=2 distbits=12“ neu.

### Dokumentation und Sonstiges

- Spezifikation `docs/{en,ru,de}/GSE_FORMAT_SPEC.md`: die Modustabelle deckt jetzt alle vier Familien ab. Der neue Abschnitt 5.2 beschreibt das Tokenformat. Das obere Halbbyte von `mode` ist von entropy in `window` umbenannt. README, FAQ und QA sind synchron aktualisiert.
- README (en/ru/de): erklärt den Namen Pointsman jetzt korrekt.
- CI: die Release-Prüfsummen sind jetzt in einer einzigen `checksums.txt` zusammengefasst. Der Job `assets` lädt die Artefakte des Matrix-Builds herunter und hängt die Binaries zusammen mit den Prüfsummen mit einem einzigen Upload an das Release an.

## v0.1.0

Änderungen bis Commit `04878a3` (2026-11-29).

### Hinzugefügt

- Dekoder: dekodiert Trainz-`.gse`-Skripte vollständig offline zurück in `.gs`-Quelltexte. Er unterstützt den CFIL-Container in beiden Formen (mit und ohne Magic), XOR32, LZ mit Flagwörtern und LZ + adaptives FGK-Huffman. Das Format wurde per Reverse Engineering aus `Kernel_7c.dll` gewonnen. Die Spezifikation steht in `docs/en/GSE_FORMAT_SPEC.md`.
- CLI: umfasst die Befehle `decode`, `batch`, `info`, `version` und `help`. Die Befehle schreiben das Ergebnis in eine Datei. Standardmäßig trägt der Eingabename die Suffix `.gs` (`foo.gse` → `foo.gs`). Das Flag `-o` legt einen exakten Namen oder ein Verzeichnis fest. Die Befehle erlauben Flags vor und nach positionsabhängigen Argumenten, und `--` beendet die Flags. Statuszeilen gehen nach stderr. Der Befehl endet mit Exit-Code 0, 1 oder 2.
- Lokalisierung: stellt CLI-Meldungen auf en, ru und de bereit, standardmäßig auf en. Das Flag `-lang` oder die Umgebungsvariable `POINTSMAN_LANG` legt die Sprache fest.
- Regression: das Repository enthält das synthetische Korpus `testdata/` und die zugehörigen Korpus-Tests. Das Korpus besteht aus 6 großen Paaren mit bytengleichem Vergleich und 28 Proben der Modi 06/00. Der Test `go test ./...` läuft ohne externe Verzeichnisse.
- Dokumentation: stellt Formatspezifikation, QA und FAQ in drei Sprachen in `docs/{en,ru,de}` bereit. Das README existiert in drei Sprachversionen: en, ru und de.
- Lizenz: das Projekt wird unter der MIT-Lizenz verbreitet (`LICENSE`).
- CI: GitHub Actions führt `gofmt` und `go vet`, Build und Tests auf ubuntu und windows aus.
