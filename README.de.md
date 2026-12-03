<div align="center">

[![CI](https://github.com/billydos/pointsman/actions/workflows/ci.yml/badge.svg)](https://github.com/billydos/pointsman/actions/workflows/ci.yml)
[![Release](https://img.shields.io/github/v/release/billydos/pointsman)](https://github.com/billydos/pointsman/releases/latest)

[English](README.md) | Deutsch | [Русский](README.ru.md)

</div>

# Pointsman

Offline-Dekoder für Trainz-`.gse`-Skripte (GameScript Encrypted) zurück in
`.gs`-Quelltexte. Unterstützte Spiele: TRS2006 … TS12 SP1 (trainz-build
2.5–3.7) sowie die neueren Spiele, die einzelne Container mit Version 2
schreiben: Trainz: A New Era (3.9–4.5), TRS19 (4.6–5.0) und TRS22 /
Trainz Plus (5.1+). Eine Trainz-Installation wird nicht benötigt: der
Dekoder arbeitet vollständig offline.

Der Name ist das englische Wort für einen Weichensteller: der adaptive
Huffman-Dekoder geht den Binärbaum Bit für Bit entlang und stellt bei
jedem Bit die Weiche, und nach jedem Symbol ordnet der Baum seine Knoten
selbst um.

## Kompressionsmodi

| Modus | Datenstrom | Unterstützung |
|---|---|---|
| `0x00` | ohne Kompression | 100% |
| `0x01`–`0x06` | LZ mit Flag-Wörtern (Fenster 0) | 100% |
| `0x11`–`0x16`, `0x21`–`0x26` | 16-Bit-dist/len-Token (Fenster 1–2, Levels 1–6) | 100% |
| `0x18`/`0x19`, `0x28`/`0x29` | LZ + adaptives FGK-Huffman (Fenster 1–2, Levels 7–9) | 100% |

Beide Speicherformen werden akzeptiert: `.gse` (ein CFIL-Container mit
Blöcken oder ein einzelner Container mit Version 1 oder 2, plus XOR32)
und ein roher `.gs`/CDP-Blob (`[srclen][mode][stream]`, automatische
Erkennung).

## Das Format auf einen Blick

```mermaid
flowchart LR
    A[".gse"] --> B["CFIL- oder Einzelcontainer<br/>Version · QWORD len · payload"]
    B --> D["XOR32<br/>mit festem Schlüssel"]
    D --> E["srclen · mode · Datenstrom"]
    E --> F{"mode"}
    F -->|"06"| G["LZ mit Flagwörtern"]
    F -->|"19/29"| H["LZ + FGK adaptives Huffman<br/>2 Modelle, LSB-first-Bits"]
    F -->|"00"| I["keine Dekompression"]
    G --> J[".gs"]
    H --> J
    I --> J
```

Die Versionserhöhung betrifft nur den Container: Trainz: A New Era und
neuer schreiben Version 2, während KEY32, die Modi und die Längentabellen
unverändert bleiben (Spezifikation §2.1).

Die Details stehen in [docs/de/GSE_FORMAT_SPEC.md](docs/de/GSE_FORMAT_SPEC.md).

## Build

Go 1.26+, nur Standardbibliothek:

```
go build -o bin\pointsman.exe .\cmd\pointsman    # Windows
go build -o bin/pointsman ./cmd/pointsman        # Linux / macOS
```

## Verwendung

```
pointsman [-lang en|ru|de] <Befehl> [Argumente]
```

Beispiele:

```console
$ pointsman decode probe.gse
OK [huffman win=2 lvl=9 shift=14]: 48216 B → probe.gs

$ # exakter Ausgabename; -f überschreibt eine vorhandene Datei
$ pointsman decode probe.gse -o out/probe.gs -f

$ # jede .gse im Verzeichnis, rekursiv
$ pointsman batch C:\games\trainz\scripts -o decoded

$ pointsman info probe.gse
Datei:          probe.gse
Format:         CFIL-Container + XOR32
Modus:          huffman win=2 lvl=9 shift=14
Quelltextlänge: 48216
Ergebnis:       OK, 48216 B

$ # Sprache der Meldungen: en, ru, de
$ pointsman -lang ru info probe.gse
```

Vertrag:

- der dekodierte Text wird in eine Datei geschrieben: standardmäßig der
  Eingabepfad mit dem Suffix `.gs` (`foo.gse` → `foo.gs`); `-o` legt
  einen exakten Namen oder ein Verzeichnis fest; eine bestehende Ausgabe
  wird ohne `-f` nicht überschrieben;
- Flags des Befehls sind vor und nach positionsabhängigen Argumenten
  erlaubt; `--` beendet die Flags; das globale `-lang` steht vor dem
  Befehlsnamen;
- Statuszeilen (`OK [Modus]: N B → Pfad`, Batch-Zusammenfassungen,
  `FAIL: Grund`) gehen nach stderr; stdout bleibt sauber, außer bei der
  Textausgabe von `info`, `version` und `help`;
- Exit-Codes: 0 — Erfolg, 1 — Dekodierfehler, 2 — Verwendungsfehler;
- Sprache der Meldungen: en standardmäßig, `-lang` oder die
  Umgebungsvariable `POINTSMAN_LANG`.

Vollständige Hilfe: `pointsman help`; je Befehl: `pointsman help decode`.

## Verifizierung

Der Dekoder ist gegen das Korpus verifiziert (siehe
[docs/de/QA.md](docs/de/QA.md)): bytengleiche Übereinstimmung
mit den .gs-Quellen der synthetischen Dateien, Abdeckung aller Modusfamilien
(`0x00`, `0x0x`, `0x1x`, `0x2x`) und beider Containerformen (CFIL und
Einzelcontainer, Versionen 1 und 2) sowie Lastläufe — ohne Fehlschläge.
Die Regression läuft mit `go test ./...` — das Korpus liegt im Repository.

Das Format wurde per Reverse Engineering aus `Kernel_7c.dll` gewonnen;
die vollständige Spezifikation steht in
[docs/de/GSE_FORMAT_SPEC.md](docs/de/GSE_FORMAT_SPEC.md).

## Repository-Struktur

| Pfad | Inhalt |
|---|---|
| `cmd/pointsman/` | CLI-Einstiegspunkt |
| `internal/cli/` | Befehle: decode, batch, info, version, help |
| `internal/i18n/` | Meldungen: en (kanonisch), ru, de |
| `internal/gse/` | Dekoder: CFIL- und Einzelcontainer, XOR32, LZ-06, FGK-Huffman |
| `testdata/` | Regressionskorpus: Synthetik und Modus-Proben |
| `docs/` | Formatspezifikation, QA, FAQ, Übersicht |

| Dokument | Inhalt |
|---|---|
| [docs/de/GSE_FORMAT_SPEC.md](docs/de/GSE_FORMAT_SPEC.md) | vollständige Formatspezifikation |
| [docs/de/QA.md](docs/de/QA.md) | Regressionskorpus, Verifizierung, Testpaar-Generierung, Umgebungsregeln |
| [docs/de/FAQ.md](docs/de/FAQ.md) | Notizen zum Reverse Engineering |

## Lizenz

Verbreitet unter der MIT-Lizenz — siehe [LICENSE](LICENSE).
