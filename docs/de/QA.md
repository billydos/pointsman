# QA: der Regressionskorpus und die Dekoder-Prüfung

Wie der Dekoder nach jeder Änderung geprüft wird. Das Korpus ist
synthetisch und liegt in diesem Repository: `testdata/` — die Go-Tests
lesen es direkt.

## 1. Korpus

| Pfad | Inhalt | Erwartung |
|---|---|---|
| `testdata/bigtest2.gse` + `.gs` | Synthetik, 261 KB, Modus 0x29 | bytengleiche Übereinstimmung |
| `testdata/bigtest3.gse` + `.gs` | Synthetik, 201 KB, Modus 0x29 | bytengleiche Übereinstimmung |
| `testdata/halvfail.gse` + `.gs` | Synthetik, 123 KB, Modus 0x29 | bytengleiche Übereinstimmung |
| `testdata/minifail.gse` + `.gs` | Synthetik, 10 KB | bytengleiche Übereinstimmung |
| `testdata/halvtest.gse` + `.gs` | Synthetik, 150 KB, wiederholungsarmer Text | bytengleiche Übereinstimmung; Halving m1 ×2 |
| `testdata/stress.gse` + `.gs` | Synthetik, 630 KB, eine Mischung aus Wiederholungen und Rauschen | bytengleiche Übereinstimmung; **Halving m1 ×8, m2 ×3** |
| `testdata/*.stream` + `*.gs` | 28 kleine Proben (Modus 06/00) | alle dekodieren; b7, b11, b19, b35 sind Generierungsartefakte |

> Im .gs der vier Artefakt-Proben blieb ein nacktes `\r`, wo der Strom
> ein `\n` enthält — ein Generierungsartefakt; der Dekoder hat recht,
> seine Ausgabe ist mit den komprimierten Strömen konsistent. Fünf
> frühere Proben-Fehlschläge (b11, b19, b35, pa16, pa20) wurden durch
> den Rollover-Fix aus Spek §5 geschlossen — es waren Matches an der
> Flagwort-Grenze.

## 2. Regressionsverfahren

Von der Repository-Wurzel:

```
go test ./internal/gse -v
```

führt das gesamte Korpus aus: die 6 synthetischen Paare mit bytengleichem
Vergleich gegen die .gs-Quellen und die 28 `*.stream`-Proben.

Erwartetes Ergebnis: jeder Untertest PASS. Jeder Fehlschlag ist eine
Regression.

Ein CLI-Smoke über das Korpus (Ergebnisse außerhalb des Korpus):

```
go build -o bin\pointsman.exe .\cmd\pointsman
pointsman batch testdata -o <temp-Verzeichnis>    # jede .gse, rekursiv
```

## 3. Neue Testpaare „Quelle ↔ .gse“ erzeugen

Zum Erweitern des Korpus:

```
"F:\Program Files\Trainz Simulator 2012\bin\TrainzUtil.exe" encrypt <datei>.gs -s
```

schreibt `<datei>.gse` neben die Quelle. Achtung: `compile` erzeugt
`.gsl` (VM-Bytecode) — ein anderes Format, ohne Bezug zu PointsMan.

Dump des unkomprimierten Stroms vor XOR (tiefes Debugging): die
Frida-Skripte `F:\TrainzLag\gse\xordump4.js` / `xordump5.js` (ein Hook
auf TrainzUtil.exe+0x4f8870, Spawn-Modus). Ablaufverfolgung der
Encoder-Symbole: `symtrace*.js` (ein Hook auf Kernel_7c.dll+0x61b0).
Debugging-Techniken stehen in `FAQ.md`.

## 4. Betriebsregeln der Umgebung

- `F:\Program Files\Trainz Simulator 2012\UserData\editing\` ist **nur
  lesend** (das sind zum Editieren geöffnete Benutzer-Assets; eine
  Änderung zerstört den Spielzustand). Für Experimente nach außen
  kopieren.
